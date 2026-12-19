package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID      uint   `json:"user_id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	Role        string `json:"role"`
	AuthVersion uint   `json:"auth_version"`
	TokenUse    string `json:"token_use,omitempty"`
	RememberMe  bool   `json:"remember_me,omitempty"`
	jwt.RegisteredClaims
}

func (s *AuthService) GenerateToken(u *user.User) (string, error) {
	return s.GenerateTokenForAudience(u, audienceForUser(u))
}

func (s *AuthService) GenerateTokenForAudience(u *user.User, audience string) (string, error) {
	if err := validateTokenAudienceForUser(u, audience); err != nil {
		return "", err
	}
	now := time.Now()
	claims := Claims{
		UserID:      u.ID,
		Email:       u.Email,
		Username:    u.Username,
		Role:        string(auth.NormalizeRole(u.Role)),
		AuthVersion: u.AuthVersion,
		TokenUse:    "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Audience:  jwt.ClaimStrings{audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtCfg.GetJWTExpireDuration())),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	return signClaims(claims, s.jwtCfg.Secret)
}

func (s *AuthService) GenerateRefreshToken(u *user.User) (string, error) {
	return s.IssueRefreshTokenForAudience(u, audienceForUser(u), true)
}

func (s *AuthService) GenerateRefreshTokenWithRememberPreference(u *user.User, rememberMe bool) (string, error) {
	return s.IssueRefreshTokenForAudience(u, audienceForUser(u), rememberMe)
}

func (s *AuthService) GenerateRefreshTokenForAudience(u *user.User, audience string, rememberMe bool) (string, error) {
	return s.IssueRefreshTokenForAudience(u, audience, rememberMe)
}

func (s *AuthService) IssueRefreshTokenForAudience(u *user.User, audience string, rememberMe bool) (string, error) {
	token, tokenID, expiresAt, err := s.generateRefreshToken(u, audience, rememberMe)
	if err != nil {
		return token, err
	}
	if s.refreshTokenStore == nil {
		return "", errors.New("refresh token session store is unavailable")
	}
	if err := s.refreshTokenStore.CreateRefreshTokenSession(u.ID, u.AuthVersion, tokenID, hashRefreshToken(token), audience, time.Now().UTC(), expiresAt); err != nil {
		return "", err
	}
	return token, nil
}

func (s *AuthService) generateRefreshToken(u *user.User, audience string, rememberMe bool) (string, string, time.Time, error) {
	if err := validateTokenAudienceForUser(u, audience); err != nil {
		return "", "", time.Time{}, err
	}
	now := time.Now()
	expiresAt := now.Add(s.jwtCfg.GetRefreshExpireDuration())
	tokenID := uuid.NewString()
	claims := Claims{
		UserID:      u.ID,
		Email:       u.Email,
		Username:    u.Username,
		Role:        string(auth.NormalizeRole(u.Role)),
		AuthVersion: u.AuthVersion,
		TokenUse:    "refresh",
		RememberMe:  rememberMe,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			Audience:  jwt.ClaimStrings{audience},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token, err := signClaims(claims, s.jwtCfg.Secret)
	return token, tokenID, expiresAt, err
}

func (s *AuthService) RevokeRefreshTokensForUser(userID uint) error {
	if s.refreshTokenStore == nil {
		return errors.New("refresh token session store is unavailable")
	}
	return s.refreshTokenStore.RevokeUserAuthSessions(userID, time.Now().UTC())
}

func (s *AuthService) RotateRefreshToken(claims *Claims, rawToken string, currentUser *user.User, audience string) (string, error) {
	if claims == nil || claims.ID == "" || rawToken == "" || currentUser == nil || claims.UserID != currentUser.ID {
		return "", auth.ErrRefreshTokenSessionInvalid
	}
	if !isSupportedTokenAudience(audience) || len(claims.Audience) != 1 || claims.Audience[0] != audience {
		return "", auth.ErrRefreshTokenSessionInvalid
	}
	if currentUser.Status != "active" || currentUser.AuthVersion != claims.AuthVersion {
		return "", errors.New("user account session is no longer active")
	}
	if s.refreshTokenStore == nil {
		return "", errors.New("refresh token session store is unavailable")
	}

	newToken, newTokenID, expiresAt, err := s.generateRefreshToken(currentUser, audience, claims.RememberMe)
	if err != nil {
		return "", err
	}
	issuedAt := time.Now().UTC()
	err = s.refreshTokenStore.RotateRefreshTokenSession(
		claims.ID,
		hashRefreshToken(rawToken),
		audience,
		currentUser.ID,
		claims.AuthVersion,
		newTokenID,
		hashRefreshToken(newToken),
		issuedAt,
		expiresAt,
	)
	if errors.Is(err, auth.ErrRefreshTokenSessionInvalid) {
		if revokeErr := s.RevokeRefreshTokensForUser(currentUser.ID); revokeErr != nil {
			return "", fmt.Errorf("%w: revoke sessions after refresh token reuse: %v", ErrAuthenticationInfrastructure, revokeErr)
		}
	}
	if err != nil {
		return "", err
	}
	return newToken, nil
}

func (s *AuthService) AccessTokenMaxAgeSeconds() int {
	return int(s.jwtCfg.GetJWTExpireDuration().Seconds())
}

func (s *AuthService) RefreshTokenMaxAgeSeconds() int {
	return int(s.jwtCfg.GetRefreshExpireDuration().Seconds())
}

func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtCfg.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func (s *AuthService) ValidateActiveToken(tokenString string, expectedAudience ...string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenUse != "access" {
		return nil, errors.New("invalid access token")
	}
	if err := validateExpectedAudience(claims, expectedAudience); err != nil {
		return nil, err
	}

	currentUser, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		if !repository.IsRecordNotFound(err) {
			return nil, fmt.Errorf("%w: validate access token user: %v", ErrAuthenticationInfrastructure, err)
		}
		return nil, err
	}
	if currentUser.Status != "active" || currentUser.AuthVersion != claims.AuthVersion {
		return nil, errors.New("user account session is no longer active")
	}
	if len(expectedAudience) > 0 {
		if err := validateTokenAudienceForUser(currentUser, expectedAudience[0]); err != nil {
			return nil, err
		}
	}

	claims.Email = currentUser.Email
	claims.Username = currentUser.Username
	claims.Role = string(auth.NormalizeRole(currentUser.Role))
	claims.AuthVersion = currentUser.AuthVersion
	return claims, nil
}

func (s *AuthService) ValidateRefreshToken(tokenString string, expectedAudience ...string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenUse != "refresh" {
		return nil, errors.New("invalid refresh token")
	}
	if err := validateExpectedAudience(claims, expectedAudience); err != nil {
		return nil, err
	}

	currentUser, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		if !repository.IsRecordNotFound(err) {
			return nil, fmt.Errorf("%w: validate refresh token user: %v", ErrAuthenticationInfrastructure, err)
		}
		return nil, err
	}
	if currentUser.Status != "active" || currentUser.AuthVersion != claims.AuthVersion {
		return nil, errors.New("user account session is no longer active")
	}
	if len(expectedAudience) > 0 {
		if err := validateTokenAudienceForUser(currentUser, expectedAudience[0]); err != nil {
			return nil, err
		}
	}

	claims.Email = currentUser.Email
	claims.Username = currentUser.Username
	claims.Role = string(auth.NormalizeRole(currentUser.Role))
	claims.AuthVersion = currentUser.AuthVersion
	return claims, nil
}

func audienceForUser(u *user.User) string {
	if u != nil && auth.IsBackofficeRole(u.Role) {
		return auth.TokenAudienceAdmin
	}
	return auth.TokenAudienceStorefront
}

func validateExpectedAudience(claims *Claims, expected []string) error {
	if len(expected) == 0 {
		return nil
	}
	if len(claims.Audience) != 1 || claims.Audience[0] != expected[0] {
		return errors.New("invalid token audience")
	}
	return nil
}

func isSupportedTokenAudience(audience string) bool {
	return audience == auth.TokenAudienceAdmin || audience == auth.TokenAudienceStorefront
}

func validateTokenAudienceForUser(u *user.User, audience string) error {
	if u == nil || u.ID == 0 || !isSupportedTokenAudience(audience) {
		return errors.New("invalid token audience or user")
	}
	if audience == auth.TokenAudienceAdmin && !auth.IsBackofficeRole(u.Role) {
		return errors.New("admin audience requires a backoffice role")
	}
	if audience == auth.TokenAudienceStorefront && !auth.IsStorefrontRole(u.Role) {
		return errors.New("storefront audience requires a storefront role")
	}
	return nil
}

func signClaims(claims Claims, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func hashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
