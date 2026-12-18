package guests

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	guestPropertyRoutePrefix = "/api/v1/properties"
)

// Routes registers guest-domain HTTP endpoints.
//
// Authentication and authorization are injected by the application
// composition layer rather than hard-coded into the guest package.
type Routes struct {
	handler *Handler

	readMiddleware           []httpserver.Middleware
	manageMiddleware         []httpserver.Middleware
	profileMiddleware        []httpserver.Middleware
	identityReadMiddleware   []httpserver.Middleware
	identityManageMiddleware []httpserver.Middleware
	identityExportMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by guest routes.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects staff-facing guest directory/profile reads.
	//
	// Intended permission:
	//
	//	guest.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects guest mutations and contact matching used by
	// operational workflows.
	//
	// Intended permission:
	//
	//	guest.manage
	ManageMiddleware []httpserver.Middleware

	// ProfileMiddleware protects the guest-safe profile representation.
	//
	// This is intentionally independent from staff middleware so a future
	// authenticated guest portal can authorize access according to guest
	// identity rather than staff permissions.
	//
	// It must not be treated as an anonymous/public endpoint because the
	// response still contains personal contact information.
	ProfileMiddleware []httpserver.Middleware

	IdentityReadMiddleware   []httpserver.Middleware
	IdentityManageMiddleware []httpserver.Middleware
	IdentityExportMiddleware []httpserver.Middleware
}

// NewRoutes creates the guest route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"guest handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneGuestMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneGuestMiddleware(
			cfg.ManageMiddleware,
		),

		profileMiddleware: cloneGuestMiddleware(
			cfg.ProfileMiddleware,
		),
		identityReadMiddleware:   cloneGuestMiddleware(cfg.IdentityReadMiddleware),
		identityManageMiddleware: cloneGuestMiddleware(cfg.IdentityManageMiddleware),
		identityExportMiddleware: cloneGuestMiddleware(cfg.IdentityExportMiddleware),
	}, nil
}

// RegisterRoutes implements httpserver.RouteRegistrar.
func (r *Routes) RegisterRoutes(
	mux *http.ServeMux,
) {
	if r == nil ||
		r.handler == nil ||
		mux == nil {
		return
	}

	r.registerDirectoryRoutes(mux)
	r.registerProfileRoutes(mux)
	r.registerIdentityRoutes(mux)
}

func (r *Routes) registerIdentityRoutes(mux *http.ServeMux) {
	base := guestPropertyRoutePrefix + "/{propertyID}/guests/{guestID}/identity"
	mux.Handle("GET "+base, r.identityRead(http.HandlerFunc(r.handler.GetIdentity), "guest.identity.read"))
	mux.Handle("PUT "+base, r.identityManage(http.HandlerFunc(r.handler.SaveIdentity), "guest.identity.manage"))
	mux.Handle("DELETE "+base, r.identityManage(http.HandlerFunc(r.handler.DeleteIdentity), "guest.identity.manage"))
	mux.Handle("PUT "+base+"/document", r.identityManage(http.HandlerFunc(r.handler.UploadIdentityDocument), "guest.identity.document.modify"))
	mux.Handle("GET "+base+"/document", r.identityRead(http.HandlerFunc(r.handler.GetIdentityDocument), "guest.identity.document.read"))
	mux.Handle("GET "+base+"/export", r.identityExport(http.HandlerFunc(r.handler.ExportIdentity), "guest.identity.export"))
	mux.Handle(
		"GET "+guestPropertyRoutePrefix+"/{propertyID}/guest-identity-retention-report",
		r.identityExport(http.HandlerFunc(r.handler.GetIdentityRetentionReport), "guest.identity.retention_report"),
	)
}

// -------------------------------------------------------------------------
// Staff Guest Directory
// -------------------------------------------------------------------------

func (r *Routes) registerDirectoryRoutes(
	mux *http.ServeMux,
) {
	base :=
		guestPropertyRoutePrefix +
			"/{propertyID}/guests"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.List,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{guestID}",
		r.read(
			http.HandlerFunc(
				r.handler.Get,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation / profile modification
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.Create,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{guestID}",
		r.manage(
			http.HandlerFunc(
				r.handler.Update,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Contact matching
	// ---------------------------------------------------------------------

	// Matching is treated as an operational action rather than a basic
	// directory read because it can be used while deciding which persistent
	// guest identity should be associated with another workflow.
	mux.Handle(
		"POST "+base+"/match",
		r.manage(
			http.HandlerFunc(
				r.handler.MatchByContact,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{guestID}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.Deactivate,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{guestID}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.Reactivate,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{guestID}",
		r.manage(
			http.HandlerFunc(
				r.handler.Delete,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Guest-Safe Profile
// -------------------------------------------------------------------------

func (r *Routes) registerProfileRoutes(
	mux *http.ServeMux,
) {
	base :=
		guestPropertyRoutePrefix +
			"/{propertyID}/guests/{guestID}"

	mux.Handle(
		"GET "+base+"/profile",
		r.profile(
			http.HandlerFunc(
				r.handler.GetProfile,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Middleware
// -------------------------------------------------------------------------

func (r *Routes) read(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.readMiddleware...,
	).Then(handler)
}

func (r *Routes) manage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.manageMiddleware...,
	).Then(handler)
}

func (r *Routes) profile(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.profileMiddleware...,
	).Then(handler)
}

func (r *Routes) identityRead(handler http.Handler, action string) http.Handler {
	middleware := append([]httpserver.Middleware{r.handler.identityDeniedAudit(action)}, r.identityReadMiddleware...)
	return httpserver.NewChain(
		middleware...,
	).Then(handler)
}

func (r *Routes) identityManage(handler http.Handler, action string) http.Handler {
	middleware := append([]httpserver.Middleware{r.handler.identityDeniedAudit(action)}, r.identityManageMiddleware...)
	return httpserver.NewChain(
		middleware...,
	).Then(handler)
}

func (r *Routes) identityExport(handler http.Handler, action string) http.Handler {
	middleware := append([]httpserver.Middleware{r.handler.identityDeniedAudit(action)}, r.identityExportMiddleware...)
	return httpserver.NewChain(
		middleware...,
	).Then(handler)
}

func cloneGuestMiddleware(
	middleware []httpserver.Middleware,
) []httpserver.Middleware {
	if len(middleware) == 0 {
		return nil
	}

	result := make(
		[]httpserver.Middleware,
		len(middleware),
	)

	copy(
		result,
		middleware,
	)

	return result
}
