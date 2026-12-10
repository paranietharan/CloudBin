package main

import (
	"log"

	"cloudbin-shared/env"
	"cloudbin-shared/httpserver"
	"cloudbin-storage-node/internal/config"
	"cloudbin-storage-node/internal/server"
)

func main() {
	env.LoadFile(".env")
	env.LoadFile("../.env")

	cfg := config.Load()
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("storage node init failed: %v", err)
	}

	log.Printf("storage node %s listening on :%s", cfg.NodeID, cfg.Port)
	if err := httpserver.Run(srv); err != nil {
		log.Fatalf("storage-node stopped: %v", err)
	}
}
