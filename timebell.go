package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
)

var ringMutex sync.Mutex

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

func readConfig() (Config, error) {
	var config Config
	if err := readJsonFile(filepath.Join(STORAGE_PATH, CONFIG_FILENAME), &config); err != nil {
		return Config{}, fmt.Errorf("failed to read config: %w", err)
	}
	return config, nil
}

func speechMessage(hour int) string {
	return fmt.Sprintf("%d時になりました。", hour)
}

func requestAudioQuery(text string, speaker int) ([]byte, error) {
	requestUrl := fmt.Sprintf("%s/audio_query?text=%s&speaker=%d", VOICEVOX_API_URL, url.QueryEscape(text), speaker)

	response, err := http.Post(requestUrl, "", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to make audio query request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("audio query API returned status: %s", response.Status)
	}
	return io.ReadAll(response.Body)
}

func requestSynthesis(audioQuery []byte, speaker int) ([]byte, error) {
	requestUrl := fmt.Sprintf("%s/synthesis?speaker=%d", VOICEVOX_API_URL, speaker)

	response, err := http.Post(requestUrl, "application/json", bytes.NewBuffer(audioQuery))
	if err != nil {
		return nil, fmt.Errorf("failed to make synthesis request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("synthesis API returned status: %s", response.Status)
	}
	return io.ReadAll(response.Body)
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
