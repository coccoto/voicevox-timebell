package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"
)

const (
	serverAddr  = ":8080"
	voicevoxURL = "http://voicevox-engine:50021"
	configPath  = "/app/storage/config.json"
)

var audioDevice = os.Getenv("AUDIO_DEVICE")

//go:embed static
var staticFS embed.FS

func main() {
	if audioDevice == "" {
		fmt.Println("AUDIO_DEVICE is not set")
		os.Exit(1)
	}

	handler, err := newHandler()
	if err != nil {
		fmt.Println("Failed to create handler:", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go runScheduler(ctx)
	listen(ctx, handler)
}

func newHandler() (http.Handler, error) {
	staticRoot, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, fmt.Errorf("failed to load static files: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(staticRoot))
	mux.HandleFunc("GET /api/config", getConfigHandler)
	mux.HandleFunc("PUT /api/config", putConfigHandler)
	mux.HandleFunc("GET /api/speakers", speakersHandler)
	mux.HandleFunc("POST /api/test-play", testPlayHandler)
	return mux, nil
}

func listen(ctx context.Context, handler http.Handler) {
	server := &http.Server{Addr: serverAddr, Handler: handler}

	go func() {
		fmt.Println("Server listening on", serverAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("Failed to listen:", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	if err := server.Shutdown(context.Background()); err != nil {
		fmt.Println("Failed to shutdown:", err)
	}
}
