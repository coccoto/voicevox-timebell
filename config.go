package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
)

type Config struct {
	HourList    []int  `json:"hourList"`
	SpeakerUUID string `json:"speakerUuid"`
	StyleID     int    `json:"styleId"`
}

func readConfig() (Config, error) {
	var config Config

	data, err := os.ReadFile(configPath)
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

func writeConfig(config Config) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0644)
}

func getConfigHandler(writer http.ResponseWriter, request *http.Request) {
	config, err := readConfig()
	if err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to read config: %v", err))
		return
	}
	writeJSON(writer, http.StatusOK, config)
}

func putConfigHandler(writer http.ResponseWriter, request *http.Request) {
	var config Config
	if err := json.NewDecoder(request.Body).Decode(&config); err != nil {
		sendErrorResponse(writer, http.StatusBadRequest, fmt.Sprintf("Invalid config: %v", err))
		return
	}

	if err := writeConfig(config); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to save config: %v", err))
		return
	}
	sendSuccessResponse(writer, "Config saved")
}
