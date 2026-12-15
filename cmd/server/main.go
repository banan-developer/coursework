package main

import (
	"log"
	"messenger_v2/internal/database"
	"messenger_v2/pkg/auth"
	"net/http"
	"os"
)

func main() {
	if err := auth.InitStore(); err != nil {
		log.Fatal(err)
	}
	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := database.CheckSchema(db); err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8020"
	}
	log.Printf("Messenger is listening on %s (login: /login)", addr)
	log.Fatal(http.ListenAndServe(addr, newHandler(db)))
}
