package staffprofiles

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const staffDirectoryRoutePrefix = "/api/v1/organizations/{organizationID}/staff"

type Routes struct {
	handler             *Handler
	readMiddleware      []httpserver.Middleware
	manageMiddleware    []httpserver.Middleware
	sensitiveMiddleware []httpserver.Middleware
}

type RoutesConfig struct {
	Handler             *Handler
	ReadMiddleware      []httpserver.Middleware
	ManageMiddleware    []httpserver.Middleware
	SensitiveMiddleware []httpserver.Middleware
}

func NewRoutes(cfg RoutesConfig) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New("staff profile handler is required")
	}
	return &Routes{
		handler:             cfg.Handler,
		readMiddleware:      cloneStaffMiddleware(cfg.ReadMiddleware),
		manageMiddleware:    cloneStaffMiddleware(cfg.ManageMiddleware),
		sensitiveMiddleware: cloneStaffMiddleware(cfg.SensitiveMiddleware),
	}, nil
}

func (r *Routes) RegisterRoutes(mux *http.ServeMux) {
	if r == nil || r.handler == nil || mux == nil {
		return
	}
	mux.Handle("GET "+staffDirectoryRoutePrefix, r.read(http.HandlerFunc(r.handler.ListDirectory)))
	base := staffDirectoryRoutePrefix + "/{userID}"
	mux.Handle("GET "+base+"/profile", r.read(http.HandlerFunc(r.handler.GetProfile)))
	mux.Handle("GET "+base+"/activity", r.read(http.HandlerFunc(r.handler.ListActivity)))
	mux.Handle("PUT "+base+"/profile", r.manage(http.HandlerFunc(r.handler.SaveProfile)))
	mux.Handle("GET "+base+"/sensitive-profile", r.sensitive(http.HandlerFunc(r.handler.GetSensitive)))
	mux.Handle("PUT "+base+"/sensitive-profile", r.manage(http.HandlerFunc(r.handler.SaveSensitive)))
	mux.Handle("GET "+base+"/photo", r.read(http.HandlerFunc(r.handler.GetPhoto)))
	mux.Handle("PUT "+base+"/photo", r.manage(http.HandlerFunc(r.handler.UploadPhoto)))
	mux.Handle("DELETE "+base+"/photo", r.manage(http.HandlerFunc(r.handler.DeletePhoto)))
	mux.Handle("GET "+base+"/documents", r.sensitive(http.HandlerFunc(r.handler.ListDocuments)))
	mux.Handle("POST "+base+"/documents", r.manage(http.HandlerFunc(r.handler.UploadDocument)))
	mux.Handle("GET "+base+"/documents/{documentID}", r.sensitive(http.HandlerFunc(r.handler.DownloadDocument)))
	mux.Handle("DELETE "+base+"/documents/{documentID}", r.manage(http.HandlerFunc(r.handler.DeleteDocument)))
}

func (r *Routes) read(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.readMiddleware...).Then(handler)
}

func (r *Routes) manage(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.manageMiddleware...).Then(handler)
}

func (r *Routes) sensitive(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.sensitiveMiddleware...).Then(handler)
}

func cloneStaffMiddleware(middleware []httpserver.Middleware) []httpserver.Middleware {
	if len(middleware) == 0 {
		return nil
	}
	return append([]httpserver.Middleware(nil), middleware...)
}
