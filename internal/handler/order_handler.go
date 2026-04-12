package handler

import (
	"encoding/json"
	"net/http"

	"github.com/SteffiPGalway/go-integration-starter-kit/internal/logging"
	"github.com/SteffiPGalway/go-integration-starter-kit/internal/mapping"
	"github.com/SteffiPGalway/go-integration-starter-kit/internal/middleware"
	"github.com/SteffiPGalway/go-integration-starter-kit/internal/transport"
	"github.com/SteffiPGalway/go-integration-starter-kit/internal/validation"
)

func OrderHandler(w http.ResponseWriter, r *http.Request) {

	requestID := middleware.GetRequestID(r)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	logging.Log(map[string]interface{}{
		"level":        "info",
		"event":        "request_received",
		"request_id":   requestID,
		"method":       r.Method,
		"path":         r.URL.Path,
		"content_type": r.Header.Get("Content-Type"),
	})

	var req transport.IncomingOrderRequest

	logging.Log(map[string]interface{}{
		"event":      "json_decoded",
		"request_id": requestID,
		"message_id": req.MessageID,
	})

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		logging.Log(map[string]interface{}{
			"level":      "error",
			"event":      "json_decode_failed",
			"request_id": requestID,
			"error":      err.Error(),
		})

		writeError(w,
			"INVALID_JSON",
			"Invalid JSON payload",
			http.StatusBadRequest,
		)
		return
	}

	if err := validation.ValidateOrder(req); err != nil {

		logging.Log(map[string]interface{}{
			"level":      "error",
			"event":      "validation_failed",
			"request_id": requestID,
			"message_id": req.MessageID,
			"error":      err.Error(),
		})

		writeError(w,
			"VALIDATION_ERROR",
			err.Error(),
			http.StatusUnprocessableEntity,
		)
		return
	}

	logging.Log(map[string]interface{}{
		"level":      "info",
		"event":      "validation_passed",
		"request_id": requestID,
		"message_id": req.MessageID,
	})

	internal := mapping.MapToInternal(req)

	logging.Log(map[string]interface{}{
		"level":      "info",
		"event":      "mapping_completed",
		"request_id": requestID,
		"order_id":   internal.OrderID,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	logging.Log(map[string]interface{}{
		"level": "info",
		"event": "sending_response",
	})

	response := map[string]string{
		"status":     "created",
		"message":    "order successfully processed",
		"request_id": requestID,
	}

	json.NewEncoder(w).Encode(response)

	logging.Log(map[string]interface{}{
		"level":      "info",
		"event":      "response_sent",
		"request_id": requestID,
		"status":     201,
		"message_id": req.MessageID,
		"order_id":   internal.OrderID,
	})
}
