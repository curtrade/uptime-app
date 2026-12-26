package main

import (
	"log"
	"net/http"
	"time"
	"uptime-app/backend/internal/auth"
	"uptime-app/backend/internal/config"
	"uptime-app/backend/internal/database"
)

func main() {
	c, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(c.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: c.Address, Handler: auth.NewHandler(&auth.Service{DB: db, Config: c}, c), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("listening on %s", c.Address)
	log.Fatal(server.ListenAndServe())
}
