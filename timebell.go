package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os/exec"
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

	if err := ringTimebell(time.Now(), config.StyleID); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to test play: %v", err))
		return
	}
	sendSuccessResponse(writer, "Test play finished")
}

func ringTimebellIfScheduled(at time.Time) error {
	config, err := readConfig()
	if err != nil {
		return err
	}
	if !config.shouldRing(at) {
		return nil
	}
	return ringTimebell(at, config.StyleID)
}

func (config Config) shouldRing(at time.Time) bool {
	if at.Hour() >= len(config.HourModes) {
		return false
	}

	switch config.HourModes[at.Hour()] {
	case hourModeHourly:
		return at.Minute() == 0
	case hourModeInterval:
		return at.Minute()%config.IntervalMinutes == 0
	default:
		return false
	}
}

func ringTimebell(at time.Time, styleID int) error {
	ringMutex.Lock()
	defer ringMutex.Unlock()

	audioQuery, err := requestAudioQuery(speechMessage(at), styleID)
	if err != nil {
		return err
	}

	audioData, err := requestSynthesis(audioQuery, styleID)
	if err != nil {
		return err
	}

	return playAudio(audioData)
}

func speechMessage(at time.Time) string {
	if at.Minute() == 0 {
		return fmt.Sprintf("%d時になりました。", at.Hour())
	}
	return fmt.Sprintf("%d時%d分になりました。", at.Hour(), at.Minute())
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
