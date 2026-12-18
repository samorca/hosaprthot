package reporting

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
)

// Clock returns the current time.
type Clock func() time.Time

// ServiceConfig contains reporting service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Clock Clock

	// MaximumPeriod limits the reporting time range accepted by the service.
	//
	// A zero value uses defaultMaximumReportPeriod.
	MaximumPeriod time.Duration
}

// Service builds read-only reports from live operational aggregates.
type Service struct {
	repository Repository
	db         database.Querier

	clock Clock

	maximumPeriod time.Duration
}

// NewService creates the reporting service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"reporting repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"reporting database must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	maximumPeriod := cfg.MaximumPeriod

	if maximumPeriod == 0 {
		maximumPeriod =
			defaultMaximumReportPeriod
	}

	if maximumPeriod < 0 {
		return nil, errors.New(
			"reporting maximum period must not be negative",
		)
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		clock: clock,

		maximumPeriod: maximumPeriod,
	}, nil
}

// -------------------------------------------------------------------------
// Property Summary
// -------------------------------------------------------------------------

// PropertySummary returns the complete operational and financial reporting
// projection for one property and period.
func (s *Service) PropertySummary(
	ctx context.Context,
	scope Scope,
) (*PropertySummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	aggregate, err := s.repository.Aggregate(
		ctx,
		s.db,
		scope,
	)
	if err != nil {
		return nil, err
	}

	if aggregate == nil {
		return nil,
			ErrPropertySummaryPersistence(
				errors.New(
					"reporting repository returned nil aggregate",
				),
			)
	}

	normalized, err :=
		normalizeAggregate(
			*aggregate,
		)
	if err != nil {
		return nil, err
	}

	financial, err :=
		mergeFinancialSummaries(
			normalized.Invoices,
			normalized.Payments,
		)
	if err != nil {
		return nil, err
	}

	report := &PropertySummary{
		PropertyID: scope.PropertyID,

		Period: scope.Period,

		GeneratedAt: s.now(),

		Reservations: normalized.Reservations,

		Stays: normalized.Stays,

		Occupancy: normalized.Occupancy,

		Rooms: normalized.Rooms,

		Housekeeping: normalized.Housekeeping,

		Maintenance: normalized.Maintenance,

		Financial: financial,
	}

	if err := ValidatePropertySummary(
		*report,
	); err != nil {
		return nil, err
	}

	return clonePropertySummary(report), nil
}

// -------------------------------------------------------------------------
// Dashboard Summary
// -------------------------------------------------------------------------

// DashboardSummary returns the smaller operational projection intended for
// property dashboards.
func (s *Service) DashboardSummary(
	ctx context.Context,
	scope Scope,
) (*DashboardSummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	reservations, err :=
		s.repository.ReservationSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	stays, err := s.repository.StaySummary(
		ctx,
		s.db,
		scope,
	)
	if err != nil {
		return nil, err
	}

	occupancy, err :=
		s.repository.OccupancySummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	housekeeping, err :=
		s.repository.HousekeepingSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	maintenance, err :=
		s.repository.MaintenanceSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	occupancy =
		ApplyOccupancyRate(occupancy)

	if err := ValidateReservationSummary(
		reservations,
	); err != nil {
		return nil, err
	}

	if err := ValidateStaySummary(
		stays,
	); err != nil {
		return nil, err
	}

	if err := ValidateOccupancySummary(
		occupancy,
	); err != nil {
		return nil, err
	}

	if err := ValidateHousekeepingSummary(
		housekeeping,
	); err != nil {
		return nil, err
	}

	if err := ValidateMaintenanceSummary(
		maintenance,
	); err != nil {
		return nil, err
	}

	report := &DashboardSummary{
		PropertyID: scope.PropertyID,

		Period: scope.Period,

		GeneratedAt: s.now(),

		Occupancy: occupancy,

		Reservations: reservations,

		Stays: stays,

		Housekeeping: housekeeping,

		Maintenance: maintenance,
	}

	return cloneDashboardSummary(report), nil
}

// -------------------------------------------------------------------------
// Operational Report
// -------------------------------------------------------------------------

