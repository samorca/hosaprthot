package housekeeping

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

// IDGenerator creates housekeeping identifiers.
type IDGenerator func() (identifiers.ID, error)

// TransactionManager executes a callback inside one database transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// RoomReader provides the physical-room information required by housekeeping.
//
// The application can satisfy this interface with an adapter around the rooms
// service.
type RoomReader interface {
	GetRoomForHousekeeping(
		ctx context.Context,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*RoomSnapshot, error)
}

// RoomSnapshot contains the physical-room data required by housekeeping.
type RoomSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Active bool
}

// AvailableForHousekeeping reports whether the physical room remains available
// for housekeeping operations.
func (r RoomSnapshot) AvailableForHousekeeping() bool {
	return r.Active
}

// StayReader supplies the stay information required for turnover-task
// validation.
type StayReader interface {
	GetStayForHousekeeping(
		ctx context.Context,
		propertyID identifiers.ID,
		stayID identifiers.ID,
	) (*StaySnapshot, error)
}

// StaySnapshot contains the stay information required to create a turnover
// task.
type StaySnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomID     identifiers.ID

	CheckedOut bool
}

// ServiceConfig contains housekeeping service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Rooms RoomReader
	Stays StayReader

	Clock       Clock
	IDGenerator IDGenerator
}

// Service manages current room-state projections and housekeeping tasks.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	rooms RoomReader
	stays StayReader

	clock      Clock
	generateID IDGenerator
}

