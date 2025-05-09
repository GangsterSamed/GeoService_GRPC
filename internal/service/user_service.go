package service

import (
	"context"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/repository"
)

type UserServiceImpl interface {
	CreateUser(user models.User) error
	GetUserByID(id string) (models.User, error)
	UpdateUser(user models.User) error
	DeleteUser(id string) error
	ListUsers(limit, offset int) (models.UsersWithCount, error)
}

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(r repository.UserRepository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) CreateUser(user models.User) error {
	return s.repo.Create(context.Background(), user)
}

func (s *UserService) GetUserByID(id string) (models.User, error) {
	return s.repo.GetByID(context.Background(), id)
}

func (s *UserService) UpdateUser(user models.User) error {
	return s.repo.Update(context.Background(), user)
}

func (s *UserService) DeleteUser(id string) error {
	return s.repo.Delete(context.Background(), id)
}

func (s *UserService) ListUsers(limit, offset int) (models.UsersWithCount, error) {
	return s.repo.List(context.Background(), models.Conditions{
		Limit:  limit,
		Offset: offset,
	})
}
