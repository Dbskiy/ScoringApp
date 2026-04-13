package service

import (
	"context"
	"testing"
	"time"

	"ScoringApp/internal/model"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

const (
	testPhoneExisting = "+7 (999) 123-45-67"
	testPhoneMissing  = "+7 (999) 000-00-00"
)

func createTestUser(
	t *testing.T,
	svc *testServices,
	phone string,
	password string,
	role types.UserRole,
	isDeleted bool,
) *model.User {
	t.Helper()

	passwordHash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}

	now := time.Now()

	user := &model.User{
		ID:           uuid.New(),
		LastName:     "Иванов",
		FirstName:    "Иван",
		MiddleName:   "Иванович",
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         role,
		IsDeleted:    isDeleted,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if isDeleted {
		user.DeletedAt = &now
	}

	if err := svc.UserRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("UserRepo.Create() error = %v", err)
	}

	return user
}

func TestAuthService_StartRegister_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.StartRegister(context.Background(), testPhoneExisting)
	if err != nil {
		t.Fatalf("StartRegister() error = %v", err)
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposeRegister,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	if otp.Phone != testPhoneExisting {
		t.Fatalf("expected phone = %s, got %s", testPhoneExisting, otp.Phone)
	}

	if otp.Purpose != types.OTPPurposeRegister {
		t.Fatalf("expected purpose = %s, got %s", types.OTPPurposeRegister, otp.Purpose)
	}
}

func TestAuthService_StartRegister_InvalidPhone(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.StartRegister(context.Background(), "123")
	if err == nil {
		t.Fatal("expected error for invalid phone")
	}
}

func TestAuthService_StartRegister_UserAlreadyExists(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	err := svc.AuthService.StartRegister(context.Background(), testPhoneExisting)
	if err == nil {
		t.Fatal("expected error for already existing user")
	}
}

func TestAuthService_VerifyRegisterCode_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	code, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposeRegister,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	err = svc.AuthService.VerifyRegisterCode(context.Background(), testPhoneExisting, code)
	if err != nil {
		t.Fatalf("VerifyRegisterCode() error = %v", err)
	}
}

func TestAuthService_VerifyRegisterCode_WrongCode(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	_, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposeRegister,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	err = svc.AuthService.VerifyRegisterCode(context.Background(), testPhoneExisting, "0000")
	if err == nil {
		t.Fatal("expected error for wrong register OTP")
	}
}

func TestAuthService_CompleteRegister_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	user, err := svc.AuthService.CompleteRegister(
		context.Background(),
		"Иванов",
		"Иван",
		"Иванович",
		testPhoneExisting,
		"ValidPass123!",
	)
	if err != nil {
		t.Fatalf("CompleteRegister() error = %v", err)
	}

	if user == nil {
		t.Fatal("expected created user")
	}

	if user.Role != types.RoleClient {
		t.Fatalf("expected role = %s, got %s", types.RoleClient, user.Role)
	}

	storedUser, err := svc.UserRepo.GetByPhone(context.Background(), testPhoneExisting)
	if err != nil {
		t.Fatalf("GetByPhone() error = %v", err)
	}

	if storedUser.Phone != testPhoneExisting {
		t.Fatalf("expected phone = %s, got %s", testPhoneExisting, storedUser.Phone)
	}

	if storedUser.PasswordHash == "" {
		t.Fatal("expected password hash to be stored")
	}
}

func TestAuthService_CompleteRegister_InvalidData(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	_, err := svc.AuthService.CompleteRegister(
		context.Background(),
		"И",
		"Иван",
		"Иванович",
		"123",
		"123",
	)
	if err == nil {
		t.Fatal("expected error for invalid registration data")
	}
}

func TestAuthService_CheckPhoneExists(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	exists, err := svc.AuthService.CheckPhoneExists(context.Background(), testPhoneExisting)
	if err != nil {
		t.Fatalf("CheckPhoneExists() error = %v", err)
	}

	if !exists {
		t.Fatal("expected phone to exist")
	}

	exists, err = svc.AuthService.CheckPhoneExists(context.Background(), testPhoneMissing)
	if err != nil {
		t.Fatalf("CheckPhoneExists() error = %v", err)
	}

	if exists {
		t.Fatal("expected phone not to exist")
	}
}

func TestAuthService_StartLogin_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	err := svc.AuthService.StartLogin(context.Background(), testPhoneExisting)
	if err != nil {
		t.Fatalf("StartLogin() error = %v", err)
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposeLogin,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	if otp.Purpose != types.OTPPurposeLogin {
		t.Fatalf("expected purpose = %s, got %s", types.OTPPurposeLogin, otp.Purpose)
	}
}

func TestAuthService_StartLogin_UserNotFound(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.StartLogin(context.Background(), testPhoneExisting)
	if err == nil {
		t.Fatal("expected error for non-existing user")
	}
}

