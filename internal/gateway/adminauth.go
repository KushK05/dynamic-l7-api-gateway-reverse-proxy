package gateway

// adminauth.go guards the admin plane (dashboard, config, faults, load generator)
// with HTTP Basic Auth so the admin port can be published for a public demo
// instead of being reachable only through an SSH tunnel. Browsers prompt once
// and then resend the credentials automatically for the dashboard's fetch and
// EventSource calls, so the embedded UI needs no changes.

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
)

// requireBasicAuth wraps next so every request must carry the given credentials.
// An empty password disables the check, which keeps the loopback-only default
// (SSH tunnel) working exactly as before. /healthz stays open so container and
// load-balancer probes do not need credentials.
func requireBasicAuth(user, password string, next http.Handler) http.Handler {
	if password == "" {
		return next
	}
	// Hashing both sides first gives equal-length inputs, so the constant-time
	// comparison does not leak the expected length through timing.
	wantUser, wantPass := sha256.Sum256([]byte(user)), sha256.Sum256([]byte(password))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		u, p, ok := r.BasicAuth()
		gotUser, gotPass := sha256.Sum256([]byte(u)), sha256.Sum256([]byte(p))
		userOK := subtle.ConstantTimeCompare(gotUser[:], wantUser[:]) == 1
		passOK := subtle.ConstantTimeCompare(gotPass[:], wantPass[:]) == 1
		if !ok || !userOK || !passOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="gateway-admin", charset="UTF-8"`)
			jsonResponse(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
