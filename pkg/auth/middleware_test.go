package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testUsers map[int]string

func (users testUsers) GetAccessRole(id int) (string, error) {
	role, ok := users[id]
	if !ok {
		return "", sql.ErrNoRows
	}
	return role, nil
}

func TestAccessUsesCurrentAccountAndRole(t *testing.T) {
	t.Setenv("SESSION_KEY", strings.Repeat("test-key-", 8))
	if err := InitStore(); err != nil {
		t.Fatal(err)
	}
	login := httptest.NewRecorder()
	if err := SetUserID(login, httptest.NewRequest("GET", "/", nil), 2); err != nil {
		t.Fatal(err)
	}
	cookie := login.Result().Cookies()[0]
	users := testUsers{2: "user"}
	handler := RequireAuth(users, RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
	check := func(want int, withCookie bool) {
		t.Helper()
		r := httptest.NewRequest("GET", "/admin", nil)
		if withCookie {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
	}
	check(http.StatusUnauthorized, false)
	check(http.StatusForbidden, true)
	users[2] = "admin"
	check(http.StatusNoContent, true)
	users[2] = "user"
	check(http.StatusForbidden, true)
	delete(users, 2)
	check(http.StatusUnauthorized, true)
}

func TestLogoutExpiresCookie(t *testing.T) {
	t.Setenv("SESSION_KEY", strings.Repeat("test-key-", 8))
	if err := InitStore(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/exit", nil)
	w := httptest.NewRecorder()
	if err := ClearSessions(w, r); err != nil {
		t.Fatal(err)
	}
	if cookie := w.Result().Cookies()[0]; cookie.MaxAge >= 0 || !cookie.HttpOnly {
		t.Fatal("logout must expire the HttpOnly session cookie")
	}
}
