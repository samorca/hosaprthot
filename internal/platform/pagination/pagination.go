package pagination

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 25
	MaxPageSize     = 100
)

// Params contains normalized pagination parameters.
//
// Page numbering starts at 1.
type Params struct {
	Page     int
	PageSize int
}

// New creates validated pagination parameters.
func New(
	page int,
	pageSize int,
) (Params, error) {
	if page < 1 {
		return Params{}, apperrors.InvalidArgument(
			"page must be at least 1",
		).WithDetails(
			map[string]any{
				"page": "must be at least 1",
			},
		)
	}

	if pageSize < 1 {
		return Params{}, apperrors.InvalidArgument(
			"page_size must be at least 1",
		).WithDetails(
			map[string]any{
				"page_size": "must be at least 1",
			},
		)
	}

	if pageSize > MaxPageSize {
		return Params{}, apperrors.InvalidArgument(
			fmt.Sprintf(
				"page_size must not exceed %d",
				MaxPageSize,
			),
		).WithDetails(
			map[string]any{
				"page_size": fmt.Sprintf(
					"must not exceed %d",
					MaxPageSize,
				),
			},
		)
	}

	return Params{
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// Default returns the platform's default pagination parameters.
func Default() Params {
	return Params{
		Page:     DefaultPage,
		PageSize: DefaultPageSize,
	}
}

// ParseQuery parses page and page_size from URL query parameters.
//
// Missing values use platform defaults.
//
// Examples:
//
//	?page=1&page_size=25
//	?page=2
//	?page_size=50
func ParseQuery(
	query url.Values,
) (Params, error) {
	page := DefaultPage
	pageSize := DefaultPageSize

	rawPage := strings.TrimSpace(
		query.Get("page"),
	)

	if rawPage != "" {
		parsed, err := strconv.Atoi(rawPage)
		if err != nil {
			return Params{}, apperrors.InvalidArgument(
				"page must be a valid integer",
			).WithDetails(
				map[string]any{
					"page": "must be a valid integer",
				},
			)
		}

		page = parsed
	}

	rawPageSize := strings.TrimSpace(
		query.Get("page_size"),
	)

	if rawPageSize != "" {
		parsed, err := strconv.Atoi(rawPageSize)
		if err != nil {
			return Params{}, apperrors.InvalidArgument(
				"page_size must be a valid integer",
			).WithDetails(
				map[string]any{
					"page_size": "must be a valid integer",
				},
			)
		}

		pageSize = parsed
	}

	return New(
		page,
		pageSize,
	)
}

// Limit returns the SQL LIMIT value.
func (p Params) Limit() int {
	if p.PageSize < 1 {
		return DefaultPageSize
	}

	if p.PageSize > MaxPageSize {
		return MaxPageSize
	}

	return p.PageSize
}

// Offset returns the SQL OFFSET value.
//
// The calculation is performed using int64 so very large page numbers do not
// wrap during the multiplication step.
func (p Params) Offset() int64 {
	page := p.Page
	if page < 1 {
		page = DefaultPage
	}

	pageSize := p.Limit()

	return int64(page-1) * int64(pageSize)
}

// Meta describes pagination information returned to API clients.
type Meta struct {
	Page        int   `json:"page"`
	PageSize    int   `json:"page_size"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

// NewMeta calculates pagination metadata.
//
// totalItems should be the total number of rows matching the same filters used
// for the collection query, before LIMIT and OFFSET are applied.
func NewMeta(
	params Params,
	totalItems int64,
) Meta {
	if totalItems < 0 {
		totalItems = 0
	}

	page := params.Page
	if page < 1 {
		page = DefaultPage
	}

	pageSize := params.Limit()

	totalPages := calculateTotalPages(
		totalItems,
		pageSize,
	)

	return Meta{
		Page:        page,
		PageSize:    pageSize,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		HasPrevious: page > 1,
		HasNext:     totalPages > 0 && page < totalPages,
	}
}

func calculateTotalPages(
	totalItems int64,
	pageSize int,
) int {
	if totalItems <= 0 || pageSize <= 0 {
		return 0
	}

	// Ceiling division without converting the potentially large row count to
	// floating point.
	total := (totalItems + int64(pageSize) - 1) /
		int64(pageSize)

	if total > int64(math.MaxInt) {
		return math.MaxInt
	}

	return int(total)
}
