package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type Config struct {
	HourList    []string `json:"hourList"`
	SpeakerUuid string   `json:"speakerUuid"`
	StyleID     string   `json:"styleId"`
}

func readConfig() (Config, error) {
	var config Config
	if err := readJsonFile(filepath.Join(STORAGE_PATH, CONFIG_FILENAME), &config); err != nil {
		return Config{}, fmt.Errorf("failed to read config: %w", err)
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

	if err := createFile(body, filepath.Join(STORAGE_PATH, CONFIG_FILENAME)); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to save config: %v", err))
		return
	}
	sendSuccessResponse(writer, "Finished configRegisterHandler")
}

func configReadHandler(writer http.ResponseWriter, request *http.Request) {
	fmt.Println("Processing configReadHandler")

	configPath := filepath.Join(STORAGE_PATH, CONFIG_FILENAME)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		json.NewEncoder(writer).Encode(Config{})
		return
	}

	var config Config
	if err := readJsonFile(configPath, &config); err != nil {
		sendErrorResponse(writer, http.StatusInternalServerError, fmt.Sprintf("Failed to read config: %v", err))
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(writer).Encode(config); err != nil {
		fmt.Println("Failed to encode config response:", err)
	}
}

func createFile(data []byte, filePath string) error {
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}

func readJsonFile(filePath string, v interface{}) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}
	return nil
}
