package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"slices"
	"sync"
	"time"
)

var ringMutex sync.Mutex

func testPlayHandler(writer http.ResponseWriter, request *http.Request) {
	config, err := readConfig()
	if err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to read config: %v", err))
		return
	}
	if config.SpeakerUUID == "" {
		sendErrorResponse(writer, http.StatusBadRequest, "Config is not saved")
		return
	}

	if err := ringTimebell(time.Now().Hour(), config.StyleID); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to test play: %v", err))
		return
	}
	sendSuccessResponse(writer, "Test play finished")
}

func ringTimebellIfScheduled(hour int) error {
	config, err := readConfig()
	if err != nil {
		return err
	}
	if !slices.Contains(config.HourList, hour) {
		return nil
	}
	return ringTimebell(hour, config.StyleID)
}

func ringTimebell(hour int, styleID int) error {
	ringMutex.Lock()
	defer ringMutex.Unlock()

	audioQuery, err := requestAudioQuery(speechMessage(hour), styleID)
	if err != nil {
		return err
	}

	audioData, err := requestSynthesis(audioQuery, styleID)
	if err != nil {
		return err
	}

	return playAudio(audioData)
}

func speechMessage(hour int) string {
	return fmt.Sprintf("%d時になりました。", hour)
}

func playAudio(audioData []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "aplay", "-D", audioDevice, "-")
	cmd.Stdin = bytes.NewReader(audioData)

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to play audio: %w: %s", err, bytes.TrimSpace(output))
	}
	return nil
}
