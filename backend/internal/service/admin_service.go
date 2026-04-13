package service

import (
	"context"

	"ScoringApp/internal/apperror"
	"ScoringApp/internal/authctx"
	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type AdminService struct {
	adminUserRepo *repository.AdminUserRepository
	auditService  *AuditService
}

func NewAdminService(
	adminUserRepo *repository.AdminUserRepository,
	auditService *AuditService,
) *AdminService {
	return &AdminService{
		adminUserRepo: adminUserRepo,
		auditService:  auditService,
	}
}

func (s *AdminService) requireAdmin(ctx context.Context) (uuid.UUID, error) {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return uuid.Nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleAdmin {
		return uuid.Nil, apperror.New(apperror.KindPermissionDenied, "only admin can perform this action")
	}

	userIDStr, ok := authctx.GetUserID(ctx)
	if !ok {
		return uuid.Nil, apperror.New(apperror.KindUnauthenticated, "admin user id not found in context")
	}

	adminID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, apperror.Wrap(apperror.KindInternal, "failed to parse admin user id", err)
	}

	return adminID, nil
}

func (s *AdminService) ListUsers(ctx context.Context) ([]*model.User, error) {
	if _, err := s.requireAdmin(ctx); err != nil {
		return nil, err
	}
	users, err := s.adminUserRepo.ListActive(ctx)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list users", err)
	}
	return users, nil
}

func (s *AdminService) ListDeletedUsers(ctx context.Context) ([]*model.User, error) {
	if _, err := s.requireAdmin(ctx); err != nil {
		return nil, err
	}
	users, err := s.adminUserRepo.ListDeleted(ctx)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list deleted users", err)
	}
	return users, nil
}

func (s *AdminService) UpdateUser(ctx context.Context, userID, lastName, firstName, middleName, phone, role string) error {
	adminID, err := s.requireAdmin(ctx)
	if err != nil {
		return err
	}

	targetID, err := uuid.Parse(userID)
	if err != nil {
		return apperror.New(apperror.KindInvalidArgument, "invalid user id")
	}

	if lastName == "" {
		return apperror.New(apperror.KindInvalidArgument, "last_name is required")
	}
	if firstName == "" {
		return apperror.New(apperror.KindInvalidArgument, "first_name is required")
	}
	if phone == "" {
		return apperror.New(apperror.KindInvalidArgument, "phone is required")
	}

	targetRole := types.UserRole(role)
	if targetRole != types.RoleClient &&
		targetRole != types.RoleOperator &&
		targetRole != types.RoleAdmin {
		return apperror.New(apperror.KindInvalidArgument, "invalid role")
	}

	user, err := s.adminUserRepo.GetByID(ctx, targetID)
	if err != nil {
		return apperror.New(apperror.KindNotFound, "user not found")
	}

	user.LastName = lastName
	user.FirstName = firstName
	user.MiddleName = middleName
	user.Phone = phone
	user.Role = targetRole

	if err := s.adminUserRepo.Update(ctx, user); err != nil {
		_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionUpdateUser, types.AuditEntityTypeUser, &targetID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to update user", err)
	}

	_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionUpdateUser, types.AuditEntityTypeUser, &targetID, types.AuditResultSuccess)
	return nil
}

func (s *AdminService) DeleteUser(ctx context.Context, userID string) error {
	adminID, err := s.requireAdmin(ctx)
	if err != nil {
		return err
	}

	targetID, err := uuid.Parse(userID)
	if err != nil {
		return apperror.New(apperror.KindInvalidArgument, "invalid user id")
	}

	if adminID == targetID {
		return apperror.New(apperror.KindConflict, "admin cannot delete itself")
	}

	if err := s.adminUserRepo.SoftDelete(ctx, targetID); err != nil {
		_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionDeleteUser, types.AuditEntityTypeUser, &targetID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to delete user", err)
	}

	_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionDeleteUser, types.AuditEntityTypeUser, &targetID, types.AuditResultSuccess)
	return nil
}

func (s *AdminService) RestoreDeletedUser(ctx context.Context, userID string) error {
	adminID, err := s.requireAdmin(ctx)
	if err != nil {
		return err
	}

	targetID, err := uuid.Parse(userID)
	if err != nil {
		return apperror.New(apperror.KindInvalidArgument, "invalid user id")
	}

	if err := s.adminUserRepo.Restore(ctx, targetID); err != nil {
		_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionRestoreUser, types.AuditEntityTypeUser, &targetID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to restore user", err)
	}

	_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionRestoreUser, types.AuditEntityTypeUser, &targetID, types.AuditResultSuccess)
	return nil
}

func (s *AdminService) DeleteUserPermanently(ctx context.Context, userID string) error {
	adminID, err := s.requireAdmin(ctx)
	if err != nil {
		return err
	}

	targetID, err := uuid.Parse(userID)
	if err != nil {
		return apperror.New(apperror.KindInvalidArgument, "invalid user id")
	}

	if adminID == targetID {
		return apperror.New(apperror.KindConflict, "admin cannot delete itself permanently")
	}

	user, err := s.adminUserRepo.GetByID(ctx, targetID)
	if err != nil {
		return apperror.New(apperror.KindNotFound, "user not found")
	}

	if !user.IsDeleted {
		return apperror.New(apperror.KindConflict, "only deleted users can be permanently removed")
	}

	if err := s.adminUserRepo.DeletePermanently(ctx, targetID); err != nil {
		_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionDeleteUserPermanently, types.AuditEntityTypeUser, &targetID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to permanently delete user", err)
	}

	_ = s.auditService.Log(ctx, &adminID, ptrRole(types.RoleAdmin), types.AuditActionDeleteUserPermanently, types.AuditEntityTypeUser, &targetID, types.AuditResultSuccess)
	return nil
}

func (s *AdminService) ListAuditLogs(ctx context.Context) ([]*model.AuditLog, error) {
	if _, err := s.requireAdmin(ctx); err != nil {
		return nil, err
	}
	logs, err := s.auditService.List(ctx)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list audit logs", err)
	}
	return logs, nil
}

func ptrRole(role types.UserRole) *types.UserRole {
	return &role
}
