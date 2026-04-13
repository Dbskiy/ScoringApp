package service

import (
	"context"
	"testing"
	"time"

	"ScoringApp/internal/types"
)

const testPhone = "+7 (999) 123-45-67"

func TestOTPService_GenerateAndVerifyCode_Success(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	code, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhone,
		types.OTPPurposeRegister,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	if code == "" {
		t.Fatal("expected non-empty OTP code")
	}

	err = svc.OTPService.VerifyCode(
		context.Background(),
		testPhone,
		types.OTPPurposeRegister,
		code,
	)
	if err != nil {
		t.Fatalf("VerifyCode() error = %v", err)
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhone,
		types.OTPPurposeRegister,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	if !otp.IsUsed {
		t.Fatal("expected OTP to be marked as used")
	}
}

func TestOTPService_VerifyCode_WrongCode_IncrementsAttempts(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	_, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhone,
		types.OTPPurposeLogin,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	err = svc.OTPService.VerifyCode(
		context.Background(),
		testPhone,
		types.OTPPurposeLogin,
		"0000",
	)
	if err == nil {
		t.Fatal("expected error for wrong OTP code")
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhone,
		types.OTPPurposeLogin,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	if otp.Attempts != 1 {
		t.Fatalf("expected attempts = 1, got %d", otp.Attempts)
	}
}

func TestOTPService_VerifyCode_BlocksAfterThreeAttempts(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	_, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhone,
		types.OTPPurposeLogin,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	for i := 0; i < 3; i++ {
		_ = svc.OTPService.VerifyCode(
			context.Background(),
			testPhone,
			types.OTPPurposeLogin,
			"9999",
		)
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhone,
		types.OTPPurposeLogin,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	if otp.BlockedUntil == nil {
		t.Fatal("expected BlockedUntil to be set")
	}

	if time.Now().After(*otp.BlockedUntil) {
		t.Fatal("expected OTP to still be blocked")
	}
}

func TestOTPService_VerifyCode_UsedCodeFails(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	code, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhone,
		types.OTPPurposeRegister,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	err = svc.OTPService.VerifyCode(
		context.Background(),
		testPhone,
		types.OTPPurposeRegister,
		code,
	)
	if err != nil {
		t.Fatalf("first VerifyCode() error = %v", err)
	}

	err = svc.OTPService.VerifyCode(
		context.Background(),
		testPhone,
		types.OTPPurposeRegister,
		code,
	)
	if err == nil {
		t.Fatal("expected error when verifying already used OTP")
	}
}

func TestOTPService_VerifyCode_ExpiredCodeFails(t *testing.T) {
	_, pool := setupTestDB(t)
	truncateAuthTables(t, pool)

	svc := newTestServices(t, pool)

	code, err := svc.OTPService.GenerateAndStoreCode(
		context.Background(),
		testPhone,
		types.OTPPurposePasswordReset,
	)
	if err != nil {
		t.Fatalf("GenerateAndStoreCode() error = %v", err)
	}

	otp, err := svc.OTPRepo.GetLatestByPhoneAndPurpose(
		context.Background(),
		testPhone,
		types.OTPPurposePasswordReset,
	)
	if err != nil {
		t.Fatalf("GetLatestByPhoneAndPurpose() error = %v", err)
	}

	_, err = pool.Exec(context.Background(), `
		UPDATE otp_codes
		SET expires_at = NOW() - INTERVAL '1 minute'
		WHERE id = $1
	`, otp.ID)
	if err != nil {
		t.Fatalf("expire OTP manually: %v", err)
	}

	err = svc.OTPService.VerifyCode(
		context.Background(),
		testPhone,
		types.OTPPurposePasswordReset,
		code,
	)
	if err == nil {
		t.Fatal("expected error for expired OTP")
	}
}
