package app

import (
	"ScoringApp/config"
	"ScoringApp/internal/client"
	externalclient "ScoringApp/internal/client/external"
	"ScoringApp/internal/db"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/server"
	"ScoringApp/internal/service"
	transportgrpc "ScoringApp/internal/transport/grpc"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	cfg            *config.Config
	dbPool         *pgxpool.Pool
	grpcServer     *server.GRPCServer
	mlClient       *client.MLClient
	externalCloser *externalclient.MultiCloser
}

func New(cfg *config.Config) (*App, error) {
	dbPool, err := db.NewPostgresPool(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	mlClient, err := client.NewMLClient(cfg)
	if err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("create ml client: %w", err)
	}

	mvdClient, err := externalclient.NewMVDClient(cfg.External.MVDAddress, cfg.External.Timeout)
	if err != nil {
		dbPool.Close()
		_ = mlClient.Close()
		return nil, fmt.Errorf("create mvd client: %w", err)
	}

	fsspClient, err := externalclient.NewFSSPClient(cfg.External.FSSPAddress, cfg.External.Timeout)
	if err != nil {
		dbPool.Close()
		_ = mlClient.Close()
		_ = mvdClient.Close()
		return nil, fmt.Errorf("create fssp client: %w", err)
	}

	bankruptcyClient, err := externalclient.NewBankruptcyClient(cfg.External.BankruptcyAddress, cfg.External.Timeout)
	if err != nil {
		dbPool.Close()
		_ = mlClient.Close()
		_ = mvdClient.Close()
		_ = fsspClient.Close()
		return nil, fmt.Errorf("create bankruptcy client: %w", err)
	}

	fnsClient, err := externalclient.NewFNSEmployerClient(cfg.External.FNSAddress, cfg.External.Timeout)
	if err != nil {
		dbPool.Close()
		_ = mlClient.Close()
		_ = mvdClient.Close()
		_ = fsspClient.Close()
		_ = bankruptcyClient.Close()
		return nil, fmt.Errorf("create fns client: %w", err)
	}

	bkiClient, err := externalclient.NewBKIClient(cfg.External.BKIAddress, cfg.External.Timeout)
	if err != nil {
		dbPool.Close()
		_ = mlClient.Close()
		_ = mvdClient.Close()
		_ = fsspClient.Close()
		_ = bankruptcyClient.Close()
		_ = fnsClient.Close()
		return nil, fmt.Errorf("create bki client: %w", err)
	}

	externalCloser := &externalclient.MultiCloser{
		MVD:        mvdClient,
		FSSP:       fsspClient,
		Bankruptcy: bankruptcyClient,
		FNS:        fnsClient,
		BKI:        bkiClient,
	}

	userRepo := repository.NewUserRepository(dbPool)
	adminUserRepo := repository.NewAdminUserRepository(dbPool)
	otpRepo := repository.NewOTPRepository(dbPool)
	applicationRepo := repository.NewApplicationRepository(dbPool)
	operatorAppRepo := repository.NewOperatorApplicationRepository(dbPool)
	scoringRepo := repository.NewScoringRepository(dbPool)
	verificationRepo := repository.NewManualVerificationRepository(dbPool)
	decisionRepo := repository.NewApplicationDecisionRepository(dbPool)
	auditRepo := repository.NewAuditRepository(dbPool)
	externalVerificationRepo := repository.NewExternalVerificationRepository(dbPool)
	creditHistoryRepo := repository.NewCreditHistorySnapshotRepository(dbPool)

	otpService := service.NewOTPService(otpRepo)
	smsProvider := service.NewMockSMSProvider()
	tokenService := service.NewTokenService(cfg)
	auditService := service.NewAuditService(auditRepo)
	scoringService := service.NewScoringService(mlClient, scoringRepo)

	externalVerificationService := service.NewExternalVerificationService(
		mvdClient,
		fsspClient,
		bankruptcyClient,
		fnsClient,
		bkiClient,
		externalVerificationRepo,
		creditHistoryRepo,
	)

	authService := service.NewAuthService(userRepo, otpService, smsProvider, tokenService, auditService)
	applicationService := service.NewApplicationService(
		applicationRepo,
		scoringRepo,
		scoringService,
		auditService,
		externalVerificationService,
	)
	operatorService := service.NewOperatorService(operatorAppRepo, scoringRepo, verificationRepo, decisionRepo, auditService)
	adminService := service.NewAdminService(adminUserRepo, auditService)

	authHandler := transportgrpc.NewAuthHandler(authService)
	applicationHandler := transportgrpc.NewApplicationHandler(applicationService)
	operatorHandler := transportgrpc.NewOperatorHandler(operatorService)
	adminHandler := transportgrpc.NewAdminHandler(adminService)

	authInterceptor := server.NewAuthInterceptor(tokenService)

	grpcServer, err := server.NewGRPCServer(
		cfg,
		server.Handlers{
			AuthHandler:        authHandler,
			ApplicationHandler: applicationHandler,
			OperatorHandler:    operatorHandler,
			AdminHandler:       adminHandler,
		},
		server.Dependencies{
			AuthInterceptor: authInterceptor,
		},
	)
	if err != nil {
		dbPool.Close()
		_ = mlClient.Close()
		externalCloser.CloseAll()
		return nil, fmt.Errorf("create grpc server: %w", err)
	}

	return &App{
		cfg:            cfg,
		dbPool:         dbPool,
		grpcServer:     grpcServer,
		mlClient:       mlClient,
		externalCloser: externalCloser,
	}, nil
}

func (a *App) Run() error {
	log.Printf("postgres connected")
	log.Printf("grpc server configured on %s:%d", a.cfg.GRPC.Host, a.cfg.GRPC.Port)

	return a.grpcServer.Run()
}

func (a *App) Close() {
	if a.externalCloser != nil {
		a.externalCloser.CloseAll()
	}
	if a.mlClient != nil {
		_ = a.mlClient.Close()
	}
	if a.dbPool != nil {
		a.dbPool.Close()
	}
}
