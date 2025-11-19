package handler

import (
	"github.com/labstack/echo/v4"
)

func BindAndValidate[T any](c echo.Context) (*T, error) {
	obj := new(T)

	// Bind
	if err := c.Bind(obj); err != nil {
		return nil, err
	}

	// Validate
	if err := c.Validate(obj); err != nil {
		return nil, err
	}

	return obj, nil
}
