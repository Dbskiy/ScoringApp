package service

import (
	"ScoringApp/internal/model"
	"context"
	"os"
	"testing"
	"time"

	"ScoringApp/config"
	"ScoringApp/internal/client"
	externalclient "ScoringApp/internal/client/external"
	"ScoringApp/internal/db"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func loadTestConfig(t *testing.T) *config.Config {
	t.Helper()

	cfg, err := config.Load("../../config/test.yaml")
	if err != nil {
		t.Fatalf("load test config: %v", err)
	}

	return cfg
}

func setupTestDB(t *testing.T) (*config.Config, *pgxpool.Pool) {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	if err := os.Chdir("../.."); err != nil {
		t.Fatalf("chdir to project root: %v", err)
	}

	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})

	cfg, err := config.Load("config/test.yaml")
	if err != nil {
		t.Fatalf("load test config from project root: %v", err)
	}

	if err := db.RunMigrations(cfg); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	pool, err := db.NewPostgresPool(context.Background(), cfg)
	if err != nil {
		t.Fatalf("create test postgres pool: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return cfg, pool
}

func truncateAuthTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	query := `
		TRUNCATE TABLE audit_logs, otp_codes, users CASCADE;
	`

	if _, err := pool.Exec(context.Background(), query); err != nil {
		t.Fatalf("truncate auth tables: %v", err)
	}
}

func truncateApplicationTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	query := `
		TRUNCATE TABLE 
			audit_logs,
			scoring_results,
			external_verification_results,
			credit_history_snapshots,
			credit_applications,
			otp_codes,
			users
		CASCADE;
	`

	if _, err := pool.Exec(context.Background(), query); err != nil {
		t.Fatalf("truncate application tables: %v", err)
	}
}

type testServices struct {
	UserRepo     *repository.UserRepository
	OTPRepo      *repository.OTPRepository
	AuditRepo    *repository.AuditRepository
	OTPService   *OTPService
	TokenService *TokenService
	AuditService *AuditService
	AuthService  *AuthService
}

func newTestServices(t *testing.T, pool *pgxpool.Pool) *testServices {
	t.Helper()

	cfg, err := config.Load("../../config/test.yaml")
	if err != nil {
		cfg, err = config.Load("config/test.yaml")
		if err != nil {
			t.Fatalf("load config for services: %v", err)
		}
	}

	userRepo := repository.NewUserRepository(pool)
	otpRepo := repository.NewOTPRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	otpService := NewOTPService(otpRepo)
	tokenService := NewTokenService(cfg)
	auditService := NewAuditService(auditRepo)
	smsProvider := NewMockSMSProvider()
	authService := NewAuthService(userRepo, otpService, smsProvider, tokenService, auditService)

	return &testServices{
		UserRepo:     userRepo,
		OTPRepo:      otpRepo,
		AuditRepo:    auditRepo,
		OTPService:   otpService,
		TokenService: tokenService,
		AuditService: auditService,
		AuthService:  authService,
	}
}

type applicationTestServices struct {
	UserRepo                    *repository.UserRepository
	ApplicationRepo             *repository.ApplicationRepository
	ScoringRepo                 *repository.ScoringRepository
	AuditRepo                   *repository.AuditRepository
	ExternalVerificationRepo    *repository.ExternalVerificationRepository
	CreditHistorySnapshotRepo   *repository.CreditHistorySnapshotRepository
	AuditService                *AuditService
	ScoringService              *ScoringService
	ExternalVerificationService *ExternalVerificationService
	ApplicationService          *ApplicationService
	MLClient                    *client.MLClient
	MVDClient                   *externalclient.MVDClient
	FSSPClient                  *externalclient.FSSPClient
	BankruptcyClient            *externalclient.BankruptcyClient
	FNSClient                   *externalclient.FNSEmployerClient
	BKIClient                   *externalclient.BKIClient
}

