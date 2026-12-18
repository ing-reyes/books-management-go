package service

import (
	"books/internal/model"
	"books/internal/store"
	"errors"
)

type UserService struct {
	store store.UserStore
}

func NewUserService(s store.UserStore) *UserService {
	return &UserService{store: s}
}

func (s *UserService) GetAllUsers() ([]*model.User, error) {
	return s.store.GetAll()
}

func (s *UserService) GetUserByID(id int) (*model.User, error) {
	return s.store.GetByID(id)
}

func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	return s.store.GetByEmail(email)
}

func (s *UserService) CreateUser(user model.User) (*model.User, error) {
	if user.Username == "" {
		return nil, errors.New("El username es requerido")
	}
	if user.Email == "" {
		return nil, errors.New("El email es requerido")
	}
	if user.Password == "" {
		return nil, errors.New("El password es requerido")
	}
	return s.store.Create(&user)
}

func (s *UserService) UpdateUser(id int, user model.User) (*model.User, error) {
	if user.Username == "" {
		return nil, errors.New("El username es requerido")
	}
	if user.Email == "" {
		return nil, errors.New("El email es requerido")
	}
	if user.Password == "" {
		return nil, errors.New("El password es requerido")
	}
	return s.store.Update(id, &user)
}

func (s *UserService) DeleteUser(id int) error {
	return s.store.Delete(id)
}
