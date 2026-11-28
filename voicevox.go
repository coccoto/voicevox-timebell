package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func voicevoxSpeakersHandler(writer http.ResponseWriter, request *http.Request) {
	fmt.Println("Processing voicevox speakers request")

	fmt.Println(VOICEVOX_API_URL)
	response, err := http.Get(fmt.Sprintf("%s/speakers", VOICEVOX_API_URL))
	if err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, "Failed to fetch speakers from VoiceVox API")
		return
	}
	defer response.Body.Close()

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(response.StatusCode)
	if _, err := io.Copy(writer, response.Body); err != nil {
		fmt.Println("Failed to copy response body:", err)
	}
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
