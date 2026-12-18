package properties

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	propertiesRoutePrefix          = "/api/v1/properties"
	publicPropertiesRoutePrefix    = "/api/v1/public/properties"
	publicOrganizationsRoutePrefix = "/api/v1/public/organizations"
)

// Routes registers property-domain HTTP endpoints.
//
// Middleware is injected rather than hard-coded so this package remains
// independent of the authentication and authorization implementations.
type Routes struct {
	handler *Handler

	publicMiddleware    []httpserver.Middleware
	directoryMiddleware []httpserver.Middleware
	createMiddleware    []httpserver.Middleware
	readMiddleware      []httpserver.Middleware
	manageMiddleware    []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by property
// routes.
type RoutesConfig struct {
	Handler *Handler

	// PublicMiddleware applies only to guest-facing property endpoints.
	//
	// This can later include public API throttling or abuse controls, but must
	// not require staff authentication.
	PublicMiddleware []httpserver.Middleware

	// DirectoryMiddleware protects the unfiltered property directory.
	DirectoryMiddleware []httpserver.Middleware

	// CreateMiddleware protects property creation outside an organization.
	CreateMiddleware []httpserver.Middleware

	// ReadMiddleware protects staff-facing property read operations.
	//
	// Expected future composition:
	//
	//	auth.Authentication(...)
	//	auth.RequirePermission(..., "property.read", ...)
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects property mutations, amenities, and image
	// metadata changes.
	//
	// Expected future composition:
	//
	//	auth.Authentication(...)
	//	auth.RequirePermission(..., "property.manage", ...)
	ManageMiddleware []httpserver.Middleware
}

// NewRoutes creates the property route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"properties handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		publicMiddleware: cloneRouteMiddleware(
			cfg.PublicMiddleware,
		),
		directoryMiddleware: cloneRouteMiddleware(
			cfg.DirectoryMiddleware,
		),
		createMiddleware: cloneRouteMiddleware(
			cfg.CreateMiddleware,
		),

		readMiddleware: cloneRouteMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneRouteMiddleware(
			cfg.ManageMiddleware,
		),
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

	r.registerPublicRoutes(mux)
	r.registerPropertyRoutes(mux)
	r.registerAmenityRoutes(mux)
	r.registerImageRoutes(mux)
}

func (r *Routes) registerPublicRoutes(
	mux *http.ServeMux,
) {
	mux.Handle(
		"GET "+publicPropertiesRoutePrefix+"/{slug}",
		r.public(
			http.HandlerFunc(
				r.handler.PublicGetBySlug,
			),
		),
	)
	mux.Handle(
		"GET "+publicOrganizationsRoutePrefix+"/{organizationSlug}/properties",
		r.public(
			http.HandlerFunc(
				r.handler.PublicListByOrganization,
			),
		),
	)
}

func (r *Routes) registerPropertyRoutes(
	mux *http.ServeMux,
) {
	// Property directory.
	mux.Handle(
		"GET "+propertiesRoutePrefix,
		r.directory(
			http.HandlerFunc(
				r.handler.List,
			),
		),
	)

	mux.Handle(
		"GET "+propertiesRoutePrefix+"/{id}",
		r.read(
			http.HandlerFunc(
				r.handler.Get,
			),
		),
	)

	mux.Handle(
		"GET "+propertiesRoutePrefix+"/{id}/configuration",
		r.read(
			http.HandlerFunc(
				r.handler.GetConfiguration,
			),
		),
	)

	mux.Handle(
		"PUT "+propertiesRoutePrefix+"/{id}/configuration",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateConfiguration,
			),
		),
	)

	// Property creation and general configuration.
	mux.Handle(
		"POST "+propertiesRoutePrefix,
		r.create(
			http.HandlerFunc(
				r.handler.Create,
			),
		),
	)

	mux.Handle(
		"PUT "+propertiesRoutePrefix+"/{id}",
		r.manage(
			http.HandlerFunc(
				r.handler.Update,
			),
		),
	)

	// Operational lifecycle.
	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/activate",
		r.manage(
			http.HandlerFunc(
				r.handler.Activate,
			),
		),
	)

	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/set-inactive",
		r.manage(
			http.HandlerFunc(
				r.handler.SetInactive,
			),
		),
	)

	// Public visibility.
	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/publish",
		r.manage(
			http.HandlerFunc(
				r.handler.Publish,
			),
		),
	)

	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/unpublish",
		r.manage(
			http.HandlerFunc(
				r.handler.Unpublish,
			),
		),
	)

	// Administrative lifecycle.
	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.Deactivate,
			),
		),
	)

	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.Reactivate,
			),
		),
	)

	mux.Handle(
		"DELETE "+propertiesRoutePrefix+"/{id}",
		r.manage(
			http.HandlerFunc(
				r.handler.Delete,
			),
		),
	)
}

func (r *Routes) registerAmenityRoutes(
	mux *http.ServeMux,
) {
	// Staff amenity directory.
	mux.Handle(
		"GET "+propertiesRoutePrefix+"/{id}/amenities",
		r.read(
			http.HandlerFunc(
				r.handler.ListAmenities,
			),
		),
	)

	// Amenity management.
	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/amenities",
		r.manage(
			http.HandlerFunc(
				r.handler.CreateAmenity,
			),
		),
	)

	mux.Handle(
		"PUT "+propertiesRoutePrefix+"/{id}/amenities/{amenityID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateAmenity,
			),
		),
	)

	mux.Handle(
		"DELETE "+propertiesRoutePrefix+"/{id}/amenities/{amenityID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteAmenity,
			),
		),
	)
}

func (r *Routes) registerImageRoutes(
	mux *http.ServeMux,
) {
	// Staff image directory.
	mux.Handle(
		"GET "+propertiesRoutePrefix+"/{id}/images",
		r.read(
			http.HandlerFunc(
				r.handler.ListImages,
			),
		),
	)

	// Image metadata management.
	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/images",
		r.manage(
			http.HandlerFunc(
				r.handler.CreateImage,
			),
		),
	)

	mux.Handle(
		"PUT "+propertiesRoutePrefix+"/{id}/images/{imageID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateImage,
			),
		),
	)

	mux.Handle(
		"POST "+propertiesRoutePrefix+"/{id}/images/{imageID}/cover",
		r.manage(
			http.HandlerFunc(
				r.handler.SetCoverImage,
			),
		),
	)

	mux.Handle(
		"DELETE "+propertiesRoutePrefix+"/{id}/images/{imageID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteImage,
			),
		),
	)
}

func (r *Routes) public(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.publicMiddleware...,
	).Then(handler)
}

func (r *Routes) read(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.readMiddleware...,
	).Then(handler)
}

func (r *Routes) directory(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.directoryMiddleware...,
	).Then(handler)
}

func (r *Routes) create(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.createMiddleware...,
	).Then(handler)
}

func (r *Routes) manage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.manageMiddleware...,
	).Then(handler)
}

func cloneRouteMiddleware(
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
