package maintenance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maintenanceSQLStateUniqueViolation     = "23505"
	maintenanceSQLStateForeignKeyViolation = "23503"

	constraintMaintenanceRoomStateUnique = "maintenance_room_states_room_uidx"

	constraintMaintenanceRoomStateRoom = "maintenance_room_states_room_property_fk"

	constraintMaintenanceWorkOrderRoom = "maintenance_work_orders_room_property_fk"

	operationRoomStateExists = "maintenance.room_state.exists"

	operationRoomStateLock = "maintenance.room_state.lock"

	operationBlockingWorkOrderCheck = "maintenance.work_order.blocking_check"

	operationWorkOrderLock = "maintenance.work_order.lock"
)

const maintenanceRoomStateColumns = `
	id,
	property_id,
	room_id,
	status,
	reason,
	blocked_at,
	expected_return_at,
	created_at,
	updated_at,
	deleted_at
`

const maintenanceWorkOrderColumns = `
	id,
	property_id,
	room_id,
	status,
	priority,
	category,
	title,
	description,
	blocks_occupancy,
	assigned_to,
	stay_id,
	created_at,
	updated_at,
	started_at,
	resolved_at,
	cancelled_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL maintenance repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Room State Creation
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRoomState(
	ctx context.Context,
	db database.Querier,
	state *RoomState,
) error {
	if state == nil {
		return ErrRoomStateCreatePersistence(
			errors.New("maintenance room state must not be nil"),
		)
	}

	const query = `
		INSERT INTO maintenance_room_states (
			id,
			property_id,
			room_id,
			status,
			reason,
			blocked_at,
			expected_return_at,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		state.ID.String(),
		state.PropertyID.String(),
		state.RoomID.String(),
		state.Status.String(),
		maintenanceOptionalString(state.Reason),
		state.BlockedAt,
		state.ExpectedReturnAt,
		state.CreatedAt,
		state.UpdatedAt,
		state.DeletedAt,
	)
	if err != nil {
		return translateMaintenanceRoomStateWriteError(
			err,
			state.PropertyID,
			state.RoomID,
			operationRoomStateCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) ExistsRoomState(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	excludeStateID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM maintenance_room_states
			WHERE property_id = $1
			  AND room_id = $2
			  AND deleted_at IS NULL
	`

	args := []any{
		propertyID.String(),
		roomID.String(),
	}

	if excludeStateID != nil {
		query += " AND id <> $3"

		args = append(
			args,
			excludeStateID.String(),
		)
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrRoomStatePersistence(
			operationRoomStateExists,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Room State Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetRoomStateByID(
	ctx context.Context,
	db database.Querier,
	stateID identifiers.ID,
) (*RoomState, error) {
	query := `
		SELECT
			` + maintenanceRoomStateColumns + `
		FROM maintenance_room_states
		WHERE id = $1
	`

	state, err := scanMaintenanceRoomState(
		db.QueryRow(ctx, query, stateID.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomStateNotFound(stateID)
		}

		return nil, ErrRoomStateGetPersistence(err)
	}

	return state, nil
}

func (r *PostgresRepository) GetRoomStateByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
) (*RoomState, error) {
	query := `
		SELECT
			` + maintenanceRoomStateColumns + `
		FROM maintenance_room_states
		WHERE property_id = $1
		  AND id = $2
	`

	state, err := scanMaintenanceRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			stateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomStatePropertyMismatch()
		}

		return nil, ErrRoomStateGetPersistence(err)
	}

	return state, nil
}

func (r *PostgresRepository) GetRoomStateByRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*RoomState, error) {
	query := `
		SELECT
			` + maintenanceRoomStateColumns + `
		FROM maintenance_room_states
		WHERE property_id = $1
		  AND room_id = $2
		  AND deleted_at IS NULL
	`

	state, err := scanMaintenanceRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomStateForRoomNotFound(roomID)
		}

		return nil, ErrRoomStateGetPersistence(err)
	}

	return state, nil
}

func (r *PostgresRepository) GetRoomStateForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
) (*RoomState, error) {
	query := `
		SELECT
			` + maintenanceRoomStateColumns + `
		FROM maintenance_room_states
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	state, err := scanMaintenanceRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			stateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomStatePropertyMismatch()
		}

		return nil, ErrRoomStatePersistence(
			operationRoomStateLock,
			err,
		)
	}

	return state, nil
}

