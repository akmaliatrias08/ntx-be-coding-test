package middleware

import (
	"context"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ntx/be-test/response"
	"github.com/redis/go-redis/v9"
)

type contextKey string

const (
	ctxUserID contextKey = "userID"
	ctxRole   contextKey = "role"
)

func JWT(secret string, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// TODO: implement
			response.Error(w, http.StatusNotImplemented, "not implemented")
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// TODO: implement
			response.Error(w, http.StatusNotImplemented, "not implemented")
		})
	}
}

// DO NOT MODIFY — context helpers are final; use them inside JWT and RequireRole.
func UserIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxUserID).(string)
	return v
}

// DO NOT MODIFY
func RoleFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxRole).(string)
	return v
}

// DO NOT MODIFY
func SetUserCtx(ctx context.Context, userID, role string) context.Context {
	ctx = context.WithValue(ctx, ctxUserID, userID)
	ctx = context.WithValue(ctx, ctxRole, role)
	return ctx
}

// ParseToken validates a signed JWT and extracts userID and role from its claims.
// Implement this — it is called by the JWT middleware above.
func ParseToken(tokenStr, secret string) (userID, role string, err error) {
	// TODO: implement
	return "", "", jwt.ErrTokenInvalidClaims
}
