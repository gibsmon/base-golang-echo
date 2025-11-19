package controller

import (
	res "ecom/config/handler"
	con "ecom/constant"
	"ecom/entity"
	"ecom/service"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

type UserController struct {
	Service *service.UserService
}

func NewUserController(s *service.UserService) *UserController {
	return &UserController{Service: s}
}

func (c *UserController) GetUsers(ctx echo.Context) error {
	users, err := c.Service.GetAll()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad Request")
	}
	return res.JSONResponse(ctx, users, "Get All User")
}

func (c *UserController) GetUser(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	user, err := c.Service.GetByID(uint(id))
	if err != nil {
		return ctx.JSON(http.StatusNotFound, echo.Map{"error": "user not found"})
	}
	return ctx.JSON(http.StatusOK, user)
}

func (c *UserController) CreateUser(ctx echo.Context) error {
	u, err := res.BindAndValidate[entity.User](ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad Request")
	}

	_, err = c.Service.Create(*u)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Can't Save to Database")
	}
	return res.JSONResponse(ctx, con.CREATED, "Get All User")
}

func (c *UserController) UpdateUser(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var user entity.User
	if err := ctx.Bind(&user); err != nil {
		return ctx.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	user.ID = uint(id)
	updatedUser, err := c.Service.Update(user)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, updatedUser)
}

func (c *UserController) DeleteUser(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	if err := c.Service.Delete(uint(id)); err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return ctx.NoContent(http.StatusNoContent)
}