// NewService creates the housekeeping service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"housekeeping repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"housekeeping database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"housekeeping transaction manager must not be nil",
		)
	}

	if cfg.Rooms == nil {
		return nil, errors.New(
			"housekeeping room reader must not be nil",
		)
	}

	if cfg.Stays == nil {
		return nil, errors.New(
			"housekeeping stay reader must not be nil",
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

// CreateRoomState creates the current housekeeping projection for a physical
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
		input.Status = RoomStatusDirty
	}

	if err := ValidateCreateRoomStateInput(
		input,
	); err != nil {
		return nil, err
	}

	room, err := s.rooms.GetRoomForHousekeeping(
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

	if err := validateHousekeepingRoom(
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

		Notes: cloneStringPointer(
			input.Notes,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	// CLEAN must satisfy the database and model invariant requiring a
	// successful inspection/readiness timestamp.
	if state.Status == RoomStatusClean {
		state.InspectedAt = cloneTimePointer(
			&now,
		)
	}

	if state.Status == RoomStatusCleaning {
		state.StartedAt = cloneTimePointer(
			&now,
		)
	}

	if state.Status ==
		RoomStatusInspectionRequired {
		state.CleanedAt = cloneTimePointer(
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

// GetRoomState retrieves one property-scoped room-state record.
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

// GetRoomStateByRoom retrieves the current state for a physical room.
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

// GetReadiness returns the small cross-domain readiness projection.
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

// RequireOccupancyReady returns the readiness projection only when
// housekeeping permits occupancy.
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

// ListRoomStates returns current room-state projections and pagination
// metadata.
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

// UpdateRoomState replaces administrative room-state notes.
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

	update := UpdateRoomState{
		Notes: cloneStringPointer(
			input.Notes,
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
// Room State Transitions
// -------------------------------------------------------------------------

// MarkRoomDirty marks a room as requiring cleaning.
func (s *Service) MarkRoomDirty(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input MarkDirtyInput,
) (*RoomState, error) {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	if err := ValidateMarkDirtyInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRoomState(
		ctx,
		propertyID,
		stateID,
		func(
			tx database.Querier,
			state *RoomState,
			now time.Time,
		) error {
			if state.Status == RoomStatusDirty {
				return ErrRoomAlreadyDirty(
					state.RoomID,
				)
			}

			return s.repository.MarkRoomDirty(
				ctx,
				tx,
				propertyID,
				stateID,
				input.Notes,
				now,
			)
		},
	)
}

// StartRoomCleaning starts work on a dirty room.
func (s *Service) StartRoomCleaning(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input StartCleaningInput,
) (*RoomState, error) {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	if err := ValidateStartCleaningInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRoomState(
		ctx,
		propertyID,
		stateID,
		func(
			tx database.Querier,
			state *RoomState,
			now time.Time,
		) error {
			if state.Status ==
				RoomStatusCleaning {
				return ErrCleaningAlreadyStarted(
					state.RoomID,
				)
			}

			if !state.Status.CanStartCleaning() {
				return ErrInvalidRoomStatusTransition(
					state.Status,
					RoomStatusCleaning,
				)
			}

			return s.repository.StartRoomCleaning(
				ctx,
				tx,
				propertyID,
				stateID,
				now,
				input.Notes,
			)
		},
	)
}

// CompleteRoomCleaning completes active cleaning.
//
// Depending on policy input, the next state is CLEAN or
// INSPECTION_REQUIRED.
func (s *Service) CompleteRoomCleaning(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input CompleteCleaningInput,
) (*RoomState, error) {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	if err := ValidateCompleteCleaningInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRoomState(
		ctx,
		propertyID,
		stateID,
		func(
			tx database.Querier,
			state *RoomState,
			now time.Time,
		) error {
			if !state.Status.CanCompleteCleaning() {
				return ErrCleaningNotInProgress(
					state.RoomID,
					state.Status,
				)
			}

			nextStatus := RoomStatusClean

			var inspectedAt *time.Time

			if input.RequireInspection {
				nextStatus =
					RoomStatusInspectionRequired
			} else {
				// Direct completion to CLEAN must satisfy the room-state
				// invariant that CLEAN has an inspected/readiness timestamp.
				inspectedAt = cloneTimePointer(
					&now,
				)
			}

			return s.repository.CompleteRoomCleaning(
				ctx,
				tx,
				propertyID,
				stateID,
				nextStatus,
				now,
				inspectedAt,
				input.Notes,
			)
		},
	)
}

// InspectRoom records the result of a required inspection.
//
// Passing transitions to CLEAN. Failure transitions to DIRTY.
func (s *Service) InspectRoom(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input InspectRoomInput,
) (*RoomState, error) {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	if err := ValidateInspectRoomInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionRoomState(
		ctx,
		propertyID,
		stateID,
		func(
			tx database.Querier,
			state *RoomState,
			now time.Time,
		) error {
			if !state.Status.CanInspect() {
				return ErrInspectionNotRequired(
					state.RoomID,
					state.Status,
				)
			}

			nextStatus := RoomStatusDirty
			var inspectedAt *time.Time

			if input.Passed {
				nextStatus = RoomStatusClean
				inspectedAt = cloneTimePointer(
					&now,
				)
			}

			return s.repository.InspectRoom(
				ctx,
				tx,
				propertyID,
				stateID,
				nextStatus,
				inspectedAt,
				input.Notes,
				now,
			)
		},
	)
}

// SoftDeleteRoomState administratively removes a room-state projection.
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
// Task Creation
// -------------------------------------------------------------------------

// CreateTask creates an OPEN housekeeping task.
func (s *Service) CreateTask(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateTaskInput,
) (*Task, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateTaskInput(input)

	if err := ValidateCreateTaskInput(
		input,
	); err != nil {
		return nil, err
	}

	room, err := s.rooms.GetRoomForHousekeeping(
		ctx,
		propertyID,
		input.RoomID,
	)
	if err != nil {
		return nil, ErrTaskPersistence(
			operationTaskCreate,
			err,
		)
	}

	if err := validateHousekeepingRoom(
		propertyID,
		input.RoomID,
		room,
	); err != nil {
		return nil, err
	}

	if input.Type == TaskTypeTurnover {
		if err := s.validateTurnoverTask(
			ctx,
			propertyID,
			input,
		); err != nil {
			return nil, err
		}
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrTaskCreatePersistence(err)
	}

	now := s.now()

	task := &Task{
		ID: id,

		PropertyID: propertyID,
		RoomID:     input.RoomID,

		Status: TaskStatusOpen,
		Type:   input.Type,

		StayID: cloneIdentifierPointer(
			input.StayID,
		),

		AssignedTo: cloneIdentifierPointer(
			input.AssignedTo,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	newTask := NewTask{
		ID: task.ID,

		PropertyID: task.PropertyID,
		RoomID:     task.RoomID,

		Status: task.Status,
		Type:   task.Type,

		StayID: cloneIdentifierPointer(
			task.StayID,
		),

		AssignedTo: cloneIdentifierPointer(
			task.AssignedTo,
		),

		Notes: cloneStringPointer(
			task.Notes,
		),
	}

	if err := ValidateNewTask(newTask); err != nil {
		return nil, err
	}

	if err := ValidateTask(*task); err != nil {
		return nil, err
	}

	if err := s.repository.CreateTask(
		ctx,
		s.db,
		task,
	); err != nil {
		return nil, err
	}

	return task, nil
}

// -------------------------------------------------------------------------
// Task Retrieval / Listing
// -------------------------------------------------------------------------

// GetTask retrieves one property-scoped housekeeping task.
func (s *Service) GetTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
) (*Task, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateTaskLookup(
		propertyID,
		taskID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetTaskByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		taskID,
	)
}

// ListTasks lists housekeeping tasks with pagination metadata.
func (s *Service) ListTasks(
	ctx context.Context,
	filter TaskListFilter,
	page pagination.Params,
) ([]Task, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeTaskListFilter(filter)

	if err := ValidateTaskListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	tasks, total, err := s.repository.ListTasks(
		ctx,
		s.db,
		filter,
		page,
	)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return tasks, pagination.NewMeta(
		page,
		total,
	), nil
}

// UpdateTask replaces mutable task metadata.
func (s *Service) UpdateTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input UpdateTaskInput,
) (*Task, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeUpdateTaskInput(input)

	if err := ValidateUpdateTaskInput(
		input,
	); err != nil {
		return nil, err
	}

	task, err :=
		s.repository.GetTaskByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			taskID,
		)
	if err != nil {
		return nil, err
	}

	if task.IsDeleted() {
		return nil, ErrTaskDeleted(taskID)
	}

	if task.Status.IsTerminal() {
		return nil, ErrInvalidTaskTransition(
			task.Status,
			task.Status,
		)
	}

	update := UpdateTask{
		AssignedTo: cloneIdentifierPointer(
			input.AssignedTo,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),
	}

	if err := ValidateUpdateTask(
		update,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateTask(
		ctx,
		s.db,
		propertyID,
		taskID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetTaskByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		taskID,
	)
}

// -------------------------------------------------------------------------
// Task Transitions
// -------------------------------------------------------------------------

// StartTask transitions OPEN to IN_PROGRESS.
func (s *Service) StartTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input StartTaskInput,
) (*Task, error) {
	input = NormalizeStartTaskInput(input)

	if err := ValidateStartTaskInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionTask(
		ctx,
		propertyID,
		taskID,
		func(
			tx database.Querier,
			task *Task,
			now time.Time,
		) error {
			if task.Status ==
				TaskStatusInProgress {
				return ErrTaskAlreadyStarted(
					taskID,
				)
			}

			if !task.Status.CanStart() {
				return ErrInvalidTaskTransition(
					task.Status,
					TaskStatusInProgress,
				)
			}

			return s.repository.StartTask(
				ctx,
				tx,
				propertyID,
				taskID,
				input,
				now,
			)
		},
	)
}

// CompleteTask transitions IN_PROGRESS to COMPLETED.
func (s *Service) CompleteTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input CompleteTaskInput,
) (*Task, error) {
	input = NormalizeCompleteTaskInput(input)

	if err := ValidateCompleteTaskInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionTask(
		ctx,
		propertyID,
		taskID,
		func(
			tx database.Querier,
			task *Task,
			now time.Time,
		) error {
			if task.Status ==
				TaskStatusCompleted {
				return ErrTaskAlreadyCompleted(
					taskID,
				)
			}

			if !task.Status.CanComplete() {
				return ErrTaskNotInProgress(
					taskID,
					task.Status,
				)
			}

			return s.repository.CompleteTask(
				ctx,
				tx,
				propertyID,
				taskID,
				input,
				now,
			)
		},
	)
}

// CancelTask transitions OPEN or IN_PROGRESS to CANCELLED.
func (s *Service) CancelTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input CancelTaskInput,
) (*Task, error) {
	input = NormalizeCancelTaskInput(input)

	if err := ValidateCancelTaskInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionTask(
		ctx,
		propertyID,
		taskID,
		func(
			tx database.Querier,
			task *Task,
			now time.Time,
		) error {
			if task.Status ==
				TaskStatusCancelled {
				return ErrTaskAlreadyCancelled(
					taskID,
				)
			}

			if !task.Status.CanCancel() {
				return ErrTaskCannotCancel(
					taskID,
					task.Status,
				)
			}

			return s.repository.CancelTask(
				ctx,
				tx,
				propertyID,
				taskID,
				input,
				now,
			)
		},
	)
}

// SoftDeleteTask removes a terminal task from normal directory queries.
func (s *Service) SoftDeleteTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	task, err :=
		s.repository.GetTaskByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			taskID,
		)
	if err != nil {
		return err
	}

	if task.IsDeleted() {
		return ErrTaskDeleted(taskID)
	}

	if !task.Status.IsTerminal() {
		return ErrInvalidTaskTransition(
			task.Status,
			task.Status,
		)
	}

	return s.repository.SoftDeleteTask(
		ctx,
		s.db,
		propertyID,
		taskID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Transition Helpers
// -------------------------------------------------------------------------

type roomStateTransition func(
	tx database.Querier,
	state *RoomState,
	now time.Time,
) error

func (s *Service) transitionRoomState(
	ctx context.Context,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	transition roomStateTransition,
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

			if err := transition(
				tx,
				state,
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
				"room-state transition completed without a result",
			),
		)
	}

	return updated, nil
}

type taskTransition func(
	tx database.Querier,
	task *Task,
	now time.Time,
) error

func (s *Service) transitionTask(
	ctx context.Context,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	transition taskTransition,
) (*Task, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateTaskLookup(
		propertyID,
		taskID,
	); err != nil {
		return nil, err
	}

	var updated *Task

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			task, err :=
				s.repository.GetTaskForUpdate(
					ctx,
					tx,
					propertyID,
					taskID,
				)
			if err != nil {
				return err
			}

			if task.IsDeleted() {
				return ErrTaskDeleted(taskID)
			}

			if err := transition(
				tx,
				task,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetTaskByPropertyAndID(
					ctx,
					tx,
					propertyID,
					taskID,
				)
			if err != nil {
				return err
			}

			return ValidateTask(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrTaskUpdatePersistence(
			errors.New(
				"task transition completed without a result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Turnover Validation
// -------------------------------------------------------------------------

func (s *Service) validateTurnoverTask(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateTaskInput,
) error {
	if input.StayID == nil ||
		input.StayID.IsZero() {
		return ErrStayPropertyMismatch()
	}

	stay, err := s.stays.GetStayForHousekeeping(
		ctx,
		propertyID,
		*input.StayID,
	)
	if err != nil {
		return ErrTaskPersistence(
			operationTaskCreate,
			err,
		)
	}

	if stay == nil ||
		stay.PropertyID != propertyID {
		return ErrStayPropertyMismatch()
	}

	if stay.ID != *input.StayID {
		return ErrStayPropertyMismatch()
	}

	if stay.RoomID != input.RoomID {
		return ErrStayRoomMismatch(
			input.RoomID,
			*input.StayID,
		)
	}

	if !stay.CheckedOut {
		return ErrTaskPersistence(
			operationTaskCreate,
			errors.New(
				"turnover task requires a checked-out stay",
			),
		)
	}

	exists, err :=
		s.repository.ExistsLiveTurnoverTask(
			ctx,
			s.db,
			propertyID,
			input.RoomID,
			*input.StayID,
			nil,
		)
	if err != nil {
		return err
	}

	if exists {
		return ErrTurnoverTaskAlreadyExists(
			propertyID,
			input.RoomID,
			*input.StayID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Room Validation
// -------------------------------------------------------------------------

func validateHousekeepingRoom(
	propertyID identifiers.ID,
	roomID identifiers.ID,
	room *RoomSnapshot,
) error {
	if room == nil {
		return ErrRoomUnavailable(roomID)
	}

	if room.PropertyID != propertyID {
		return ErrRoomPropertyMismatch()
	}

	if room.ID != roomID {
		return ErrRoomPropertyMismatch()
	}

	if !room.AvailableForHousekeeping() {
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
			"housekeeping service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"housekeeping repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"housekeeping database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"housekeeping transaction manager is not initialized",
		)
	}

	if s.rooms == nil {
		return errors.New(
			"housekeeping room reader is not initialized",
		)
	}

	if s.stays == nil {
		return errors.New(
			"housekeeping stay reader is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"housekeeping clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"housekeeping identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