func newApplicationTestServices(t *testing.T, cfg *config.Config, pool *pgxpool.Pool) *applicationTestServices {
	t.Helper()

	userRepo := repository.NewUserRepository(pool)
	applicationRepo := repository.NewApplicationRepository(pool)
	scoringRepo := repository.NewScoringRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)
	externalVerificationRepo := repository.NewExternalVerificationRepository(pool)
	creditHistoryRepo := repository.NewCreditHistorySnapshotRepository(pool)

	auditService := NewAuditService(auditRepo)

	mlClient, err := client.NewMLClient(cfg)
	if err != nil {
		t.Fatalf("create ml client: %v", err)
	}
	t.Cleanup(func() {
		_ = mlClient.Close()
	})

	mvdClient, err := externalclient.NewMVDClient(cfg.External.MVDAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create mvd client: %v", err)
	}
	t.Cleanup(func() {
		_ = mvdClient.Close()
	})

	fsspClient, err := externalclient.NewFSSPClient(cfg.External.FSSPAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create fssp client: %v", err)
	}
	t.Cleanup(func() {
		_ = fsspClient.Close()
	})

	bankruptcyClient, err := externalclient.NewBankruptcyClient(cfg.External.BankruptcyAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create bankruptcy client: %v", err)
	}
	t.Cleanup(func() {
		_ = bankruptcyClient.Close()
	})

	fnsClient, err := externalclient.NewFNSEmployerClient(cfg.External.FNSAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create fns client: %v", err)
	}
	t.Cleanup(func() {
		_ = fnsClient.Close()
	})

	bkiClient, err := externalclient.NewBKIClient(cfg.External.BKIAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create bki client: %v", err)
	}
	t.Cleanup(func() {
		_ = bkiClient.Close()
	})

	scoringService := NewScoringService(mlClient, scoringRepo)

	externalVerificationService := NewExternalVerificationService(
		mvdClient,
		fsspClient,
		bankruptcyClient,
		fnsClient,
		bkiClient,
		externalVerificationRepo,
		creditHistoryRepo,
	)

	applicationService := NewApplicationService(
		applicationRepo,
		scoringRepo,
		scoringService,
		auditService,
		externalVerificationService,
	)

	return &applicationTestServices{
		UserRepo:                    userRepo,
		ApplicationRepo:             applicationRepo,
		ScoringRepo:                 scoringRepo,
		AuditRepo:                   auditRepo,
		ExternalVerificationRepo:    externalVerificationRepo,
		CreditHistorySnapshotRepo:   creditHistoryRepo,
		AuditService:                auditService,
		ScoringService:              scoringService,
		ExternalVerificationService: externalVerificationService,
		ApplicationService:          applicationService,
		MLClient:                    mlClient,
		MVDClient:                   mvdClient,
		FSSPClient:                  fsspClient,
		BankruptcyClient:            bankruptcyClient,
		FNSClient:                   fnsClient,
		BKIClient:                   bkiClient,
	}
}

func timeNow() time.Time {
	return time.Now()
}

func createClientUser(
	t *testing.T,
	userRepo *repository.UserRepository,
	phone string,
) uuid.UUID {
	t.Helper()

	passwordHash, err := hashPassword("ValidPass123!")
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}

	userID := uuid.New()
	now := uuid.New()
	_ = now

	user := &model.User{
		ID:           userID,
		LastName:     "Иванов",
		FirstName:    "Иван",
		MiddleName:   "Иванович",
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         types.RoleClient,
		IsDeleted:    false,
		CreatedAt:    timeNow(),
		UpdatedAt:    timeNow(),
	}

	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create client user: %v", err)
	}

	return userID
}

type repositoryUserForTest struct {
	ID           uuid.UUID
	LastName     string
	FirstName    string
	MiddleName   string
	Phone        string
	PasswordHash string
	Role         types.UserRole
}

func (u *repositoryUserForTest) toModelUser() *repositoryUserModelAdapter {
	return &repositoryUserModelAdapter{
		ID:           u.ID,
		LastName:     u.LastName,
		FirstName:    u.FirstName,
		MiddleName:   u.MiddleName,
		Phone:        u.Phone,
		PasswordHash: u.PasswordHash,
		Role:         u.Role,
	}
}

