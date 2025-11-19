package di

import (
	"ecom/config/database"
	"ecom/controller"
)

type AuthContainer struct {
	AuthController *controller.AuthController
}

func AuthProcess() *AuthContainer {
	container := AuthDI(database.Connection())
	return container
}
