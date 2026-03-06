package middleware

import (
	"context"
	"net/http"
	"strings"

	"fuel-erp/internal/response"
)

type contextKey string

const (
	TenantKey contextKey = "tenant"
)

// TenantFromHeader extracts the tenant slug from the X-Tenant header and
// stores it in the request context. All downstream handlers retrieve the
// tenant with TenantFromCtx.
//
// The header value must be a valid slug (lowercase letters, digits, hyphens).
// Requests without the header are rejected with 400.
func TenantFromHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimSpace(r.Header.Get("X-Tenant"))
		if slug == "" {
			response.Error(w, http.StatusBadRequest, "missing X-Tenant header")
			return
		}
		if !isValidSlug(slug) {
			response.Error(w, http.StatusBadRequest, "invalid tenant slug")
			return
		}
		ctx := context.WithValue(r.Context(), TenantKey, slug)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// TenantFromCtx returns the tenant slug stored in the context.
// Returns an empty string if not set (should not happen after TenantFromHeader).
func TenantFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(TenantKey).(string)
	return v
}

// isValidSlug allows lowercase letters, digits, and hyphens, min length 2.
func isValidSlug(s string) bool {
	if len(s) < 2 {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return false
		}
	}
	return true
}
