package service

import (
	"encoding/json"
	"time"

	"commerce-platform/internal/domain/audit"
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/repository"
	"errors"
	"fmt"
	"sort"
)

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrEmailExists            = errors.New("email already exists")
	ErrUsernameExists         = errors.New("username already exists")
	ErrSelfDelete             = errors.New("cannot delete yourself")
	ErrSelfStatusChange       = errors.New("cannot modify your own status")
	ErrSelfRoleChange         = errors.New("cannot modify your own role")
	ErrRoleForbidden          = errors.New("insufficient privileges for requested role change")
	ErrBackofficeRoleRequired = errors.New("backoffice account role is required")
	ErrUserAuditUnavailable   = errors.New("user account audit repository is unavailable")
)

type UserMutationAuditContext struct {
	ActorID   uint
	Username  string
	IPAddress string
	UserAgent string
	Method    string
	Path      string
	Action    string
	Changes   interface{}
	StartedAt time.Time
}

type UserCreateInput struct {
	Email     string
	Username  string
	Password  string
	FirstName string
	LastName  string
	Role      string
	Locale    string
	Status    string
}

type UserUpdateInput struct {
	Email     string
	Username  string
	Password  string
	FirstName string
	LastName  string
	Role      string
	Locale    string
	Status    string
}

type UserService struct {
	userRepo  *repository.UserRepository
	auditRepo *repository.AuditRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) ConfigureAuditRepository(auditRepo *repository.AuditRepository) {
	if s != nil {
		s.auditRepo = auditRepo
	}
}

func (s *UserService) ListUsers(page, pageSize int, role, status, search string) ([]user.User, int64, error) {
	return s.userRepo.FindAllBackofficeAccountsWithFilters(page, pageSize, role, status, search)
}

func (s *UserService) ListCustomerAccounts(page, pageSize int, status, search string) ([]user.User, int64, error) {
	return s.userRepo.FindAllCustomerAccountsWithFilters(page, pageSize, status, search)
}

func (s *UserService) GetUser(id uint) (*user.User, error) {
	u, err := s.userRepo.FindByID(id)
	if repository.IsRecordNotFound(err) {
		return nil, ErrUserNotFound
	}
	return u, err
}

