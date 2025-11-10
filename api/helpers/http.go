package helpers

import (
	"encoding/json"
	"net/http"

	"github.com/kfurfles/hfa/api/types"
)

func WriteError(w http.ResponseWriter, statusCode int, errorType, message string) {
	errorResponse := types.ErrorResponse{
		Error: types.ErrorDetail{
			Message: message,
			Type:    errorType,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse)
}
