package handler

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

func JSONResponse(c echo.Context, data interface{}, message string) error {
	resp := map[string]interface{}{
		"code":    http.StatusOK,
		"message": message,
		"data":    data,
	}
	return c.JSON(http.StatusOK, resp)
}
