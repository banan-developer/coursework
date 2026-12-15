package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

type UserLookup interface {
	GetAccessRole(userID int) (string, error)
}

type roleKey struct{}

// Check the account and its current role on the server, not in the cookie or UI.
func RequireAuth(users UserLookup, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserId(r)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		role, err := users.GetAccessRole(userID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, "cannot check account", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), roleKey{}, role)))
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsAdmin(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func IsAdmin(r *http.Request) bool {
	return r.Context().Value(roleKey{}) == "admin"
}