type repositoryUserModelAdapter struct {
	ID           uuid.UUID
	LastName     string
	FirstName    string
	MiddleName   string
	Phone        string
	PasswordHash string
	Role         types.UserRole
}

func (u *repositoryUserModelAdapter) toModel() *repositoryUserCreateModel {
	return &repositoryUserCreateModel{
		ID:           u.ID,
		LastName:     u.LastName,
		FirstName:    u.FirstName,
		MiddleName:   u.MiddleName,
		Phone:        u.Phone,
		PasswordHash: u.PasswordHash,
		Role:         u.Role,
	}
}

type repositoryUserCreateModel struct {
	ID           uuid.UUID
	LastName     string
	FirstName    string
	MiddleName   string
	Phone        string
	PasswordHash string
	Role         types.UserRole
}

func (u *repositoryUserModelAdapter) toModelUser() *repositoryUserCreateModel {
	return u.toModel()
}

func createApplicationClientUser(
	t *testing.T,
	userRepo *repository.UserRepository,
	phone string,
) uuid.UUID {
	t.Helper()

	passwordHash, err := hashPassword("ValidPass123!")
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}

	userID := uuid.New()
	now := time.Now()

	user := &model.User{
		ID:           userID,
		LastName:     "Иванов",
		FirstName:    "Иван",
		MiddleName:   "Иванович",
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         types.RoleClient,
		IsDeleted:    false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create client user: %v", err)
	}

	return userID
}

type operatorTestServices struct {
	UserRepo                  *repository.UserRepository
	ApplicationRepo           *repository.ApplicationRepository
	OperatorApplicationRepo   *repository.OperatorApplicationRepository
	ScoringRepo               *repository.ScoringRepository
	ManualVerificationRepo    *repository.ManualVerificationRepository
	ApplicationDecisionRepo   *repository.ApplicationDecisionRepository
	AuditRepo                 *repository.AuditRepository
	ExternalVerificationRepo  *repository.ExternalVerificationRepository
	CreditHistorySnapshotRepo *repository.CreditHistorySnapshotRepository

	AuditService                *AuditService
	ScoringService              *ScoringService
	ExternalVerificationService *ExternalVerificationService
	ApplicationService          *ApplicationService
	OperatorService             *OperatorService

	MLClient         *client.MLClient
	MVDClient        *externalclient.MVDClient
	FSSPClient       *externalclient.FSSPClient
	BankruptcyClient *externalclient.BankruptcyClient
	FNSClient        *externalclient.FNSEmployerClient
	BKIClient        *externalclient.BKIClient
}

