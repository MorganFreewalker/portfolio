package api

import (
	"encoding/json"
	"net/http"
)

type ResponseWriter struct {
	w http.ResponseWriter
}

func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{w: w}
}

func (rw *ResponseWriter) SetJSONHeaders() {
	rw.w.Header().Set("Content-Type", "application/json")
	rw.w.Header().Set("Access-Control-Allow-Origin", "*")
	rw.w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	rw.w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	rw.w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Authorization")
}

func (rw *ResponseWriter) WriteError(status int, message string) {
	rw.SetJSONHeaders()
	rw.w.WriteHeader(status)
	json.NewEncoder(rw.w).Encode(map[string]interface{}{
		"message": message,
	})
}

func (rw *ResponseWriter) WriteOK() {
	rw.SetJSONHeaders()
	rw.w.WriteHeader(http.StatusOK)
}

func (rw *ResponseWriter) WriteJSON(data interface{}) {
	rw.SetJSONHeaders()
	json.NewEncoder(rw.w).Encode(data)
}

func (rw *ResponseWriter) WriteJSONWithStatus(status int, data interface{}) {
	rw.SetJSONHeaders()
	rw.w.WriteHeader(status)
	json.NewEncoder(rw.w).Encode(data)
}

func (rw *ResponseWriter) WriteResponse(data interface{}) {
	rw.SetJSONHeaders()
	json.NewEncoder(rw.w).Encode(map[string]interface{}{
		"data": data,
	})
}

func (rw *ResponseWriter) WriteResponseWithStatus(status int, data interface{}) {
	rw.SetJSONHeaders()
	rw.w.WriteHeader(status)
	json.NewEncoder(rw.w).Encode(map[string]interface{}{
		"data": data,
	})
}
