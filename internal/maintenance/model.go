package maintenance

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Room Maintenance Status
// -------------------------------------------------------------------------

// RoomStatus represents the current maintenance availability of a physical
// room.
type RoomStatus string

const (
	// RoomStatusAvailable means maintenance does not currently prevent room
	// occupancy.
	RoomStatusAvailable RoomStatus = "AVAILABLE"

	// RoomStatusOutOfService represents a temporary operational restriction.
	RoomStatusOutOfService RoomStatus = "OUT_OF_SERVICE"

	// RoomStatusOutOfOrder represents a more serious operational restriction.
	RoomStatusOutOfOrder RoomStatus = "OUT_OF_ORDER"
)

// Valid reports whether the status is supported.
func (s RoomStatus) Valid() bool {
	switch s {
	case RoomStatusAvailable,
		RoomStatusOutOfService,
		RoomStatusOutOfOrder:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s RoomStatus) String() string {
	return string(s)
}

// ParseRoomStatus normalizes an externally supplied room status.
func ParseRoomStatus(
	value string,
) RoomStatus {
	return RoomStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// OccupancyReady reports whether maintenance currently allows occupancy.
//
// This represents only the maintenance portion of room readiness.
// Housekeeping, physical-room lifecycle, and current stay occupancy remain
// separate concerns.
func (s RoomStatus) OccupancyReady() bool {
	return s == RoomStatusAvailable
}

// BlocksOccupancy reports whether maintenance currently prevents check-in.
func (s RoomStatus) BlocksOccupancy() bool {
	switch s {
	case RoomStatusOutOfService,
		RoomStatusOutOfOrder:
		return true

	default:
		return false
	}
}

// -------------------------------------------------------------------------
// Current Room State
// -------------------------------------------------------------------------

// RoomState represents the current maintenance projection for one physical
// room.
type RoomState struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomID     identifiers.ID `json:"room_id"`

	Status RoomStatus `json:"status"`

	Reason *string `json:"reason,omitempty"`

	BlockedAt *time.Time `json:"blocked_at,omitempty"`

	ExpectedReturnAt *time.Time `json:"expected_return_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the room-state projection is soft deleted.
func (s RoomState) IsDeleted() bool {
	return s.DeletedAt != nil
}

// IsAvailable reports whether maintenance currently permits occupancy.
func (s RoomState) IsAvailable() bool {
	return !s.IsDeleted() &&
		s.Status == RoomStatusAvailable
}

// IsOutOfService reports whether the room is temporarily unavailable.
func (s RoomState) IsOutOfService() bool {
	return !s.IsDeleted() &&
		s.Status == RoomStatusOutOfService
}

// IsOutOfOrder reports whether the room has a serious operational
// restriction.
func (s RoomState) IsOutOfOrder() bool {
	return !s.IsDeleted() &&
		s.Status == RoomStatusOutOfOrder
}

// OccupancyReady reports the maintenance portion of room readiness.
func (s RoomState) OccupancyReady() bool {
	return !s.IsDeleted() &&
		s.Status.OccupancyReady()
}

// -------------------------------------------------------------------------
// Room State Creation / Mutation
// -------------------------------------------------------------------------

// NewRoomState contains values required to create a maintenance room-state
// projection.
type NewRoomState struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomID     identifiers.ID

	Status RoomStatus

	Reason *string

	BlockedAt *time.Time

	ExpectedReturnAt *time.Time
}

// CreateRoomStateInput contains caller-supplied room-state creation data.
type CreateRoomStateInput struct {
	RoomID identifiers.ID

	Status RoomStatus

	Reason *string

	ExpectedReturnAt *time.Time
}

// UpdateRoomState contains mutable administrative state metadata.
type UpdateRoomState struct {
	Reason *string

	ExpectedReturnAt *time.Time
}

// UpdateRoomStateInput contains caller-supplied state metadata.
type UpdateRoomStateInput struct {
	Reason *string

	ExpectedReturnAt *time.Time
}

// BlockRoomInput represents a maintenance restriction.
//
// Status must be OUT_OF_SERVICE or OUT_OF_ORDER.
type BlockRoomInput struct {
	Status RoomStatus

	Reason *string

	ExpectedReturnAt *time.Time
}

// RestoreRoomInput contains optional metadata for returning a room to
// AVAILABLE.
type RestoreRoomInput struct {
	Reason *string
}

// -------------------------------------------------------------------------
// Work Order Status
// -------------------------------------------------------------------------

// WorkOrderStatus represents the lifecycle of a maintenance work order.
type WorkOrderStatus string

const (
	WorkOrderStatusOpen       WorkOrderStatus = "OPEN"
	WorkOrderStatusInProgress WorkOrderStatus = "IN_PROGRESS"
	WorkOrderStatusResolved   WorkOrderStatus = "RESOLVED"
	WorkOrderStatusCancelled  WorkOrderStatus = "CANCELLED"
)

// Valid reports whether the work-order status is supported.
func (s WorkOrderStatus) Valid() bool {
	switch s {
	case WorkOrderStatusOpen,
		WorkOrderStatusInProgress,
		WorkOrderStatusResolved,
		WorkOrderStatusCancelled:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s WorkOrderStatus) String() string {
	return string(s)
}

// ParseWorkOrderStatus normalizes a status value.
func ParseWorkOrderStatus(
	value string,
) WorkOrderStatus {
	return WorkOrderStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// CanStart reports whether repair work can begin.
func (s WorkOrderStatus) CanStart() bool {
	return s == WorkOrderStatusOpen
}

// CanResolve reports whether active repair work can be resolved.
func (s WorkOrderStatus) CanResolve() bool {
	return s == WorkOrderStatusInProgress
}

// CanCancel reports whether the work order may be cancelled.
func (s WorkOrderStatus) CanCancel() bool {
	switch s {
	case WorkOrderStatusOpen,
		WorkOrderStatusInProgress:
		return true

	default:
		return false
	}
}

// IsTerminal reports whether normal work-order processing has ended.
func (s WorkOrderStatus) IsTerminal() bool {
	return s == WorkOrderStatusResolved ||
		s == WorkOrderStatusCancelled
}

// -------------------------------------------------------------------------
// Priority
// -------------------------------------------------------------------------

// Priority represents work-order urgency.
type Priority string

const (
	PriorityLow    Priority = "LOW"
	PriorityNormal Priority = "NORMAL"
	PriorityHigh   Priority = "HIGH"
	PriorityUrgent Priority = "URGENT"
)

// Valid reports whether the priority is supported.
func (p Priority) Valid() bool {
	switch p {
	case PriorityLow,
		PriorityNormal,
		PriorityHigh,
		PriorityUrgent:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (p Priority) String() string {
	return string(p)
}

// ParsePriority normalizes an externally supplied priority.
func ParsePriority(
	value string,
) Priority {
	return Priority(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Category
// -------------------------------------------------------------------------

// Category describes the type of maintenance work.
type Category string

const (
	CategoryGeneral    Category = "GENERAL"
	CategoryPlumbing   Category = "PLUMBING"
	CategoryElectrical Category = "ELECTRICAL"
	CategoryHVAC       Category = "HVAC"
	CategoryAppliance  Category = "APPLIANCE"
	CategoryFurniture  Category = "FURNITURE"
	CategoryStructural Category = "STRUCTURAL"
	CategorySafety     Category = "SAFETY"
	CategoryOther      Category = "OTHER"
)

// Valid reports whether the maintenance category is supported.
func (c Category) Valid() bool {
	switch c {
	case CategoryGeneral,
		CategoryPlumbing,
		CategoryElectrical,
		CategoryHVAC,
		CategoryAppliance,
		CategoryFurniture,
		CategoryStructural,
		CategorySafety,
		CategoryOther:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (c Category) String() string {
	return string(c)
}

// ParseCategory normalizes an externally supplied category.
func ParseCategory(
	value string,
) Category {
	return Category(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Work Order
// -------------------------------------------------------------------------

// WorkOrder represents maintenance work for one physical room.
type WorkOrder struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomID     identifiers.ID `json:"room_id"`

	Status WorkOrderStatus `json:"status"`

	Priority Priority `json:"priority"`
	Category Category `json:"category"`

	Title string `json:"title"`

	Description *string `json:"description,omitempty"`

	// BlocksOccupancy explicitly records whether this issue should prevent a
	// guest from occupying the room.
	BlocksOccupancy bool `json:"blocks_occupancy"`

	AssignedTo *identifiers.ID `json:"assigned_to,omitempty"`

	StayID *identifiers.ID `json:"stay_id,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	StartedAt   *time.Time `json:"started_at,omitempty"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`

	DeletedAt *time.Time `json:"-"`
}

// IsOpen reports whether repair work has not started.
func (w WorkOrder) IsOpen() bool {
	return !w.IsDeleted() &&
		w.Status == WorkOrderStatusOpen
}

// IsInProgress reports whether repair activity is underway.
func (w WorkOrder) IsInProgress() bool {
	return !w.IsDeleted() &&
		w.Status == WorkOrderStatusInProgress
}

// IsResolved reports whether the issue has been resolved.
func (w WorkOrder) IsResolved() bool {
	return w.Status == WorkOrderStatusResolved &&
		w.ResolvedAt != nil
}

// IsCancelled reports whether the work order was cancelled.
func (w WorkOrder) IsCancelled() bool {
	return w.Status ==
		WorkOrderStatusCancelled &&
		w.CancelledAt != nil
}

// IsDeleted reports whether the work-order record is soft deleted.
func (w WorkOrder) IsDeleted() bool {
	return w.DeletedAt != nil
}

// IsLive reports whether the work order remains operationally active.
func (w WorkOrder) IsLive() bool {
	return !w.IsDeleted() &&
		(w.Status == WorkOrderStatusOpen ||
			w.Status ==
				WorkOrderStatusInProgress)
}

// BlocksCurrentOccupancy reports whether this live work order blocks room
// occupancy.
func (w WorkOrder) BlocksCurrentOccupancy() bool {
	return w.IsLive() &&
		w.BlocksOccupancy
}

// -------------------------------------------------------------------------
// Work Order Creation / Updates
// -------------------------------------------------------------------------

// NewWorkOrder contains fully materialized work-order creation data.
type NewWorkOrder struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomID     identifiers.ID

	Status WorkOrderStatus

	Priority Priority
	Category Category

	Title string

	Description *string

	BlocksOccupancy bool

	AssignedTo *identifiers.ID

	StayID *identifiers.ID
}

