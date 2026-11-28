package main

import (
	"fmt"
	"net/http"
	"time"
)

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
