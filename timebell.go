package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"
)

var ringMutex sync.Mutex

func testPlayHandler(writer http.ResponseWriter, request *http.Request) {
	fmt.Println("Processing testPlayHandler")

	config, err := readConfig()
	if err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to test play: %v", err))
		return
	}

	if err := ringTimebell(time.Now().Hour(), config.StyleID); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to test play: %v", err))
		return
	}
	sendSuccessResponse(writer, "Finished testPlayHandler")
}

func ringTimebellIfScheduled(hour int) error {
	config, err := readConfig()
	if err != nil {
		return err
	}
	if !slices.Contains(config.HourList, strconv.Itoa(hour)) {
		return nil
	}
	return ringTimebell(hour, config.StyleID)
}

func ringTimebell(hour int, styleIDText string) error {
	styleID, err := strconv.Atoi(styleIDText)
	if err != nil {
		return fmt.Errorf("invalid styleID: %w", err)
	}

	ringMutex.Lock()
	defer ringMutex.Unlock()

	audioQuery, err := requestAudioQuery(speechMessage(hour), styleID)
	if err != nil {
		return fmt.Errorf("audio query failed: %w", err)
	}

	audioData, err := requestSynthesis(audioQuery, styleID)
	if err != nil {
		return fmt.Errorf("synthesis failed: %w", err)
	}

	if err := createFile(audioData, filepath.Join(STORAGE_PATH, VOICE_FILENAME)); err != nil {
		return fmt.Errorf("save audio failed: %w", err)
	}

	if err := playAudioFile(); err != nil {
		return fmt.Errorf("play audio failed: %w", err)
	}

	if err := cleanAudioFile(); err != nil {
		fmt.Println("Warning: cleanup failed:", err)
	}
	return nil
}

func speechMessage(hour int) string {
	return fmt.Sprintf("%d時になりました。", hour)
}

func playAudioFile() error {
	soundFilePath := filepath.Join(STORAGE_PATH, VOICE_FILENAME)
	cmd := exec.Command("aplay", "-D", "plughw:1,0", soundFilePath)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to play audio file: %w", err)
	}
	return nil
}

func cleanAudioFile() error {
	soundFilePath := filepath.Join(STORAGE_PATH, VOICE_FILENAME)
	if err := os.Remove(soundFilePath); err != nil {
		return fmt.Errorf("failed to remove audio file: %w", err)
	}
	return nil
}
