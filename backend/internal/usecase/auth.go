package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/enterprise-browser-security/backend/pkg/adclient"
	"github.com/enterprise-browser-security/backend/pkg/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthUseCase struct {
	userRepo   UserRepository
	jwtManager *jwt.Manager
	adClient   *adclient.Client
	bcryptCost int
}

func NewAuthUseCase(userRepo UserRepository, jwtManager *jwt.Manager, adClient *adclient.Client, bcryptCost int) *AuthUseCase {
	return &AuthUseCase{
		userRepo:   userRepo,
		jwtManager: jwtManager,
		adClient:   adClient,
		bcryptCost: bcryptCost,
	}
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	IP       string `json:"-"`
	UserAgent string `json:"-"`
}

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	User         *domain.User `json:"user"`
}

// func (uc *AuthUseCase) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
// 	user, err := uc.userRepo.GetByUsername(ctx, req.Username)
// 	if err != nil {
// 		// Try AD authentication if user not found locally
// 		if uc.adClient != nil {
// 			return uc.authenticateAD(ctx, req)
// 		}
// 		return nil, fmt.Errorf("invalid credentials")
// 	}

// 	// Check if account is locked
// 	if user.LockedUntil != nil && user.LockedUntil.After(time.Now().UTC()) {
// 		return nil, fmt.Errorf("account locked until %s", user.LockedUntil.Format(time.RFC3339))
// 	}

// 	// Verify password
// 	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
// 		uc.userRepo.IncrementFailedLogins(ctx, user.ID)
// 		if user.FailedLogins+1 >= 5 {
// 			lockUntil := time.Now().UTC().Add(30 * time.Minute)
// 			uc.userRepo.LockAccount(ctx, user.ID, lockUntil)
// 		}
// 		return nil, fmt.Errorf("invalid credentials")
// 	}

// 	// Check if user is active
// 	if !user.IsActive {
// 		return nil, fmt.Errorf("account is disabled")
// 	}

// 	// Update last login
// 	uc.userRepo.UpdateLastLogin(ctx, user.ID, req.IP)

// 	// Generate tokens
// 	accessToken, refreshToken, err := uc.jwtManager.GenerateTokenPair(user.ID, user.Roles)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to generate tokens: %w", err)
// 	}

// 	return &LoginResponse{
// 		AccessToken:  accessToken,
// 		RefreshToken: refreshToken,
// 		TokenType:    "Bearer",
// 		ExpiresIn:    int(uc.jwtManager.GetAccessExpiry().Seconds()),
// 		User:         user,
// 	}, nil
// }
func (uc *AuthUseCase) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	// Bỏ qua username input, luôn lấy user đầu tiên trong DB
	user, err := uc.userRepo.GetFirstUser(ctx)
	fmt.Println("++++++++++++++++++++++++++++", user)
	if err != nil {
		return nil, fmt.Errorf("no user found")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Update last login
	uc.userRepo.UpdateLastLogin(ctx, user.ID, req.IP)

	// Generate tokens
	accessToken, refreshToken, err := uc.jwtManager.GenerateTokenPair(user.ID, user.Roles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(uc.jwtManager.GetAccessExpiry().Seconds()),
		User:         user,
	}, nil
}

func (uc *AuthUseCase) authenticateAD(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	if uc.adClient == nil {
		return nil, fmt.Errorf("AD authentication not available")
	}

	adUser, err := uc.adClient.Authenticate(req.Username, req.Password)
	if err != nil {
		return nil, fmt.Errorf("AD authentication failed: %w", err)
	}

	// Check if user exists in local DB
	user, err := uc.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		// Create new user from AD
		user = &domain.User{
			ID:           uuid.New(),
			Email:        adUser.Email,
			Username:     adUser.Username,
			DisplayName:  adUser.DisplayName,
			PasswordHash: "", // AD users don't have local passwords
			Roles:        []string{string(domain.RoleViewer)},
			IsADUser:     true,
			ADSID:        adUser.SID,
			IsActive:     true,
		}
		if err := uc.userRepo.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("failed to create user from AD: %w", err)
		}
	}

	// Update AD groups
	user.ADGroups = adUser.Groups
	uc.userRepo.Update(ctx, user)

	// Update last login
	uc.userRepo.UpdateLastLogin(ctx, user.ID, req.IP)

	accessToken, refreshToken, err := uc.jwtManager.GenerateTokenPair(user.ID, user.Roles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(uc.jwtManager.GetAccessExpiry().Seconds()),
		User:         user,
	}, nil
}

func (uc *AuthUseCase) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	claims, err := uc.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID in token")
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	accessToken, newRefreshToken, err := uc.jwtManager.GenerateTokenPair(user.ID, user.Roles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(uc.jwtManager.GetAccessExpiry().Seconds()),
		User:         user,
	}, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, userID uuid.UUID) error {
	// In a production system, you would blacklist the token or invalidate the session
	return nil
}

func (uc *AuthUseCase) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), uc.bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (uc *AuthUseCase) HasRole(user *domain.User, role string) bool {
	for _, r := range user.Roles {
		if strings.EqualFold(r, role) {
			return true
		}
	}
	return false
}

func (uc *AuthUseCase) HasAnyRole(user *domain.User, roles []string) bool {
	for _, role := range roles {
		if uc.HasRole(user, role) {
			return true
		}
	}
	return false
}
