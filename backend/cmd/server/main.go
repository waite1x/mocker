package main

import (
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"github.com/waite1x/mocker/internal/mockapi"
)

func main() {
	_ = godotenv.Load("../.env.local", "../.env", ".env.local", ".env")
	config := mockapi.LoadConfig()
	store, err := mockapi.OpenStore(config.DatabasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer store.Close()

	address := net.JoinHostPort(config.Hostname, config.Port)
	log.Printf("Mock API Studio listening on %s (mock prefix %s, database %s)", address, config.MockPrefix, config.DatabasePath)
	if err := mockapi.NewRouter(config, store).Run(address); err != nil {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}
