package service

import (
	"context"
	"fmt"
	"time"

	mlpb "ScoringApp/gen/genproto/ml"
	"ScoringApp/internal/client"
	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type ScoringService struct {
	mlClient    *client.MLClient
	scoringRepo *repository.ScoringRepository
}

func NewScoringService(
	mlClient *client.MLClient,
	scoringRepo *repository.ScoringRepository,
) *ScoringService {
	return &ScoringService{
		mlClient:    mlClient,
		scoringRepo: scoringRepo,
	}
}

func (s *ScoringService) RunInitialScoring(
	ctx context.Context,
	app *model.CreditApplication,
	creditHistory *model.CreditHistorySnapshot,
) (*model.ScoringResult, error) {
	req := buildMLPredictRequest(app, creditHistory)

	resp, err := s.mlClient.Predict(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("call ml predict: %w", err)
	}

	result := &model.ScoringResult{
		ID:                  uuid.New(),
		ApplicationID:       app.ID,
		DefaultProbability:  resp.GetDefaultProbability(),
		Score:               int(resp.GetScore()),
		RiskCategory:        types.RiskCategory(resp.GetRiskCategory()),
		PreliminaryDecision: types.PreliminaryDecision(resp.GetPreliminaryDecision()),
		CreatedAt:           time.Now(),
	}

	if err := s.scoringRepo.Create(ctx, result); err != nil {
		return nil, fmt.Errorf("save scoring result: %w", err)
	}

	return result, nil
}

func buildMLPredictRequest(
	app *model.CreditApplication,
	creditHistory *model.CreditHistorySnapshot,
) *mlpb.PredictRequest {
	ageDays := convertBirthDateToAgeDays(app.BirthDate)
	employmentDays := convertExperienceToEmploymentDays(
		app.ExperienceYears,
		app.ExperienceMonths,
		app.ExperienceDays,
	)

	monthlyPayment := estimateMonthlyPayment(app.CreditAmount, app.CreditTermYears)
	goodsPrice := estimateGoodsPrice(app.CreditAmount)

	educationLevel := mapEducationToML(string(app.Education))
	familyStatus := mapFamilyStatusToML(string(app.FamilyStatus))
	employmentType := mapEmploymentTypeToML(string(app.EmploymentType))

	return &mlpb.PredictRequest{
		AgeDays:              ageDays,
		MonthlyIncome:        app.MonthlyIncome,
		EmploymentType:       employmentType,
		EmploymentDays:       employmentDays,
		EducationLevel:       educationLevel,
		FamilyStatus:         familyStatus,
		CreditAmount:         app.CreditAmount,
		MonthlyPayment:       monthlyPayment,
		GoodsPrice:           goodsPrice,
		BureauLoansCount:     creditHistory.BureauLoansCount,
		BureauActiveLoans:    creditHistory.BureauActiveLoans,
		BureauTotalCreditSum: creditHistory.BureauTotalCreditSum,
		BureauTotalDebt:      creditHistory.BureauTotalDebt,
		BureauTotalOverdue:   creditHistory.BureauTotalOverdue,
	}
}
