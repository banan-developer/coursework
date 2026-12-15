package transport

import (
	"fmt"
	"messenger_v2/internal/domain"
	"messenger_v2/internal/service"
	"messenger_v2/internal/transport/websocket"
	"messenger_v2/pkg/auth"
	"net/http"
)

type AuthHandler struct {
	authService *service.AuthService
	hub         *websocket.Hub
}

func NewAuthHandler(authService *service.AuthService, hub *websocket.Hub) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		hub:         hub,
	}
}

func (a *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "./web/html/login.html")
		return
	}

	if r.Method == http.MethodPost {
		login := r.FormValue("email")
		password := r.FormValue("password")
		UserID, err := a.authService.Login(login, password)

		if err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		if err := auth.SetUserID(w, r, UserID); err != nil {
			http.Error(w, "cannot create session", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (a *AuthHandler) Registration(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "./web/html/registration.html")
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	res := &domain.RegistrationRequest{
		Login:    r.FormValue("email"),
		Password: r.FormValue("password"),
		Name:     r.FormValue("name"),
		Sex:      r.FormValue("sex"),
		Group:    r.FormValue("group"),
	}

	err := a.authService.Registration(res)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Проверьте данные регистрации. Возможно, email уже занят.", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if userID, ok := auth.GetUserId(r); ok {
		h.hub.CloseUser(userID)
	}
	if err := auth.ClearSessions(w, r); err != nil {
		http.Error(w, "cannot clear session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
