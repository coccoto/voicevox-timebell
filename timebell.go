package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os/exec"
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

	return playAudio(audioData)
}

func speechMessage(hour int) string {
	return fmt.Sprintf("%d時になりました。", hour)
}

func playAudio(audioData []byte) error {
	cmd := exec.Command("aplay", "-D", "plughw:1,0", "-")
	cmd.Stdin = bytes.NewReader(audioData)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to play audio: %w", err)
	}
	return nil
}
