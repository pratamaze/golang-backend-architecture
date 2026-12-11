package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
)

type errorBody struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	body := apiError{Code: "internal_error", Message: "internal server error"}

	switch {
	case errors.Is(err, apperror.ErrInvalid):
		status = http.StatusUnprocessableEntity
		body = apiError{Code: "invalid_input", Message: err.Error()}
	case errors.Is(err, apperror.ErrNotFound):
		status = http.StatusNotFound
		body = apiError{Code: "not_found", Message: "resource not found"}
	case errors.Is(err, apperror.ErrConflict):
		status = http.StatusConflict
		body = apiError{Code: "conflict", Message: "resource conflict"}
	}

	c.JSON(status, errorBody{Error: body})
}
