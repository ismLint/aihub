package response

import (
	"encoding/json"
	"net/http"
)

type Envelope struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

type ErrorBody struct {
	Error Error `json:"error"`
}

type Error struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId,omitempty"`
}

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Data(w http.ResponseWriter, status int, data any) {
	JSON(w, status, Envelope{Data: data, Meta: map[string]any{}})
}

func ErrorJSON(w http.ResponseWriter, status int, code, message, requestID string) {
	JSON(w, status, ErrorBody{Error: Error{Code: code, Message: message, RequestID: requestID}})
}
