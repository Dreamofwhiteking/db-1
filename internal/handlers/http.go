package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
)

type errorResponse struct {
	Error string `json:"error"`
}

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return e.Message }

func BadRequest(format string, args ...any) *APIError {
	return &APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf(format, args...)}
}

func NotFound(format string, args ...any) *APIError {
	return &APIError{Status: http.StatusNotFound, Message: fmt.Sprintf(format, args...)}
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	if payload == nil {
		w.WriteHeader(status)
		return
	}

	body, err := json.Marshal(payload)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"не удалось сериализовать ответ"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return BadRequest("тело запроса пусто")
	}

	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return BadRequest("тело запроса пусто")
		}
		return BadRequest("некорректный JSON: %v", err)
	}
	return nil
}

func PathInt64(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, BadRequest("параметр пути %q должен быть положительным целым числом", name)
	}
	return value, nil
}

func PathDate(r *http.Request, name string) (domain.Date, error) {
	raw := r.PathValue(name)
	date, err := domain.ParseDate(raw)
	if err != nil {
		var zero domain.Date
		return zero, BadRequest("параметр пути %q: %v", name, err)
	}
	return date, nil
}
