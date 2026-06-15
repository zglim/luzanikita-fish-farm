package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/astaxie/beego"
)

// statusFor issues a GET against the in-process beego handler and returns the
// HTTP status code. beego init (DB-less) and the route registration are handled
// by the package init() in default_test.go.
func statusFor(target string) int {
	r, _ := http.NewRequest("GET", target, nil)
	w := httptest.NewRecorder()
	beego.BeeApp.Handlers.ServeHTTP(w, r)
	return w.Code
}

// TestListParamsReturn400 verifies that invalid list parameters fail fast with a
// readable HTTP 400 across the resource list endpoints, instead of panicking
// (which previously could happen on an unknown `fields` reaching reflection) or
// being silently returned with HTTP 200. Each of these requests is rejected by
// up-front validation before any database access, so no DB is required.
func TestListParamsReturn400(t *testing.T) {
	cases := []struct {
		name   string
		target string
	}{
		// unknown projection field used to panic in reflection; must be 400.
		{"unknown fields (users)", "/v1/users?fields=NoSuchField"},
		{"unknown fields (farms)", "/v1/farms?fields=bogus"},
		{"unknown fields (products)", "/v1/products?fields=nope"},
		// unknown / malformed sort parameters must be 400, not 500.
		{"unknown sortby", "/v1/users?sortby=NoSuchField"},
		{"invalid order value", "/v1/users?sortby=Email&order=sideways"},
		{"order without sortby", "/v1/products?order=asc"},
		// unknown filter field must be 400.
		{"unknown query field", "/v1/users?query=NoSuchField:1"},
		// malformed query key/value pair must be 400.
		{"malformed query pair", "/v1/users?query=missingcolon"},
	}
	for _, c := range cases {
		if code := statusFor(c.target); code != http.StatusBadRequest {
			t.Errorf("%s: GET %s = %d, want 400", c.name, c.target, code)
		}
	}
}
