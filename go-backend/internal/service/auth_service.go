package service

import (
	"errors"
	"fmt"
	"time"

	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/resilience"
	"commerce-platform/internal/repository"
)

type UserRepository interface {
	Create(u *user.User) error
	FindByEmail(email string) (*user.User, error)
	FindByUsername(username string) (*user.User, error)
	FindByID(id uint) (*user.User, error)
	Update(u *user.User) error
	Delete(id uint) error
	List(offset, limit int) ([]user.User, int64, error)
}

var (
	ErrInvalidCredentials           = errors.New("invalid credentials")
	ErrUserAccountInactive          = errors.New("user account is not active")
	ErrEmailAlreadyExists           = errors.New("email already exists")
	ErrUsernameAlreadyExists        = errors.New("username already exists")
	ErrRegistrationConflict         = errors.New("email or username already exists")
	ErrAuthenticationInfrastructure = errors.New("authentication infrastructure failure")
)

type AuthService struct {
	userRepo                UserRepository
	refreshTokenStore       RefreshTokenSessionStore
	jwtCfg                  config.JWTConfig
	oauthCfg                config.OAuthConfig
	googleOAuthHTTPClient   *resilience.HTTPClient
	googleTokenInfoEndpoint string
}

type RefreshTokenSessionStore interface {
	CreateRefreshTokenSession(userID, authVersion uint, tokenID, tokenHash, audience string, issuedAt, expiresAt time.Time) error
	RotateRefreshTokenSession(oldTokenID, oldTokenHash, audience string, userID, authVersion uint, newTokenID, newTokenHash string, issuedAt, expiresAt time.Time) error
	RevokeUserAuthSessions(userID uint, now time.Time) error
}

func NewAuthService(userRepo UserRepository, jwtCfg config.JWTConfig, oauthCfg ...config.OAuthConfig) *AuthService {
	oauthConfig := config.OAuthConfig{}
	if len(oauthCfg) > 0 {
		oauthConfig = oauthCfg[0]
	}
	return &AuthService{
		userRepo:                userRepo,
		jwtCfg:                  jwtCfg,
		oauthCfg:                oauthConfig,
		googleTokenInfoEndpoint: googleTokenInfoEndpoint,
	}
}

func (s *AuthService) ConfigureRefreshTokenSessionStore(store RefreshTokenSessionStore) {
	if s != nil {
		s.refreshTokenStore = store
	}
}

// Register 用户注册
func (s *AuthService) Register(email, username, password string) (*user.User, error) {
	if _, err := s.userRepo.FindByEmail(email); err == nil {
		return nil, ErrEmailAlreadyExists
	} else if !repository.IsRecordNotFound(err) {
		return nil, fmt.Errorf("%w: check email availability: %v", ErrAuthenticationInfrastructure, err)
	}

	if _, err := s.userRepo.FindByUsername(username); err == nil {
		return nil, ErrUsernameAlreadyExists
	} else if !repository.IsRecordNotFound(err) {
		return nil, fmt.Errorf("%w: check username availability: %v", ErrAuthenticationInfrastructure, err)
	}

	// 创建用户
	u := &user.User{
		Email:    email,
		Username: username,
		Role:     "user",
		Status:   "active",
	}

	if err := u.HashPassword(password); err != nil {
		return nil, err
	}

	if err := s.userRepo.Create(u); err != nil {
		if repository.IsDuplicatedKey(err) {
			return nil, ErrRegistrationConflict
		}
		return nil, fmt.Errorf("%w: create user: %v", ErrAuthenticationInfrastructure, err)
	}

	return u, nil
}

// Login 用户登录
func (s *AuthService) Login(emailOrUsername, password string) (string, *user.User, error) {
	u, err := s.userRepo.FindByEmail(emailOrUsername)
	if err != nil && !repository.IsRecordNotFound(err) {
		return "", nil, fmt.Errorf("%w: find user by email: %v", ErrAuthenticationInfrastructure, err)
	}
	if repository.IsRecordNotFound(err) {
		u, err = s.userRepo.FindByUsername(emailOrUsername)
		if err != nil {
			if repository.IsRecordNotFound(err) {
				return "", nil, ErrInvalidCredentials
			}
			return "", nil, fmt.Errorf("%w: find user by username: %v", ErrAuthenticationInfrastructure, err)
		}
	}
	if u == nil {
		return "", nil, fmt.Errorf("%w: user repository returned an empty account", ErrAuthenticationInfrastructure)
	}

	// 验证密码
	if !u.CheckPassword(password) {
		return "", nil, ErrInvalidCredentials
	}

	// 检查用户状态
	if u.Status != "active" {
		return "", nil, ErrUserAccountInactive
	}

	// 生成JWT
	token, err := s.GenerateToken(u)
	if err != nil {
		return "", nil, err
	}

	return token, u, nil
}

// GetUserByID 根据ID获取用户
func (s *AuthService) GetUserByID(id uint) (*user.User, error) {
	u, err := s.userRepo.FindByID(id)
	if err != nil && !repository.IsRecordNotFound(err) {
		return nil, fmt.Errorf("%w: find user by ID: %v", ErrAuthenticationInfrastructure, err)
	}
	return u, err
}
