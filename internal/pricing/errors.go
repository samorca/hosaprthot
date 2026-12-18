package pricing

import (
	"fmt"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceRatePlan     = "rate plan"
	resourceRoomTypeRate = "room type rate"

	operationRatePlanCreate     = "pricing.rate_plan.create"
	operationRatePlanGet        = "pricing.rate_plan.get"
	operationRatePlanUpdate     = "pricing.rate_plan.update"
	operationRatePlanList       = "pricing.rate_plan.list"
	operationRatePlanActivate   = "pricing.rate_plan.activate"
	operationRatePlanDeactivate = "pricing.rate_plan.deactivate"
	operationRatePlanDelete     = "pricing.rate_plan.delete"
	operationRatePlanPublish    = "pricing.rate_plan.publish"
	operationRatePlanUnpublish  = "pricing.rate_plan.unpublish"

	operationRateCreate     = "pricing.room_type_rate.create"
	operationRateGet        = "pricing.room_type_rate.get"
	operationRateUpdate     = "pricing.room_type_rate.update"
	operationRateList       = "pricing.room_type_rate.list"
	operationRateActivate   = "pricing.room_type_rate.activate"
	operationRateDeactivate = "pricing.room_type_rate.deactivate"
	operationRateDelete     = "pricing.room_type_rate.delete"

	operationPriceResolve = "pricing.resolve"
	operationStayPrice    = "pricing.stay_price"
)

// -------------------------------------------------------------------------
// Rate Plan Errors
// -------------------------------------------------------------------------

// ErrRatePlanNotFound reports a missing rate plan.
func ErrRatePlanNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceRatePlan,
		id.String(),
	).WithOperation(
		operationRatePlanGet,
	)
}

// ErrRatePlanPropertyMismatch hides the existence of a rate plan belonging to
// another property.
func ErrRatePlanPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceRatePlan,
		"",
	).WithOperation(
		operationRatePlanGet,
	)
}

// ErrRatePlanNameAlreadyExists reports a duplicate non-deleted rate-plan name
// within a property.
func ErrRatePlanNameAlreadyExists(
	propertyID identifiers.ID,
	name string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRatePlan,
	).WithOperation(
		operationRatePlanCreate,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"name": fmt.Sprintf(
				"rate plan name %q already exists for this property",
				name,
			),
		},
	)
}

// ErrRatePlanCodeAlreadyExists reports a duplicate non-deleted rate-plan code
// within a property.
func ErrRatePlanCodeAlreadyExists(
	propertyID identifiers.ID,
	code string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRatePlan,
	).WithOperation(
		operationRatePlanCreate,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"code": fmt.Sprintf(
				"rate plan code %q already exists for this property",
				code,
			),
		},
	)
}

// ErrInvalidRatePlanStatus reports an unsupported lifecycle status.
func ErrInvalidRatePlanStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"rate plan contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported rate plan status",
				status,
			),
		},
	).WithOperation(
		operationRatePlanUpdate,
	).WithResource(
		resourceRatePlan,
	)
}

// ErrInvalidRatePlanTransition reports an illegal lifecycle transition.
func ErrInvalidRatePlanTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"rate plan cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRatePlanUpdate,
	).WithResource(
		resourceRatePlan,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrRatePlanAlreadyDeactivated reports repeated administrative deactivation.
func ErrRatePlanAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"rate plan is already deactivated",
	).WithOperation(
		operationRatePlanDeactivate,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		id.String(),
	)
}

// ErrRatePlanNotDeactivated reports an attempt to reactivate a plan that was
// not administratively deactivated.
func ErrRatePlanNotDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"rate plan is not deactivated",
	).WithOperation(
		operationRatePlanActivate,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		id.String(),
	)
}

// ErrRatePlanDeleted reports an operation against a soft-deleted rate plan.
func ErrRatePlanDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"rate plan has been deleted",
	).WithOperation(
		operationRatePlanUpdate,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		id.String(),
	)
}

// ErrRatePlanInUse prevents deletion when non-deleted prices still reference
// the plan.
func ErrRatePlanInUse(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"rate plan is still referenced by room type rates",
	).WithOperation(
		operationRatePlanDelete,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		id.String(),
	)
}

// ErrRatePlanCannotPublish reports unmet public rate-plan requirements.
func ErrRatePlanCannotPublish(
	id identifiers.ID,
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "rate plan is not ready for public publication"
	}

	return apperrors.PreconditionFailed(
		reason,
	).WithOperation(
		operationRatePlanPublish,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		id.String(),
	)
}

