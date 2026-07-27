package main

import (
	"fmt"
	"log"

	"github.com/abarintuma/go_crud-mongo/internal/config"
	"github.com/abarintuma/go_crud-mongo/internal/db"
	"github.com/abarintuma/go_crud-mongo/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("!XX.. Failed to configure., check config file!! XXX")
	}

	client, database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("!XX Error connecting to DB: %v !! XXX", err)
	}

	defer func() {
		if err := db.Disconnect(client); err != nil {
			log.Printf("!XX Failed to disconnect from MongoDB: %v! XXX", err)
		}
	}()

	router := server.NewRouter(database)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)

	if err := router.Run(addr); err != nil {
		log.Fatalf("!XX.. Server error!! XXX")
	}
}
