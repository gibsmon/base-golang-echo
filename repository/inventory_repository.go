package repository

import (
	"ecom/entity"
	"gorm.io/gorm"
)

type InventoryRepository struct {
	DB *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{DB: db}
}

func (r *InventoryRepository) FindAll() ([]entity.User, error) {
	var users []entity.User
	result := r.DB.Find(&users)
	return users, result.Error
}

func (r *InventoryRepository) FindByID(id uint) (entity.User, error) {
	var user entity.User
	result := r.DB.First(&user, id)
	return user, result.Error
}

func (r *InventoryRepository) Create(user entity.User) (entity.User, error) {
	result := r.DB.Create(&user)
	return user, result.Error
}

func (r *InventoryRepository) Update(user entity.User) (entity.User, error) {
	result := r.DB.Save(&user)
	return user, result.Error
}

func (r *InventoryRepository) Delete(id uint) error {
	return r.DB.Delete(&entity.User{}, id).Error
}
