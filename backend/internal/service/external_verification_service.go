package service

import (
	"context"
	"fmt"
	"time"

	bankruptcypb "ScoringApp/gen/genproto/external/bankruptcy"
	"ScoringApp/internal/client/external"
	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"

	"github.com/google/uuid"
)

type ExternalVerificationService struct {
	mvdClient        *external.MVDClient
	fsspClient       *external.FSSPClient
	bankruptcyClient *external.BankruptcyClient
	fnsClient        *external.FNSEmployerClient
	bkiClient        *external.BKIClient

	externalVerificationRepo *repository.ExternalVerificationRepository
	creditHistoryRepo        *repository.CreditHistorySnapshotRepository
}

func NewExternalVerificationService(
	mvdClient *external.MVDClient,
	fsspClient *external.FSSPClient,
	bankruptcyClient *external.BankruptcyClient,
	fnsClient *external.FNSEmployerClient,
	bkiClient *external.BKIClient,
	externalVerificationRepo *repository.ExternalVerificationRepository,
	creditHistoryRepo *repository.CreditHistorySnapshotRepository,
) *ExternalVerificationService {
	return &ExternalVerificationService{
		mvdClient:                mvdClient,
		fsspClient:               fsspClient,
		bankruptcyClient:         bankruptcyClient,
		fnsClient:                fnsClient,
		bkiClient:                bkiClient,
		externalVerificationRepo: externalVerificationRepo,
		creditHistoryRepo:        creditHistoryRepo,
	}
}

type ExternalVerificationBundle struct {
	Verification  *model.ExternalVerificationResult
	CreditHistory *model.CreditHistorySnapshot
}

func (s *ExternalVerificationService) RunAllChecks(
	ctx context.Context,
	app *model.CreditApplication,
) (*ExternalVerificationBundle, error) {
	passportSeries, passportNumber, err := external.SplitPassport(app.Passport)
	if err != nil {
		return nil, fmt.Errorf("split passport: %w", err)
	}

	lastName, firstName, middleName, err := external.SplitFullName(app.FullName)
	if err != nil {
		return nil, fmt.Errorf("split full name: %w", err)
	}

	mvdResp, err := s.mvdClient.CheckPassport(ctx, passportSeries, passportNumber)
	if err != nil {
		return nil, fmt.Errorf("check passport via mvd: %w", err)
	}

	fsspResp, err := s.fsspClient.CheckDebts(
		ctx,
		lastName,
		firstName,
		middleName,
		app.BirthDate,
		app.Region,
	)
	if err != nil {
		return nil, fmt.Errorf("check debts via fssp: %w", err)
	}

	bankruptcyResp, err := s.bankruptcyClient.CheckBankruptcy(
		ctx,
		app.FullName,
		app.BirthDate,
		app.SNILS,
	)
	if err != nil {
		return nil, fmt.Errorf("check bankruptcy: %w", err)
	}

	fnsResp, err := s.fnsClient.CheckEmployer(
		ctx,
		app.Organization,
		string(app.EmploymentType),
	)
	if err != nil {
		return nil, fmt.Errorf("check employer via fns: %w", err)
	}

	bkiResp, err := s.bkiClient.GetCreditHistory(
		ctx,
		app.FullName,
		app.BirthDate,
		app.Passport,
		app.SNILS,
	)
	if err != nil {
		return nil, fmt.Errorf("get credit history via bki: %w", err)
	}

	verification := &model.ExternalVerificationResult{
		ID:                 uuid.New(),
		ApplicationID:      app.ID,
		PassportValid:      mvdResp.GetPassportValid(),
		PassportStatusCode: int(mvdResp.GetStatusCode()),
		PassportStatusText: mvdResp.GetStatusText(),

		EmployerVerified:   fnsResp.GetOrganizationFound(),
		EmployerActive:     fnsResp.GetOrganizationActive(),
		EmployerStatusText: fnsResp.GetStatusText(),

		FSSPDebtFound: fsspResp.GetDebtsFound(),
		FSSPDebtCount: int(fsspResp.GetDebtsCount()),
		FSSPTotalDebt: fsspResp.GetTotalDebt(),

		BankruptcyFound:      bankruptcyResp.GetBankruptcyFound(),
		BankruptcyStatus:     firstBankruptcyStatus(bankruptcyResp.GetRecords()),
		BankruptcyCaseNumber: firstBankruptcyCaseNumber(bankruptcyResp.GetRecords()),
		BankruptcyActive:     firstBankruptcyIsActive(bankruptcyResp.GetRecords()),

		CreatedAt: time.Now(),
	}

	creditHistory := &model.CreditHistorySnapshot{
		ID:                   uuid.New(),
		ApplicationID:        app.ID,
		BureauLoansCount:     bkiResp.GetBureauLoansCount(),
		BureauActiveLoans:    bkiResp.GetBureauActiveLoans(),
		BureauTotalCreditSum: bkiResp.GetBureauTotalCreditSum(),
		BureauTotalDebt:      bkiResp.GetBureauTotalDebt(),
		BureauTotalOverdue:   bkiResp.GetBureauTotalOverdue(),
		CreatedAt:            time.Now(),
	}

	if err := s.externalVerificationRepo.Create(ctx, verification); err != nil {
		return nil, fmt.Errorf("save external verification result: %w", err)
	}

	if err := s.creditHistoryRepo.Create(ctx, creditHistory); err != nil {
		return nil, fmt.Errorf("save credit history snapshot: %w", err)
	}

	return &ExternalVerificationBundle{
		Verification:  verification,
		CreditHistory: creditHistory,
	}, nil
}

func firstBankruptcyStatus(records []*bankruptcypb.BankruptcyRecord) string {
	if len(records) == 0 {
		return ""
	}
	return records[0].GetStatus()
}

func firstBankruptcyCaseNumber(records []*bankruptcypb.BankruptcyRecord) string {
	if len(records) == 0 {
		return ""
	}
	return records[0].GetCaseNumber()
}

func firstBankruptcyIsActive(records []*bankruptcypb.BankruptcyRecord) bool {
	if len(records) == 0 {
		return false
	}
	return records[0].GetIsActive()
}
