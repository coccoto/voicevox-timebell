package main

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func sendErrorResponse(writer http.ResponseWriter, statusCode int, message string) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	response := APIResponse{
		Status:  "error",
		Message: message,
	}
	json.NewEncoder(writer).Encode(response)
}

func sendSuccessResponse(writer http.ResponseWriter, message string) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	response := APIResponse{
		Status:  "success",
		Message: message,
	}
	json.NewEncoder(writer).Encode(response)
}
