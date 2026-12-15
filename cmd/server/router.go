package main

import (
	"database/sql"
	"messenger_v2/internal/repository"
	"messenger_v2/internal/service"
	"messenger_v2/internal/transport"
	"messenger_v2/internal/transport/websocket"
	"messenger_v2/pkg/auth"
	"net/http"
)

func newHandler(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	hub := websocket.NewHub()
	userRepo := repository.NewUserRepository(db)
	userHandler := transport.NewUserHandler(service.NewUserService(userRepo))
	authHandler := transport.NewAuthHandler(service.NewAuthService(userRepo), hub)
	wallHandler := transport.NewWallHandler(service.NewWallService(repository.NewWallRepo(db)))
	friendHandler := transport.NewFriendHandler(service.NewFrinedService(repository.NewFriendRepo(db)))
	messageService := service.NewMessageService(repository.NewMessageRepo(db))
	messageHandler := transport.NewMessageHandler(messageService, hub)
	groupHandler := transport.NewGroupHandler(repository.NewChatRepo(db))
	wsHandler := transport.NewWebSocketHandler(messageService, hub)
	adminHandler := transport.NewAdminHandler(service.NewAdminService(repository.NewAdminRepository(db)), hub)

	protected := func(path string, handler http.HandlerFunc) {
		mux.Handle(path, auth.RequireAuth(userRepo, handler))
	}
	protected("/api/profile", userHandler.Profile)
	protected("/api/profile/avatar", userHandler.UploadAvatarUser)
	protected("/api/post", wallHandler.Post)
	protected("/api/friend", friendHandler.Friends)
	protected("/api/incomingrequest", friendHandler.GetIncomigRequest)
	protected("/api/outgoingrequest", friendHandler.OutgoingRequests)
	protected("/api/messages", messageHandler.Messages)
	protected("/api/messages/file", messageHandler.SendMessageWithFile)
	protected("/api/groups", groupHandler.Groups)
	protected("/ws", wsHandler.HandleWS)
	adminOnly := func(path string, handler http.HandlerFunc) {
		mux.Handle(path, auth.RequireAuth(userRepo, auth.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			handler(w, r)
		}))))
	}
	adminOnly("/api/admin/users", adminHandler.Users)
	adminOnly("/api/admin/posts", adminHandler.Posts)
	adminOnly("/api/admin/messages", adminHandler.Messages)
	adminOnly("/api/admin/report", adminHandler.Report)
	adminOnly("/admin", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", 405)
			return
		}
		http.ServeFile(w, r, "./web/html/admin.html")
	})

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))
	mux.Handle("/static/uploads/", http.StripPrefix("/static/uploads/", http.FileServer(http.Dir(transport.UploadRoot()))))
	mux.Handle("/js/", http.StripPrefix("/js/", http.FileServer(http.Dir("./web/js"))))
	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/registration", authHandler.Registration)
	mux.HandleFunc("/exit", authHandler.Logout)
	for path, file := range map[string]string{
		"/profile": "profile.html", "/friend": "friend.html", "/chat": "chat.html",
		"/friends": "friends.html", "/messages": "messages.html",
	} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if _, ok := auth.GetUserId(r); !ok {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			http.ServeFile(w, r, "./web/html/"+file)
		})
	}
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self' ws: wss:; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		mux.ServeHTTP(w, r)
	})
}
