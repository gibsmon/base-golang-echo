package di

import (
	"ecom/config/database"
	"ecom/controller"
)

type UserContainer struct {
	UserController *controller.UserController
}

func UserProcess() *UserContainer {
	db := database.Connection()
	return UserDI(db)
}
