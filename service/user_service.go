package service

import (
	"ecom/entity"
	"ecom/repository"
)

type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

func (s *UserService) GetAll() ([]entity.User, error) {
	return s.Repo.FindAll()
}

func (s *UserService) GetByID(id uint) (entity.User, error) {
	return s.Repo.FindByID(id)
}

func (s *UserService) Create(user entity.User) (entity.User, error) {
	return s.Repo.Create(user)
}

func (s *UserService) Update(user entity.User) (entity.User, error) {
	return s.Repo.Update(user)
}

func (s *UserService) Delete(id uint) error {
	return s.Repo.Delete(id)
}
