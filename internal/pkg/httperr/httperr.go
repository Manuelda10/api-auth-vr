package httperr

import (
	"encoding/json"
	"net/http"
)

type problem struct {
	Message string `json:"message"`
}

func BadRequest(w http.ResponseWriter, msg string)   { write(w, http.StatusBadRequest, msg) }
func Unauthorized(w http.ResponseWriter, msg string) { write(w, http.StatusUnauthorized, msg) }

func write(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(problem{Message: msg})
}
