package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/qxblvde/Pricera/internal/adapters/auth"
)

type authContextKey struct{}

func authenticated(a *auth.Auth, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := a.Parse(r.Header.Get("Authorization"))
		if token == nil {
			writeError(w, 401, "invalid bearer token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authContextKey{}, token.Claims)))
	})
}

func HasWriteAccess(ctx context.Context) bool {
	claims, ok := ctx.Value(authContextKey{}).(jwt.MapClaims)
	if !ok {
		return false
	}
	for _, key := range []string{"role", "scope", "roles"} {
		switch value := claims[key].(type) {
		case string:
			for _, item := range strings.Fields(value) {
				if item == "admin" || item == "pricing.write" || item == "pricera.write" {
					return true
				}
			}
		case []any:
			for _, item := range value {
				if role, ok := item.(string); ok && (role == "admin" || role == "pricing.write" || role == "pricera.write") {
					return true
				}
			}
		}
	}
	return false
}
