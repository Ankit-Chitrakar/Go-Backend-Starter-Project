package services

import (
	"context"
	"errors"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
)

type userService struct {
	repo ports.UserRepository
}

func NewUserService(repo ports.UserRepository) ports.UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) GetByID(ctx context.Context, id int) (*domain.User, error) {
	return s.repo.GetById(ctx, id)
}

func (s *userService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.repo.GetByEmail(ctx, email)
}

func (s *userService) Update(ctx context.Context, user *domain.User, requestingUserID int, isAdmin bool) (*domain.User, error) {
	if !isAdmin && user.ID != requestingUserID {
		return nil, errors.New("unauthorized: cannot update other users")
	}

	if !isAdmin {
		existingUser, err := s.repo.GetById(ctx, user.ID)
		if err != nil {
			return nil, err
		}

		user.Role = existingUser.Role
	}

	return s.repo.Update(ctx, user)
}

func (s *userService) Delete(ctx context.Context, id int, requestingUserID int, isAdmin bool) error {
	if !isAdmin && id != requestingUserID {
		return errors.New("unauthorized: cannot delete other users")
	}

	if isAdmin && id == requestingUserID {
		return errors.New("admins cannot delete their own account")
	}

	return s.repo.Delete(ctx, id)
}

func (s *userService) List(ctx context.Context) ([]domain.User, error) {
	return s.repo.List(ctx)
}
