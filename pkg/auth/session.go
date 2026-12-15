package auth

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/sessions"
)

var Store *sessions.CookieStore

const sessionName = "notes-session"
const userIDKey = "user_id"

func InitStore() error {
	key := os.Getenv("SESSION_KEY")
	if len(key) < 32 {
		return fmt.Errorf("SESSION_KEY must contain at least 32 characters")
	}
	Store = sessions.NewCookieStore([]byte(key))
	Store.Options = &sessions.Options{
		Path: "/", MaxAge: 60 * 60 * 24,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: os.Getenv("SESSION_SECURE") == "true",
	}
	return nil
}

func SetUserID(w http.ResponseWriter, r *http.Request, userID int) error {
	session, _ := Store.Get(r, sessionName)
	session.Values[userIDKey] = userID
	return session.Save(r, w)
}

func GetUserId(r *http.Request) (int, bool) {
	session, err := Store.Get(r, sessionName)
	if err != nil {
		return 0, false
	}
	id, ok := session.Values[userIDKey].(int)
	return id, ok && id > 0
}

func ClearSessions(w http.ResponseWriter, r *http.Request) error {
	session, _ := Store.Get(r, sessionName)
	session.Values = make(map[interface{}]interface{})
	session.Options.MaxAge = -1
	return session.Save(r, w)
}
