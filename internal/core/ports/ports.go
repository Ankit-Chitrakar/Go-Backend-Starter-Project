package ports

import (
	"context"
	"time"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
)

// Repository InterfaceS (Database Layer)

// 1. Todo Repository
type TodoRepository interface {
    // Create now requires a userID owner
    Create(ctx context.Context, userID int, title string, isCompleted bool) (*domain.Todo, error)
    GetById(ctx context.Context, id int) (*domain.Todo, error)
    // GetAll now filters by user (or returns all for admin)
    GetAll(ctx context.Context, userID int, isAdmin bool) ([]domain.Todo, error)
    Update(ctx context.Context, todo *domain.Todo) (*domain.Todo, error)
    Delete(ctx context.Context, id int) error
}

// 2. User Repository
type UserRepository interface {
	Create(ctx context.Context, email string, passwordHash string, fullName string, role domain.Role) (*domain.User, error)
	GetById(ctx context.Context, id int) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	Update(ctx context.Context, user *domain.User) (*domain.User, error)
	Delete(ctx context.Context, id int) error
}

// 3. RefreshTokenRepository
type RefreshTokenRepository interface {
	Create(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) (*domain.RefreshToken, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	RevokeByTokenHash(ctx context.Context, tokenHash string) error
	RevokeAllByUserID(ctx context.Context, userID int) error
	DeleteExpired(ctx context.Context) error
}

// Service Interface (Business Logic Layer)

// 1. Todo Service
type TodoService interface {
    Create(ctx context.Context, userID int, title string) (*domain.Todo, error)
    Get(ctx context.Context, id int, requestingUserID int, isAdmin bool) (*domain.Todo, error)
    GetAll(ctx context.Context, requestingUserID int, isAdmin bool) ([]domain.Todo, error)
    MarkCompleted(ctx context.Context, id int, requestingUserID int, isAdmin bool) (*domain.Todo, error)
    ModifyTitle(ctx context.Context, id int, title string, requestingUserID int, isAdmin bool) (*domain.Todo, error)
    Delete(ctx context.Context, id int, requestingUserID int, isAdmin bool) error
}

// 2. AuthService
type AuthService interface {
	Register(ctx context.Context, email string, password string, fullName string, role domain.Role) (*domain.User, error)
	Login(ctx context.Context, email string, password string) (*domain.AuthTokens, *domain.User, error)
	RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthTokens, error)
	Logout(ctx context.Context, refreshToken string) error
	ValidateToken(ctx context.Context, token string) (*domain.TokenClaims, error)
}

// 3. UserService
type UserService interface {
	GetByID(ctx context.Context, id int) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User, requestingUserID int, isAdmin bool) (*domain.User, error)
	Delete(ctx context.Context, id int, requestingUserID int, isAdmin bool) error
	List(ctx context.Context) ([]domain.User, error)
}


// 4. PasswordService
type PasswordService interface {
	Hash(password string) (string, error)
	Verify(hashedPassword string, password string) error
}

// 5. TokenService
type TokenService interface {
	GenerateAccessToken(claims *domain.TokenClaims) (string, time.Time, error)
	GenerateRefreshToken(claims *domain.TokenClaims) (string, time.Time, error)
	ValidateToken(tokenString string) (*domain.TokenClaims, error)
	ExtractClaims(tokenString string) (*domain.TokenClaims, error)
	HashToken(token string) string
	VerifyTokenHash(token string, storedTokenHash string) bool
}
