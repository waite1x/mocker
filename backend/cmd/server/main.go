package main

import (
	"io/fs"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/mockapi"
	"github.com/waite1x/mocker/web"
)

func main() {
	configureTrayDefaults()
	if logFile := configureBackgroundLogging(); logFile != nil {
		defer logFile.Close()
	}
	frontend, err := fs.Sub(web.Files, "dist")
	if err != nil {
		log.Fatal(err)
	}
	app, err := application.Start(frontend)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if runTray(app) {
		return
	}

	if shouldOpenBrowser() {
		if err := openBrowser(managementURL(app.Config)); err != nil {
			log.Printf("continuing without opening a browser: %v", err)
		}
	}

	if err := <-app.Done; err != nil {
		log.Printf("server stopped: %v", err)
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
	logDir := filepath.Join(configDir, "ReqMocker")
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
