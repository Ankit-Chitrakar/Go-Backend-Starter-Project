package services

import (
	"errors"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

type passwordService struct {
	cost int
}

func NewPasswordService() ports.PasswordService {
	return &passwordService{
		cost: bcrypt.DefaultCost,
	}
}

func (s *passwordService) Hash(password string) (string, error) {
	if len(password) < 8 {
		return "", errors.New("password must be at least 8 characters long")
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return "", err
	}

	return string(hashedBytes), nil
}
func (s *passwordService) Verify(hashedPassword string, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return errors.New("invalid credentials")
		}
		return err
	}
	return nil
}