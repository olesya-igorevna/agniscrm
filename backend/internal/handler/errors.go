package handler

import (
	"agnis-crm/internal/entities"
	"agnis-crm/internal/httpx"
	"errors"
	"log"

	"github.com/gin-gonic/gin"
)

var writeError = httpx.WriteError

func domainError(c *gin.Context, err error) {
	var validation *entities.ValidationError
	switch {
	case errors.As(err, &validation):
		writeError(c, 400, "validation_error", "некорректные данные", validation.Details...)
	case errors.Is(err, entities.ErrNotFound):
		writeError(c, 404, "not_found", "запись не найдена")
	case errors.Is(err, entities.ErrConflict):
		writeError(c, 409, "conflict", "запись используется в других данных")
	case errors.Is(err, entities.ErrTimeout):
		writeError(c, 504, "timeout", "превышено время ожидания базы данных")
	case errors.Is(err, entities.ErrUnavailable):
		writeError(c, 503, "unavailable", "база данных недоступна")
	default:
		log.Printf("operation failed: %v", err)
		writeError(c, 500, "internal_error", "внутренняя ошибка сервера")
	}
}
