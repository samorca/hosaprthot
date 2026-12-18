package properties

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutesIncludesPropertyConfigurationEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	routes := &Routes{handler: &Handler{}}
	routes.RegisterRoutes(mux)

	for _, method := range []string{http.MethodGet, http.MethodPut} {
		request := httptest.NewRequest(
			method,
			"/api/v1/properties/0123456789abcdef0123456789abcdef/configuration",
			nil,
		)
		_, pattern := mux.Handler(request)
		if pattern == "" {
			t.Fatalf("no registered route matches %s %s", method, request.URL.Path)
		}
	}
}
