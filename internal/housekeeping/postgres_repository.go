package housekeeping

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
	housekeepingSQLStateUniqueViolation     = "23505"
	housekeepingSQLStateForeignKeyViolation = "23503"

	constraintRoomStateRoomUnique = "housekeeping_room_states_room_uidx"

	constraintRoomStateRoomProperty = "housekeeping_room_states_room_property_fk"

	constraintTaskRoomProperty = "housekeeping_tasks_room_property_fk"

	constraintTaskTurnoverStayUnique = "housekeeping_tasks_turnover_stay_uidx"

	operationRoomStateExists = "housekeeping.room_state.exists"

	operationRoomStateLock = "housekeeping.room_state.lock"

	operationTaskTurnoverExists = "housekeeping.task.turnover_exists"

	operationTaskLock = "housekeeping.task.lock"
)

const roomStateColumns = `
	id,
	property_id,
	room_id,
	status,
	notes,
	started_at,
	cleaned_at,
	inspected_at,
	created_at,
	updated_at,
	deleted_at
`

const taskColumns = `
	id,
	property_id,
	room_id,
	status,
	task_type,
	stay_id,
	assigned_to,
	notes,
	created_at,
	updated_at,
	started_at,
	completed_at,
	cancelled_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL housekeeping repository.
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
			errors.New("room state must not be nil"),
		)
	}

	const query = `
		INSERT INTO housekeeping_room_states (
			id,
			property_id,
			room_id,
			status,
			notes,
			started_at,
			cleaned_at,
			inspected_at,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		state.ID.String(),
		state.PropertyID.String(),
		state.RoomID.String(),
		state.Status.String(),
		housekeepingOptionalString(
			state.Notes,
		),
		state.StartedAt,
		state.CleanedAt,
		state.InspectedAt,
		state.CreatedAt,
		state.UpdatedAt,
		state.DeletedAt,
	)
	if err != nil {
		return translateRoomStateWriteError(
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
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM housekeeping_room_states
			WHERE property_id = $1
			  AND room_id = $2
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM housekeeping_room_states
			WHERE property_id = $1
			  AND room_id = $2
			  AND id <> $3
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	if excludeStateID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			roomID.String(),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			roomID.String(),
			excludeStateID.String(),
		).Scan(&exists)
	}

	if err != nil {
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
			` + roomStateColumns + `
		FROM housekeeping_room_states
		WHERE id = $1
	`

	state, err := scanRoomState(
		db.QueryRow(
			ctx,
			query,
			stateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomStateNotFound(
				stateID,
			)
		}

		return nil, ErrRoomStateGetPersistence(
			err,
		)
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
			` + roomStateColumns + `
		FROM housekeeping_room_states
		WHERE property_id = $1
		  AND id = $2
	`

	state, err := scanRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			stateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRoomStatePropertyMismatch()
		}

		return nil,
			ErrRoomStateGetPersistence(err)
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
			` + roomStateColumns + `
		FROM housekeeping_room_states
		WHERE property_id = $1
		  AND room_id = $2
		  AND deleted_at IS NULL
	`

	state, err := scanRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRoomStateForRoomNotFound(
					roomID,
				)
		}

		return nil,
			ErrRoomStateGetPersistence(err)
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
			` + roomStateColumns + `
		FROM housekeeping_room_states
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	state, err := scanRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			stateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRoomStatePropertyMismatch()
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
			` + roomStateColumns + `
		FROM housekeeping_room_states
		WHERE property_id = $1
		  AND room_id = $2
		  AND deleted_at IS NULL
		FOR UPDATE
	`

	state, err := scanRoomState(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRoomStateForRoomNotFound(
					roomID,
				)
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
	where, arguments :=
		buildRoomStateWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM housekeeping_room_states
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrRoomStateListPersistence(err)
	}

	if total == 0 {
		return []RoomState{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM housekeeping_room_states
			%s
			ORDER BY
				status ASC,
				updated_at ASC,
				room_id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		roomStateColumns,
		where,
		len(arguments)+1,
		len(arguments)+2,
	)

	args := append(
		append([]any(nil), arguments...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil, 0,
			ErrRoomStateListPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]RoomState,
		0,
		page.Limit(),
	)

	for rows.Next() {
		state, scanErr := scanRoomState(rows)
		if scanErr != nil {
			return nil, 0,
				ErrRoomStateListPersistence(
					scanErr,
				)
		}

		result = append(result, *state)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrRoomStateListPersistence(err)
	}

	return result, total, nil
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
		UPDATE housekeeping_room_states
		SET
			notes = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		housekeepingOptionalString(
			input.Notes,
		),
		updatedAt,
	)
	if err != nil {
		return ErrRoomStateUpdatePersistence(
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomStatePropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Room State Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) MarkRoomDirty(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	notes *string,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_room_states
		SET
			status = 'DIRTY',
			notes = COALESCE($3, notes),
			started_at = NULL,
			cleaned_at = NULL,
			inspected_at = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status <> 'DIRTY'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		housekeepingOptionalString(notes),
		updatedAt,
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateMarkDirty,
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

	return ErrRoomAlreadyDirty(state.RoomID)
}

func (r *PostgresRepository) StartRoomCleaning(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	startedAt time.Time,
	notes *string,
) error {
	const query = `
		UPDATE housekeeping_room_states
		SET
			status = 'CLEANING',
			notes = COALESCE($4, notes),
			started_at = $3,
			cleaned_at = NULL,
			inspected_at = NULL,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'DIRTY'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		startedAt,
		housekeepingOptionalString(notes),
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateStartCleaning,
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

	if state.Status == RoomStatusCleaning {
		return ErrCleaningAlreadyStarted(
			state.RoomID,
		)
	}

	return ErrInvalidRoomStatusTransition(
		state.Status,
		RoomStatusCleaning,
	)
}

func (r *PostgresRepository) CompleteRoomCleaning(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	nextStatus RoomStatus,
	cleanedAt time.Time,
	inspectedAt *time.Time,
	notes *string,
) error {
	const query = `
		UPDATE housekeeping_room_states
		SET
			status = $3,
			notes = COALESCE($6, notes),
			cleaned_at = $4,
			inspected_at = $5,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'CLEANING'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		nextStatus.String(),
		cleanedAt,
		inspectedAt,
		housekeepingOptionalString(notes),
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateCompleteCleaning,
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

	return ErrCleaningNotInProgress(
		state.RoomID,
		state.Status,
	)
}

func (r *PostgresRepository) InspectRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stateID identifiers.ID,
	nextStatus RoomStatus,
	inspectedAt *time.Time,
	notes *string,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_room_states
		SET
			status = $3,
			notes = COALESCE($5, notes),
			started_at = NULL,
			inspected_at = $4,
			updated_at = $6
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'INSPECTION_REQUIRED'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stateID.String(),
		nextStatus.String(),
		inspectedAt,
		housekeepingOptionalString(notes),
		updatedAt,
	)
	if err != nil {
		return ErrRoomStatePersistence(
			operationRoomStateInspect,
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

	return ErrInspectionNotRequired(
		state.RoomID,
		state.Status,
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
		UPDATE housekeeping_room_states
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
// Task Creation / Identity
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateTask(
	ctx context.Context,
	db database.Querier,
	task *Task,
) error {
	if task == nil {
		return ErrTaskCreatePersistence(
			errors.New("task must not be nil"),
		)
	}

	const query = `
		INSERT INTO housekeeping_tasks (
			id,
			property_id,
			room_id,
			status,
			task_type,
			stay_id,
			assigned_to,
			notes,
			created_at,
			updated_at,
			started_at,
			completed_at,
			cancelled_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		task.ID.String(),
		task.PropertyID.String(),
		task.RoomID.String(),
		task.Status.String(),
		task.Type.String(),
		housekeepingOptionalIdentifier(
			task.StayID,
		),
		housekeepingOptionalIdentifier(
			task.AssignedTo,
		),
		housekeepingOptionalString(
			task.Notes,
		),
		task.CreatedAt,
		task.UpdatedAt,
		task.StartedAt,
		task.CompletedAt,
		task.CancelledAt,
		task.DeletedAt,
	)
	if err != nil {
		return translateTaskWriteError(
			err,
			task,
			operationTaskCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) ExistsLiveTurnoverTask(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	stayID identifiers.ID,
	excludeTaskID *identifiers.ID,
) (bool, error) {
	base := `
		SELECT EXISTS (
			SELECT 1
			FROM housekeeping_tasks
			WHERE property_id = $1
			  AND room_id = $2
			  AND stay_id = $3
			  AND task_type = 'TURNOVER'
			  AND status IN (
				'OPEN',
				'IN_PROGRESS'
			  )
			  AND deleted_at IS NULL
	`

	args := []any{
		propertyID.String(),
		roomID.String(),
		stayID.String(),
	}

	if excludeTaskID != nil {
		base += " AND id <> $4"
		args = append(
			args,
			excludeTaskID.String(),
		)
	}

	base += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		base,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrTaskPersistence(
			operationTaskTurnoverExists,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Task Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetTaskByID(
	ctx context.Context,
	db database.Querier,
	taskID identifiers.ID,
) (*Task, error) {
	query := `
		SELECT
			` + taskColumns + `
		FROM housekeeping_tasks
		WHERE id = $1
	`

	task, err := scanTask(
		db.QueryRow(
			ctx,
			query,
			taskID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound(taskID)
		}

		return nil, ErrTaskGetPersistence(err)
	}

	return task, nil
}

func (r *PostgresRepository) GetTaskByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
) (*Task, error) {
	query := `
		SELECT
			` + taskColumns + `
		FROM housekeeping_tasks
		WHERE property_id = $1
		  AND id = $2
	`

	task, err := scanTask(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			taskID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskPropertyMismatch()
		}

		return nil, ErrTaskGetPersistence(err)
	}

	return task, nil
}

func (r *PostgresRepository) GetTaskForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
) (*Task, error) {
	query := `
		SELECT
			` + taskColumns + `
		FROM housekeeping_tasks
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	task, err := scanTask(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			taskID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskPropertyMismatch()
		}

		return nil, ErrTaskPersistence(
			operationTaskLock,
			err,
		)
	}

	return task, nil
}

// -------------------------------------------------------------------------
// Task Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListTasks(
	ctx context.Context,
	db database.Querier,
	filter TaskListFilter,
	page pagination.Params,
) ([]Task, int64, error) {
	where, arguments := buildTaskWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM housekeeping_tasks
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrTaskListPersistence(err)
	}

	if total == 0 {
		return []Task{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM housekeeping_tasks
			%s
			ORDER BY
				created_at ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		taskColumns,
		where,
		len(arguments)+1,
		len(arguments)+2,
	)

	args := append(
		append([]any(nil), arguments...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil, 0,
			ErrTaskListPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]Task,
		0,
		page.Limit(),
	)

	for rows.Next() {
		task, scanErr := scanTask(rows)
		if scanErr != nil {
			return nil, 0,
				ErrTaskListPersistence(
					scanErr,
				)
		}

		result = append(result, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrTaskListPersistence(err)
	}

	return result, total, nil
}

// -------------------------------------------------------------------------
// Task Metadata
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateTask(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input UpdateTask,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_tasks
		SET
			assigned_to = $3,
			notes = $4,
			updated_at = $5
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
		taskID.String(),
		housekeepingOptionalIdentifier(
			input.AssignedTo,
		),
		housekeepingOptionalString(
			input.Notes,
		),
		updatedAt,
	)
	if err != nil {
		return ErrTaskUpdatePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	task, err := r.GetTaskByPropertyAndID(
		ctx,
		db,
		propertyID,
		taskID,
	)
	if err != nil {
		return err
	}

	if task.IsDeleted() {
		return ErrTaskDeleted(taskID)
	}

	return ErrInvalidTaskTransition(
		task.Status,
		task.Status,
	)
}

// -------------------------------------------------------------------------
// Task Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) StartTask(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input StartTaskInput,
	startedAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_tasks
		SET
			status = 'IN_PROGRESS',
			assigned_to = COALESCE($3, assigned_to),
			notes = COALESCE($4, notes),
			started_at = $5,
			completed_at = NULL,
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
		taskID.String(),
		housekeepingOptionalIdentifier(
			input.AssignedTo,
		),
		housekeepingOptionalString(
			input.Notes,
		),
		startedAt,
	)
	if err != nil {
		return ErrTaskPersistence(
			operationTaskStart,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	task, err := r.GetTaskByPropertyAndID(
		ctx,
		db,
		propertyID,
		taskID,
	)
	if err != nil {
		return err
	}

	if task.IsDeleted() {
		return ErrTaskDeleted(taskID)
	}

	if task.Status == TaskStatusInProgress {
		return ErrTaskAlreadyStarted(taskID)
	}

	return ErrInvalidTaskTransition(
		task.Status,
		TaskStatusInProgress,
	)
}

func (r *PostgresRepository) CompleteTask(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input CompleteTaskInput,
	completedAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_tasks
		SET
			status = 'COMPLETED',
			notes = COALESCE($3, notes),
			completed_at = $4,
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
		taskID.String(),
		housekeepingOptionalString(
			input.Notes,
		),
		completedAt,
	)
	if err != nil {
		return ErrTaskPersistence(
			operationTaskComplete,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	task, err := r.GetTaskByPropertyAndID(
		ctx,
		db,
		propertyID,
		taskID,
	)
	if err != nil {
		return err
	}

	if task.IsDeleted() {
		return ErrTaskDeleted(taskID)
	}

	if task.Status == TaskStatusCompleted {
		return ErrTaskAlreadyCompleted(taskID)
	}

	return ErrTaskNotInProgress(
		taskID,
		task.Status,
	)
}

func (r *PostgresRepository) CancelTask(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	input CancelTaskInput,
	cancelledAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_tasks
		SET
			status = 'CANCELLED',
			notes = COALESCE($3, notes),
			completed_at = NULL,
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
		taskID.String(),
		housekeepingOptionalString(
			input.Notes,
		),
		cancelledAt,
	)
	if err != nil {
		return ErrTaskPersistence(
			operationTaskCancel,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	task, err := r.GetTaskByPropertyAndID(
		ctx,
		db,
		propertyID,
		taskID,
	)
	if err != nil {
		return err
	}

	if task.IsDeleted() {
		return ErrTaskDeleted(taskID)
	}

	if task.Status == TaskStatusCancelled {
		return ErrTaskAlreadyCancelled(taskID)
	}

	return ErrTaskCannotCancel(
		taskID,
		task.Status,
	)
}

func (r *PostgresRepository) SoftDeleteTask(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	taskID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE housekeeping_tasks
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'COMPLETED',
			'CANCELLED'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		taskID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrTaskPersistence(
			operationTaskDelete,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	task, err := r.GetTaskByPropertyAndID(
		ctx,
		db,
		propertyID,
		taskID,
	)
	if err != nil {
		return err
	}

	if task.IsDeleted() {
		return ErrTaskDeleted(taskID)
	}

	return ErrInvalidTaskTransition(
		task.Status,
		task.Status,
	)
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildRoomStateWhere(
	filter RoomStateListFilter,
) (string, []any) {
	conditions := make([]string, 0, 7)
	arguments := make([]any, 0, 5)

	add := func(value any) string {
		arguments = append(arguments, value)

		return fmt.Sprintf(
			"$%d",
			len(arguments),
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
				"status = 'CLEAN'",
			)
		} else {
			conditions = append(
				conditions,
				"status <> 'CLEAN'",
			)
		}
	}

	if len(conditions) == 0 {
		return "", arguments
	}

	return "WHERE " + strings.Join(
		conditions,
		" AND ",
	), arguments
}

func buildTaskWhere(
	filter TaskListFilter,
) (string, []any) {
	conditions := make([]string, 0, 9)
	arguments := make([]any, 0, 7)

	add := func(value any) string {
		arguments = append(arguments, value)

		return fmt.Sprintf(
			"$%d",
			len(arguments),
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

	if filter.Type != nil {
		conditions = append(
			conditions,
			"task_type = "+
				add(filter.Type.String()),
		)
	}

	if len(conditions) == 0 {
		return "", arguments
	}

	return "WHERE " + strings.Join(
		conditions,
		" AND ",
	), arguments
}

// -------------------------------------------------------------------------
// Scanners
// -------------------------------------------------------------------------

func scanRoomState(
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
		&state.Notes,
		&state.StartedAt,
		&state.CleanedAt,
		&state.InspectedAt,
		&state.CreatedAt,
		&state.UpdatedAt,
		&state.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room-state identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room-state property identifier: %w",
			err,
		)
	}

	parsedRoomID, err :=
		identifiers.Parse(roomID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room-state room identifier: %w",
			err,
		)
	}

	parsedStatus := ParseRoomStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored housekeeping room status %q",
			status,
		)
	}

	state.ID = parsedID
	state.PropertyID = parsedPropertyID
	state.RoomID = parsedRoomID
	state.Status = parsedStatus

	state.Notes = NormalizeOptionalString(
		state.Notes,
	)

	return &state, nil
}

func scanTask(
	row pgx.Row,
) (*Task, error) {
	var task Task

	var id string
	var propertyID string
	var roomID string

	var status string
	var taskType string

	var stayID *string
	var assignedTo *string

	if err := row.Scan(
		&id,
		&propertyID,
		&roomID,
		&status,
		&taskType,
		&stayID,
		&assignedTo,
		&task.Notes,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.StartedAt,
		&task.CompletedAt,
		&task.CancelledAt,
		&task.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored task identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored task property identifier: %w",
			err,
		)
	}

	parsedRoomID, err :=
		identifiers.Parse(roomID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored task room identifier: %w",
			err,
		)
	}

	parsedStatus := ParseTaskStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored housekeeping task status %q",
			status,
		)
	}

	parsedType := ParseTaskType(taskType)
	if !parsedType.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored housekeeping task type %q",
			taskType,
		)
	}

	parsedStayID, err :=
		parseOptionalHousekeepingID(
			stayID,
			"stay_id",
			"stay",
		)
	if err != nil {
		return nil, err
	}

	parsedAssignedTo, err :=
		parseOptionalHousekeepingID(
			assignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return nil, err
	}

	task.ID = parsedID
	task.PropertyID = parsedPropertyID
	task.RoomID = parsedRoomID

	task.Status = parsedStatus
	task.Type = parsedType

	task.StayID = parsedStayID
	task.AssignedTo = parsedAssignedTo

	task.Notes = NormalizeOptionalString(
		task.Notes,
	)

	return &task, nil
}

