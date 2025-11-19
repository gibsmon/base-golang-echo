package service

import (
	"ecom/entity"
	"ecom/repository"
)

type InventoryService struct {
	Repo *repository.InventoryRepository
}

func NewInventoryService(repo *repository.InventoryRepository) *InventoryService {
	return &InventoryService{Repo: repo}
}

func (s *InventoryService) GetAll() ([]entity.User, error) {
	return s.Repo.FindAll()
}

func (s *InventoryService) GetByID(id uint) (entity.User, error) {
	return s.Repo.FindByID(id)
}

func (s *InventoryService) Create(user entity.User) (entity.User, error) {
	return s.Repo.Create(user)
}

func (s *InventoryService) Update(user entity.User) (entity.User, error) {
	return s.Repo.Update(user)
}

func (s *InventoryService) Delete(id uint) error {
	return s.Repo.Delete(id)
}