// CreateWorkOrderInput contains caller-supplied work-order data.
type CreateWorkOrderInput struct {
	RoomID identifiers.ID

	Priority Priority
	Category Category

	Title string

	Description *string

	BlocksOccupancy bool

	AssignedTo *identifiers.ID

	StayID *identifiers.ID
}

// UpdateWorkOrder contains mutable persistence metadata.
//
// Lifecycle state uses dedicated transition methods.
type UpdateWorkOrder struct {
	Priority Priority
	Category Category

	Title string

	Description *string

	BlocksOccupancy bool

	AssignedTo *identifiers.ID
}

// UpdateWorkOrderInput contains caller-supplied work-order metadata.
type UpdateWorkOrderInput struct {
	Priority Priority
	Category Category

	Title string

	Description *string

	BlocksOccupancy bool

	AssignedTo *identifiers.ID
}

// StartWorkOrderInput contains optional assignment and description changes
// applied when repair work starts.
type StartWorkOrderInput struct {
	AssignedTo *identifiers.ID

	Description *string
}

// ResolveWorkOrderInput contains optional resolution metadata.
type ResolveWorkOrderInput struct {
	Description *string

	// RestoreRoom allows an orchestration layer to request that the current
	// room-state projection also return to AVAILABLE after resolution.
	//
	// Resolution and room restoration remain separate explicit facts.
	RestoreRoom bool
}

