package entity

import "time"

type User struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" validate:"required,min=3"`
	Username    string    `json:"username" validate:"required" gorm:"unique"`
	Password    string    `json:"password" gorm:"unique"`
	Email       string    `json:"email" validate:"required,email" gorm:"unique"`
	PhoneNumber string    `json:"phone_number" validate:"required,email" gorm:"unique"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	IsData string `json:"isData" gorm:"-" validate:"required"`
}
