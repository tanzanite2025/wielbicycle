package service

import (
	"testing"
	"time"

	"commerce-platform/internal/domain/audit"
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserServiceCreateUserAndAuditLogCommitOrRollbackTogether(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&user.User{}, &audit.AuditLog{}))

	userService := NewUserService(repository.NewUserRepository(db))
	userService.ConfigureAuditRepository(repository.NewAuditRepository(db))
	auditContext := UserMutationAuditContext{
		ActorID: 9, Username: "operator", IPAddress: "192.0.2.10", Method: "POST",
		Path: "/api/admin/users", Action: "create", StartedAt: time.Now().Add(-time.Second),
		Changes: map[string]interface{}{"password_changed": true},
	}
	createdUser, err := userService.CreateUserWithAudit(UserCreateInput{
		Email: "audited-user@example.test", Username: "audited-user", Password: "synthetic-user-password",
		Role: "support", Locale: "en", Status: "active",
	}, "admin", auditContext)
	require.NoError(t, err)
	require.NotZero(t, createdUser.ID)

	var auditLog audit.AuditLog
	require.NoError(t, db.Where("resource_id = ? AND action = ?", createdUser.ID, "create").First(&auditLog).Error)
	require.Equal(t, uint(9), auditLog.UserID)
	require.Contains(t, auditLog.NewValue, "audited-user@example.test")
	require.NotContains(t, auditLog.NewValue, "synthetic-user-password")
	require.Contains(t, auditLog.Changes, "password_changed")

	updateAuditContext := auditContext
	updateAuditContext.Action = "update"
	updatedUser, err := userService.UpdateUserWithAudit(createdUser.ID, 9, "admin", UserUpdateInput{Role: "viewer"}, updateAuditContext)
	require.NoError(t, err)
	require.Equal(t, "viewer", updatedUser.Role)
	require.EqualValues(t, 1, updatedUser.AuthVersion)

	statusAuditContext := auditContext
	statusAuditContext.Action = "status_change"
	require.NoError(t, userService.UpdateUserStatusWithAudit(createdUser.ID, 9, "admin", "suspended", statusAuditContext))
	updatedUser, err = userService.GetBackofficeUser(createdUser.ID)
	require.NoError(t, err)
	require.Equal(t, "suspended", updatedUser.Status)
	require.EqualValues(t, 2, updatedUser.AuthVersion)

	rollbackDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, rollbackDB.AutoMigrate(&user.User{}))
	rollbackService := NewUserService(repository.NewUserRepository(rollbackDB))
	rollbackService.ConfigureAuditRepository(repository.NewAuditRepository(rollbackDB))
	_, err = rollbackService.CreateUserWithAudit(UserCreateInput{
		Email: "rollback-user@example.test", Username: "rollback-user", Password: "synthetic-user-password",
		Role: "support", Locale: "en", Status: "active",
	}, "admin", auditContext)
	require.Error(t, err)

	var accountCount int64
	require.NoError(t, rollbackDB.Model(&user.User{}).Where("email = ?", "rollback-user@example.test").Count(&accountCount).Error)
	require.Zero(t, accountCount)
}
