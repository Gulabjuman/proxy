package middleware

import (
	"net/http"
	"strings"
)

// Simple Basic Auth
func BasicAuth(username, password string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != username || pass != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// Check if request is coming from Admin Panel
func IsAdminRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/admin")
}
