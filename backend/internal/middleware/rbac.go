package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

const (
	RoleHeaderKey = "X-Role"
	RoleAdmin     = "admin"
	RolePhysician = "physician"
	RolePatient   = "patient"
)

func RBACMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow access to Swagger UI and documentation without authentication
		if strings.HasPrefix(r.URL.Path, "/swagger/") {
			next.ServeHTTP(w, r)
			return
		}

		role := r.Header.Get(RoleHeaderKey)

		if role == "" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "Role header is required"})
			return
		}

		if role != RoleAdmin && role != RolePhysician && role != RolePatient {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid role"})
			return
		}

		// Store role in context for handlers
		ctx := r.Context()
		ctx = context.WithValue(ctx, "role", role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
