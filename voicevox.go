package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var voicevoxClient = &http.Client{Timeout: 60 * time.Second}

func speakersHandler(writer http.ResponseWriter, request *http.Request) {
	response, err := voicevoxClient.Get(voicevoxURL + "/speakers")
	if err != nil {
		sendErrorResponse(writer, http.StatusBadGateway, fmt.Sprintf("Failed to fetch speakers: %v", err))
		return
	}
	defer response.Body.Close()

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(response.StatusCode)
	if _, err := io.Copy(writer, response.Body); err != nil {
		fmt.Println("Failed to copy speakers response:", err)
	}
}

func requestAudioQuery(text string, styleID int) ([]byte, error) {
	query := url.Values{"text": {text}, "speaker": {strconv.Itoa(styleID)}}
	return postVoicevox("/audio_query", query, nil)
}

func requestSynthesis(audioQuery []byte, styleID int) ([]byte, error) {
	query := url.Values{"speaker": {strconv.Itoa(styleID)}}
	return postVoicevox("/synthesis", query, bytes.NewReader(audioQuery))
}

func postVoicevox(path string, query url.Values, body io.Reader) ([]byte, error) {
	response, err := voicevoxClient.Post(voicevoxURL+path+"?"+query.Encode(), "application/json", body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned status: %s", path, response.Status)
	}
	return io.ReadAll(response.Body)
}
