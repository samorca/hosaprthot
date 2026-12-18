package maintenance

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates maintenance-domain identifiers.
type IDGenerator func() (identifiers.ID, error)

// TransactionManager executes a callback inside one database transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// RoomReader supplies the physical-room information required by maintenance.
type RoomReader interface {
	GetRoomForMaintenance(
		ctx context.Context,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*RoomSnapshot, error)
}

// RoomSnapshot contains the physical-room data required by maintenance.
type RoomSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Active bool
}

// AvailableForMaintenance reports whether the room remains available to the
// maintenance domain.
func (r RoomSnapshot) AvailableForMaintenance() bool {
	return r.Active
}

// StayReader supplies optional stay information for work-order validation.
type StayReader interface {
	GetStayForMaintenance(
		ctx context.Context,
		propertyID identifiers.ID,
		stayID identifiers.ID,
	) (*StaySnapshot, error)
}

// StaySnapshot contains the stay information needed to associate a maintenance
// work order with a stay and physical room.
type StaySnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomID     identifiers.ID
}

// ServiceConfig contains maintenance service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Rooms RoomReader
	Stays StayReader

	Clock       Clock
	IDGenerator IDGenerator
}

// Service manages current maintenance room projections and work orders.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	rooms RoomReader
	stays StayReader

	clock      Clock
	generateID IDGenerator
}

