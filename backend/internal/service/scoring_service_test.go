package service

import (
	"math"
	"testing"

	"ScoringApp/internal/model"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

func TestBuildMLPredictRequest(t *testing.T) {
	app := &model.CreditApplication{
		ID:                uuid.New(),
		ClientID:          uuid.New(),
		ApplicationNumber: "APP-TEST",
		Status:            types.ApplicationStatusManualReview,

		CreditAmount:    240000,
		CreditTermYears: 2,
		Purpose:         "car",
		FullName:        "Ivan Ivanov",
		Phone:           "+79991234567",
		Consent:         true,

		Passport:       "1234 567890",
		BirthDate:      "01.01.2000",
		BirthPlace:     "Moscow",
		DepartmentCode: "123-456",
		IssueDate:      "01.01.2020",
		IssuedBy:       "MVD",
		PostalCode:     "101000",
		Region:         "Moscow",
		Street:         "Tverskaya",
		House:          "1",
		Building:       "",
		Apartment:      "1",

		EmploymentType:   types.EmploymentTypeOfficial,
		Organization:     "Company",
		Position:         "Engineer",
		ExperienceYears:  2,
		ExperienceMonths: 3,
		ExperienceDays:   10,
		WorkAddress:      "Office address",

		MonthlyIncome: 80000,
		FamilyStatus:  types.FamilyStatusMarried,
		SNILS:         "123-456-789 00",
		Education:     types.EducationLevelHigher,
	}

	creditHistory := &model.CreditHistorySnapshot{
		ID:                   uuid.New(),
		ApplicationID:        app.ID,
		BureauLoansCount:     3,
		BureauActiveLoans:    2,
		BureauTotalCreditSum: 500000,
		BureauTotalDebt:      120000,
		BureauTotalOverdue:   5000,
	}

	req := buildMLPredictRequest(app, creditHistory)

	if req == nil {
		t.Fatal("expected non-nil request")
	}

	if req.MonthlyIncome != app.MonthlyIncome {
		t.Fatalf("expected monthly income %v, got %v", app.MonthlyIncome, req.MonthlyIncome)
	}

	if req.CreditAmount != app.CreditAmount {
		t.Fatalf("expected credit amount %v, got %v", app.CreditAmount, req.CreditAmount)
	}

	expectedMonthlyPayment := 10000.0
	if req.MonthlyPayment != expectedMonthlyPayment {
		t.Fatalf("expected monthly payment %v, got %v", expectedMonthlyPayment, req.MonthlyPayment)
	}

	expectedGoodsPrice := 223200.0
	if math.Abs(req.GoodsPrice-expectedGoodsPrice) > 0.000001 {
		t.Fatalf("expected goods price %v, got %v", expectedGoodsPrice, req.GoodsPrice)
	}

	if req.EducationLevel != "Higher education" {
		t.Fatalf("expected education level %q, got %q", "Higher education", req.EducationLevel)
	}

	if req.FamilyStatus != "Married" {
		t.Fatalf("expected family status %q, got %q", "Married", req.FamilyStatus)
	}

	if req.EmploymentType != "Working" {
		t.Fatalf("expected employment type %q, got %q", "Working", req.EmploymentType)
	}

	if req.BureauLoansCount != creditHistory.BureauLoansCount {
		t.Fatalf("expected bureau loans count %v, got %v", creditHistory.BureauLoansCount, req.BureauLoansCount)
	}

	if req.BureauActiveLoans != creditHistory.BureauActiveLoans {
		t.Fatalf("expected bureau active loans %v, got %v", creditHistory.BureauActiveLoans, req.BureauActiveLoans)
	}

	if req.BureauTotalCreditSum != creditHistory.BureauTotalCreditSum {
		t.Fatalf("expected bureau total credit sum %v, got %v", creditHistory.BureauTotalCreditSum, req.BureauTotalCreditSum)
	}

	if req.BureauTotalDebt != creditHistory.BureauTotalDebt {
		t.Fatalf("expected bureau total debt %v, got %v", creditHistory.BureauTotalDebt, req.BureauTotalDebt)
	}

	if req.BureauTotalOverdue != creditHistory.BureauTotalOverdue {
		t.Fatalf("expected bureau total overdue %v, got %v", creditHistory.BureauTotalOverdue, req.BureauTotalOverdue)
	}

	if req.AgeDays >= 0 {
		t.Fatalf("expected negative age_days, got %v", req.AgeDays)
	}

	expectedEmploymentDays := float64(-(2*365 + 3*30 + 10))
	if req.EmploymentDays != expectedEmploymentDays {
		t.Fatalf("expected employment days %v, got %v", expectedEmploymentDays, req.EmploymentDays)
	}
}
