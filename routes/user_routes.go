package routes

import (
	"ecom/di"
	"github.com/labstack/echo/v4"
)

func InitProcess(e *echo.Echo) {
	container := di.UserProcess()
	authContainer := di.AuthProcess()

	setupUserRoutes(e, container)
	authenticationAndRegistration(e, authContainer)
}

func authenticationAndRegistration(e *echo.Echo, container *di.AuthContainer) {
	e.POST("/login", container.AuthController.Login)
	e.GET("/error", func(c echo.Context) error {
		var a *int
		*a = 10 // panic: nil pointer dereference
		return nil
	})
}

func setupUserRoutes(e *echo.Echo, container *di.UserContainer) {
	users := e.Group("/users")
	{
		users.GET("/", container.UserController.GetUsers)
		users.GET("/:id", container.UserController.GetUser)
		users.POST("/", container.UserController.CreateUser)
		users.PUT("/:id", container.UserController.UpdateUser)
		users.DELETE("/:id", container.UserController.DeleteUser)
	}
}