// NewService creates the maintenance service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"maintenance repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"maintenance database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"maintenance transaction manager must not be nil",
		)
	}

	if cfg.Rooms == nil {
		return nil, errors.New(
			"maintenance room reader must not be nil",
		)
	}

	if cfg.Stays == nil {
		return nil, errors.New(
			"maintenance stay reader must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		transactions: cfg.Transactions,

		rooms: cfg.Rooms,
		stays: cfg.Stays,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Room State Creation
// -------------------------------------------------------------------------

// CreateRoomState creates the current maintenance projection for a physical
// room.
func (s *Service) CreateRoomState(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateRoomStateInput,
) (*RoomState, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateRoomStateInput(
		input,
	)

	if input.Status == "" {
		input.Status = RoomStatusAvailable
	}

	if err := ValidateCreateRoomStateInput(
		input,
	); err != nil {
		return nil, err
	}

	room, err := s.rooms.GetRoomForMaintenance(
		ctx,
		propertyID,
		input.RoomID,
	)
	if err != nil {
		return nil, ErrRoomStatePersistence(
			operationRoomStateCreate,
			err,
		)
	}

	if err := validateMaintenanceRoom(
		propertyID,
		input.RoomID,
		room,
	); err != nil {
		return nil, err
	}

	exists, err := s.repository.ExistsRoomState(
		ctx,
		s.db,
		propertyID,
		input.RoomID,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrRoomStateAlreadyExists(
			propertyID,
			input.RoomID,
		)
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrRoomStateCreatePersistence(
			err,
		)
	}

	now := s.now()

	state := &RoomState{
		ID: id,

		PropertyID: propertyID,
		RoomID:     input.RoomID,

		Status: input.Status,

		Reason: cloneStringPointer(
			input.Reason,
		),

		ExpectedReturnAt: cloneTimePointer(
			input.ExpectedReturnAt,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if state.Status.BlocksOccupancy() {
		state.BlockedAt = cloneTimePointer(
			&now,
		)
	}

	if err := ValidateRoomState(
		*state,
	); err != nil {
		return nil, err
	}

	if err := s.repository.CreateRoomState(
		ctx,
		s.db,
		state,
	); err != nil {
		return nil, err
	}

	return state, nil
}

// -------------------------------------------------------------------------
// Room State Retrieval
// -------------------------------------------------------------------------

func (s *Service) GetRoomState(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
) (*RoomState, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateRoomStateLookup(
		propertyID,
		stateID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomStateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		stateID,
	)
}

func (s *Service) GetRoomStateByRoom(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*RoomState, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateRoomStateRoomLookup(
		propertyID,
		roomID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomStateByRoom(
		ctx,
		s.db,
		propertyID,
		roomID,
	)
}

// GetReadiness returns the narrow cross-domain maintenance readiness
// projection.
func (s *Service) GetReadiness(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*Readiness, error) {
	state, err := s.GetRoomStateByRoom(
		ctx,
		propertyID,
		roomID,
	)
	if err != nil {
		return nil, err
	}

	readiness := state.Readiness()

	return &readiness, nil
}

// RequireOccupancyReady returns readiness only when maintenance permits
// occupancy.
func (s *Service) RequireOccupancyReady(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*Readiness, error) {
	state, err := s.GetRoomStateByRoom(
		ctx,
		propertyID,
		roomID,
	)
	if err != nil {
		return nil, err
	}

	if !state.OccupancyReady() {
		return nil, ErrRoomNotOccupancyReady(
			roomID,
			state.Status,
		)
	}

	readiness := state.Readiness()

	return &readiness, nil
}

// ListRoomStates returns maintenance room projections and pagination metadata.
func (s *Service) ListRoomStates(
	ctx context.Context,
	filter RoomStateListFilter,
	page pagination.Params,
) ([]RoomState, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeRoomStateListFilter(
		filter,
	)

	if err := ValidateRoomStateListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	states, total, err :=
		s.repository.ListRoomStates(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return states, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Room State Metadata
// -------------------------------------------------------------------------

func (s *Service) UpdateRoomState(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input UpdateRoomStateInput,
) (*RoomState, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeUpdateRoomStateInput(
		input,
	)

	if err := ValidateUpdateRoomStateInput(
		input,
	); err != nil {
		return nil, err
	}

	state, err :=
		s.repository.GetRoomStateByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			stateID,
		)
	if err != nil {
		return nil, err
	}

	if state.IsDeleted() {
		return nil, ErrRoomStateDeleted(
			stateID,
		)
	}

	if state.Status == RoomStatusAvailable &&
		input.ExpectedReturnAt != nil {
		return nil, ErrInvalidRoomStatusTransition(
			state.Status,
			state.Status,
		)
	}

	if state.BlockedAt != nil &&
		input.ExpectedReturnAt != nil &&
		!input.ExpectedReturnAt.After(
			*state.BlockedAt,
		) {
		return nil, ErrRoomStateUpdatePersistence(
			errors.New(
				"expected return time must be after blocked time",
			),
		)
	}

	update := UpdateRoomState{
		Reason: cloneStringPointer(
			input.Reason,
		),

		ExpectedReturnAt: cloneTimePointer(
			input.ExpectedReturnAt,
		),
	}

	if err := ValidateUpdateRoomState(
		update,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateRoomState(
		ctx,
		s.db,
		propertyID,
		stateID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomStateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		stateID,
	)
}

// -------------------------------------------------------------------------
// Room State Lifecycle
// -------------------------------------------------------------------------

// BlockRoom transitions an AVAILABLE room to OUT_OF_SERVICE or OUT_OF_ORDER.
func (s *Service) BlockRoom(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input BlockRoomInput,
) (*RoomState, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeBlockRoomInput(input)

	if err := ValidateBlockRoomInput(
		input,
	); err != nil {
		return nil, err
	}

	var updated *RoomState

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			state, err :=
				s.repository.GetRoomStateForUpdate(
					ctx,
					tx,
					propertyID,
					stateID,
				)
			if err != nil {
				return err
			}

			if state.IsDeleted() {
				return ErrRoomStateDeleted(
					stateID,
				)
			}

			if state.Status.BlocksOccupancy() {
				return ErrRoomAlreadyBlocked(
					state.RoomID,
					state.Status,
				)
			}

			now := s.now()

			if input.ExpectedReturnAt != nil &&
				!input.ExpectedReturnAt.After(
					now,
				) {
				return ErrRoomStateUpdatePersistence(
					errors.New(
						"expected return time must be after blocked time",
					),
				)
			}

			if err := s.repository.BlockRoom(
				ctx,
				tx,
				propertyID,
				stateID,
				input.Status,
				input.Reason,
				now,
				input.ExpectedReturnAt,
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetRoomStateByPropertyAndID(
					ctx,
					tx,
					propertyID,
					stateID,
				)
			if err != nil {
				return err
			}

			return ValidateRoomState(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrRoomStateUpdatePersistence(
			errors.New(
				"room blocking completed without a state result",
			),
		)
	}

	return updated, nil
}

// RestoreRoom returns a blocked room to AVAILABLE after verifying that no
// active occupancy-blocking work orders remain.
func (s *Service) RestoreRoom(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input RestoreRoomInput,
) (*RoomState, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeRestoreRoomInput(input)

	if err := ValidateRestoreRoomInput(
		input,
	); err != nil {
		return nil, err
	}

	var updated *RoomState

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			state, err :=
				s.repository.GetRoomStateForUpdate(
					ctx,
					tx,
					propertyID,
					stateID,
				)
			if err != nil {
				return err
			}

			if state.IsDeleted() {
				return ErrRoomStateDeleted(
					stateID,
				)
			}

			if state.Status == RoomStatusAvailable {
				return ErrRoomAlreadyAvailable(
					state.RoomID,
				)
			}

			blocking, err :=
				s.repository.HasLiveBlockingWorkOrders(
					ctx,
					tx,
					propertyID,
					state.RoomID,
					nil,
				)
			if err != nil {
				return err
			}

			if blocking {
				return ErrBlockingWorkOrdersRemain(
					state.RoomID,
				)
			}

			if err := s.repository.RestoreRoom(
				ctx,
				tx,
				propertyID,
				stateID,
				input.Reason,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetRoomStateByPropertyAndID(
					ctx,
					tx,
					propertyID,
					stateID,
				)
			if err != nil {
				return err
			}

			return ValidateRoomState(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrRoomStateUpdatePersistence(
			errors.New(
				"room restoration completed without a state result",
			),
		)
	}

	return updated, nil
}

func (s *Service) SoftDeleteRoomState(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	state, err :=
		s.repository.GetRoomStateByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			stateID,
		)
	if err != nil {
		return err
	}

	if state.IsDeleted() {
		return ErrRoomStateDeleted(stateID)
	}

	return s.repository.SoftDeleteRoomState(
		ctx,
		s.db,
		propertyID,
		stateID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Work Order Creation
// -------------------------------------------------------------------------

func (s *Service) CreateWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateWorkOrderInput,
) (*WorkOrder, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateWorkOrderInput(
		input,
	)

	if input.Priority == "" {
		input.Priority = PriorityNormal
	}

	if input.Category == "" {
		input.Category = CategoryGeneral
	}

	if err := ValidateCreateWorkOrderInput(
		input,
	); err != nil {
		return nil, err
	}

	room, err := s.rooms.GetRoomForMaintenance(
		ctx,
		propertyID,
		input.RoomID,
	)
	if err != nil {
		return nil, ErrWorkOrderPersistence(
			operationWorkOrderCreate,
			err,
		)
	}

	if err := validateMaintenanceRoom(
		propertyID,
		input.RoomID,
		room,
	); err != nil {
		return nil, err
	}

	if input.StayID != nil {
		if err := s.validateWorkOrderStay(
			ctx,
			propertyID,
			input.RoomID,
			*input.StayID,
		); err != nil {
			return nil, err
		}
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrWorkOrderCreatePersistence(
			err,
		)
	}

	now := s.now()

	order := &WorkOrder{
		ID: id,

		PropertyID: propertyID,
		RoomID:     input.RoomID,

		Status: WorkOrderStatusOpen,

		Priority: input.Priority,
		Category: input.Category,

		Title: input.Title,

		Description: cloneStringPointer(
			input.Description,
		),

		BlocksOccupancy: input.BlocksOccupancy,

		AssignedTo: cloneIdentifierPointer(
			input.AssignedTo,
		),

		StayID: cloneIdentifierPointer(
			input.StayID,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	newOrder := NewWorkOrder{
		ID: order.ID,

		PropertyID: order.PropertyID,
		RoomID:     order.RoomID,

		Status: order.Status,

		Priority: order.Priority,
		Category: order.Category,

		Title: order.Title,

		Description: cloneStringPointer(
			order.Description,
		),

		BlocksOccupancy: order.BlocksOccupancy,

		AssignedTo: cloneIdentifierPointer(
			order.AssignedTo,
		),

		StayID: cloneIdentifierPointer(
			order.StayID,
		),
	}

	if err := ValidateNewWorkOrder(
		newOrder,
	); err != nil {
		return nil, err
	}

	if err := ValidateWorkOrder(
		*order,
	); err != nil {
		return nil, err
	}

	if err := s.repository.CreateWorkOrder(
		ctx,
		s.db,
		order,
	); err != nil {
		return nil, err
	}

	return order, nil
}

// -------------------------------------------------------------------------
// Work Order Retrieval / Listing
// -------------------------------------------------------------------------

func (s *Service) GetWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
) (*WorkOrder, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateWorkOrderLookup(
		propertyID,
		workOrderID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetWorkOrderByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		workOrderID,
	)
}

func (s *Service) ListWorkOrders(
	ctx context.Context,
	filter WorkOrderListFilter,
	page pagination.Params,
) ([]WorkOrder, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeWorkOrderListFilter(
		filter,
	)

	if err := ValidateWorkOrderListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	orders, total, err :=
		s.repository.ListWorkOrders(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return orders, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Work Order Metadata
// -------------------------------------------------------------------------

func (s *Service) UpdateWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input UpdateWorkOrderInput,
) (*WorkOrder, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeUpdateWorkOrderInput(
		input,
	)

	if err := ValidateUpdateWorkOrderInput(
		input,
	); err != nil {
		return nil, err
	}

	order, err :=
		s.repository.GetWorkOrderByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			workOrderID,
		)
	if err != nil {
		return nil, err
	}

	if order.IsDeleted() {
		return nil, ErrWorkOrderDeleted(
			workOrderID,
		)
	}

	if order.Status.IsTerminal() {
		return nil, ErrInvalidWorkOrderTransition(
			order.Status,
			order.Status,
		)
	}

	update := UpdateWorkOrder{
		Priority: input.Priority,
		Category: input.Category,

		Title: input.Title,

		Description: cloneStringPointer(
			input.Description,
		),

		BlocksOccupancy: input.BlocksOccupancy,

		AssignedTo: cloneIdentifierPointer(
			input.AssignedTo,
		),
	}

	if err := ValidateUpdateWorkOrder(
		update,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateWorkOrder(
		ctx,
		s.db,
		propertyID,
		workOrderID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetWorkOrderByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		workOrderID,
	)
}

// -------------------------------------------------------------------------
// Work Order Lifecycle
// -------------------------------------------------------------------------

func (s *Service) StartWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input StartWorkOrderInput,
) (*WorkOrder, error) {
	input = NormalizeStartWorkOrderInput(
		input,
	)

	if err := ValidateStartWorkOrderInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionWorkOrder(
		ctx,
		propertyID,
		workOrderID,
		func(
			tx database.Querier,
			order *WorkOrder,
			now time.Time,
		) error {
			if order.Status ==
				WorkOrderStatusInProgress {
				return ErrWorkOrderAlreadyStarted(
					workOrderID,
				)
			}

			if !order.Status.CanStart() {
				return ErrInvalidWorkOrderTransition(
					order.Status,
					WorkOrderStatusInProgress,
				)
			}

			return s.repository.StartWorkOrder(
				ctx,
				tx,
				propertyID,
				workOrderID,
				input,
				now,
			)
		},
	)
}

// ResolveWorkOrder resolves maintenance work. If RestoreRoom is requested, the
// room is restored only when no other live blocking work orders remain.
func (s *Service) ResolveWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input ResolveWorkOrderInput,
) (*WorkOrder, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeResolveWorkOrderInput(
		input,
	)

	if err := ValidateResolveWorkOrderInput(
		input,
	); err != nil {
		return nil, err
	}

	var updated *WorkOrder

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			order, err :=
				s.repository.GetWorkOrderForUpdate(
					ctx,
					tx,
					propertyID,
					workOrderID,
				)
			if err != nil {
				return err
			}

			if order.IsDeleted() {
				return ErrWorkOrderDeleted(
					workOrderID,
				)
			}

			if order.Status ==
				WorkOrderStatusResolved {
				return ErrWorkOrderAlreadyResolved(
					workOrderID,
				)
			}

			if !order.Status.CanResolve() {
				return ErrWorkOrderNotInProgress(
					workOrderID,
					order.Status,
				)
			}

			now := s.now()

			if err := s.repository.ResolveWorkOrder(
				ctx,
				tx,
				propertyID,
				workOrderID,
				input,
				now,
			); err != nil {
				return err
			}

			if input.RestoreRoom {
				if err := s.restoreRoomAfterResolution(
					ctx,
					tx,
					propertyID,
					order,
					input.Description,
					now,
				); err != nil {
					return err
				}
			}

			updated, err =
				s.repository.GetWorkOrderByPropertyAndID(
					ctx,
					tx,
					propertyID,
					workOrderID,
				)
			if err != nil {
				return err
			}

			return ValidateWorkOrder(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrWorkOrderUpdatePersistence(
			errors.New(
				"work-order resolution completed without a result",
			),
		)
	}

	return updated, nil
}

func (s *Service) CancelWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input CancelWorkOrderInput,
) (*WorkOrder, error) {
	input = NormalizeCancelWorkOrderInput(
		input,
	)

	if err := ValidateCancelWorkOrderInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionWorkOrder(
		ctx,
		propertyID,
		workOrderID,
		func(
			tx database.Querier,
			order *WorkOrder,
			now time.Time,
		) error {
			if order.Status ==
				WorkOrderStatusCancelled {
				return ErrWorkOrderAlreadyCancelled(
					workOrderID,
				)
			}

			if !order.Status.CanCancel() {
				return ErrWorkOrderCannotCancel(
					workOrderID,
					order.Status,
				)
			}

			return s.repository.CancelWorkOrder(
				ctx,
				tx,
				propertyID,
				workOrderID,
				input,
				now,
			)
		},
	)
}

func (s *Service) SoftDeleteWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	order, err :=
		s.repository.GetWorkOrderByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			workOrderID,
		)
	if err != nil {
		return err
	}

	if order.IsDeleted() {
		return ErrWorkOrderDeleted(
			workOrderID,
		)
	}

	if !order.Status.IsTerminal() {
		return ErrInvalidWorkOrderTransition(
			order.Status,
			order.Status,
		)
	}

	return s.repository.SoftDeleteWorkOrder(
		ctx,
		s.db,
		propertyID,
		workOrderID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Work Order Transition Helper
// -------------------------------------------------------------------------

type workOrderTransition func(
	tx database.Querier,
	order *WorkOrder,
	now time.Time,
) error

func (s *Service) transitionWorkOrder(
	ctx context.Context,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	transition workOrderTransition,
) (*WorkOrder, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateWorkOrderLookup(
		propertyID,
		workOrderID,
	); err != nil {
		return nil, err
	}

	var updated *WorkOrder

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			order, err :=
				s.repository.GetWorkOrderForUpdate(
					ctx,
					tx,
					propertyID,
					workOrderID,
				)
			if err != nil {
				return err
			}

			if order.IsDeleted() {
				return ErrWorkOrderDeleted(
					workOrderID,
				)
			}

			if err := transition(
				tx,
				order,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetWorkOrderByPropertyAndID(
					ctx,
					tx,
					propertyID,
					workOrderID,
				)
			if err != nil {
				return err
			}

			return ValidateWorkOrder(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrWorkOrderUpdatePersistence(
			errors.New(
				"work-order transition completed without a result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Resolution / Room Restoration
// -------------------------------------------------------------------------

func (s *Service) restoreRoomAfterResolution(
	ctx context.Context,
	tx database.Querier,
	propertyID identifiers.ID,
	order *WorkOrder,
	reason *string,
	now time.Time,
) error {
	if order == nil {
		return ErrWorkOrderUpdatePersistence(
			errors.New(
				"resolved work order must not be nil",
			),
		)
	}

	state, err :=
		s.repository.GetRoomStateByRoomForUpdate(
			ctx,
			tx,
			propertyID,
			order.RoomID,
		)
	if err != nil {
		return err
	}

	if state.IsDeleted() {
		return ErrRoomStateDeleted(state.ID)
	}

	if state.Status == RoomStatusAvailable {
		return nil
	}

	blocking, err :=
		s.repository.HasLiveBlockingWorkOrders(
			ctx,
			tx,
			propertyID,
			order.RoomID,
			&order.ID,
		)
	if err != nil {
		return err
	}

	if blocking {
		return ErrBlockingWorkOrdersRemain(
			order.RoomID,
		)
	}

	return s.repository.RestoreRoom(
		ctx,
		tx,
		propertyID,
		state.ID,
		reason,
		now,
	)
}

// -------------------------------------------------------------------------
// Stay Validation
// -------------------------------------------------------------------------

func (s *Service) validateWorkOrderStay(
	ctx context.Context,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	stayID identifiers.ID,
) error {
	stay, err := s.stays.GetStayForMaintenance(
		ctx,
		propertyID,
		stayID,
	)
	if err != nil {
		return ErrWorkOrderPersistence(
			operationWorkOrderCreate,
			err,
		)
	}

	if stay == nil ||
		stay.PropertyID != propertyID ||
		stay.ID != stayID {
		return ErrStayPropertyMismatch()
	}

	if stay.RoomID != roomID {
		return ErrStayRoomMismatch(
			roomID,
			stayID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Physical Room Validation
// -------------------------------------------------------------------------

func validateMaintenanceRoom(
	propertyID identifiers.ID,
	roomID identifiers.ID,
	room *RoomSnapshot,
) error {
	if room == nil {
		return ErrRoomUnavailable(roomID)
	}

	if room.PropertyID != propertyID ||
		room.ID != roomID {
		return ErrRoomPropertyMismatch()
	}

	if !room.AvailableForMaintenance() {
		return ErrRoomUnavailable(roomID)
	}

	return nil
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"maintenance service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"maintenance repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"maintenance database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"maintenance transaction manager is not initialized",
		)
	}

	if s.rooms == nil {
		return errors.New(
			"maintenance room reader is not initialized",
		)
	}

	if s.stays == nil {
		return errors.New(
			"maintenance stay reader is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"maintenance clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"maintenance identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