func (s *UserService) GetBackofficeUser(id uint) (*user.User, error) {
	u, err := s.GetUser(id)
	if err != nil {
		return nil, err
	}
	if !auth.IsBackofficeRole(u.Role) {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *UserService) GetBackofficeUserForUpdate(id uint) (*user.User, error) {
	account, err := s.userRepo.FindBackofficeAccountForUpdate(id)
	if repository.IsRecordNotFound(err) {
		return nil, ErrUserNotFound
	}
	return account, err
}

func (s *UserService) CreateUser(input UserCreateInput, actorRole string) (*user.User, error) {
	role := auth.NormalizeRole(input.Role)
	if err := ensureActorCanAssignRole(actorRole, role); err != nil {
		return nil, err
	}
	locale, err := requireSupportedLocale(input.Locale)
	if err != nil {
		return nil, err
	}

	if err := s.ensureEmailAvailable(input.Email, 0); err != nil {
		return nil, err
	}
	if err := s.ensureUsernameAvailable(input.Username, 0); err != nil {
		return nil, err
	}

	newUser := &user.User{
		Email:     input.Email,
		Username:  input.Username,
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Role:      string(role),
		Locale:    locale,
		Status:    input.Status,
	}

	if err := newUser.HashPassword(input.Password); err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.userRepo.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

func (s *UserService) CreateUserWithAudit(input UserCreateInput, actorRole string, auditContext UserMutationAuditContext) (*user.User, error) {
	if s == nil || s.userRepo == nil || s.auditRepo == nil {
		return nil, ErrUserAuditUnavailable
	}
	var createdUser *user.User
	err := s.userRepo.WithAuditTransaction(func(transactionUserRepository *repository.UserRepository, transactionAuditRepository *repository.AuditRepository) error {
		transactionService := *s
		transactionService.userRepo = transactionUserRepository
		created, err := transactionService.CreateUser(input, actorRole)
		if err != nil {
			return err
		}
		createdUser = created
		log := newUserMutationAuditLog(auditContext, created.ID, nil, userMutationAuditSnapshot(created))
		return transactionAuditRepository.CreateAuditLog(log)
	})
	if err != nil {
		return nil, err
	}
	return createdUser, nil
}

func (s *UserService) UpdateUser(id, actorID uint, actorRole string, input UserUpdateInput) (*user.User, error) {
	existingUser, err := s.GetBackofficeUser(id)
	if err != nil {
		return nil, err
	}

	if err := ensureActorCanManageTarget(actorRole, existingUser.Role); err != nil {
		return nil, err
	}

	roleChanged := input.Role != "" && auth.NormalizeRole(input.Role) != auth.NormalizeRole(existingUser.Role)
	if input.Role != "" {
		nextRole := auth.NormalizeRole(input.Role)
		if actorID == id && nextRole != auth.NormalizeRole(existingUser.Role) {
			return nil, ErrSelfRoleChange
		}
		if err := ensureActorCanAssignRole(actorRole, nextRole); err != nil {
			return nil, err
		}
		existingUser.Role = string(nextRole)
	}

	statusChanged := input.Status != "" && input.Status != existingUser.Status
	if input.Status != "" {
		if actorID == id && input.Status != existingUser.Status {
			return nil, ErrSelfStatusChange
		}
		existingUser.Status = input.Status
	}

	if input.Email != "" && input.Email != existingUser.Email {
		if err := s.ensureEmailAvailable(input.Email, existingUser.ID); err != nil {
			return nil, err
		}
		existingUser.Email = input.Email
	}

	if input.Username != "" && input.Username != existingUser.Username {
		if err := s.ensureUsernameAvailable(input.Username, existingUser.ID); err != nil {
			return nil, err
		}
		existingUser.Username = input.Username
	}

	if input.Password != "" {
		if err := existingUser.HashPassword(input.Password); err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		existingUser.AuthVersion++
	} else if statusChanged || roleChanged {
		existingUser.AuthVersion++
	}

	if input.FirstName != "" {
		existingUser.FirstName = input.FirstName
	}
	if input.LastName != "" {
		existingUser.LastName = input.LastName
	}
	if input.Locale != "" {
		locale, err := requireSupportedLocale(input.Locale)
		if err != nil {
			return nil, err
		}
		existingUser.Locale = locale
	}

	if err := s.userRepo.UpdateBackofficeAccount(existingUser); err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return existingUser, nil
}

func (s *UserService) UpdateUserWithAudit(id, actorID uint, actorRole string, input UserUpdateInput, auditContext UserMutationAuditContext) (*user.User, error) {
	if s == nil || s.userRepo == nil || s.auditRepo == nil {
		return nil, ErrUserAuditUnavailable
	}
	var updatedUser *user.User
	err := s.userRepo.WithAuditTransaction(func(transactionUserRepository *repository.UserRepository, transactionAuditRepository *repository.AuditRepository) error {
		transactionService := *s
		transactionService.userRepo = transactionUserRepository
		oldUser, err := transactionService.GetBackofficeUserForUpdate(id)
		if err != nil {
			return err
		}
		updated, err := transactionService.UpdateUser(id, actorID, actorRole, input)
		if err != nil {
			return err
		}
		updatedUser = updated
		log := newUserMutationAuditLog(auditContext, id, userMutationAuditSnapshot(oldUser), userMutationAuditSnapshot(updated))
		return transactionAuditRepository.CreateAuditLog(log)
	})
	if err != nil {
		return nil, err
	}
	return updatedUser, nil
}

func (s *UserService) DeleteUser(id, actorID uint, actorRoles ...string) error {
	actorRole := firstActorRole(actorRoles)
	if actorID == id {
		return ErrSelfDelete
	}

	target, err := s.GetBackofficeUser(id)
	if err != nil {
		return err
	}
	if err := ensureActorCanManageTarget(actorRole, target.Role); err != nil {
		return err
	}
	if err := s.userRepo.DeleteBackofficeAccount(id); err != nil {
		if repository.IsRecordNotFound(err) {
			return ErrUserNotFound
		}
		return err
	}
	return nil
}

func (s *UserService) DeleteUserWithAudit(id, actorID uint, actorRole string, auditContext UserMutationAuditContext) error {
	if s == nil || s.userRepo == nil || s.auditRepo == nil {
		return ErrUserAuditUnavailable
	}
	return s.userRepo.WithAuditTransaction(func(transactionUserRepository *repository.UserRepository, transactionAuditRepository *repository.AuditRepository) error {
		transactionService := *s
		transactionService.userRepo = transactionUserRepository
		target, err := transactionService.GetBackofficeUserForUpdate(id)
		if err != nil {
			return err
		}
		if err := transactionService.DeleteUser(id, actorID, actorRole); err != nil {
			return err
		}
		log := newUserMutationAuditLog(auditContext, id, userMutationAuditSnapshot(target), map[string]interface{}{"id": id, "deleted": true})
		return transactionAuditRepository.CreateAuditLog(log)
	})
}

func (s *UserService) UpdateUserStatus(id, actorID uint, actorRole, status string) error {
	if actorID == id {
		return ErrSelfStatusChange
	}

	existingUser, err := s.GetBackofficeUser(id)
	if err != nil {
		return err
	}
	if err := ensureActorCanManageTarget(actorRole, existingUser.Role); err != nil {
		return err
	}
	if existingUser.Status == status {
		return nil
	}

	if err := s.userRepo.UpdateBackofficeStatus(id, status); err != nil {
		if repository.IsRecordNotFound(err) {
			return ErrUserNotFound
		}
		return err
	}
	return nil
}

func (s *UserService) UpdateUserStatusWithAudit(id, actorID uint, actorRole, status string, auditContext UserMutationAuditContext) error {
	if s == nil || s.userRepo == nil || s.auditRepo == nil {
		return ErrUserAuditUnavailable
	}
	return s.userRepo.WithAuditTransaction(func(transactionUserRepository *repository.UserRepository, transactionAuditRepository *repository.AuditRepository) error {
		transactionService := *s
		transactionService.userRepo = transactionUserRepository
		oldUser, err := transactionService.GetBackofficeUserForUpdate(id)
		if err != nil {
			return err
		}
		if err := transactionService.UpdateUserStatus(id, actorID, actorRole, status); err != nil {
			return err
		}
		newUser := *oldUser
		newUser.Status = status
		if status != oldUser.Status {
			newUser.AuthVersion++
		}
		log := newUserMutationAuditLog(auditContext, id, userMutationAuditSnapshot(oldUser), userMutationAuditSnapshot(&newUser))
		return transactionAuditRepository.CreateAuditLog(log)
	})
}

func (s *UserService) GetUserStats() (map[string]interface{}, error) {
	return s.userRepo.GetBackofficeAccountStats()
}

func (s *UserService) BatchDeleteUsers(ids []uint, actorID uint, actorRoles ...string) (int, error) {
	actorRole := firstActorRole(actorRoles)
	uniqueIDs := make([]uint, 0, len(ids))
	seenIDs := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id == actorID {
			return 0, ErrSelfDelete
		}
		if _, exists := seenIDs[id]; exists {
			continue
		}
		seenIDs[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	for _, id := range uniqueIDs {
		target, err := s.GetBackofficeUser(id)
		if err != nil {
			return 0, err
		}
		if err := ensureActorCanManageTarget(actorRole, target.Role); err != nil {
			return 0, err
		}
	}

	deleted, err := s.userRepo.DeleteBackofficeAccounts(uniqueIDs)
	if repository.IsRecordNotFound(err) {
		return 0, ErrUserNotFound
	}
	return deleted, err
}

func (s *UserService) BatchDeleteUsersWithAudit(ids []uint, actorID uint, actorRole string, auditContext UserMutationAuditContext) (int, error) {
	if s == nil || s.userRepo == nil || s.auditRepo == nil {
		return 0, ErrUserAuditUnavailable
	}
	deleted := 0
	err := s.userRepo.WithAuditTransaction(func(transactionUserRepository *repository.UserRepository, transactionAuditRepository *repository.AuditRepository) error {
		transactionService := *s
		transactionService.userRepo = transactionUserRepository
		uniqueIDs := uniqueUserIDs(ids)
		oldUsers := make([]user.User, 0, len(uniqueIDs))
		for _, id := range uniqueIDs {
			account, err := transactionService.GetBackofficeUserForUpdate(id)
			if err != nil {
				return err
			}
			oldUsers = append(oldUsers, *account)
		}
		count, err := transactionService.BatchDeleteUsers(uniqueIDs, actorID, actorRole)
		if err != nil {
			return err
		}
		for _, account := range oldUsers {
			log := newUserMutationAuditLog(auditContext, account.ID, userMutationAuditSnapshot(&account), map[string]interface{}{"id": account.ID, "deleted": true})
			if err := transactionAuditRepository.CreateAuditLog(log); err != nil {
				return err
			}
		}
		deleted = count
		return nil
	})
	if err != nil {
		return 0, err
	}
	return deleted, nil
}

type userAccountAuditSnapshot struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	Locale    string    `json:"locale"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func userMutationAuditSnapshot(account *user.User) userAccountAuditSnapshot {
	return userAccountAuditSnapshot{
		ID: account.ID, Email: account.Email, Username: account.Username,
		FirstName: account.FirstName, LastName: account.LastName,
		Role: auth.NormalizeRole(account.Role).String(), Locale: account.Locale,
		Status: account.Status, CreatedAt: account.CreatedAt,
	}
}

func newUserMutationAuditLog(context UserMutationAuditContext, resourceID uint, oldValue, newValue interface{}) *audit.AuditLog {
	createdAt := time.Now().UTC()
	startedAt := context.StartedAt
	if startedAt.IsZero() {
		startedAt = createdAt
	}
	return &audit.AuditLog{
		UserID: context.ActorID, Username: context.Username, Action: context.Action,
		Resource: "user", ResourceID: resourceID, IPAddress: context.IPAddress,
		UserAgent: context.UserAgent, Method: context.Method, Path: context.Path,
		Changes:  marshalUserMutationAuditValue(context.Changes),
		OldValue: marshalUserMutationAuditValue(oldValue), NewValue: marshalUserMutationAuditValue(newValue),
		Status: "success", Duration: int(createdAt.Sub(startedAt).Milliseconds()), CreatedAt: createdAt,
	}
}

func marshalUserMutationAuditValue(value interface{}) string {
	if value == nil {
		return ""
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func uniqueUserIDs(ids []uint) []uint {
	uniqueIDs := make([]uint, 0, len(ids))
	seenIDs := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seenIDs[id]; exists {
			continue
		}
		seenIDs[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	sort.Slice(uniqueIDs, func(left, right int) bool { return uniqueIDs[left] < uniqueIDs[right] })
	return uniqueIDs
}

func (s *UserService) AddBrowsingHistory(userID, productID uint) error {
	return s.userRepo.AddBrowsingHistory(userID, productID)
}

func (s *UserService) GetBrowsingHistory(userID uint, limit int) ([]user.BrowsingHistory, error) {
	return s.userRepo.GetBrowsingHistory(userID, limit)
}

func (s *UserService) DeleteBrowsingHistory(userID, productID uint) error {
	return s.userRepo.DeleteBrowsingHistory(userID, productID)
}

func (s *UserService) ClearBrowsingHistory(userID uint) error {
	return s.userRepo.ClearBrowsingHistory(userID)
}

func (s *UserService) ensureEmailAvailable(email string, currentUserID uint) error {
	existingUser, err := s.userRepo.FindByEmail(email)
	if repository.IsRecordNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if existingUser != nil && existingUser.ID != currentUserID {
		return ErrEmailExists
	}
	return nil
}

func (s *UserService) ensureUsernameAvailable(username string, currentUserID uint) error {
	existingUser, err := s.userRepo.FindByUsername(username)
	if repository.IsRecordNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if existingUser != nil && existingUser.ID != currentUserID {
		return ErrUsernameExists
	}
	return nil
}

func ensureActorCanAssignRole(actorRole string, targetRole auth.Role) error {
	if !auth.IsBackofficeRole(actorRole) {
		return ErrRoleForbidden
	}
	if !auth.IsBackofficeRole(targetRole.String()) {
		return ErrBackofficeRoleRequired
	}
	if targetRole == auth.RoleAdmin && auth.NormalizeRole(actorRole) != auth.RoleAdmin {
		return ErrRoleForbidden
	}
	return nil
}

func ensureActorCanManageTarget(actorRole, targetRole string) error {
	if !auth.IsBackofficeRole(actorRole) {
		return ErrRoleForbidden
	}
	normalizedTargetRole := auth.NormalizeRole(targetRole)
	if !auth.IsBackofficeRole(normalizedTargetRole.String()) {
		return ErrBackofficeRoleRequired
	}
	if normalizedTargetRole == auth.RoleAdmin && auth.NormalizeRole(actorRole) != auth.RoleAdmin {
		return ErrRoleForbidden
	}
	return nil
}

func firstActorRole(actorRoles []string) string {
	if len(actorRoles) == 0 {
		return ""
	}
	return actorRoles[0]
}
