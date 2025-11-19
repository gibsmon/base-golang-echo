package controller

import (
	res "ecom/config/handler"
	model "ecom/model/request"
	"ecom/service"
	"github.com/labstack/echo/v4"
	"net/http"
)

type AuthController struct {
	Service     *service.UserService
	AuthService *service.AuthService
}

func NewAuthController(s *service.UserService, a *service.AuthService) *AuthController {
	return &AuthController{Service: s, AuthService: a}
}

func (c *AuthController) Login(ctx echo.Context) error {
	u, err := res.BindAndValidate[model.RequestLoginDTO](ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad Request")
	}

	result, err := c.AuthService.AuthProcess(u)
	if err != nil {
		return err
	}

	return res.JSONResponse(ctx, result, "oke")
}
