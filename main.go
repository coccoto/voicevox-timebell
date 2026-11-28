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
	SERVER_PORT      = ":8080"
	VOICEVOX_API_URL = "http://voicevox-engine:50021"
	STORAGE_PATH     = "/app/storage"
	CONFIG_FILENAME  = "config.json"
	VOICE_FILENAME   = "voice.wav"
)

//go:embed web
var webFS embed.FS

func main() {
	if err := setupRoutes(); err != nil {
		fmt.Println("Failed to setup routes:", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go runScheduler(ctx)
	listen(ctx)
}

func setupRoutes() error {
	webRoot, err := fs.Sub(webFS, "web")
	if err != nil {
		return fmt.Errorf("failed to load web files: %w", err)
	}

	http.Handle("/", http.FileServerFS(webRoot))
	http.HandleFunc("/api/test-play", testPlayHandler)
	http.HandleFunc("/api/config-register", configRegisterHandler)
	http.HandleFunc("/api/config-read", configReadHandler)
	// VoiceVox API
	http.HandleFunc("/api/speakers", voicevoxSpeakersHandler)
	return nil
}

func listen(ctx context.Context) {
	server := &http.Server{Addr: SERVER_PORT}

	go func() {
		fmt.Println("Server listening on port", SERVER_PORT)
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