func TestAuthService_LoginWithPassword_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	user := createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	tokenPair, loggedInUser, err := svc.AuthService.LoginWithPassword(
		context.Background(),
		testPhoneExisting,
		"ValidPass123!",
	)
	if err != nil {
		t.Fatalf("LoginWithPassword() error = %v", err)
	}

	if tokenPair == nil {
		t.Fatal("expected token pair")
	}

	if tokenPair.AccessToken == "" {
		t.Fatal("expected non-empty access token")
	}

	if tokenPair.RefreshToken == "" {
		t.Fatal("expected non-empty refresh token")
	}

	if loggedInUser == nil {
		t.Fatal("expected logged in user")
	}

	if loggedInUser.ID != user.ID {
		t.Fatalf("expected user ID = %s, got %s", user.ID, loggedInUser.ID)
	}
}

func TestAuthService_LoginWithPassword_WrongPassword(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	_, _, err := svc.AuthService.LoginWithPassword(
		context.Background(),
		testPhoneExisting,
		"WrongPass123!",
	)
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
}

func TestAuthService_LoginWithPassword_DeletedUser(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, true)

	_, _, err := svc.AuthService.LoginWithPassword(
		context.Background(),
		testPhoneExisting,
		"ValidPass123!",
	)
	if err == nil {
		t.Fatal("expected error for deleted user")
	}
}

func TestAuthService_RefreshToken_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	tokenPair, _, err := svc.AuthService.LoginWithPassword(
		context.Background(),
		testPhoneExisting,
		"ValidPass123!",
	)
	if err != nil {
		t.Fatalf("LoginWithPassword() error = %v", err)
	}

	newPair, err := svc.AuthService.RefreshToken(context.Background(), tokenPair.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshToken() error = %v", err)
	}

	if newPair.AccessToken == "" {
		t.Fatal("expected non-empty refreshed access token")
	}

	if newPair.RefreshToken == "" {
		t.Fatal("expected non-empty refreshed refresh token")
	}
}

func TestAuthService_StartPasswordReset_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, false)

	err := svc.AuthService.StartPasswordReset(context.Background(), testPhoneExisting)
	if err != nil {
		t.Fatalf("StartPasswordReset() error = %v", err)
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposePasswordReset,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	if otp.Purpose != types.OTPPurposePasswordReset {
		t.Fatalf("expected purpose = %s, got %s", types.OTPPurposePasswordReset, otp.Purpose)
	}
}

func TestAuthService_StartPasswordReset_InvalidPhone(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.StartPasswordReset(context.Background(), "123")
	if err == nil {
		t.Fatal("expected error for invalid phone")
	}
}

func TestAuthService_StartPasswordReset_UserNotFound(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.StartPasswordReset(context.Background(), testPhoneExisting)
	if err == nil {
		t.Fatal("expected error for non-existing user")
	}
}

func TestAuthService_StartPasswordReset_DeletedUser(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "ValidPass123!", types.RoleClient, true)

	err := svc.AuthService.StartPasswordReset(context.Background(), testPhoneExisting)
	if err == nil {
		t.Fatal("expected error for deleted user")
	}
}

func TestAuthService_ConfirmPasswordReset_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "OldPass123!", types.RoleClient, false)

	code, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposePasswordReset,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	err = svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		testPhoneExisting,
		code,
		"NewPass123!",
	)
	if err != nil {
		t.Fatalf("ConfirmPasswordReset() error = %v", err)
	}

	_, _, err = svc.AuthService.LoginWithPassword(
		context.Background(),
		testPhoneExisting,
		"OldPass123!",
	)
	if err == nil {
		t.Fatal("expected old password to stop working after reset")
	}

	_, _, err = svc.AuthService.LoginWithPassword(
		context.Background(),
		testPhoneExisting,
		"NewPass123!",
	)
	if err != nil {
		t.Fatalf("expected new password to work after reset, got error = %v", err)
	}
}

func TestAuthService_ConfirmPasswordReset_InvalidPhone(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		"123",
		"1111",
		"NewPass123!",
	)
	if err == nil {
		t.Fatal("expected error for invalid phone")
	}
}

func TestAuthService_ConfirmPasswordReset_EmptyCode(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		testPhoneExisting,
		"",
		"NewPass123!",
	)
	if err == nil {
		t.Fatal("expected error for empty code")
	}
}

func TestAuthService_ConfirmPasswordReset_InvalidPassword(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		testPhoneExisting,
		"1111",
		"123",
	)
	if err == nil {
		t.Fatal("expected error for invalid new password")
	}
}

func TestAuthService_ConfirmPasswordReset_UserNotFound(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	err := svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		testPhoneExisting,
		"1111",
		"NewPass123!",
	)
	if err == nil {
		t.Fatal("expected error for non-existing user")
	}
}

func TestAuthService_ConfirmPasswordReset_DeletedUser(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "OldPass123!", types.RoleClient, true)

	err := svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		testPhoneExisting,
		"1111",
		"NewPass123!",
	)
	if err == nil {
		t.Fatal("expected error for deleted user")
	}
}

func TestAuthService_ConfirmPasswordReset_WrongCode(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)
	createTestUser(t, svc, testPhoneExisting, "OldPass123!", types.RoleClient, false)

	_, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhoneExisting,
		types.OTPPurposePasswordReset,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	err = svc.AuthService.ConfirmPasswordReset(
		context.Background(),
		testPhoneExisting,
		"0000",
		"NewPass123!",
	)
	if err == nil {
		t.Fatal("expected error for wrong reset code")
	}
}
