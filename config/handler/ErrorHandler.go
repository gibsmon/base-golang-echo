package handler

import (
	"errors"
	"github.com/labstack/echo/v4"
	"log"
	"net/http"
	"runtime/debug"
)

func CustomErrorHandler(err error, c echo.Context) {

	code := http.StatusInternalServerError
	var he *echo.HTTPError

	msg := map[string]interface{}{}

	if errors.As(err, &he) {
		if he.Code == 500 {
			log.Printf("[ERROR] %v\n%s\n", err, string(debug.Stack()))
		}

		code = he.Code
		msg["code"] = he.Code
		if he.Message != nil {
			msg["message"] = he.Message
		}
	}

	if !c.Response().Committed {
		if jErr := c.JSON(code, msg); jErr != nil {
			c.Logger().Error(jErr)
		}
	}
}
