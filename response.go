package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type APIResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func sendErrorResponse(writer http.ResponseWriter, statusCode int, message string) {
	fmt.Println("Error:", message)
	writeJSON(writer, statusCode, APIResponse{Status: "error", Message: message})
}

func sendSuccessResponse(writer http.ResponseWriter, message string) {
	writeJSON(writer, http.StatusOK, APIResponse{Status: "success", Message: message})
}

func writeJSON(writer http.ResponseWriter, statusCode int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		fmt.Println("Failed to write response:", err)
	}
}
