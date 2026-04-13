package service

import (
	"context"
	"fmt"
	"time"

	"ScoringApp/internal/apperror"
	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"
	"ScoringApp/internal/validation"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type SMSProvider interface {
	SendSMS(ctx context.Context, phone string, message string) error
}

type AuthService struct {
	userRepo     *repository.UserRepository
	otpService   *OTPService
	smsProvider  SMSProvider
	tokenService *TokenService
	auditService *AuditService
}

func NewAuthService(
	userRepo *repository.UserRepository,
	otpService *OTPService,
	smsProvider SMSProvider,
	tokenService *TokenService,
	auditService *AuditService,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		otpService:   otpService,
		smsProvider:  smsProvider,
		tokenService: tokenService,
		auditService: auditService,
	}
}

func (s *AuthService) StartRegister(ctx context.Context, phone string) error {
	if err := validation.ValidateStartRegister(phone); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	exists, err := s.userRepo.ExistsByPhone(ctx, phone)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to check user existence", err)
	}
	if exists {
		return apperror.New(apperror.KindConflict, "user with this phone already exists")
	}

	code, err := s.otpService.GenerateAndStoreCode(ctx, phone, types.OTPPurposeRegister)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to generate register otp", err)
	}

	message := fmt.Sprintf("Код подтверждения: %s. Срок действия: 5 минут.", code)

	if err := s.smsProvider.SendSMS(ctx, phone, message); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to send register sms", err)
	}

	return nil
}

func (s *AuthService) VerifyRegisterCode(ctx context.Context, phone, code string) error {
	if err := validation.ValidatePhone(phone); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}
	if code == "" {
		return apperror.New(apperror.KindInvalidArgument, "code is required")
	}

	if err := s.otpService.VerifyCode(ctx, phone, types.OTPPurposeRegister, code); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	return nil
}

func (s *AuthService) CompleteRegister(
	ctx context.Context,
	lastName string,
	firstName string,
	middleName string,
	phone string,
	password string,
) (*model.User, error) {
	if err := validation.ValidateCompleteRegister(lastName, firstName, middleName, phone, password); err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	exists, err := s.userRepo.ExistsByPhone(ctx, phone)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to check user existence", err)
	}
	if exists {
		return nil, apperror.New(apperror.KindConflict, "user with this phone already exists")
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to hash password", err)
	}

	now := time.Now()

	user := &model.User{
		ID:           uuid.New(),
		LastName:     lastName,
		FirstName:    firstName,
		MiddleName:   middleName,
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         types.RoleClient,
		IsDeleted:    false,
		DeletedAt:    nil,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		_ = s.auditService.Log(ctx, nil, nil, types.AuditActionRegister, types.AuditEntityTypeUser, nil, types.AuditResultFailure)
		return nil, apperror.Wrap(apperror.KindInternal, "failed to create user", err)
	}

	_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionRegister, types.AuditEntityTypeUser, &user.ID, types.AuditResultSuccess)

	return user, nil
}

func (s *AuthService) StartLogin(ctx context.Context, phone string) error {
	if err := validation.ValidateStartLogin(phone); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	exists, err := s.userRepo.ExistsByPhone(ctx, phone)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to check user existence", err)
	}
	if !exists {
		return apperror.New(apperror.KindNotFound, "user with this phone does not exist")
	}

	code, err := s.otpService.GenerateAndStoreCode(ctx, phone, types.OTPPurposeLogin)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to generate login otp", err)
	}

	message := fmt.Sprintf("Код входа: %s. Срок действия: 5 минут.", code)

	if err := s.smsProvider.SendSMS(ctx, phone, message); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to send login sms", err)
	}

	return nil
}

func (s *AuthService) VerifyLoginCode(ctx context.Context, phone, code string) error {
	if err := validation.ValidatePhone(phone); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}
	if code == "" {
		return apperror.New(apperror.KindInvalidArgument, "code is required")
	}

	if err := s.otpService.VerifyCode(ctx, phone, types.OTPPurposeLogin, code); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	return nil
}

