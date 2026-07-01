package user

import (
	"time"

	"github.com/google/uuid"
)

type Service interface {
	CreateUser(req *CreateUserRequest) (*User, error)
	GetUser(id uuid.UUID) (*User, error)
	GetUserByEmail(email string) (*User, error)
	ListUsers() ([]*User, error)
	UpdateUser(id uuid.UUID, req *UpdateUserRequest) (*User, error)
	DeleteUser(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateUser(req *CreateUserRequest) (*User, error) {
	// Check if user already exists
	_, err := s.repo.GetByEmail(req.Email)
	if err == nil {
		return nil, &ConflictError{"User with this email already exists"}
	}

	user := &User{
		ID:        uuid.New(),
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) GetUser(id uuid.UUID) (*User, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetUserByEmail(email string) (*User, error) {
	return s.repo.GetByEmail(email)
}

func (s *service) ListUsers() ([]*User, error) {
	return s.repo.GetAll()
}

func (s *service) UpdateUser(id uuid.UUID, req *UpdateUserRequest) (*User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) DeleteUser(id uuid.UUID) error {
	return s.repo.Delete(id)
}