func (s *Service) OperationalReport(
	ctx context.Context,
	scope Scope,
) (*OperationalReport, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	reservations, err :=
		s.repository.ReservationSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	stays, err := s.repository.StaySummary(
		ctx,
		s.db,
		scope,
	)
	if err != nil {
		return nil, err
	}

	occupancy, err :=
		s.repository.OccupancySummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	rooms, err :=
		s.repository.RoomStatusSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	housekeeping, err :=
		s.repository.HousekeepingSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	maintenance, err :=
		s.repository.MaintenanceSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	occupancy =
		ApplyOccupancyRate(occupancy)

	report := &OperationalReport{
		PropertyID: scope.PropertyID,

		Period: scope.Period,

		GeneratedAt: s.now(),

		Reservations: reservations,

		Stays: stays,

		Occupancy: occupancy,

		Rooms: rooms,

		Housekeeping: housekeeping,

		Maintenance: maintenance,
	}

	if err := ValidateOperationalReport(
		*report,
	); err != nil {
		return nil, err
	}

	return cloneOperationalReport(report), nil
}

// -------------------------------------------------------------------------
// Financial Report
// -------------------------------------------------------------------------

func (s *Service) FinancialReport(
	ctx context.Context,
	scope Scope,
) (*FinancialReport, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	invoices, err :=
		s.repository.InvoiceSummaries(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	payments, err :=
		s.repository.PaymentSummaries(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	summaries, err :=
		mergeFinancialSummaries(
			invoices,
			payments,
		)
	if err != nil {
		return nil, err
	}

	report := &FinancialReport{
		PropertyID: scope.PropertyID,

		Period: scope.Period,

		GeneratedAt: s.now(),

		Summaries: summaries,
	}

	if err := ValidateFinancialReport(
		*report,
	); err != nil {
		return nil, err
	}

	return cloneFinancialReport(report), nil
}

// -------------------------------------------------------------------------
// Trend Report
// -------------------------------------------------------------------------

func (s *Service) TrendReport(
	ctx context.Context,
	scope Scope,
) (*TrendReport, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	occupancy, err :=
		s.repository.DailyOccupancy(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	reservations, err :=
		s.repository.DailyReservations(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	revenue, err :=
		s.repository.DailyRevenue(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	for index := range occupancy {
		occupancy[index] =
			ApplyDailyOccupancyRate(
				occupancy[index],
			)

		if err :=
			ValidateDailyOccupancyPoint(
				occupancy[index],
				scope.Period,
			); err != nil {
			return nil, err
		}
	}

	for index := range reservations {
		reservations[index].Date =
			reservations[index].
				Date.UTC()

		if err :=
			ValidateDailyReservationPoint(
				reservations[index],
				scope.Period,
			); err != nil {
			return nil, err
		}
	}

	for index := range revenue {
		revenue[index] =
			ApplyDailyRevenueNet(
				revenue[index],
			)

		if err :=
			ValidateDailyRevenuePoint(
				revenue[index],
				scope.Period,
			); err != nil {
			return nil, err
		}
	}

	sortDailyOccupancy(occupancy)
	sortDailyReservations(reservations)
	sortDailyRevenue(revenue)

	report := &TrendReport{
		PropertyID: scope.PropertyID,

		Period: scope.Period,

		GeneratedAt: s.now(),

		Occupancy: occupancy,

		Reservations: reservations,

		Revenue: revenue,
	}

	if err := ValidateTrendReport(
		*report,
	); err != nil {
		return nil, err
	}

	return cloneTrendReport(report), nil
}

// -------------------------------------------------------------------------
// Individual Operational Summaries
// -------------------------------------------------------------------------

func (s *Service) ReservationSummary(
	ctx context.Context,
	scope Scope,
) (*ReservationSummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	summary, err :=
		s.repository.ReservationSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	if err := ValidateReservationSummary(
		summary,
	); err != nil {
		return nil, err
	}

	return &summary, nil
}

func (s *Service) StaySummary(
	ctx context.Context,
	scope Scope,
) (*StaySummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	summary, err :=
		s.repository.StaySummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	if err := ValidateStaySummary(
		summary,
	); err != nil {
		return nil, err
	}

	return &summary, nil
}

func (s *Service) OccupancySummary(
	ctx context.Context,
	scope Scope,
) (*OccupancySummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	summary, err :=
		s.repository.OccupancySummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	summary = ApplyOccupancyRate(summary)

	if err := ValidateOccupancySummary(
		summary,
	); err != nil {
		return nil, err
	}

	return &summary, nil
}

func (s *Service) RoomStatusSummary(
	ctx context.Context,
	scope Scope,
) (*RoomStatusSummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	summary, err :=
		s.repository.RoomStatusSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	if err := ValidateRoomStatusSummary(
		summary,
	); err != nil {
		return nil, err
	}

	return &summary, nil
}

func (s *Service) HousekeepingSummary(
	ctx context.Context,
	scope Scope,
) (*HousekeepingSummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	summary, err :=
		s.repository.HousekeepingSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	if err := ValidateHousekeepingSummary(
		summary,
	); err != nil {
		return nil, err
	}

	return &summary, nil
}

func (s *Service) MaintenanceSummary(
	ctx context.Context,
	scope Scope,
) (*MaintenanceSummary, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	scope, err := s.validateScope(scope)
	if err != nil {
		return nil, err
	}

	summary, err :=
		s.repository.MaintenanceSummary(
			ctx,
			s.db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	if err := ValidateMaintenanceSummary(
		summary,
	); err != nil {
		return nil, err
	}

	return &summary, nil
}

// -------------------------------------------------------------------------
// Scope Validation
// -------------------------------------------------------------------------

func (s *Service) validateScope(
	scope Scope,
) (Scope, error) {
	scope = NormalizeScope(scope)

	if err := ValidateScopeWithMaximumPeriod(
		scope,
		s.maximumPeriod,
	); err != nil {
		return Scope{}, err
	}

	return scope, nil
}

// -------------------------------------------------------------------------
// Aggregate Normalization
// -------------------------------------------------------------------------

func normalizeAggregate(
	aggregate Aggregate,
) (Aggregate, error) {
	aggregate.Occupancy =
		ApplyOccupancyRate(
			aggregate.Occupancy,
		)

	invoices := make(
		[]InvoiceSummary,
		len(aggregate.Invoices),
	)

	for index := range aggregate.Invoices {
		invoices[index] =
			NormalizeInvoiceSummary(
				aggregate.Invoices[index],
			)
	}

	payments := make(
		[]PaymentSummary,
		len(aggregate.Payments),
	)

	for index := range aggregate.Payments {
		payments[index] =
			ApplyPaymentNet(
				aggregate.Payments[index],
			)
	}

	aggregate.Invoices = invoices
	aggregate.Payments = payments

	if err := ValidateAggregate(
		aggregate,
	); err != nil {
		return Aggregate{}, err
	}

	return aggregate, nil
}

// -------------------------------------------------------------------------
// Financial Merge
// -------------------------------------------------------------------------

// mergeFinancialSummaries combines billing and payment aggregates by
// currency.
//
// It never adds values from different currencies.
func mergeFinancialSummaries(
	invoices []InvoiceSummary,
	payments []PaymentSummary,
) ([]FinancialSummary, error) {
	invoiceByCurrency := make(
		map[string]InvoiceSummary,
		len(invoices),
	)

	paymentByCurrency := make(
		map[string]PaymentSummary,
		len(payments),
	)

	currencies := make(
		map[string]struct{},
		len(invoices)+len(payments),
	)

	for _, invoice := range invoices {
		invoice =
			NormalizeInvoiceSummary(
				invoice,
			)

		if err := ValidateInvoiceSummary(
			invoice,
		); err != nil {
			return nil, err
		}

		if _, exists := invoiceByCurrency[invoice.Currency]; exists {
			return nil,
				ErrDuplicateCurrencyAggregate(
					"invoices",
					invoice.Currency,
				)
		}

		invoiceByCurrency[invoice.Currency] = invoice

		currencies[invoice.Currency] =
			struct{}{}
	}

	for _, payment := range payments {
		payment = ApplyPaymentNet(payment)

		if err := ValidatePaymentSummary(
			payment,
		); err != nil {
			return nil, err
		}

		if _, exists := paymentByCurrency[payment.Currency]; exists {
			return nil,
				ErrDuplicateCurrencyAggregate(
					"payments",
					payment.Currency,
				)
		}

		paymentByCurrency[payment.Currency] = payment

		currencies[payment.Currency] =
			struct{}{}
	}

	currencyList := make(
		[]string,
		0,
		len(currencies),
	)

	for currency := range currencies {
		currencyList = append(
			currencyList,
			currency,
		)
	}

	sort.Strings(currencyList)

	result := make(
		[]FinancialSummary,
		0,
		len(currencyList),
	)

	for _, currency := range currencyList {
		invoice, exists :=
			invoiceByCurrency[currency]

		if !exists {
			invoice =
				EmptyInvoiceSummary(
					currency,
				)
		}

		payment, exists :=
			paymentByCurrency[currency]

		if !exists {
			payment =
				EmptyPaymentSummary(
					currency,
				)
		}

		summary :=
			NormalizeFinancialSummary(
				FinancialSummary{
					Currency: currency,

					Invoices: invoice,

					Payments: payment,
				},
			)

		if err := ValidateFinancialSummary(
			summary,
		); err != nil {
			return nil, err
		}

		result = append(
			result,
			summary,
		)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Trend Ordering
// -------------------------------------------------------------------------

func sortDailyOccupancy(
	points []DailyOccupancyPoint,
) {
	sort.SliceStable(
		points,
		func(left int, right int) bool {
			return points[left].
				Date.Before(
				points[right].Date,
			)
		},
	)
}

func sortDailyReservations(
	points []DailyReservationPoint,
) {
	sort.SliceStable(
		points,
		func(left int, right int) bool {
			return points[left].
				Date.Before(
				points[right].Date,
			)
		},
	)
}

func sortDailyRevenue(
	points []DailyRevenuePoint,
) {
	sort.SliceStable(
		points,
		func(left int, right int) bool {
			if points[left].Date.Equal(
				points[right].Date,
			) {
				return points[left].Currency <
					points[right].Currency
			}

			return points[left].
				Date.Before(
				points[right].Date,
			)
		},
	)
}

// -------------------------------------------------------------------------
// Defensive Copies
// -------------------------------------------------------------------------

func clonePropertySummary(
	report *PropertySummary,
) *PropertySummary {
	if report == nil {
		return nil
	}

	result := *report

	result.Financial =
		cloneFinancialSummaries(
			report.Financial,
		)

	return &result
}

func cloneDashboardSummary(
	report *DashboardSummary,
) *DashboardSummary {
	if report == nil {
		return nil
	}

	result := *report

	return &result
}

func cloneOperationalReport(
	report *OperationalReport,
) *OperationalReport {
	if report == nil {
		return nil
	}

	result := *report

	return &result
}

func cloneFinancialReport(
	report *FinancialReport,
) *FinancialReport {
	if report == nil {
		return nil
	}

	result := *report

	result.Summaries =
		cloneFinancialSummaries(
			report.Summaries,
		)

	return &result
}

func cloneTrendReport(
	report *TrendReport,
) *TrendReport {
	if report == nil {
		return nil
	}

	result := *report

	result.Occupancy =
		append(
			[]DailyOccupancyPoint(nil),
			report.Occupancy...,
		)

	result.Reservations =
		append(
			[]DailyReservationPoint(nil),
			report.Reservations...,
		)

	result.Revenue =
		append(
			[]DailyRevenuePoint(nil),
			report.Revenue...,
		)

	return &result
}

func cloneFinancialSummaries(
	summaries []FinancialSummary,
) []FinancialSummary {
	if len(summaries) == 0 {
		return []FinancialSummary{}
	}

	return append(
		[]FinancialSummary(nil),
		summaries...,
	)
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"reporting service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"reporting repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"reporting database is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"reporting clock is not initialized",
		)
	}

	if s.maximumPeriod < 0 {
		return errors.New(
			"reporting maximum period is invalid",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