// CancelWorkOrderInput contains optional cancellation metadata.
type CancelWorkOrderInput struct {
	Description *string
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

// RoomStateListFilter controls maintenance room-state directory queries.
type RoomStateListFilter struct {
	PropertyID identifiers.ID

	RoomID *identifiers.ID

	Status *RoomStatus

	OccupancyReady *bool

	IncludeDeleted bool
}

// WorkOrderListFilter controls maintenance work-order queries.
type WorkOrderListFilter struct {
	PropertyID identifiers.ID

	RoomID *identifiers.ID
	StayID *identifiers.ID

	AssignedTo *identifiers.ID

	Status *WorkOrderStatus

	Priority *Priority
	Category *Category

	BlocksOccupancy *bool

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Readiness Projection
// -------------------------------------------------------------------------

// Readiness is the narrow maintenance representation consumed by other
// operational domains.
type Readiness struct {
	PropertyID identifiers.ID `json:"property_id"`
	RoomID     identifiers.ID `json:"room_id"`

	Status RoomStatus `json:"status"`

	OccupancyReady bool `json:"occupancy_ready"`

	ExpectedReturnAt *time.Time `json:"expected_return_at,omitempty"`
}

// Readiness returns the maintenance room-readiness projection.
func (s RoomState) Readiness() Readiness {
	return Readiness{
		PropertyID: s.PropertyID,
		RoomID:     s.RoomID,

		Status: s.Status,

		OccupancyReady: s.OccupancyReady(),

		ExpectedReturnAt: cloneTimePointer(
			s.ExpectedReturnAt,
		),
	}
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeOptionalString trims optional strings and converts blank strings to
// nil.
func NormalizeOptionalString(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeTitle trims surrounding whitespace.
func NormalizeTitle(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeCreateRoomStateInput returns canonical room-state creation data.
func NormalizeCreateRoomStateInput(
	input CreateRoomStateInput,
) CreateRoomStateInput {
	input.Reason = NormalizeOptionalString(
		input.Reason,
	)

	input.ExpectedReturnAt =
		cloneTimePointer(
			input.ExpectedReturnAt,
		)

	return input
}

// NormalizeUpdateRoomStateInput returns canonical room-state metadata.
func NormalizeUpdateRoomStateInput(
	input UpdateRoomStateInput,
) UpdateRoomStateInput {
	input.Reason = NormalizeOptionalString(
		input.Reason,
	)

	input.ExpectedReturnAt =
		cloneTimePointer(
			input.ExpectedReturnAt,
		)

	return input
}

// NormalizeBlockRoomInput returns canonical room-blocking metadata.
func NormalizeBlockRoomInput(
	input BlockRoomInput,
) BlockRoomInput {
	input.Reason = NormalizeOptionalString(
		input.Reason,
	)

	input.ExpectedReturnAt =
		cloneTimePointer(
			input.ExpectedReturnAt,
		)

	return input
}

// NormalizeRestoreRoomInput returns canonical restore metadata.
func NormalizeRestoreRoomInput(
	input RestoreRoomInput,
) RestoreRoomInput {
	input.Reason = NormalizeOptionalString(
		input.Reason,
	)

	return input
}

// NormalizeCreateWorkOrderInput returns canonical work-order creation data.
func NormalizeCreateWorkOrderInput(
	input CreateWorkOrderInput,
) CreateWorkOrderInput {
	input.Title = NormalizeTitle(
		input.Title,
	)

	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	input.AssignedTo =
		cloneIdentifierPointer(
			input.AssignedTo,
		)

	input.StayID =
		cloneIdentifierPointer(
			input.StayID,
		)

	return input
}

// NormalizeUpdateWorkOrderInput returns canonical mutable work-order data.
func NormalizeUpdateWorkOrderInput(
	input UpdateWorkOrderInput,
) UpdateWorkOrderInput {
	input.Title = NormalizeTitle(
		input.Title,
	)

	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	input.AssignedTo =
		cloneIdentifierPointer(
			input.AssignedTo,
		)

	return input
}

// NormalizeStartWorkOrderInput returns canonical start metadata.
func NormalizeStartWorkOrderInput(
	input StartWorkOrderInput,
) StartWorkOrderInput {
	input.AssignedTo =
		cloneIdentifierPointer(
			input.AssignedTo,
		)

	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	return input
}

// NormalizeResolveWorkOrderInput returns canonical resolution metadata.
func NormalizeResolveWorkOrderInput(
	input ResolveWorkOrderInput,
) ResolveWorkOrderInput {
	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	return input
}

// NormalizeCancelWorkOrderInput returns canonical cancellation metadata.
func NormalizeCancelWorkOrderInput(
	input CancelWorkOrderInput,
) CancelWorkOrderInput {
	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	return input
}

// NormalizeRoomStateListFilter returns canonical room-state filters.
func NormalizeRoomStateListFilter(
	filter RoomStateListFilter,
) RoomStateListFilter {
	filter.RoomID =
		cloneIdentifierPointer(
			filter.RoomID,
		)

	filter.Status =
		cloneRoomStatusPointer(
			filter.Status,
		)

	if filter.OccupancyReady != nil {
		value := *filter.OccupancyReady

		filter.OccupancyReady = &value
	}

	return filter
}

// NormalizeWorkOrderListFilter returns canonical work-order filters.
func NormalizeWorkOrderListFilter(
	filter WorkOrderListFilter,
) WorkOrderListFilter {
	filter.RoomID =
		cloneIdentifierPointer(
			filter.RoomID,
		)

	filter.StayID =
		cloneIdentifierPointer(
			filter.StayID,
		)

	filter.AssignedTo =
		cloneIdentifierPointer(
			filter.AssignedTo,
		)

	filter.Status =
		cloneWorkOrderStatusPointer(
			filter.Status,
		)

	filter.Priority =
		clonePriorityPointer(
			filter.Priority,
		)

	filter.Category =
		cloneCategoryPointer(
			filter.Category,
		)

	if filter.BlocksOccupancy != nil {
		value := *filter.BlocksOccupancy

		filter.BlocksOccupancy = &value
	}

	return filter
}

// -------------------------------------------------------------------------
// Defensive Copy Helpers
// -------------------------------------------------------------------------

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTimePointer(
	value *time.Time,
) *time.Time {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneIdentifierPointer(
	value *identifiers.ID,
) *identifiers.ID {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneRoomStatusPointer(
	value *RoomStatus,
) *RoomStatus {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneWorkOrderStatusPointer(
	value *WorkOrderStatus,
) *WorkOrderStatus {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func clonePriorityPointer(
	value *Priority,
) *Priority {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneCategoryPointer(
	value *Category,
) *Category {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
