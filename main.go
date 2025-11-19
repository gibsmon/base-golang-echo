package main

import (
	"ecom/config/handler"
	"ecom/config/token"
	"ecom/routes"
	"github.com/go-playground/validator/v10"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.HTTPErrorHandler = handler.CustomErrorHandler
	// Test route that triggers a panic

	e.Validator = &CustomValidator{validator: validator.New()}
	e.Use(echojwt.WithConfig(token.JwtConfig()))

	routes.InitProcess(e)
	e.Logger.Fatal(e.Start(":8080"))
}

//
//func login(c echo.Context) error {
//	username := c.FormValue("username")
//	password := c.FormValue("password")
//
//	if username != "admin" || password != "1234" {
//		return echo.ErrUnauthorized
//	}
//
//	// Claims
//	claims := &token.JwtCustomClaims{
//		Name: username,
//		RegisteredClaims: jwt.RegisteredClaims{
//			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 1)),
//		},
//	}
//
//	// Generate token
//	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//	t, err := token.SignedString([]byte("secret"))
//	if err != nil {
//		return err
//	}
//
//	return c.JSON(http.StatusOK, map[string]string{
//		"token": t,
//	})
//}
