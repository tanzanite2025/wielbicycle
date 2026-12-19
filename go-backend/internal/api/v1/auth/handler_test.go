package auth

import (
	"bytes"
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/securecookie"
	"commerce-platform/internal/service"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type inMemoryRefreshTokenSession struct {
	UserID    uint
	TokenHash string
	Audience  string
	ExpiresAt time.Time
	Consumed  bool
	Revoked   bool
}

type inMemoryRefreshTokenSessionStore struct {
	mutex    sync.Mutex
	sessions map[string]inMemoryRefreshTokenSession
}

func newInMemoryRefreshTokenSessionStore() *inMemoryRefreshTokenSessionStore {
	return &inMemoryRefreshTokenSessionStore{sessions: make(map[string]inMemoryRefreshTokenSession)}
}

func (store *inMemoryRefreshTokenSessionStore) CreateRefreshTokenSession(userID, authVersion uint, tokenID, tokenHash, audience string, issuedAt, expiresAt time.Time) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.sessions[tokenID] = inMemoryRefreshTokenSession{UserID: userID, TokenHash: tokenHash, Audience: audience, ExpiresAt: expiresAt}
	return nil
}

func (store *inMemoryRefreshTokenSessionStore) RotateRefreshTokenSession(oldTokenID, oldTokenHash, audience string, userID, authVersion uint, newTokenID, newTokenHash string, issuedAt, expiresAt time.Time) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	current, exists := store.sessions[oldTokenID]
	if !exists || current.TokenHash != oldTokenHash || current.UserID != userID || current.Audience != audience || current.Consumed || current.Revoked || !current.ExpiresAt.After(issuedAt) {
		return auth.ErrRefreshTokenSessionInvalid
	}
	current.Consumed = true
	store.sessions[oldTokenID] = current
	store.sessions[newTokenID] = inMemoryRefreshTokenSession{UserID: userID, TokenHash: newTokenHash, Audience: audience, ExpiresAt: expiresAt}
	return nil
}

func (store *inMemoryRefreshTokenSessionStore) RevokeUserAuthSessions(userID uint, now time.Time) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	for tokenID, session := range store.sessions {
		if session.UserID == userID {
			session.Revoked = true
			store.sessions[tokenID] = session
		}
	}
	return nil
}

// MockUserRepository for testing
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(u *user.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *MockUserRepository) FindByEmail(email string) (*user.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockUserRepository) FindByUsername(username string) (*user.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockUserRepository) FindByID(id uint) (*user.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *MockUserRepository) Update(u *user.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserRepository) List(offset, limit int) ([]user.User, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]user.User), args.Get(1).(int64), args.Error(2)
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestRegisterHandler(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtCfg := config.JWTConfig{
		Secret:             "test-secret",
		ExpireHours:        24,
		RefreshExpireHours: 168,
	}
	authService := service.NewAuthService(mockRepo, jwtCfg)
	handler := NewHandler(authService)

	router := setupTestRouter()
	router.POST("/register", handler.Register)

	// 准备请求
	reqBody := RegisterRequest{
		Email:    "test@example.com",
		Username: "testuser",
		Password: "password123",
	}
	jsonBody, _ := json.Marshal(reqBody)

	mockRepo.On("FindByEmail", "test@example.com").Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("FindByUsername", "testuser").Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.AnythingOfType("*user.User")).Return(nil)

	// 发送请求
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "POST", "/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "Created successfully", response["message"])
	assert.NotNil(t, response["data"])
	mockRepo.AssertExpectations(t)
}

