package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Validater interface {
	ValidateValue() bool
}

func Encoding[T any](values T, w http.ResponseWriter, status int) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(values)
	if err != nil {
		return fmt.Errorf("Encode error : %v", err)
	}
	return nil
}

func Decode[T Validater](r *http.Request) (T, error) {
	var value T
	if err := json.NewDecoder(r.Body).Decode(&value); err != nil {
		return value, fmt.Errorf("decode json: %w", err)
	}

	if !value.ValidateValue() {
		return value, fmt.Errorf("Info user is missing Email or Password!")
	}
	return value, nil
}
