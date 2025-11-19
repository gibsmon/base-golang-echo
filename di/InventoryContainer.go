package di

import (
	"ecom/config/database"
	"ecom/controller"
)

type InventoryContainer struct {
	InventoryController *controller.InventoryController
}

func InventoryProcess() *InventoryContainer {
	container := InventoryDI(database.Connection())
	return container
}
