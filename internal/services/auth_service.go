package services

import (
	"context"
	"errors"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
)

type authService struct {
	userRepo        ports.UserRepository
	refreshTokenRepo ports.RefreshTokenRepository
	passwordService ports.PasswordService
	tokenService    ports.TokenService
}

func NewAuthService(
	userRepo ports.UserRepository,
	refreshTokenRepo ports.RefreshTokenRepository,
	passpasswordService ports.PasswordService,
	tokenService ports.TokenService,
) ports.AuthService {
	return &authService{
		userRepo:        userRepo,
		refreshTokenRepo: refreshTokenRepo,
		passwordService: passpasswordService,
		tokenService:    tokenService,
	}
}

func (s *authService) Register(ctx context.Context, email string, password string, fullName string, role domain.Role) (*domain.User, error) {
	hashedPassword, err := s.passwordService.Hash(password)
	if err != nil {
		return nil, err
	}
	return s.userRepo.Create(ctx, email, hashedPassword, fullName, role)
}

func (s *authService) Login(ctx context.Context, email string, password string) (*domain.AuthTokens, *domain.User, error) {
	// check user exists
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	if err := s.passwordService.Verify(user.PasswordHash, password); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	claims := &domain.TokenClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
	}

	accessToken, accessExpiresAt, err := s.tokenService.GenerateAccessToken(claims)
	if err != nil {
		return nil, nil, err
	}

	refreshToken, refreshExpiresAt, err := s.tokenService.GenerateRefreshToken(claims)
	if err != nil {
		return nil, nil, err
	}

	// Hash the refreshToken before storing into db
	tokenHash := s.tokenService.HashToken(refreshToken)

	// store the refreshTokenHash for that user in the db
	_, err = s.refreshTokenRepo.Create(ctx, user.ID, tokenHash, refreshExpiresAt) // 7 days
	if err != nil {
		return nil, nil, err
	}

	// Return the tokens to the user
	tokens := &domain.AuthTokens{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
		ExpiresAt: accessExpiresAt, // 15 minute
		TokenType: "Bearer",
	}

	return tokens, user, nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthTokens, error) {
	// Hash the token to look it up in the database
	tokenHash := s.tokenService.HashToken(refreshToken)

	// check tokenHash present in the db or not
	storedRefreshToken, err := s.refreshTokenRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// check if the refresh token is expired
	if storedRefreshToken.IsExpired() {
		return nil, errors.New("refresh token expired")
	}

	// check if token is revoked
	if storedRefreshToken.IsRevoked() {
		return nil, errors.New("refresh token revoked")
	}

	// extract the claims from the JWT token 
	claims, err := s.tokenService.ExtractClaims(refreshToken)

	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// verify that user still active and exists 
	user, err := s.userRepo.GetById(ctx, claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// generate new access and refresh tokens 
	newRefreshToken, newRefreshExpiresAt, err := s.tokenService.GenerateRefreshToken(claims)
	if err != nil {
		return nil, err
	}

	// Revoke old token 
	if err := s.refreshTokenRepo.RevokeByTokenHash(ctx, tokenHash); err != nil {
		return nil, err
	}

	// Hash the new refreshToken before storing into db
	newTokenHash := s.tokenService.HashToken(newRefreshToken)

	// store the new refreshTokenHash for that user in the db
	_, err = s.refreshTokenRepo.Create(ctx, user.ID, newTokenHash, newRefreshExpiresAt)
	if err != nil {
		return nil, err
	}

	newAccessToken, newAccessExpiresAt, err := s.tokenService.GenerateAccessToken(claims)
	if err != nil {
		return nil, err
	}

	// return new tokens to the user
	tokens := &domain.AuthTokens{
		AccessToken: newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt: newAccessExpiresAt,
		TokenType: "Bearer",
	}

	return tokens, nil
}
func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	// Hash the token to find it in database
	tokenHash := s.tokenService.HashToken(refreshToken)
	return s.refreshTokenRepo.RevokeByTokenHash(ctx, tokenHash)
}
func (s *authService) ValidateToken(ctx context.Context, token string) (*domain.TokenClaims, error) {
	return s.tokenService.ValidateToken(token)
}