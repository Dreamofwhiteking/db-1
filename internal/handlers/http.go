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

// errorResponse - тело ответа с ошибкой.
type errorResponse struct {
	Error string `json:"error"`
}

// APIError - ошибка, которая возвращается клиенту с заданным http-кодом.
type APIError struct {
	Status  int
	Message string
}

// Error реализует интерфейс error.
func (e *APIError) Error() string { return e.Message }

// BadRequest создаёт ошибку 400.
func BadRequest(format string, args ...any) *APIError {
	return &APIError{Status: http.StatusBadRequest, Message: fmt.Sprintf(format, args...)}
}

// NotFound создаёт ошибку 404.
func NotFound(format string, args ...any) *APIError {
	return &APIError{Status: http.StatusNotFound, Message: fmt.Sprintf(format, args...)}
}

// WriteJSON отправляет JSON-ответ с указанным кодом.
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

// DecodeJSON разбирает тело запроса как JSON, запрещая неизвестные поля.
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

// PathInt64 читает положительный целочисленный параметр пути.
func PathInt64(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, BadRequest("параметр пути %q должен быть положительным целым числом", name)
	}
	return value, nil
}

// PathDate читает дату в формате YYYY-MM-DD из параметра пути.
func PathDate(r *http.Request, name string) (domain.Date, error) {
	raw := r.PathValue(name)
	date, err := domain.ParseDate(raw)
	if err != nil {
		var zero domain.Date
		return zero, BadRequest("параметр пути %q: %v", name, err)
	}
	return date, nil
}