// -------------------------------------------------------------------------
// Constraint Translation
// -------------------------------------------------------------------------

func translateRoomStateWriteError(
	err error,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	operation string,
) error {
	switch housekeepingConstraintName(err) {
	case constraintRoomStateRoomUnique:
		return ErrRoomStateAlreadyExists(
			propertyID,
			roomID,
		)

	case constraintRoomStateRoomProperty:
		return ErrRoomPropertyMismatch()

	default:
		return ErrRoomStatePersistence(
			operation,
			err,
		)
	}
}

func translateTaskWriteError(
	err error,
	task *Task,
	operation string,
) error {
	switch housekeepingConstraintName(err) {
	case constraintTaskRoomProperty:
		return ErrTaskRoomPropertyMismatch()

	case constraintTaskTurnoverStayUnique:
		if task.StayID != nil {
			return ErrTurnoverTaskAlreadyExists(
				task.PropertyID,
				task.RoomID,
				*task.StayID,
			)
		}

		return ErrTaskCreatePersistence(err)

	default:
		return ErrTaskPersistence(
			operation,
			err,
		)
	}
}

func housekeepingConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		housekeepingSQLStateUniqueViolation &&
		pgErr.Code !=
			housekeepingSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Argument Helpers
// -------------------------------------------------------------------------

func housekeepingOptionalString(
	value *string,
) any {
	normalized := NormalizeOptionalString(
		value,
	)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func housekeepingOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil ||
		value.IsZero() {
		return nil
	}

	return value.String()
}
