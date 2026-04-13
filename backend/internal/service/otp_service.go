package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type OTPService struct {
	otpRepo       *repository.OTPRepository
	codeTTL       time.Duration
	maxAttempts   int
	blockDuration time.Duration
}

func NewOTPService(otpRepo *repository.OTPRepository) *OTPService {
	return &OTPService{
		otpRepo:       otpRepo,
		codeTTL:       5 * time.Minute,
		maxAttempts:   3,
		blockDuration: 10 * time.Minute,
	}
}

func (s *OTPService) GenerateAndStoreCode(
	ctx context.Context,
	phone string,
	purpose types.OTPPurpose,
) (string, error) {
	code, err := generate4DigitCode()
	if err != nil {
		return "", fmt.Errorf("generate otp code: %w", err)
	}

	codeHash, err := hashOTPCode(code)
	if err != nil {
		return "", fmt.Errorf("hash otp code: %w", err)
	}

	now := time.Now()

	otp := &model.OTPCode{
		ID:           uuid.New(),
		Phone:        phone,
		CodeHash:     codeHash,
		Purpose:      purpose,
		ExpiresAt:    now.Add(s.codeTTL),
		Attempts:     0,
		BlockedUntil: nil,
		IsUsed:       false,
		CreatedAt:    now,
	}

	if err := s.otpRepo.Create(ctx, otp); err != nil {
		return "", fmt.Errorf("store otp code: %w", err)
	}

	return code, nil
}

func (s *OTPService) VerifyCode(
	ctx context.Context,
	phone string,
	purpose types.OTPPurpose,
	code string,
) error {
	otp, err := s.otpRepo.GetLatestByPhoneAndPurpose(ctx, phone, purpose)
	if err != nil {
		return fmt.Errorf("load otp code: %w", err)
	}

	now := time.Now()

	if otp.IsUsed {
		return fmt.Errorf("otp code already used")
	}

	if otp.BlockedUntil != nil && now.Before(*otp.BlockedUntil) {
		return fmt.Errorf("otp temporarily blocked until %s", otp.BlockedUntil.Format(time.RFC3339))
	}

	if now.After(otp.ExpiresAt) {
		return fmt.Errorf("otp code expired")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(otp.CodeHash), []byte(code)); err != nil {
		if incErr := s.otpRepo.IncrementAttempts(ctx, otp.ID); incErr != nil {
			return fmt.Errorf("increment otp attempts after invalid code: %w", incErr)
		}

		newAttempts := otp.Attempts + 1
		if newAttempts >= s.maxAttempts {
			blockedUntil := now.Add(s.blockDuration)
			if blockErr := s.otpRepo.SetBlockedUntil(ctx, otp.ID, blockedUntil); blockErr != nil {
				return fmt.Errorf("block otp after max attempts: %w", blockErr)
			}
			return fmt.Errorf("otp code invalid, too many attempts, blocked until %s", blockedUntil.Format(time.RFC3339))
		}

		return fmt.Errorf("otp code invalid")
	}

	if err := s.otpRepo.MarkUsed(ctx, otp.ID); err != nil {
		return fmt.Errorf("mark otp as used: %w", err)
	}

	return nil
}

func generate4DigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%04d", n.Int64()), nil
}

func hashOTPCode(code string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}