func (r *PostgresRepository) GetRoomStateByRoomForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*RoomState, error) {
	query := `
		SELECT
			` + maintenanceRoomStateColumns + `
		FROM maintenance_room_states
		WHERE property_id = $1
		  AND room_id = $2
		  AND deleted_at IS NULL
		FOR UPDATE
	`

	state, err := scanMaintenanceRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomStateForRoomNotFound(roomID)
		}

		return nil, ErrRoomStatePersistence(
			operationRoomStateLock,
			err,
		)
	}

	return state, nil
}

// -------------------------------------------------------------------------
// Room State Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListRoomStates(
	ctx context.Context,
	db database.Querier,
	filter RoomStateListFilter,
	page pagination.Params,
) ([]RoomState, int64, error) {
	where, args := buildMaintenanceRoomStateWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM maintenance_room_states
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, ErrRoomStateListPersistence(err)
	}

	if total == 0 {
		return []RoomState{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM maintenance_room_states
			%s
			ORDER BY
				status ASC,
				updated_at ASC,
				room_id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		maintenanceRoomStateColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, ErrRoomStateListPersistence(err)
	}
	defer rows.Close()

	states := make(
		[]RoomState,
		0,
		page.Limit(),
	)

	for rows.Next() {
		state, scanErr :=
			scanMaintenanceRoomState(rows)
		if scanErr != nil {
			return nil, 0,
				ErrRoomStateListPersistence(
					scanErr,
				)
		}

		states = append(states, *state)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrRoomStateListPersistence(err)
	}

	return states, total, nil
}

// -------------------------------------------------------------------------
// Room State Metadata
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateRoomState(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	input UpdateRoomState,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE maintenance_room_states
		SET
			reason = $3,
			expected_return_at = $4,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		maintenanceOptionalString(input.Reason),
		input.ExpectedReturnAt,
		updatedAt,
	)
	if err != nil {
		return ErrRoomStateUpdatePersistence(err)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomStatePropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Room State Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) BlockRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	status RoomStatus,
	reason *string,
	blockedAt time.Time,
	expectedReturnAt *time.Time,
) error {
	const query = `
		UPDATE maintenance_room_states
		SET
			status = $3,
			reason = $4,
			blocked_at = $5,
			expected_return_at = $6,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'AVAILABLE'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		status.String(),
		maintenanceOptionalString(reason),
		blockedAt,
		expectedReturnAt,
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateBlock,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	state, err := r.GetRoomStateByPropertyAndID(
		ctx,
		db,
		propertyID,
		stateID,
	)
	if err != nil {
		return err
	}

	if state.IsDeleted() {
		return ErrRoomStateDeleted(stateID)
	}

	if state.Status.BlocksOccupancy() {
		return ErrRoomAlreadyBlocked(
			state.RoomID,
			state.Status,
		)
	}

	return ErrInvalidRoomStatusTransition(
		state.Status,
		status,
	)
}

func (r *PostgresRepository) RestoreRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	reason *string,
	restoredAt time.Time,
) error {
	const query = `
		UPDATE maintenance_room_states
		SET
			status = 'AVAILABLE',
			reason = $3,
			blocked_at = NULL,
			expected_return_at = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'OUT_OF_SERVICE',
			'OUT_OF_ORDER'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		maintenanceOptionalString(reason),
		restoredAt,
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateRestore,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	state, err := r.GetRoomStateByPropertyAndID(
		ctx,
		db,
		propertyID,
		stateID,
	)
	if err != nil {
		return err
	}

	if state.IsDeleted() {
		return ErrRoomStateDeleted(stateID)
	}

	if state.Status == RoomStatusAvailable {
		return ErrRoomAlreadyAvailable(state.RoomID)
	}

	return ErrInvalidRoomStatusTransition(
		state.Status,
		RoomStatusAvailable,
	)
}

