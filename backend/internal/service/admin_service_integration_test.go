package service

import (
	"context"
	"testing"

	"ScoringApp/internal/authctx"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

const (
	testAdminPhone = "+7 (999) 333-33-33"
)

func adminCtx(adminID uuid.UUID) context.Context {
	return authctx.SetAuthContext(
		context.Background(),
		adminID.String(),
		testAdminPhone,
		types.RoleAdmin,
	)
}

func TestAdminService_ListUsers_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	_ = createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	users, err := svc.AdminService.ListUsers(adminCtx(adminID))
	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}

	if len(users) < 2 {
		t.Fatalf("expected at least 2 users, got %d", len(users))
	}
}

func TestAdminService_ListUsers_WrongRole(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := authctx.SetAuthContext(
		context.Background(),
		clientID.String(),
		testAppPhone,
		types.RoleClient,
	)

	_, err := svc.AdminService.ListUsers(ctx)
	if err == nil {
		t.Fatal("expected permission error for non-admin role")
	}
}

func TestAdminService_ListDeletedUsers_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	if err := svc.AdminUserRepo.SoftDelete(context.Background(), clientID); err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}

	users, err := svc.AdminService.ListDeletedUsers(adminCtx(adminID))
	if err != nil {
		t.Fatalf("ListDeletedUsers() error = %v", err)
	}

	if len(users) != 1 {
		t.Fatalf("expected 1 deleted user, got %d", len(users))
	}

	if !users[0].IsDeleted {
		t.Fatal("expected deleted user")
	}
}

func TestAdminService_UpdateUser_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	err := svc.AdminService.UpdateUser(
		adminCtx(adminID),
		clientID.String(),
		"Новый",
		"Пользователь",
		"Тестович",
		"+7 (999) 444-44-44",
		string(types.RoleOperator),
	)
	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}

	updatedUser, err := svc.AdminUserRepo.GetByID(context.Background(), clientID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if updatedUser.LastName != "Новый" {
		t.Fatalf("expected last name = Новый, got %s", updatedUser.LastName)
	}

	if updatedUser.Role != types.RoleOperator {
		t.Fatalf("expected role = %s, got %s", types.RoleOperator, updatedUser.Role)
	}
}

func TestAdminService_UpdateUser_InvalidUserID(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)
	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)

	err := svc.AdminService.UpdateUser(
		adminCtx(adminID),
		"invalid-id",
		"Новый",
		"Пользователь",
		"Тестович",
		"+7 (999) 444-44-44",
		string(types.RoleOperator),
	)
	if err == nil {
		t.Fatal("expected invalid user id error")
	}
}

func TestAdminService_UpdateUser_InvalidRole(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)
	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	err := svc.AdminService.UpdateUser(
		adminCtx(adminID),
		clientID.String(),
		"Новый",
		"Пользователь",
		"Тестович",
		"+7 (999) 444-44-44",
		"invalid-role",
	)
	if err == nil {
		t.Fatal("expected invalid role error")
	}
}

func TestAdminService_DeleteUser_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	err := svc.AdminService.DeleteUser(adminCtx(adminID), clientID.String())
	if err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	user, err := svc.AdminUserRepo.GetByID(context.Background(), clientID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if !user.IsDeleted {
		t.Fatal("expected user to be soft deleted")
	}
}

func TestAdminService_DeleteUser_SelfDeleteForbidden(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)
	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)

	err := svc.AdminService.DeleteUser(adminCtx(adminID), adminID.String())
	if err == nil {
		t.Fatal("expected self delete conflict error")
	}
}

func TestAdminService_RestoreDeletedUser_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	if err := svc.AdminUserRepo.SoftDelete(context.Background(), clientID); err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}

	err := svc.AdminService.RestoreDeletedUser(adminCtx(adminID), clientID.String())
	if err != nil {
		t.Fatalf("RestoreDeletedUser() error = %v", err)
	}

	user, err := svc.AdminUserRepo.GetByID(context.Background(), clientID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if user.IsDeleted {
		t.Fatal("expected user to be restored")
	}
}

func TestAdminService_DeleteUserPermanently_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	if err := svc.AdminUserRepo.SoftDelete(context.Background(), clientID); err != nil {
		t.Fatalf("SoftDelete() error = %v", err)
	}

	err := svc.AdminService.DeleteUserPermanently(adminCtx(adminID), clientID.String())
	if err != nil {
		t.Fatalf("DeleteUserPermanently() error = %v", err)
	}

	_, err = svc.AdminUserRepo.GetByID(context.Background(), clientID)
	if err == nil {
		t.Fatal("expected user to be permanently deleted")
	}
}

func TestAdminService_DeleteUserPermanently_NotDeletedUser(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	err := svc.AdminService.DeleteUserPermanently(adminCtx(adminID), clientID.String())
	if err == nil {
		t.Fatal("expected conflict error for non-deleted user")
	}
}

func TestAdminService_DeleteUserPermanently_SelfDeleteForbidden(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)
	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)

	err := svc.AdminService.DeleteUserPermanently(adminCtx(adminID), adminID.String())
	if err == nil {
		t.Fatal("expected self permanent delete conflict error")
	}
}

func TestAdminService_ListAuditLogs_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)

	adminID := createAdminUser(t, svc.UserRepo, testAdminPhone)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	if err := svc.AdminService.DeleteUser(adminCtx(adminID), clientID.String()); err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	logs, err := svc.AdminService.ListAuditLogs(adminCtx(adminID))
	if err != nil {
		t.Fatalf("ListAuditLogs() error = %v", err)
	}

	if len(logs) == 0 {
		t.Fatal("expected audit logs")
	}
}

func TestAdminService_ListAuditLogs_WrongRole(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newAdminTestServices(t, pool)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := authctx.SetAuthContext(
		context.Background(),
		clientID.String(),
		testAppPhone,
		types.RoleClient,
	)

	_, err := svc.AdminService.ListAuditLogs(ctx)
	if err == nil {
		t.Fatal("expected permission error for non-admin role")
	}
}
