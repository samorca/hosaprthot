package organizations

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutesIncludesBrandEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	routes := &Routes{handler: &Handler{}}
	routes.RegisterRoutes(mux)

	for _, test := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/api/v1/organizations/org/brands"},
		{method: http.MethodPost, path: "/api/v1/organizations/org/brands"},
		{method: http.MethodPut, path: "/api/v1/organizations/org/brands/brand"},
		{method: http.MethodPost, path: "/api/v1/organizations/org/brands/brand/properties"},
		{method: http.MethodGet, path: "/api/v1/organizations/org/brands/brand/reports/operational"},
		{method: http.MethodGet, path: "/api/v1/organizations/org/brands/brand/reports/financial"},
		{method: http.MethodGet, path: "/api/v1/organizations/org/reports/operational"},
		{method: http.MethodPost, path: "/api/v1/organizations/org/properties/property/members"},
		{method: http.MethodPut, path: "/api/v1/organizations/org/properties/property/members/user"},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			_, pattern := mux.Handler(request)
			if pattern == "" {
				t.Fatalf("no registered route matches %s %s", test.method, test.path)
			}
		})
	}
}