// ErrRatePlanPersistence wraps an unexpected rate-plan persistence failure.
func ErrRatePlanPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceRatePlan,
	)
}

// -------------------------------------------------------------------------
// Room-Type Rate Errors
// -------------------------------------------------------------------------

// ErrRoomTypeRateNotFound reports a missing room-type price record.
func ErrRoomTypeRateNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoomTypeRate,
		id.String(),
	).WithOperation(
		operationRateGet,
	)
}

// ErrRoomTypeRatePropertyMismatch hides a rate record belonging to another
// property.
func ErrRoomTypeRatePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoomTypeRate,
		"",
	).WithOperation(
		operationRateGet,
	)
}

// ErrRateRoomTypePropertyMismatch reports an attempt to create or update a
// price using a room type from another property.
func ErrRateRoomTypePropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type rate and room type must belong to the same property",
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// ErrRatePlanAssignmentPropertyMismatch reports an attempt to use a rate plan
// from another property.
func ErrRatePlanAssignmentPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type rate and rate plan must belong to the same property",
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// ErrRateIntervalAlreadyExists reports an exact duplicate business interval.
func ErrRateIntervalAlreadyExists(
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	period RatePeriod,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRoomTypeRate,
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"rate_plan_id": ratePlanID.String(),

			"start_date": formatPricingDate(
				period.StartDate,
			),

			"end_date": formatPricingDate(
				period.EndDate,
			),
		},
	)
}

// ErrRatePeriodOverlap reports an ambiguous overlapping price interval for the
// same room type and rate plan.
//
// The database currently prevents exact duplicate intervals. The service owns
// the stronger no-ambiguous-overlap policy so pricing can evolve toward
// explicit priorities/promotions later without changing this error boundary.
func ErrRatePeriodOverlap(
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	period RatePeriod,
) *apperrors.AppError {
	return apperrors.Conflict(
		"room type rate overlaps an existing pricing period",
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"rate_plan_id": ratePlanID.String(),

			"start_date": formatPricingDate(
				period.StartDate,
			),

			"end_date": formatPricingDate(
				period.EndDate,
			),
		},
	)
}

// ErrInvalidRatePeriod reports a malformed or zero-length pricing period.
func ErrInvalidRatePeriod(
	period RatePeriod,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"room type rate contains invalid fields",
		map[string]any{
			"period": "end date must be after start date",

			"start_date": formatPricingDate(
				period.StartDate,
			),

			"end_date": formatPricingDate(
				period.EndDate,
			),
		},
	).WithOperation(
		operationRateUpdate,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// ErrRateCurrencyMismatch reports disagreement between the rate record and its
// rate-plan currency.
func ErrRateCurrencyMismatch(
	rateCurrency string,
	planCurrency string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type rate currency must match the rate plan currency",
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"rate_currency": rateCurrency,
			"plan_currency": planCurrency,
		},
	)
}

// ErrPropertyCurrencyMismatch reports disagreement with the current property's
// configured currency.
//
// Whether multiple currencies should eventually be permitted is a future
// pricing/product decision. The initial service can enforce one property
// currency using this error.
func ErrPropertyCurrencyMismatch(
	rateCurrency string,
	propertyCurrency string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"pricing currency must match the property currency",
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"rate_currency":     rateCurrency,
			"property_currency": propertyCurrency,
		},
	)
}

