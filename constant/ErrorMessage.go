package constant

import (
	"errors"
	"net/http"
)

type ErrorMessage error

var (
	BadRequest ErrorMessage = errors.New(http.StatusText(http.StatusBadRequest))
	NotFound   ErrorMessage = errors.New(http.StatusText(http.StatusNotFound))
	Internal   ErrorMessage = errors.New(http.StatusText(http.StatusInternalServerError))
	Unauth     ErrorMessage = errors.New(http.StatusText(http.StatusUnauthorized))
)
