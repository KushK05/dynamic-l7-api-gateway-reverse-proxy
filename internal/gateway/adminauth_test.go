package gateway

// Tests for the admin-plane Basic Auth wrapper used when the dashboard is published.

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireBasicAuth(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	h := requireBasicAuth("admin", "s3cret", ok)
	cases := []struct {
		name, path, user, pass string
		setAuth                bool
		want                   int
	}{
		{"no credentials", "/dashboard", "", "", false, 401},
		{"wrong password", "/admin/v1/config", "admin", "nope", true, 401},
		{"wrong user", "/admin/v1/config", "root", "s3cret", true, 401},
		{"valid", "/admin/v1/config", "admin", "s3cret", true, 204},
		{"healthz open", "/healthz", "", "", false, 204},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		if c.setAuth {
			req.SetBasicAuth(c.user, c.pass)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != c.want {
			t.Fatalf("%s: code %d want %d", c.name, w.Code, c.want)
		}
		if c.want == 401 && w.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("%s: missing WWW-Authenticate challenge", c.name)
		}
	}
}

func TestRequireBasicAuthDisabledWithoutPassword(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	w := httptest.NewRecorder()
	requireBasicAuth("admin", "", ok).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if w.Code != 204 {
		t.Fatalf("code %d want 204", w.Code)
	}
}
