package main

import (
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/joho/godotenv"
	"github.com/waite1x/mocker/internal/mockapi"
)

func main() {
	_ = godotenv.Load("../.env.local", "../.env", ".env.local", ".env")
	if logFile := configureBackgroundLogging(); logFile != nil {
		defer logFile.Close()
	}
	config := mockapi.LoadConfig()
	store, err := mockapi.OpenStore(config.DatabasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer store.Close()

	address := net.JoinHostPort(config.Hostname, config.Port)
	log.Printf("Mock API Studio listening on %s (mock prefix %s, database %s)", address, config.MockPrefix, config.DatabasePath)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("listen on %s: %v", address, err)
	}

	server := &http.Server{Handler: mockapi.NewRouter(config, store)}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	if shouldOpenBrowser() {
		if err := openBrowser(managementURL(config)); err != nil {
			log.Printf("continuing without opening a browser: %v", err)
		}
	}

	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}

func managementURL(config mockapi.Config) string {
	host := config.Hostname
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	basePath := strings.Trim(config.BasePath, "/")
	if basePath != "" {
		basePath = "/" + basePath
	}
	return (&url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(host, config.Port),
		Path:   basePath + "/",
	}).String()
}

func configureBackgroundLogging() *os.File {
	if runtime.GOOS != "windows" {
		return nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	logDir := filepath.Join(configDir, "MockAPIStudio")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, "server.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	log.SetOutput(logFile)
	return logFile
}
