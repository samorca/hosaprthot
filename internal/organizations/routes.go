package organizations

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const routePrefix = "/api/v1/organizations"

type Routes struct {
	handler                  *Handler
	authenticatedMiddleware  []httpserver.Middleware
	createMiddleware         []httpserver.Middleware
	readMiddleware           []httpserver.Middleware
	manageMiddleware         []httpserver.Middleware
	memberManageMiddleware   []httpserver.Middleware
	propertyManageMiddleware []httpserver.Middleware
	financialReadMiddleware  []httpserver.Middleware
	reportReadMiddleware     []httpserver.Middleware
}

type RoutesConfig struct {
	Handler                  *Handler
	AuthenticatedMiddleware  []httpserver.Middleware
	CreateMiddleware         []httpserver.Middleware
	ReadMiddleware           []httpserver.Middleware
	ManageMiddleware         []httpserver.Middleware
	MemberManageMiddleware   []httpserver.Middleware
	PropertyManageMiddleware []httpserver.Middleware
	FinancialReadMiddleware  []httpserver.Middleware
	ReportReadMiddleware     []httpserver.Middleware
}

func NewRoutes(cfg RoutesConfig) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New("organizations handler must not be nil")
	}
	return &Routes{
		handler:                  cfg.Handler,
		authenticatedMiddleware:  cloneMiddleware(cfg.AuthenticatedMiddleware),
		createMiddleware:         cloneMiddleware(cfg.CreateMiddleware),
		readMiddleware:           cloneMiddleware(cfg.ReadMiddleware),
		manageMiddleware:         cloneMiddleware(cfg.ManageMiddleware),
		memberManageMiddleware:   cloneMiddleware(cfg.MemberManageMiddleware),
		propertyManageMiddleware: cloneMiddleware(cfg.PropertyManageMiddleware),
		financialReadMiddleware:  cloneMiddleware(cfg.FinancialReadMiddleware),
		reportReadMiddleware:     cloneMiddleware(cfg.ReportReadMiddleware),
	}, nil
}

func (r *Routes) RegisterRoutes(mux *http.ServeMux) {
	if r == nil || r.handler == nil || mux == nil {
		return
	}

	mux.Handle("GET "+routePrefix, r.authenticated(http.HandlerFunc(r.handler.List)))
	mux.Handle("POST "+routePrefix, r.create(http.HandlerFunc(r.handler.Create)))

	mux.Handle("GET "+routePrefix+"/{organizationID}", r.read(http.HandlerFunc(r.handler.Get)))
	mux.Handle("GET "+routePrefix+"/{organizationID}/reports/operational", r.reportRead(http.HandlerFunc(r.handler.GroupOperationalReport)))
	mux.Handle("PUT "+routePrefix+"/{organizationID}", r.manage(http.HandlerFunc(r.handler.Update)))

	mux.Handle("GET "+routePrefix+"/{organizationID}/properties", r.read(http.HandlerFunc(r.handler.ListProperties)))
	mux.Handle("POST "+routePrefix+"/{organizationID}/properties/create", r.propertyManage(http.HandlerFunc(r.handler.CreateBranch)))
	mux.Handle("POST "+routePrefix+"/{organizationID}/properties", r.propertyManage(http.HandlerFunc(r.handler.LinkProperty)))
	mux.Handle("DELETE "+routePrefix+"/{organizationID}/properties/{propertyID}", r.propertyManage(http.HandlerFunc(r.handler.UnlinkProperty)))
	mux.Handle("GET "+routePrefix+"/{organizationID}/brands", r.read(http.HandlerFunc(r.handler.ListBrands)))
	mux.Handle("POST "+routePrefix+"/{organizationID}/brands", r.manage(http.HandlerFunc(r.handler.CreateBrand)))
	mux.Handle("GET "+routePrefix+"/{organizationID}/brands/{brandID}", r.read(http.HandlerFunc(r.handler.GetBrand)))
	mux.Handle("PUT "+routePrefix+"/{organizationID}/brands/{brandID}", r.manage(http.HandlerFunc(r.handler.UpdateBrand)))
	mux.Handle("POST "+routePrefix+"/{organizationID}/brands/{brandID}/properties", r.propertyManage(http.HandlerFunc(r.handler.AssignPropertyToBrand)))
	mux.Handle("DELETE "+routePrefix+"/{organizationID}/brands/{brandID}/properties/{propertyID}", r.propertyManage(http.HandlerFunc(r.handler.UnassignPropertyFromBrand)))
	mux.Handle("GET "+routePrefix+"/{organizationID}/brands/{brandID}/reports/operational", r.read(http.HandlerFunc(r.handler.BrandReport)))
	mux.Handle("GET "+routePrefix+"/{organizationID}/brands/{brandID}/reports/financial", r.financialRead(http.HandlerFunc(r.handler.BrandFinancialReport)))
	mux.Handle("GET "+routePrefix+"/{organizationID}/properties/{propertyID}/members", r.read(http.HandlerFunc(r.handler.ListPropertyMembers)))
	mux.Handle("POST "+routePrefix+"/{organizationID}/properties/{propertyID}/members", r.propertyManage(http.HandlerFunc(r.handler.AddPropertyMember)))
	mux.Handle("PUT "+routePrefix+"/{organizationID}/properties/{propertyID}/members/{userID}", r.propertyManage(http.HandlerFunc(r.handler.UpdatePropertyMemberRole)))
	mux.Handle("DELETE "+routePrefix+"/{organizationID}/properties/{propertyID}/members/{userID}", r.propertyManage(http.HandlerFunc(r.handler.RemovePropertyMember)))

	mux.Handle("GET "+routePrefix+"/{organizationID}/members", r.read(http.HandlerFunc(r.handler.ListMembers)))
	mux.Handle("POST "+routePrefix+"/{organizationID}/members", r.memberManage(http.HandlerFunc(r.handler.AddMember)))
	mux.Handle("PUT "+routePrefix+"/{organizationID}/members/{userID}", r.memberManage(http.HandlerFunc(r.handler.UpdateMember)))
	mux.Handle("DELETE "+routePrefix+"/{organizationID}/members/{userID}", r.memberManage(http.HandlerFunc(r.handler.RemoveMember)))
}

func (r *Routes) authenticated(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.authenticatedMiddleware...).Then(handler)
}

func (r *Routes) create(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.createMiddleware...).Then(handler)
}

func (r *Routes) read(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.readMiddleware...).Then(handler)
}

func (r *Routes) manage(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.manageMiddleware...).Then(handler)
}

func (r *Routes) memberManage(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.memberManageMiddleware...).Then(handler)
}

func (r *Routes) propertyManage(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.propertyManageMiddleware...).Then(handler)
}

func (r *Routes) financialRead(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.financialReadMiddleware...).Then(handler)
}

func (r *Routes) reportRead(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.reportReadMiddleware...).Then(handler)
}

func cloneMiddleware(middleware []httpserver.Middleware) []httpserver.Middleware {
	if len(middleware) == 0 {
		return nil
	}
	result := make([]httpserver.Middleware, len(middleware))
	copy(result, middleware)
	return result
}