func (s *AuthService) LoginWithPassword(ctx context.Context, phone, password string) (*TokenPair, *model.User, error) {
	if err := validation.ValidatePhone(phone); err != nil {
		return nil, nil, apperror.New(apperror.KindInvalidArgument, err.Error())
	}
	if password == "" {
		return nil, nil, apperror.New(apperror.KindInvalidArgument, "password is required")
	}

	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		_ = s.auditService.Log(ctx, nil, nil, types.AuditActionLogin, types.AuditEntityTypeAuth, nil, types.AuditResultFailure)
		return nil, nil, apperror.New(apperror.KindNotFound, "user not found")
	}

	if user.IsDeleted {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionLogin, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return nil, nil, apperror.New(apperror.KindPermissionDenied, "user is deleted")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionLogin, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return nil, nil, apperror.New(apperror.KindUnauthenticated, "invalid password")
	}

	tokenPair, err := s.tokenService.GenerateTokenPair(user.ID, user.Phone, user.Role)
	if err != nil {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionLogin, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return nil, nil, apperror.Wrap(apperror.KindInternal, "failed to generate token pair", err)
	}

	_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionLogin, types.AuditEntityTypeAuth, &user.ID, types.AuditResultSuccess)

	return tokenPair, user, nil
}

func (s *AuthService) RefreshToken(_ context.Context, refreshToken string) (*TokenPair, error) {
	if refreshToken == "" {
		return nil, apperror.New(apperror.KindInvalidArgument, "refresh_token is required")
	}

	tokenPair, err := s.tokenService.Refresh(refreshToken)
	if err != nil {
		return nil, apperror.New(apperror.KindUnauthenticated, "invalid refresh token")
	}

	return tokenPair, nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func ptrUserRole(role types.UserRole) *types.UserRole {
	return &role
}

func (s *AuthService) CheckPhoneExists(ctx context.Context, phone string) (bool, error) {
	if err := validation.ValidatePhone(phone); err != nil {
		return false, apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	exists, err := s.userRepo.ExistsByPhone(ctx, phone)
	if err != nil {
		return false, apperror.Wrap(apperror.KindInternal, "failed to check user existence", err)
	}

	return exists, nil
}

func (s *AuthService) StartPasswordReset(ctx context.Context, phone string) error {
	if err := validation.ValidateStartPasswordReset(phone); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		return apperror.New(apperror.KindNotFound, "user not found")
	}

	if user.IsDeleted {
		return apperror.New(apperror.KindPermissionDenied, "user is deleted")
	}

	code, err := s.otpService.GenerateAndStoreCode(ctx, phone, types.OTPPurposePasswordReset)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to generate password reset otp", err)
	}

	message := fmt.Sprintf("Код для сброса пароля: %s. Срок действия: 5 минут.", code)

	if err := s.smsProvider.SendSMS(ctx, phone, message); err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to send password reset sms", err)
	}

	return nil
}

func (s *AuthService) ConfirmPasswordReset(ctx context.Context, phone, code, newPassword string) error {
	if err := validation.ValidateConfirmPasswordReset(phone, code, newPassword); err != nil {
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	user, err := s.userRepo.GetByPhone(ctx, phone)
	if err != nil {
		_ = s.auditService.Log(ctx, nil, nil, types.AuditActionResetPassword, types.AuditEntityTypeAuth, nil, types.AuditResultFailure)
		return apperror.New(apperror.KindNotFound, "user not found")
	}

	if user.IsDeleted {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionResetPassword, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return apperror.New(apperror.KindPermissionDenied, "user is deleted")
	}

	if err := s.otpService.VerifyCode(ctx, phone, types.OTPPurposePasswordReset, code); err != nil {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionResetPassword, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionResetPassword, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to hash password", err)
	}

	if err := s.userRepo.UpdatePassword(ctx, user.ID, passwordHash); err != nil {
		_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionResetPassword, types.AuditEntityTypeAuth, &user.ID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to update password", err)
	}

	_ = s.auditService.Log(ctx, &user.ID, ptrUserRole(user.Role), types.AuditActionResetPassword, types.AuditEntityTypeAuth, &user.ID, types.AuditResultSuccess)

	return nil
}
