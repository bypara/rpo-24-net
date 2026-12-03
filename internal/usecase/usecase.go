package usecase

import (
	"errors"
	"fmt"
	"strings"

	"awesomeProject3/internal/models"
)

var ErrInvalidUser = errors.New("invalid user")

type Repository interface {
	Get() ([]models.User, error)
	Create(models.ReqUser) error
	Update(id int, user models.ReqUser) error
	Delete(id int) error
}

type Usecase interface {
	GetUsers() ([]models.User, error)
	CreateUser(models.ReqUser) error
	UpdateUser(id int, user models.ReqUser) error
	DeleteUser(id int) error
}

type UC struct {
	repo Repository
}

func New(repo Repository) Usecase {
	return &UC{repo: repo}
}

func (u *UC) GetUsers() ([]models.User, error) {
	return u.repo.Get()
}

func (u *UC) CreateUser(user models.ReqUser) error {
	if err := validateUser(user); err != nil {
		return err
	}
	return u.repo.Create(user)
}

func (u *UC) UpdateUser(id int, user models.ReqUser) error {
	if err := validateUser(user); err != nil {
		return err
	}
	return u.repo.Update(id, user)
}

func (u *UC) DeleteUser(id int) error {
	return u.repo.Delete(id)
}

func validateUser(user models.ReqUser) error {
	if strings.TrimSpace(user.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidUser)
	}
	if user.Age < 0 {
		return fmt.Errorf("%w: age must be non-negative", ErrInvalidUser)
	}
	return nil
}
