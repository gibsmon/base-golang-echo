package repository

import (
	"context"
	"ecom/entity"
	"errors"
	"gorm.io/gorm"
	"time"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) FindAll() ([]entity.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var users []entity.User
	result := r.DB.WithContext(ctx).Find(&users)
	return users, result.Error
}

func (r *UserRepository) FindByID(id uint) (entity.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user entity.User
	result := r.DB.WithContext(ctx).First(&user, id)
	return user, result.Error
}

func (r *UserRepository) FindByUsername(username string) (entity.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user entity.User
	result := r.DB.WithContext(ctx).Where("username = ?", username).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return entity.User{}, errors.New("")
	}
	return user, result.Error
}

func (r *UserRepository) Create(user entity.User) (entity.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result := r.DB.WithContext(ctx).Create(&user)
	return user, result.Error
}

func (r *UserRepository) Update(user entity.User) (entity.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result := r.DB.WithContext(ctx).Save(&user)
	return user, result.Error
}

func (r *UserRepository) Delete(id uint) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return r.DB.WithContext(ctx).Delete(&entity.User{}, id).Error
}