func (r *PostgresRepository) SoftDeleteRoomState(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE maintenance_room_states
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomStatePropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Occupancy Blocking
// -------------------------------------------------------------------------

func (r *PostgresRepository) HasLiveBlockingWorkOrders(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	excludeWorkOrderID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM maintenance_work_orders
			WHERE property_id = $1
			  AND room_id = $2
			  AND blocks_occupancy = true
			  AND status IN (
				'OPEN',
				'IN_PROGRESS'
			  )
			  AND deleted_at IS NULL
	`

	args := []any{
		propertyID.String(),
		roomID.String(),
	}

	if excludeWorkOrderID != nil {
		query += " AND id <> $3"

		args = append(
			args,
			excludeWorkOrderID.String(),
		)
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrWorkOrderPersistence(
			operationBlockingWorkOrderCheck,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Work Order Creation
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateWorkOrder(
	ctx context.Context,
	db database.Querier,
	order *WorkOrder,
) error {
	if order == nil {
		return ErrWorkOrderCreatePersistence(
			errors.New("maintenance work order must not be nil"),
		)
	}

	const query = `
		INSERT INTO maintenance_work_orders (
			id,
			property_id,
			room_id,
			status,
			priority,
			category,
			title,
			description,
			blocks_occupancy,
			assigned_to,
			stay_id,
			created_at,
			updated_at,
			started_at,
			resolved_at,
			cancelled_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		order.ID.String(),
		order.PropertyID.String(),
		order.RoomID.String(),
		order.Status.String(),
		order.Priority.String(),
		order.Category.String(),
		NormalizeTitle(order.Title),
		maintenanceOptionalString(order.Description),
		order.BlocksOccupancy,
		maintenanceOptionalIdentifier(order.AssignedTo),
		maintenanceOptionalIdentifier(order.StayID),
		order.CreatedAt,
		order.UpdatedAt,
		order.StartedAt,
		order.ResolvedAt,
		order.CancelledAt,
		order.DeletedAt,
	)
	if err != nil {
		return translateMaintenanceWorkOrderWriteError(
			err,
			operationWorkOrderCreate,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Work Order Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetWorkOrderByID(
	ctx context.Context,
	db database.Querier,
	workOrderID identifiers.ID,
) (*WorkOrder, error) {
	query := `
		SELECT
			` + maintenanceWorkOrderColumns + `
		FROM maintenance_work_orders
		WHERE id = $1
	`

	order, err := scanMaintenanceWorkOrder(
		db.QueryRow(
			ctx,
			query,
			workOrderID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkOrderNotFound(
				workOrderID,
			)
		}

		return nil, ErrWorkOrderGetPersistence(err)
	}

	return order, nil
}

func (r *PostgresRepository) GetWorkOrderByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
) (*WorkOrder, error) {
	query := `
		SELECT
			` + maintenanceWorkOrderColumns + `
		FROM maintenance_work_orders
		WHERE property_id = $1
		  AND id = $2
	`

	order, err := scanMaintenanceWorkOrder(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			workOrderID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkOrderPropertyMismatch()
		}

		return nil, ErrWorkOrderGetPersistence(err)
	}

	return order, nil
}

func (r *PostgresRepository) GetWorkOrderForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
) (*WorkOrder, error) {
	query := `
		SELECT
			` + maintenanceWorkOrderColumns + `
		FROM maintenance_work_orders
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	order, err := scanMaintenanceWorkOrder(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			workOrderID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkOrderPropertyMismatch()
		}

		return nil, ErrWorkOrderPersistence(
			operationWorkOrderLock,
			err,
		)
	}

	return order, nil
}

// -------------------------------------------------------------------------
// Work Order Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListWorkOrders(
	ctx context.Context,
	db database.Querier,
	filter WorkOrderListFilter,
	page pagination.Params,
) ([]WorkOrder, int64, error) {
	where, args := buildMaintenanceWorkOrderWhere(
		filter,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM maintenance_work_orders
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrWorkOrderListPersistence(err)
	}

	if total == 0 {
		return []WorkOrder{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM maintenance_work_orders
			%s
			ORDER BY
				CASE priority
					WHEN 'URGENT' THEN 1
					WHEN 'HIGH' THEN 2
					WHEN 'NORMAL' THEN 3
					WHEN 'LOW' THEN 4
				END ASC,
				created_at ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		maintenanceWorkOrderColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0,
			ErrWorkOrderListPersistence(err)
	}
	defer rows.Close()

	orders := make(
		[]WorkOrder,
		0,
		page.Limit(),
	)

	for rows.Next() {
		order, scanErr :=
			scanMaintenanceWorkOrder(rows)
		if scanErr != nil {
			return nil, 0,
				ErrWorkOrderListPersistence(
					scanErr,
				)
		}

		orders = append(orders, *order)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrWorkOrderListPersistence(err)
	}

	return orders, total, nil
}

// -------------------------------------------------------------------------
// Work Order Update
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateWorkOrder(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input UpdateWorkOrder,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE maintenance_work_orders
		SET
			priority = $3,
			category = $4,
			title = $5,
			description = $6,
			blocks_occupancy = $7,
			assigned_to = $8,
			updated_at = $9
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'OPEN',
			'IN_PROGRESS'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		workOrderID.String(),
		input.Priority.String(),
		input.Category.String(),
		NormalizeTitle(input.Title),
		maintenanceOptionalString(input.Description),
		input.BlocksOccupancy,
		maintenanceOptionalIdentifier(input.AssignedTo),
		updatedAt,
	)
	if err != nil {
		return ErrWorkOrderUpdatePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.workOrderMutationStateError(
		ctx,
		db,
		propertyID,
		workOrderID,
		WorkOrderStatusOpen,
	)
}

// -------------------------------------------------------------------------
// Work Order Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) StartWorkOrder(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input StartWorkOrderInput,
	startedAt time.Time,
) error {
	const query = `
		UPDATE maintenance_work_orders
		SET
			status = 'IN_PROGRESS',
			assigned_to = COALESCE($3, assigned_to),
			description = COALESCE($4, description),
			started_at = $5,
			resolved_at = NULL,
			cancelled_at = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'OPEN'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		workOrderID.String(),
		maintenanceOptionalIdentifier(input.AssignedTo),
		maintenanceOptionalString(input.Description),
		startedAt,
	)
	if err != nil {
		return ErrWorkOrderPersistence(
			operationWorkOrderStart,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	order, err := r.GetWorkOrderByPropertyAndID(
		ctx,
		db,
		propertyID,
		workOrderID,
	)
	if err != nil {
		return err
	}

	if order.IsDeleted() {
		return ErrWorkOrderDeleted(workOrderID)
	}

	if order.Status == WorkOrderStatusInProgress {
		return ErrWorkOrderAlreadyStarted(
			workOrderID,
		)
	}

	return ErrInvalidWorkOrderTransition(
		order.Status,
		WorkOrderStatusInProgress,
	)
}

func (r *PostgresRepository) ResolveWorkOrder(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input ResolveWorkOrderInput,
	resolvedAt time.Time,
) error {
	const query = `
		UPDATE maintenance_work_orders
		SET
			status = 'RESOLVED',
			description = COALESCE($3, description),
			resolved_at = $4,
			cancelled_at = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'IN_PROGRESS'
		  AND started_at IS NOT NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		workOrderID.String(),
		maintenanceOptionalString(input.Description),
		resolvedAt,
	)
	if err != nil {
		return ErrWorkOrderPersistence(
			operationWorkOrderResolve,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	order, err := r.GetWorkOrderByPropertyAndID(
		ctx,
		db,
		propertyID,
		workOrderID,
	)
	if err != nil {
		return err
	}

	if order.IsDeleted() {
		return ErrWorkOrderDeleted(workOrderID)
	}

	if order.Status == WorkOrderStatusResolved {
		return ErrWorkOrderAlreadyResolved(
			workOrderID,
		)
	}

	return ErrWorkOrderNotInProgress(
		workOrderID,
		order.Status,
	)
}

func (r *PostgresRepository) CancelWorkOrder(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	input CancelWorkOrderInput,
	cancelledAt time.Time,
) error {
	const query = `
		UPDATE maintenance_work_orders
		SET
			status = 'CANCELLED',
			description = COALESCE($3, description),
			resolved_at = NULL,
			cancelled_at = $4,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'OPEN',
			'IN_PROGRESS'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		workOrderID.String(),
		maintenanceOptionalString(input.Description),
		cancelledAt,
	)
	if err != nil {
		return ErrWorkOrderPersistence(
			operationWorkOrderCancel,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	order, err := r.GetWorkOrderByPropertyAndID(
		ctx,
		db,
		propertyID,
		workOrderID,
	)
	if err != nil {
		return err
	}

	if order.IsDeleted() {
		return ErrWorkOrderDeleted(workOrderID)
	}

	if order.Status == WorkOrderStatusCancelled {
		return ErrWorkOrderAlreadyCancelled(
			workOrderID,
		)
	}

	return ErrWorkOrderCannotCancel(
		workOrderID,
		order.Status,
	)
}

func (r *PostgresRepository) SoftDeleteWorkOrder(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE maintenance_work_orders
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'RESOLVED',
			'CANCELLED'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		workOrderID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrWorkOrderPersistence(
			operationWorkOrderDelete,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.workOrderMutationStateError(
		ctx,
		db,
		propertyID,
		workOrderID,
		WorkOrderStatusResolved,
	)
}

// -------------------------------------------------------------------------
// State Error Helpers
// -------------------------------------------------------------------------

func (r *PostgresRepository) workOrderMutationStateError(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
	target WorkOrderStatus,
) error {
	order, err := r.GetWorkOrderByPropertyAndID(
		ctx,
		db,
		propertyID,
		workOrderID,
	)
	if err != nil {
		return err
	}

	if order.IsDeleted() {
		return ErrWorkOrderDeleted(workOrderID)
	}

	return ErrInvalidWorkOrderTransition(
		order.Status,
		target,
	)
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildMaintenanceRoomStateWhere(
	filter RoomStateListFilter,
) (string, []any) {
	conditions := make([]string, 0, 7)
	args := make([]any, 0, 5)

	add := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf(
			"$%d",
			len(args),
		)
	}

	if !filter.PropertyID.IsZero() {
		conditions = append(
			conditions,
			"property_id = "+
				add(filter.PropertyID.String()),
		)
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.RoomID != nil {
		conditions = append(
			conditions,
			"room_id = "+
				add(filter.RoomID.String()),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+
				add(filter.Status.String()),
		)
	}

	if filter.OccupancyReady != nil {
		if *filter.OccupancyReady {
			conditions = append(
				conditions,
				"status = 'AVAILABLE'",
			)
		} else {
			conditions = append(
				conditions,
				"status <> 'AVAILABLE'",
			)
		}
	}

	if len(conditions) == 0 {
		return "", args
	}

	return "WHERE " + strings.Join(
		conditions,
		" AND ",
	), args
}

func buildMaintenanceWorkOrderWhere(
	filter WorkOrderListFilter,
) (string, []any) {
	conditions := make([]string, 0, 11)
	args := make([]any, 0, 9)

	add := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf(
			"$%d",
			len(args),
		)
	}

	if !filter.PropertyID.IsZero() {
		conditions = append(
			conditions,
			"property_id = "+
				add(filter.PropertyID.String()),
		)
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.RoomID != nil {
		conditions = append(
			conditions,
			"room_id = "+
				add(filter.RoomID.String()),
		)
	}

	if filter.StayID != nil {
		conditions = append(
			conditions,
			"stay_id = "+
				add(filter.StayID.String()),
		)
	}

	if filter.AssignedTo != nil {
		conditions = append(
			conditions,
			"assigned_to = "+
				add(filter.AssignedTo.String()),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+
				add(filter.Status.String()),
		)
	}

	if filter.Priority != nil {
		conditions = append(
			conditions,
			"priority = "+
				add(filter.Priority.String()),
		)
	}

	if filter.Category != nil {
		conditions = append(
			conditions,
			"category = "+
				add(filter.Category.String()),
		)
	}

	if filter.BlocksOccupancy != nil {
		conditions = append(
			conditions,
			"blocks_occupancy = "+
				add(*filter.BlocksOccupancy),
		)
	}

	if len(conditions) == 0 {
		return "", args
	}

	return "WHERE " + strings.Join(
		conditions,
		" AND ",
	), args
}

// -------------------------------------------------------------------------
// Scanners
// -------------------------------------------------------------------------

func scanMaintenanceRoomState(
	row pgx.Row,
) (*RoomState, error) {
	var state RoomState

	var id string
	var propertyID string
	var roomID string
	var status string

	if err := row.Scan(
		&id,
		&propertyID,
		&roomID,
		&status,
		&state.Reason,
		&state.BlockedAt,
		&state.ExpectedReturnAt,
		&state.CreatedAt,
		&state.UpdatedAt,
		&state.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored maintenance state identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(
		propertyID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored maintenance property identifier: %w",
			err,
		)
	}

	parsedRoomID, err := identifiers.Parse(roomID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored maintenance room identifier: %w",
			err,
		)
	}

	parsedStatus := ParseRoomStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored maintenance room status %q",
			status,
		)
	}

	state.ID = parsedID
	state.PropertyID = parsedPropertyID
	state.RoomID = parsedRoomID
	state.Status = parsedStatus

	state.Reason = NormalizeOptionalString(
		state.Reason,
	)

	return &state, nil
}

func scanMaintenanceWorkOrder(
	row pgx.Row,
) (*WorkOrder, error) {
	var order WorkOrder

	var id string
	var propertyID string
	var roomID string

	var status string
	var priority string
	var category string

	var assignedTo *string
	var stayID *string

	if err := row.Scan(
		&id,
		&propertyID,
		&roomID,
		&status,
		&priority,
		&category,
		&order.Title,
		&order.Description,
		&order.BlocksOccupancy,
		&assignedTo,
		&stayID,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.StartedAt,
		&order.ResolvedAt,
		&order.CancelledAt,
		&order.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored work-order identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(
		propertyID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored work-order property identifier: %w",
			err,
		)
	}

	parsedRoomID, err := identifiers.Parse(roomID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored work-order room identifier: %w",
			err,
		)
	}

	parsedStatus := ParseWorkOrderStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored work-order status %q",
			status,
		)
	}

	parsedPriority := ParsePriority(priority)
	if !parsedPriority.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored maintenance priority %q",
			priority,
		)
	}

	parsedCategory := ParseCategory(category)
	if !parsedCategory.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored maintenance category %q",
			category,
		)
	}

	parsedAssignedTo, err :=
		parseOptionalMaintenanceIdentifier(
			assignedTo,
			"assignee",
		)
	if err != nil {
		return nil, err
	}

	parsedStayID, err :=
		parseOptionalMaintenanceIdentifier(
			stayID,
			"stay",
		)
	if err != nil {
		return nil, err
	}

	order.ID = parsedID
	order.PropertyID = parsedPropertyID
	order.RoomID = parsedRoomID

	order.Status = parsedStatus
	order.Priority = parsedPriority
	order.Category = parsedCategory

	order.Title = NormalizeTitle(order.Title)

	order.Description =
		NormalizeOptionalString(
			order.Description,
		)

	order.AssignedTo = parsedAssignedTo
	order.StayID = parsedStayID

	return &order, nil
}

