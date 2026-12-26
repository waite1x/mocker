package application

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/waite1x/mocker/internal/mockapi"
)

type Application struct {
	Config mockapi.Config
	Store  *mockapi.Store
	server *http.Server
	Done   <-chan error
}

func Start(frontend fs.FS) (*Application, error) {
	return start(frontend, false)
}

// StartDesktop starts the embedded desktop service on an available local port
// unless PORT was configured explicitly.
func StartDesktop(frontend fs.FS) (*Application, error) {
	return start(frontend, true)
}

func start(frontend fs.FS, desktop bool) (*Application, error) {
	_ = godotenv.Load("../.env.local", "../.env", ".env.local", ".env")
	config := mockapi.LoadConfig()
	if desktop && os.Getenv("PORT") == "" {
		config.Port = "0"
	}
	config.Frontend = frontend
	store, err := mockapi.OpenStore(config.DatabasePath)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(config.Hostname, config.Port))
	if err != nil {
		store.Close()
		return nil, err
	}
	_, config.Port, _ = net.SplitHostPort(listener.Addr().String())
	server := &http.Server{Handler: mockapi.NewRouter(config, store)}
	done := make(chan error, 1)
	go func() {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
	}()
	log.Printf("ReqMocker listening on %s (mock prefix %s, database %s)", listener.Addr(), config.MockPrefix, config.DatabasePath)
	return &Application{Config: config, Store: store, server: server, Done: done}, nil
}

func (app *Application) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := app.server.Shutdown(ctx)
	if err != nil {
		app.server.Close()
	}
	return errors.Join(err, app.Store.Close())
}
