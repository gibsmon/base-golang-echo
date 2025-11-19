package controller

import (
	"ecom/config/handler"
	"ecom/entity"
	"ecom/service"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

type InventoryController struct {
	Service *service.InventoryService
}

func NewInventoryController(s *service.InventoryService) *InventoryController {
	return &InventoryController{Service: s}
}

func (c *InventoryController) GetUsers(ctx echo.Context) error {
	users, err := c.Service.GetAll()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, users)
}

func (c *InventoryController) GetUser(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	user, err := c.Service.GetByID(uint(id))
	if err != nil {
		return ctx.JSON(http.StatusNotFound, echo.Map{"error": "user not found"})
	}
	return ctx.JSON(http.StatusOK, user)
}

func (c *InventoryController) CreateUser(ctx echo.Context) error {
	u, err := handler.BindAndValidate[entity.User](ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, err)
	}
	newUser, err := c.Service.Create(*u)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, err)
	}
	return ctx.JSON(http.StatusCreated, newUser)
}

func (c *InventoryController) UpdateUser(ctx echo.Context) error {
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

func (c *InventoryController) DeleteUser(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	if err := c.Service.Delete(uint(id)); err != nil {
		return ctx.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return ctx.NoContent(http.StatusNoContent)
}