func parseOptionalMaintenanceIdentifier(
	value *string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err := identifiers.Parse(*value)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored maintenance %s identifier: %w",
			resource,
			err,
		)
	}

	return &parsed, nil
}

// -------------------------------------------------------------------------
// Constraint Translation
// -------------------------------------------------------------------------

func translateMaintenanceRoomStateWriteError(
	err error,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	operation string,
) error {
	switch maintenanceConstraintName(err) {
	case constraintMaintenanceRoomStateUnique:
		return ErrRoomStateAlreadyExists(
			propertyID,
			roomID,
		)

	case constraintMaintenanceRoomStateRoom:
		return ErrRoomPropertyMismatch()

	default:
		return ErrRoomStatePersistence(
			operation,
			err,
		)
	}
}

func translateMaintenanceWorkOrderWriteError(
	err error,
	operation string,
) error {
	switch maintenanceConstraintName(err) {
	case constraintMaintenanceWorkOrderRoom:
		return ErrWorkOrderRoomPropertyMismatch()

	default:
		return ErrWorkOrderPersistence(
			operation,
			err,
		)
	}
}

func maintenanceConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		maintenanceSQLStateUniqueViolation &&
		pgErr.Code !=
			maintenanceSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Argument Helpers
// -------------------------------------------------------------------------

func maintenanceOptionalString(
	value *string,
) any {
	normalized := NormalizeOptionalString(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func maintenanceOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil || value.IsZero() {
		return nil
	}

	return value.String()
}
