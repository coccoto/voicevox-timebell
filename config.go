package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
)

type Config struct {
	HourList    []string `json:"hourList"`
	SpeakerUuid string   `json:"speakerUuid"`
	StyleID     string   `json:"styleId"`
}

func readConfig() (Config, error) {
	var config Config

	data, err := os.ReadFile(CONFIG_PATH)
	if errors.Is(err, fs.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return Config{}, err
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("failed to decode config: %w", err)
	}
	return config, nil
}

func configRegisterHandler(writer http.ResponseWriter, request *http.Request) {
	fmt.Println("Processing configRegisterHandler")

	body, err := io.ReadAll(request.Body)
	if err != nil {
		sendErrorResponse(writer, http.StatusBadRequest, fmt.Sprintf("Failed to read request body: %v", err))
		return
	}
	defer request.Body.Close()

	if err := os.WriteFile(CONFIG_PATH, body, 0644); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to save config: %v", err))
		return
	}
	sendSuccessResponse(writer, "Finished configRegisterHandler")
}

func configReadHandler(writer http.ResponseWriter, request *http.Request) {
	fmt.Println("Processing configReadHandler")

	config, err := readConfig()
	if err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to read config: %v", err))
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(writer).Encode(config); err != nil {
		fmt.Println("Failed to encode config response:", err)
	}
}
