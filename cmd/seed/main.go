package main

import (
	"errors"
	"flag"
	"log"
	"messenger_v2/internal/database"
	"os"
	"strings"
)

func main() {
	initSchema := flag.Bool("init", false, "create lab tables if the database is empty")
	flag.Parse()
	name := os.Getenv("DB_NAME")
	if name != "" && name != "messanger_lab4_part2" {
		log.Fatal("seed is allowed only for messanger_lab4_part2")
	}
	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *initSchema {
		var tables int
		if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE()").Scan(&tables); err != nil {
			log.Fatal(err)
		}
		if tables == 0 {
			schema, err := os.ReadFile("db/lab4/01_schema.sql")
			if err != nil {
				log.Fatal(err)
			}
			for _, statement := range strings.Split(string(schema), ";") {
				if strings.TrimSpace(statement) != "" {
					if _, err := db.Exec(statement); err != nil {
						log.Fatal(err)
					}
				}
			}
		}
	}
	if err := database.CheckSchema(db); err != nil {
		log.Fatal(err)
	}
	script, err := os.ReadFile("db/lab4/02_demo.sql")
	if err != nil {
		log.Fatal(err)
	}
	if err := database.SeedDemo(db, string(script), os.Getenv("LAB_ADMIN_PASSWORD"), os.Getenv("LAB_USER_PASSWORD")); err != nil {
		if errors.Is(err, database.ErrNotEmpty) {
			log.Println("Lab database already contains data; no accounts or passwords were changed.")
			return
		}
		log.Fatal(err)
	}
	log.Println("Demo accounts created: admin@example.test, alex@example.test, boris@example.test, vera@example.test")
}
