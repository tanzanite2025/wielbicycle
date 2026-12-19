package repository

import (
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db                                         *gorm.DB
	validateCustomerServiceAvatarBeforeBinding func(context.Context, string) error
}

func (r *UserRepository) WithContext(ctx context.Context) *UserRepository {
	if ctx == nil {
		ctx = context.Background()
	}
	clonedValue := *r
	clonedValue.db = r.db.WithContext(ctx)
	return &clonedValue
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	clonedValue := *r
	clonedValue.db = tx
	return &clonedValue
}

func (r *UserRepository) WithAuditTransaction(callback func(*UserRepository, *AuditRepository) error) error {
	if r == nil || r.db == nil || callback == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		return callback(r.WithTx(tx), NewAuditRepository(tx))
	})
}

// Create 创建用户
func (r *UserRepository) Create(u *user.User) error {
	return r.db.Create(u).Error
}

// FindByID 根据ID查找用户
func (r *UserRepository) FindByID(id uint) (*user.User, error) {
	if id == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var u user.User
	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindBackofficeAccountForUpdate(id uint) (*user.User, error) {
	if id == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var account user.User
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND LOWER(role) IN ?", id, auth.BackofficeRoleNames()).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *UserRepository) FindByIDs(ids []uint) ([]user.User, error) {
	ids = uniqueUintValues(ids)
	if len(ids) == 0 {
		return []user.User{}, nil
	}

	var users []user.User
	err := r.db.Where("id IN ?", ids).Find(&users).Error
	return users, err
}

// FindByEmail 根据邮箱查找用户
func (r *UserRepository) FindByEmail(email string) (*user.User, error) {
	var u user.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByUsername 根据用户名查找用户
func (r *UserRepository) FindByUsername(username string) (*user.User, error) {
	var u user.User
	err := r.db.Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Update 更新用户
func (r *UserRepository) Update(u *user.User) error {
	return r.db.Save(u).Error
}

// Delete 删除用户（软删除）
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&user.User{}, id).Error
}

// DeleteBackofficeAccount deletes one account only while it still has a
// backoffice role.
func (r *UserRepository) DeleteBackofficeAccount(id uint) error {
	result := r.db.Where("id = ? AND LOWER(role) IN ?", id, auth.BackofficeRoleNames()).Delete(&user.User{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateBackofficeAccount saves one account only while it still has a
// backoffice role.
func (r *UserRepository) UpdateBackofficeAccount(account *user.User) error {
	if account == nil || account.ID == 0 {
		return gorm.ErrRecordNotFound
	}
	result := r.db.Model(&user.User{}).
		Where("id = ? AND LOWER(role) IN ?", account.ID, auth.BackofficeRoleNames()).
		Updates(map[string]any{
			"email":        account.Email,
			"username":     account.Username,
			"password":     account.Password,
			"first_name":   account.FirstName,
			"last_name":    account.LastName,
			"role":         account.Role,
			"auth_version": account.AuthVersion,
			"locale":       account.Locale,
			"status":       account.Status,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// DeleteBackofficeAccounts deletes a validated set of backoffice accounts in
// one transaction. The role predicate prevents a customer account from being
// deleted if its role changes between validation and deletion.
func (r *UserRepository) DeleteBackofficeAccounts(ids []uint) (int, error) {
	ids = uniqueUintValues(ids)
	if len(ids) == 0 {
		return 0, nil
	}

	deleted := 0
	err := r.db.Transaction(func(tx *gorm.DB) error {
		query := tx.Where("id IN ? AND LOWER(role) IN ?", ids, auth.BackofficeRoleNames())
		var matching int64
		if err := query.Model(&user.User{}).Count(&matching).Error; err != nil {
			return err
		}
		if matching != int64(len(ids)) {
			return gorm.ErrRecordNotFound
		}

		result := query.Delete(&user.User{})
		if result.Error != nil {
			return result.Error
		}
		deleted = int(result.RowsAffected)
		if deleted != len(ids) {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	return deleted, err
}

// List 获取用户列表
func (r *UserRepository) List(offset, limit int) ([]user.User, int64, error) {
	var users []user.User
	var total int64

	if err := r.db.Model(&user.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Offset(offset).Limit(limit).Find(&users).Error
	return users, total, err
}

// FindAllWithFilters 根据筛选条件获取用户列表
func (r *UserRepository) FindAllWithFilters(page, pageSize int, role, status, search string) ([]user.User, int64, error) {
	query := r.db.Model(&user.User{})
	if role != "" {
		query = query.Where("role = ?", role)
	}
	return r.findUsersWithFilters(query, page, pageSize, status, search)
}

// FindAllBackofficeAccountsWithFilters returns accounts that can access the
// backoffice login. Storefront customer roles are deliberately excluded even
// when the caller does not provide a role filter.
func (r *UserRepository) FindAllBackofficeAccountsWithFilters(page, pageSize int, role, status, search string) ([]user.User, int64, error) {
	query := r.db.Model(&user.User{}).Where("LOWER(role) IN ?", auth.BackofficeRoleNames())
	if role != "" {
		query = query.Where("LOWER(role) = ?", strings.ToLower(strings.TrimSpace(role)))
	}
	return r.findUsersWithFilters(query, page, pageSize, status, search)
}

// FindAllCustomerAccountsWithFilters returns every non-backoffice account,
// including legacy roles that normalize to storefront users.
func (r *UserRepository) FindAllCustomerAccountsWithFilters(page, pageSize int, status, search string) ([]user.User, int64, error) {
	query := r.db.Model(&user.User{}).Where("COALESCE(LOWER(role), '') NOT IN ?", auth.BackofficeRoleNames())
	return r.findUsersWithFilters(query, page, pageSize, status, search)
}

func (r *UserRepository) findUsersWithFilters(query *gorm.DB, page, pageSize int, status, search string) ([]user.User, int64, error) {
	var users []user.User
	var total int64

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		query = query.Where("email LIKE ? OR username LIKE ? OR first_name LIKE ? OR last_name LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users).Error
	return users, total, err
}

func (r *UserRepository) FindCustomerServiceAgents(limit int) ([]user.User, error) {
	var users []user.User
	if limit < 1 || limit > 100 {
		limit = 50
	}

	err := r.db.Where("status = ?", "active").
		Where("role IN ?", []string{"admin", "manager", "support"}).
		Order("role ASC, created_at ASC").
		Limit(limit).
		Find(&users).Error
	return users, err
}

func (r *UserRepository) FindCustomerServiceAgentProfiles(limit int) ([]user.AgentProfile, error) {
	var profiles []user.AgentProfile
	if limit < 1 || limit > 100 {
		limit = 50
	}

	err := r.db.Preload("User").
		Preload("Groups", activeCustomerServiceAgentGroupsPreload).
		Joins("JOIN users ON users.id = customer_service_agent_profiles.user_id").
		Where("customer_service_agent_profiles.status = ?", "active").
		Where("users.status = ?", "active").
		Where("users.role IN ?", []string{"admin", "manager", "support"}).
		Order("customer_service_agent_profiles.created_at ASC, customer_service_agent_profiles.id ASC").
		Limit(limit).
		Find(&profiles).Error
	return profiles, err
}

func (r *UserRepository) FindAllCustomerServiceAgentProfiles(limit int) ([]user.AgentProfile, error) {
	var profiles []user.AgentProfile
	if limit < 1 || limit > 500 {
		limit = 100
	}

	err := r.db.Preload("User").
		Preload("Groups", allCustomerServiceAgentGroupsPreload).
		Order("customer_service_agent_profiles.created_at ASC, customer_service_agent_profiles.id ASC").
		Limit(limit).
		Find(&profiles).Error
	return profiles, err
}

func (r *UserRepository) FindCustomerServiceAgentProfileByUserID(userID uint) (*user.AgentProfile, error) {
	var profile user.AgentProfile
	err := r.db.Preload("User").
		Where("user_id = ?", userID).
		First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *UserRepository) FindCustomerServiceAgentProfileByUserIDWithGroups(userID uint) (*user.AgentProfile, error) {
	var profile user.AgentProfile
	err := r.db.Preload("User").
		Preload("Groups", allCustomerServiceAgentGroupsPreload).
		Where("user_id = ?", userID).
		First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *UserRepository) FindCustomerServiceAgentProfileGroupIDsByUserID(userID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Table("customer_service_agent_group_members AS members").
		Select("members.group_id").
		Joins("JOIN customer_service_agent_profiles AS profiles ON profiles.id = members.agent_profile_id").
		Joins("JOIN customer_service_agent_groups AS groups ON groups.id = members.group_id").
		Where("profiles.user_id = ? AND groups.status = ?", userID, "active").
		Order("groups.sort_order ASC, groups.name ASC, groups.id ASC").
		Scan(&ids).Error
	return ids, err
}

func (r *UserRepository) FindCustomerServiceAgentProfileByAgentID(agentID string) (*user.AgentProfile, error) {
	var profile user.AgentProfile
	err := r.db.Preload("User").
		Preload("Groups", allCustomerServiceAgentGroupsPreload).
		Where("agent_id = ?", agentID).
		First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *UserRepository) CreateCustomerServiceAgentProfile(profile *user.AgentProfile) error {
	if profile == nil || strings.TrimSpace(profile.Avatar) != "" {
		return ErrCustomerServiceAvatarMustUseOwningLifecycle
	}
	return r.db.Create(profile).Error
}

func (r *UserRepository) UpdateCustomerServiceAgentProfile(profile *user.AgentProfile) error {
	if profile == nil || profile.ID == 0 {
		return gorm.ErrRecordNotFound
	}
	// A previously read profile may carry an avatar that has since been removed
	// or replaced. Contact/status edits never restore that stale object binding.
	result := r.db.Model(&user.AgentProfile{}).Where("id = ?", profile.ID).Updates(map[string]any{
		"agent_id": profile.AgentID, "user_id": profile.UserID, "name": profile.Name,
		"email": profile.Email, "whats_app": profile.WhatsApp, "status": profile.Status,
		"online_status": profile.OnlineStatus, "last_active_at": profile.LastActiveAt, "last_login": profile.LastLogin,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *UserRepository) FindCustomerServiceAgentGroups(limit int, includeInactive bool) ([]user.AgentGroup, error) {
	var groups []user.AgentGroup
	if limit < 1 || limit > 500 {
		limit = 100
	}

	query := r.db.Model(&user.AgentGroup{})
	if !includeInactive {
		query = query.Where("status = ?", "active")
	}
	err := query.Order("sort_order ASC, name ASC, id ASC").Limit(limit).Find(&groups).Error
	return groups, err
}

func (r *UserRepository) FindCustomerServiceAgentGroupByID(id uint) (*user.AgentGroup, error) {
	var group user.AgentGroup
	if err := r.db.First(&group, id).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *UserRepository) FindCustomerServiceAgentGroupByCode(code string) (*user.AgentGroup, error) {
	var group user.AgentGroup
	code = normalizeCustomerServiceAgentGroupCode(code)
	if err := r.db.Where("code = ?", code).First(&group).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *UserRepository) FindCustomerServiceAgentGroupsByIDs(ids []uint) ([]user.AgentGroup, error) {
	ids = uniqueUintValues(ids)
	if len(ids) == 0 {
		return []user.AgentGroup{}, nil
	}

	var groups []user.AgentGroup
	err := r.db.Where("id IN ?", ids).Order("sort_order ASC, name ASC, id ASC").Find(&groups).Error
	return groups, err
}

func (r *UserRepository) CreateCustomerServiceAgentGroup(group *user.AgentGroup) error {
	return r.db.Create(group).Error
}

func (r *UserRepository) UpdateCustomerServiceAgentGroup(group *user.AgentGroup) error {
	return r.db.Save(group).Error
}

func (r *UserRepository) DeleteCustomerServiceAgentGroup(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", id).Delete(&user.AgentGroupMember{}).Error; err != nil {
			return err
		}
		return tx.Delete(&user.AgentGroup{}, id).Error
	})
}

func (r *UserRepository) ReplaceCustomerServiceAgentProfileGroups(profileID uint, groupIDs []uint) error {
	groupIDs = uniqueUintValues(groupIDs)
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("agent_profile_id = ?", profileID).Delete(&user.AgentGroupMember{}).Error; err != nil {
			return err
		}
		if len(groupIDs) == 0 {
			return nil
		}

		var groups []user.AgentGroup
		if err := tx.Where("id IN ?", groupIDs).Find(&groups).Error; err != nil {
			return err
		}
		if len(groups) != len(groupIDs) {
			return ErrRecordNotFound
		}

		members := make([]user.AgentGroupMember, 0, len(groupIDs))
		for _, groupID := range groupIDs {
			members = append(members, user.AgentGroupMember{
				GroupID:        groupID,
				AgentProfileID: profileID,
			})
		}
		return tx.Create(&members).Error
	})
}

func activeCustomerServiceAgentGroupsPreload(db *gorm.DB) *gorm.DB {
	return db.Where("customer_service_agent_groups.status = ?", "active").
		Order("customer_service_agent_groups.sort_order ASC, customer_service_agent_groups.name ASC, customer_service_agent_groups.id ASC")
}

func allCustomerServiceAgentGroupsPreload(db *gorm.DB) *gorm.DB {
	return db.Order("customer_service_agent_groups.sort_order ASC, customer_service_agent_groups.name ASC, customer_service_agent_groups.id ASC")
}

func uniqueUintValues(values []uint) []uint {
	seen := make(map[uint]struct{}, len(values))
	result := make([]uint, 0, len(values))
	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func normalizeCustomerServiceAgentGroupCode(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "_")
	value = strings.ReplaceAll(value, "-", "_")
	return value
}

// UpdateStatus 更新用户状态
func (r *UserRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&user.User{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateBackofficeStatus updates status only while the account still has a
// backoffice role.
func (r *UserRepository) UpdateBackofficeStatus(id uint, status string) error {
	result := r.db.Model(&user.User{}).
		Where("id = ? AND LOWER(role) IN ?", id, auth.BackofficeRoleNames()).
		Updates(map[string]any{
			"status":       status,
			"auth_version": gorm.Expr("auth_version + 1"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetStats 获取用户统计
func (r *UserRepository) GetStats() (map[string]interface{}, error) {
	return r.getStatsForUserQuery(r.db.Model(&user.User{}))
}

// GetBackofficeAccountStats returns counts for accounts that can access the
// admin panel. Customer accounts never contribute to these totals.
func (r *UserRepository) GetBackofficeAccountStats() (map[string]interface{}, error) {
	query := r.db.Model(&user.User{}).Where("LOWER(role) IN ?", auth.BackofficeRoleNames())
	return r.getStatsForUserQuery(query)
}

func (r *UserRepository) getStatsForUserQuery(query *gorm.DB) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	stats["total"] = total

	var statusStats []struct {
		Status string
		Count  int64
	}
	if err := query.Select("status, COUNT(*) as count").Group("status").Scan(&statusStats).Error; err != nil {
		return nil, err
	}

	for _, stat := range statusStats {
		stats[stat.Status] = stat.Count
	}

	var roleStats []struct {
		Role  string
		Count int64
	}
	if err := query.Select("role, COUNT(*) as count").Group("role").Scan(&roleStats).Error; err != nil {
		return nil, err
	}

	roleMap := make(map[string]int64)
	for _, stat := range roleStats {
		roleMap[stat.Role] = stat.Count
	}
	stats["by_role"] = roleMap

	return stats, nil
}

// Count 获取用户总数
func (r *UserRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&user.User{}).Count(&count).Error
	return count, err
}

// CountByDateRange 获取日期范围内的用户数
func (r *UserRepository) CountByDateRange(startDate, endDate time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&user.User{}).Where("created_at BETWEEN ? AND ?", startDate, endDate).Count(&count).Error
	return count, err
}

// FindRecent 获取最近注册的用户
func (r *UserRepository) FindRecent(limit int) ([]user.User, error) {
	var users []user.User
	err := r.db.Order("created_at DESC").Limit(limit).Find(&users).Error
	return users, err
}

// AddBrowsingHistory 添加或更新浏览历史
func (r *UserRepository) AddBrowsingHistory(userID uint, productID uint) error {
	var history user.BrowsingHistory

	// 查找是否已存在
	err := r.db.Where("user_id = ? AND product_id = ?", userID, productID).
		First(&history).Error

	if err == gorm.ErrRecordNotFound {
		// 不存在，创建新记录
		history = user.BrowsingHistory{
			UserID:       userID,
			ProductID:    productID,
			ViewCount:    1,
			LastViewedAt: time.Now(),
		}
		return r.db.Create(&history).Error
	} else if err != nil {
		return err
	}

	// 已存在，更新浏览次数和时间
	history.ViewCount++
	history.LastViewedAt = time.Now()
	return r.db.Save(&history).Error
}

// GetBrowsingHistory 获取用户浏览历史
func (r *UserRepository) GetBrowsingHistory(userID uint, limit int) ([]user.BrowsingHistory, error) {
	var history []user.BrowsingHistory

	query := r.db.Where("user_id = ?", userID).
		Order("last_viewed_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&history).Error
	return history, err
}

// DeleteBrowsingHistory 删除特定浏览记录
func (r *UserRepository) DeleteBrowsingHistory(userID uint, productID uint) error {
	return r.db.Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&user.BrowsingHistory{}).Error
}

// ClearBrowsingHistory 清空用户浏览历史
func (r *UserRepository) ClearBrowsingHistory(userID uint) error {
	return r.db.Where("user_id = ?", userID).
		Delete(&user.BrowsingHistory{}).Error
}

// DeleteOldBrowsingHistory 删除超过指定天数的浏览历史
func (r *UserRepository) DeleteOldBrowsingHistory(days int) error {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	return r.db.Where("last_viewed_at < ?", cutoffDate).
		Delete(&user.BrowsingHistory{}).Error
}