func TestRegisterHoneypotSilentlyDropsBeforeAuthService(t *testing.T) {
	handler := NewHandler(nil)
	router := setupTestRouter()
	router.POST("/register", handler.Register)

	body := `{"email":"bot@example.test","username":"bot-user","password":"password123","corporate_website":"https://spam.example.test"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Empty(t, w.Result().Cookies())
}

func TestLoginHandler(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtCfg := config.JWTConfig{
		Secret:             "test-secret",
		ExpireHours:        24,
		RefreshExpireHours: 168,
	}
	authService := service.NewAuthService(mockRepo, jwtCfg)
	authService.ConfigureRefreshTokenSessionStore(newInMemoryRefreshTokenSessionStore())
	handler := NewHandler(authService)

	router := setupTestRouter()
	router.POST("/login", handler.Login)

	// 创建测试用户
	testUser := &user.User{
		ID:       1,
		Email:    "test@example.com",
		Username: "testuser",
		Role:     "user",
		Status:   "active",
	}
	testUser.HashPassword("password123")

	// 准备请求
	reqBody := LoginRequest{
		EmailOrUsername: "test@example.com",
		Password:        "password123",
		RememberMe:      true,
	}
	jsonBody, _ := json.Marshal(reqBody)

	mockRepo.On("FindByEmail", "test@example.com").Return(testUser, nil)

	// 发送请求
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), "POST", "/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.NotNil(t, response["data"])
	cookies := w.Result().Cookies()
	assert.Len(t, cookies, 3)
	cookieMaxAges := make(map[string]int, len(cookies))
	for _, cookie := range cookies {
		cookieMaxAges[cookie.Name] = cookie.MaxAge
	}
	assert.Equal(t, 24*60*60, cookieMaxAges[securecookie.StorefrontAuthTokenCookie])
	assert.Equal(t, 168*60*60, cookieMaxAges[securecookie.StorefrontRefreshTokenCookie])
	assert.Equal(t, 168*60*60, cookieMaxAges[securecookie.StorefrontCSRFTokenCookie])
	mockRepo.AssertExpectations(t)
}

func TestRefreshTokenHandlerPreservesRememberPreference(t *testing.T) {
	for _, rememberMe := range []bool{false, true} {
		t.Run(map[bool]string{false: "session cookies", true: "remembered cookies"}[rememberMe], func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			authService := service.NewAuthService(mockRepo, config.JWTConfig{
				Secret:             "test-secret",
				ExpireHours:        24,
				RefreshExpireHours: 168,
			})
			refreshTokenSessionStore := newInMemoryRefreshTokenSessionStore()
			authService.ConfigureRefreshTokenSessionStore(refreshTokenSessionStore)
			testUser := &user.User{
				ID:       1,
				Email:    "test@example.com",
				Username: "testuser",
				Role:     "user",
				Status:   "active",
			}
			refreshToken, err := authService.IssueRefreshTokenForAudience(testUser, auth.TokenAudienceStorefront, rememberMe)
			assert.NoError(t, err)

			mockRepo.On("FindByID", uint(1)).Return(testUser, nil).Twice()
			handler := NewHandler(authService)
			router := setupTestRouter()
			router.POST("/refresh", handler.RefreshToken)

			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/refresh", nil)
			request.AddCookie(&http.Cookie{Name: securecookie.StorefrontRefreshTokenCookie, Value: refreshToken})
			responseRecorder := httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, request)

			assert.Equal(t, http.StatusOK, responseRecorder.Code)
			cookies := responseRecorder.Result().Cookies()
			assert.Len(t, cookies, 3)
			cookieMaxAges := make(map[string]int, len(cookies))
			for _, cookie := range cookies {
				cookieMaxAges[cookie.Name] = cookie.MaxAge
			}

			expectedAuthMaxAge := 0
			expectedRefreshMaxAge := 0
			if rememberMe {
				expectedAuthMaxAge = 24 * 60 * 60
				expectedRefreshMaxAge = 168 * 60 * 60
			}
			assert.Equal(t, expectedAuthMaxAge, cookieMaxAges[securecookie.StorefrontAuthTokenCookie])
			assert.Equal(t, expectedRefreshMaxAge, cookieMaxAges[securecookie.StorefrontRefreshTokenCookie])
			assert.Equal(t, expectedRefreshMaxAge, cookieMaxAges[securecookie.StorefrontCSRFTokenCookie])

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestLoginHoneypotSilentlyDropsBeforeAuthService(t *testing.T) {
	handler := NewHandler(nil)
	router := setupTestRouter()
	router.POST("/login", handler.Login)

	body := `{"email_or_username":"bot@example.test","password":"password123","corporate_website":"https://spam.example.test"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Result().Cookies())
}

func TestLoginHandlerAllowsProductionTestUserInStorefront(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authService := service.NewAuthService(mockRepo, config.JWTConfig{
		Secret:             "test-secret",
		ExpireHours:        24,
		RefreshExpireHours: 168,
	})
	authService.ConfigureRefreshTokenSessionStore(newInMemoryRefreshTokenSessionStore())
	handler := NewHandler(authService)

	router := setupTestRouter()
	router.POST("/login", handler.Login)

	testUser := &user.User{
		ID:       2,
		Email:    "production-test@example.com",
		Username: "production-test",
		Role:     "test_user",
		Status:   "active",
	}
	assert.NoError(t, testUser.HashPassword("password123"))
	mockRepo.On("FindByEmail", testUser.Email).Return(testUser, nil)

	body, err := json.Marshal(LoginRequest{
		EmailOrUsername: testUser.Email,
		Password:        "password123",
	})
	assert.NoError(t, err)

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "/login", bytes.NewReader(body))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var payload struct {
		Data struct {
			User struct {
				Role string `json:"role"`
			} `json:"user"`
		} `json:"data"`
	}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &payload))
	assert.Equal(t, "test_user", payload.Data.User.Role)
	mockRepo.AssertExpectations(t)
}

func TestGetProfileHandlerReturnsNoContentWithoutSession(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authService := service.NewAuthService(mockRepo, config.JWTConfig{Secret: "test-secret"})
	handler := NewHandler(authService)

	router := setupTestRouter()
	router.GET("/profile", handler.GetProfile)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/profile", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, w.Body.String())
	mockRepo.AssertNotCalled(t, "FindByID", mock.Anything)
}

func TestGetProfileHandlerReturnsAuthenticatedUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authService := service.NewAuthService(mockRepo, config.JWTConfig{Secret: "test-secret"})
	handler := NewHandler(authService)

	testUser := &user.User{
		ID:       7,
		Email:    "returning@example.com",
		Username: "returning-user",
		Role:     "user",
		Status:   "active",
	}
	mockRepo.On("FindByID", uint(7)).Return(testUser, nil).Once()

	router := setupTestRouter()
	router.GET("/profile", func(c *gin.Context) {
		c.Set("user_id", uint(7))
		c.Next()
	}, handler.GetProfile)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/profile", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var payload map[string]interface{}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &payload))
	data, ok := payload["data"].(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, float64(7), data["id"])
	mockRepo.AssertExpectations(t)
}
