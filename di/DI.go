package di

import (
	"ecom/controller"
	"ecom/repository"
	"ecom/service"
	"gorm.io/gorm"
)

func UserDI(db *gorm.DB) *UserContainer {
	repo := repository.NewUserRepository(db)
	service := service.NewUserService(repo)
	controller := controller.NewUserController(service)

	return &UserContainer{
		UserController: controller,
	}
}

func AuthDI(db *gorm.DB) *AuthContainer {
	repo := repository.NewUserRepository(db)

	aservice := service.NewAuthService(repo)
	service := service.NewUserService(repo)

	controller := controller.NewAuthController(service, aservice)

	return &AuthContainer{
		AuthController: controller,
	}
}

func InventoryDI(db *gorm.DB) *InventoryContainer {
	repo := repository.NewInventoryRepository(db)
	service := service.NewInventoryService(repo)
	controller := controller.NewInventoryController(service)

	return &InventoryContainer{
		InventoryController: controller,
	}
}
