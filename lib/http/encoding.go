package http

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func EncodeJSON[T any](
	w       http.ResponseWriter,
	r      *http.Request,
	status  int, 
	v       T,
) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}

func DecodeJSON[T any](r *http.Request, out *T) error {
	if err := json.NewDecoder(r.Body).Decode(out); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	return nil
}
