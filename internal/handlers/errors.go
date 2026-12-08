package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

func WriteError(w http.ResponseWriter, logger *slog.Logger, err error) {
	if err == nil {
		return
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		WriteJSON(w, apiErr.Status, errorResponse{Error: apiErr.Message})
		return
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		WriteJSON(w, http.StatusNotFound, errorResponse{Error: "запись не найдена"})

	case errors.Is(err, repository.ErrDuplicate):
		logger.Warn("конфликт уникальности в БД", slog.Any("error", err))
		WriteJSON(w, http.StatusConflict, errorResponse{
			Error: "запись с такими данными уже существует (нарушено ограничение уникальности)",
		})

	case errors.Is(err, repository.ErrReference):
		logger.Warn("нарушена ссылочная целостность", slog.Any("error", err))
		WriteJSON(w, http.StatusBadRequest, errorResponse{
			Error: "операция нарушает ссылочную целостность: связанная запись не существует либо на неё ещё ссылаются",
		})

	case errors.Is(err, repository.ErrInvalidValue):
		WriteJSON(w, http.StatusBadRequest, errorResponse{
			Error: detailMessage(err, repository.ErrInvalidValue),
		})

	default:
		logger.Error("внутренняя ошибка при обработке запроса", slog.Any("error", err))
		WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "внутренняя ошибка сервера"})
	}
}

func detailMessage(err error, sentinel error) string {
	message := err.Error()
	prefix := sentinel.Error() + ": "
	if strings.HasPrefix(message, prefix) {
		return message[len(prefix):]
	}
	return sentinel.Error()
}