// ErrNegativeRate reports an invalid negative monetary amount.
func ErrNegativeRate(
	field string,
) *apperrors.AppError {
	if field == "" {
		field = "rate"
	}

	return apperrors.ValidationFailed(
		"room type rate contains invalid fields",
		map[string]any{
			field: "must not be negative",
		},
	).WithOperation(
		operationRateUpdate,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// ErrInvalidIncludedOccupancy reports malformed occupancy-pricing configuration.
func ErrInvalidIncludedOccupancy(
	field string,
	reason string,
) *apperrors.AppError {
	if field == "" {
		field = "occupancy_pricing"
	}

	if reason == "" {
		reason = "contains invalid occupancy pricing"
	}

	return apperrors.ValidationFailed(
		"room type rate contains invalid fields",
		map[string]any{
			field: reason,
		},
	).WithOperation(
		operationRateUpdate,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// ErrIncludedOccupancyExceedsRoomCapacity reports pricing configuration that
// attempts to include more guests than the referenced room type allows.
func ErrIncludedOccupancyExceedsRoomCapacity(
	roomTypeID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"rate included occupancy exceeds room type capacity",
	).WithOperation(
		operationRateCreate,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
		},
	)
}

// ErrInvalidRoomTypeRateStatus reports an unsupported room-type-rate status.
func ErrInvalidRoomTypeRateStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"room type rate contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported room type rate status",
				status,
			),
		},
	).WithOperation(
		operationRateUpdate,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// ErrInvalidRoomTypeRateTransition reports an invalid price-record lifecycle
// transition.
func ErrInvalidRoomTypeRateTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"room type rate cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRateUpdate,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrRoomTypeRateAlreadyDeactivated reports repeated administrative
// deactivation.
func ErrRoomTypeRateAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type rate is already deactivated",
	).WithOperation(
		operationRateDeactivate,
	).WithResource(
		resourceRoomTypeRate,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeRateNotDeactivated reports an attempt to reactivate a rate that
// was not deactivated.
func ErrRoomTypeRateNotDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type rate is not deactivated",
	).WithOperation(
		operationRateActivate,
	).WithResource(
		resourceRoomTypeRate,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeRateDeleted reports an operation against a deleted rate.
func ErrRoomTypeRateDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type rate has been deleted",
	).WithOperation(
		operationRateUpdate,
	).WithResource(
		resourceRoomTypeRate,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeRatePersistence wraps unexpected price persistence failures.
func ErrRoomTypeRatePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// -------------------------------------------------------------------------
// Price Resolution Errors
// -------------------------------------------------------------------------

// ErrNoApplicableRate reports that no active price could be resolved for the
// requested room type/rate plan/date.
//
// This is not a database failure. It means the pricing configuration does not
// cover the requested date.
func ErrNoApplicableRate(
	roomTypeID identifiers.ID,
	date time.Time,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoomTypeRate,
		"",
	).WithOperation(
		operationPriceResolve,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"date": formatPricingDate(
				date,
			),
		},
	)
}

// ErrAmbiguousRate reports that more than one active candidate applies to the
// same room type/rate plan/date and no priority model exists to select one.
func ErrAmbiguousRate(
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	date time.Time,
) *apperrors.AppError {
	return apperrors.Conflict(
		"multiple active rates apply to the requested room night",
	).WithOperation(
		operationPriceResolve,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"rate_plan_id": ratePlanID.String(),
			"date": formatPricingDate(
				date,
			),
		},
	)
}

// ErrIncompleteStayPricing reports a requested stay for which one or more
// nights have no applicable price.
//
// We deliberately do not expose which exact rate record is missing from this
// generic domain error. The pricing service can attach operational diagnostics
// to internal logs.
func ErrIncompleteStayPricing(
	roomTypeID identifiers.ID,
	stay RatePeriod,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"complete pricing is not available for the requested stay",
	).WithOperation(
		operationStayPrice,
	).WithResource(
		resourceRoomTypeRate,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),

			"check_in": formatPricingDate(
				stay.StartDate,
			),

			"check_out": formatPricingDate(
				stay.EndDate,
			),
		},
	)
}

// ErrRatePlanStayRestriction reports that requested nights violate the selected
// rate-plan stay constraints.
func ErrRatePlanStayRestriction(
	ratePlanID identifiers.ID,
	nights int,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"requested stay does not satisfy the rate plan stay restrictions",
	).WithOperation(
		operationStayPrice,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		ratePlanID.String(),
	).WithDetails(
		map[string]any{
			"nights": nights,
		},
	)
}

// ErrRatePlanBookingWindow reports that the requested booking lead time is not
// accepted by the rate plan.
func ErrRatePlanBookingWindow(
	ratePlanID identifiers.ID,
	advanceDays int,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"requested stay does not satisfy the rate plan booking window",
	).WithOperation(
		operationStayPrice,
	).WithResource(
		resourceRatePlan,
	).WithResourceID(
		ratePlanID.String(),
	).WithDetails(
		map[string]any{
			"advance_days": advanceDays,
		},
	)
}

// ErrOccupancyCannotBePriced reports invalid guest counts at the pricing
// boundary.
//
// Room-capacity validation is still owned by the rooms domain.
func ErrOccupancyCannotBePriced(
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "guest occupancy cannot be priced"
	}

	return apperrors.ValidationFailed(
		"pricing request contains invalid fields",
		map[string]any{
			"occupancy": reason,
		},
	).WithOperation(
		operationStayPrice,
	)
}

// ErrPricingOverflow reports a monetary calculation exceeding the exact
// representation supported by the pricing model.
func ErrPricingOverflow(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationStayPrice,
	).WithResource(
		resourceRoomTypeRate,
	)
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func formatPricingDate(
	value time.Time,
) string {
	if value.IsZero() {
		return ""
	}

	return NormalizeDate(
		value,
	).Format(
		"2006-01-02",
	)
}
