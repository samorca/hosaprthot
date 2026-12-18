package httpserver

import (
	"net/http"
)

// Middleware represents an HTTP middleware.
//
// A middleware receives one handler and returns another handler that wraps it.
//
// Example:
//
//	func RequestID(next http.Handler) http.Handler {
//	    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//	        // Do work before request.
//
//	        next.ServeHTTP(w, r)
//
//	        // Optionally do work after request.
//	    })
//	}
type Middleware func(http.Handler) http.Handler

// Chain represents an ordered collection of middleware.
//
// Middleware is executed in the order it is supplied.
//
// Given:
//
//	NewChain(A, B, C).Then(handler)
//
// the effective request flow is:
//
//	A -> B -> C -> handler
//
// and the return flow is:
//
//	handler -> C -> B -> A
//
// This ordering is important. Recovery and request identification should
// normally wrap middleware that may fail or produce logs.
type Chain struct {
	middleware []Middleware
}

// NewChain creates a middleware chain.
//
// Nil middleware entries are ignored. This makes optional middleware safe to
// construct conditionally during application bootstrap.
func NewChain(middleware ...Middleware) Chain {
	filtered := make([]Middleware, 0, len(middleware))

	for _, mw := range middleware {
		if mw == nil {
			continue
		}

		filtered = append(filtered, mw)
	}

	return Chain{
		middleware: filtered,
	}
}

// Then applies the middleware chain to a final HTTP handler.
//
// Middleware must be wrapped in reverse order so that request execution occurs
// in the order supplied to NewChain.
func (c Chain) Then(handler http.Handler) http.Handler {
	if handler == nil {
		handler = http.NotFoundHandler()
	}

	for i := len(c.middleware) - 1; i >= 0; i-- {
		handler = c.middleware[i](handler)
	}

	return handler
}

// ThenFunc applies the middleware chain to an http.HandlerFunc.
func (c Chain) ThenFunc(
	handler http.HandlerFunc,
) http.Handler {
	if handler == nil {
		return c.Then(nil)
	}

	return c.Then(handler)
}

// Append returns a new Chain with additional middleware appended.
//
// The original chain is not modified.
func (c Chain) Append(
	middleware ...Middleware,
) Chain {
	result := make(
		[]Middleware,
		0,
		len(c.middleware)+len(middleware),
	)

	result = append(result, c.middleware...)

	for _, mw := range middleware {
		if mw == nil {
			continue
		}

		result = append(result, mw)
	}

	return Chain{
		middleware: result,
	}
}

// Prepend returns a new Chain with middleware inserted before the existing
// chain.
//
// The original chain is not modified.
func (c Chain) Prepend(
	middleware ...Middleware,
) Chain {
	result := make(
		[]Middleware,
		0,
		len(c.middleware)+len(middleware),
	)

	for _, mw := range middleware {
		if mw == nil {
			continue
		}

		result = append(result, mw)
	}

	result = append(result, c.middleware...)

	return Chain{
		middleware: result,
	}
}

// Len returns the number of middleware functions in the chain.
func (c Chain) Len() int {
	return len(c.middleware)
}

// MiddlewareFunc converts a middleware-style function into the Middleware
// type.
//
// It is primarily useful when middleware is produced dynamically.
func MiddlewareFunc(
	fn func(http.Handler) http.Handler,
) Middleware {
	if fn == nil {
		return nil
	}

	return Middleware(fn)
}

// Apply applies middleware directly without explicitly constructing a Chain.
//
// Example:
//
//	handler := Apply(
//	    router.Handler(),
//	    Recovery(logger),
//	    RequestID(logger),
//	    AccessLog(logger),
//	)
func Apply(
	handler http.Handler,
	middleware ...Middleware,
) http.Handler {
	return NewChain(middleware...).Then(handler)
}
