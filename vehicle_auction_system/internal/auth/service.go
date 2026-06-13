package auth

import (
	"context"
	"time"

	"golang.org/x/crypto/bcrypt"
	"vehicle_auction_system/configs"
	appErrors "vehicle_auction_system/internal/shared/errors"
	jwtPkg "vehicle_auction_system/pkg/jwt"
	"vehicle_auction_system/pkg/logger"
)

type Service interface {
	Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*AuthResponse, error)
	ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error
	GetProfile(ctx context.Context, userID string) (*UserResponse, error)
	Logout(ctx context.Context, refreshToken string) error
}

type service struct {
	repo       Repository
	jwtManager *jwtPkg.JWTManager
	cfg        *configs.Config
}

func NewService(repo Repository, jwtManager *jwtPkg.JWTManager, cfg *configs.Config) Service {
	return &service{
		repo:       repo,
		jwtManager: jwtManager,
		cfg:        cfg,
	}
}

func (s *service) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	// Check if email already exists
	existingUser, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		logger.Log.Errorf("Failed to check email: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if existingUser != nil {
		return nil, appErrors.ErrEmailAlreadyExists
	}

	// Check if phone already exists
	existingUser, err = s.repo.GetUserByPhone(ctx, req.Phone)
	if err != nil {
		logger.Log.Errorf("Failed to check phone: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if existingUser != nil {
		return nil, appErrors.ErrPhoneAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Log.Errorf("Failed to hash password: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Create user
	user := &User{
		FullName:      req.FullName,
		Email:         req.Email,
		Phone:         req.Phone,
		PasswordHash:  string(hashedPassword),
		Role:          RoleBuyer,
		Status:        StatusActive,
		EmailVerified: false,
		PhoneVerified: false,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		logger.Log.Errorf("Failed to create user: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Generate tokens
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		logger.Log.Errorf("Failed to generate tokens: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Save refresh token
	refreshToken := &RefreshToken{
		UserID:    user.ID,
		Token:     tokenPair.RefreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshExpiry),
	}
	if err := s.repo.SaveRefreshToken(ctx, refreshToken); err != nil {
		logger.Log.Errorf("Failed to save refresh token: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return &AuthResponse{
		User:         ToUserResponse(user),
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt,
	}, nil
}

func (s *service) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		logger.Log.Errorf("Failed to get user: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if user == nil {
		return nil, appErrors.ErrInvalidCredentials
	}

	// Check if user is blocked
	if user.Status == StatusBlocked {
		return nil, appErrors.Forbidden("Your account has been blocked")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, appErrors.ErrInvalidCredentials
	}

	// Generate tokens
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		logger.Log.Errorf("Failed to generate tokens: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Save refresh token
	refreshToken := &RefreshToken{
		UserID:    user.ID,
		Token:     tokenPair.RefreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshExpiry),
	}
	if err := s.repo.SaveRefreshToken(ctx, refreshToken); err != nil {
		logger.Log.Errorf("Failed to save refresh token: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return &AuthResponse{
		User:         ToUserResponse(user),
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt,
	}, nil
}

func (s *service) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*AuthResponse, error) {
	// Validate refresh token
	userID, err := s.jwtManager.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, appErrors.ErrTokenInvalid
	}

	// Check if token exists in DB
	storedToken, err := s.repo.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		logger.Log.Errorf("Failed to get refresh token: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if storedToken == nil {
		return nil, appErrors.ErrTokenInvalid
	}

	// Check if token is expired
	if storedToken.ExpiresAt.Before(time.Now()) {
		_ = s.repo.DeleteRefreshToken(ctx, req.RefreshToken)
		return nil, appErrors.ErrTokenExpired
	}

	// Get user
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if user == nil {
		return nil, appErrors.ErrUserNotFound
	}

	// Delete old refresh token
	_ = s.repo.DeleteRefreshToken(ctx, req.RefreshToken)

	// Generate new token pair
	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		logger.Log.Errorf("Failed to generate tokens: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Save new refresh token
	newRefreshToken := &RefreshToken{
		UserID:    user.ID,
		Token:     tokenPair.RefreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshExpiry),
	}
	if err := s.repo.SaveRefreshToken(ctx, newRefreshToken); err != nil {
		logger.Log.Errorf("Failed to save refresh token: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return &AuthResponse{
		User:         ToUserResponse(user),
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt,
	}, nil
}

func (s *service) ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user: %v", err)
		return appErrors.ErrInternalServer
	}
	if user == nil {
		return appErrors.ErrUserNotFound
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return appErrors.ErrInvalidCredentials
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		logger.Log.Errorf("Failed to hash password: %v", err)
		return appErrors.ErrInternalServer
	}

	if err := s.repo.UpdatePassword(ctx, userID, string(hashedPassword)); err != nil {
		logger.Log.Errorf("Failed to update password: %v", err)
		return appErrors.ErrInternalServer
	}

	// Invalidate all refresh tokens
	_ = s.repo.DeleteUserRefreshTokens(ctx, userID)

	return nil
}

func (s *service) GetProfile(ctx context.Context, userID string) (*UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if user == nil {
		return nil, appErrors.ErrUserNotFound
	}

	resp := ToUserResponse(user)
	return &resp, nil
}

func (s *service) Logout(ctx context.Context, refreshToken string) error {
	return s.repo.DeleteRefreshToken(ctx, refreshToken)
}