func newOperatorTestServices(t *testing.T, cfg *config.Config, pool *pgxpool.Pool) *operatorTestServices {
	t.Helper()

	userRepo := repository.NewUserRepository(pool)
	applicationRepo := repository.NewApplicationRepository(pool)
	operatorAppRepo := repository.NewOperatorApplicationRepository(pool)
	scoringRepo := repository.NewScoringRepository(pool)
	verificationRepo := repository.NewManualVerificationRepository(pool)
	decisionRepo := repository.NewApplicationDecisionRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)
	externalVerificationRepo := repository.NewExternalVerificationRepository(pool)
	creditHistoryRepo := repository.NewCreditHistorySnapshotRepository(pool)

	auditService := NewAuditService(auditRepo)

	mlClient, err := client.NewMLClient(cfg)
	if err != nil {
		t.Fatalf("create ml client: %v", err)
	}
	t.Cleanup(func() { _ = mlClient.Close() })

	mvdClient, err := externalclient.NewMVDClient(cfg.External.MVDAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create mvd client: %v", err)
	}
	t.Cleanup(func() { _ = mvdClient.Close() })

	fsspClient, err := externalclient.NewFSSPClient(cfg.External.FSSPAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create fssp client: %v", err)
	}
	t.Cleanup(func() { _ = fsspClient.Close() })

	bankruptcyClient, err := externalclient.NewBankruptcyClient(cfg.External.BankruptcyAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create bankruptcy client: %v", err)
	}
	t.Cleanup(func() { _ = bankruptcyClient.Close() })

	fnsClient, err := externalclient.NewFNSEmployerClient(cfg.External.FNSAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create fns client: %v", err)
	}
	t.Cleanup(func() { _ = fnsClient.Close() })

	bkiClient, err := externalclient.NewBKIClient(cfg.External.BKIAddress, cfg.External.Timeout)
	if err != nil {
		t.Fatalf("create bki client: %v", err)
	}
	t.Cleanup(func() { _ = bkiClient.Close() })

	scoringService := NewScoringService(mlClient, scoringRepo)

	externalVerificationService := NewExternalVerificationService(
		mvdClient,
		fsspClient,
		bankruptcyClient,
		fnsClient,
		bkiClient,
		externalVerificationRepo,
		creditHistoryRepo,
	)

	applicationService := NewApplicationService(
		applicationRepo,
		scoringRepo,
		scoringService,
		auditService,
		externalVerificationService,
	)

	operatorService := NewOperatorService(
		operatorAppRepo,
		scoringRepo,
		verificationRepo,
		decisionRepo,
		auditService,
	)

	return &operatorTestServices{
		UserRepo:                    userRepo,
		ApplicationRepo:             applicationRepo,
		OperatorApplicationRepo:     operatorAppRepo,
		ScoringRepo:                 scoringRepo,
		ManualVerificationRepo:      verificationRepo,
		ApplicationDecisionRepo:     decisionRepo,
		AuditRepo:                   auditRepo,
		ExternalVerificationRepo:    externalVerificationRepo,
		CreditHistorySnapshotRepo:   creditHistoryRepo,
		AuditService:                auditService,
		ScoringService:              scoringService,
		ExternalVerificationService: externalVerificationService,
		ApplicationService:          applicationService,
		OperatorService:             operatorService,
		MLClient:                    mlClient,
		MVDClient:                   mvdClient,
		FSSPClient:                  fsspClient,
		BankruptcyClient:            bankruptcyClient,
		FNSClient:                   fnsClient,
		BKIClient:                   bkiClient,
	}
}

func createOperatorUser(
	t *testing.T,
	userRepo *repository.UserRepository,
	phone string,
) uuid.UUID {
	t.Helper()

	passwordHash, err := hashPassword("ValidPass123!")
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}

	userID := uuid.New()
	now := time.Now()

	user := &model.User{
		ID:           userID,
		LastName:     "Петров",
		FirstName:    "Петр",
		MiddleName:   "Петрович",
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         types.RoleOperator,
		IsDeleted:    false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create operator user: %v", err)
	}

	return userID
}

type adminTestServices struct {
	UserRepo      *repository.UserRepository
	AdminUserRepo *repository.AdminUserRepository
	AuditRepo     *repository.AuditRepository
	AuditService  *AuditService
	AdminService  *AdminService
}

func newAdminTestServices(t *testing.T, pool *pgxpool.Pool) *adminTestServices {
	t.Helper()

	userRepo := repository.NewUserRepository(pool)
	adminUserRepo := repository.NewAdminUserRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	auditService := NewAuditService(auditRepo)
	adminService := NewAdminService(adminUserRepo, auditService)

	return &adminTestServices{
		UserRepo:      userRepo,
		AdminUserRepo: adminUserRepo,
		AuditRepo:     auditRepo,
		AuditService:  auditService,
		AdminService:  adminService,
	}
}

func createAdminUser(
	t *testing.T,
	userRepo *repository.UserRepository,
	phone string,
) uuid.UUID {
	t.Helper()

	passwordHash, err := hashPassword("ValidPass123!")
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}

	userID := uuid.New()
	now := time.Now()

	user := &model.User{
		ID:           userID,
		LastName:     "Сидоров",
		FirstName:    "Сидор",
		MiddleName:   "Сидорович",
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         types.RoleAdmin,
		IsDeleted:    false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("create admin user: %v", err)
	}

	return userID
}
