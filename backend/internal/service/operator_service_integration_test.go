package service

import (
	"context"
	"testing"

	"ScoringApp/internal/authctx"
	"ScoringApp/internal/model"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

const (
	testOperatorPhone = "+7 (999) 222-22-22"
)

func operatorCtx(operatorID uuid.UUID) context.Context {
	return authctx.SetAuthContext(
		context.Background(),
		operatorID.String(),
		testOperatorPhone,
		types.RoleOperator,
	)
}

func createManualReviewApplication(
	t *testing.T,
	svc *operatorTestServices,
	clientID uuid.UUID,
	clientPhone string,
) *model.CreditApplication {
	t.Helper()

	ctx := authctx.SetAuthContext(
		context.Background(),
		clientID.String(),
		clientPhone,
		types.RoleClient,
	)

	input := validApplicationInput()
	input.Phone = clientPhone

	app, err := svc.ApplicationService.CreateApplication(ctx, input)
	if err != nil {
		t.Fatalf("CreateApplication() error = %v", err)
	}

	if err := svc.OperatorApplicationRepo.UpdateStatus(context.Background(), app.ID, types.ApplicationStatusManualReview); err != nil {
		t.Fatalf("UpdateStatus() manual review error = %v", err)
	}

	stored, err := svc.OperatorApplicationRepo.GetByID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	return stored
}

func TestOperatorService_ListPendingApplications_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	_ = createManualReviewApplication(t, svc, clientID, testAppPhone)

	apps, err := svc.OperatorService.ListPendingApplications(operatorCtx(operatorID))
	if err != nil {
		t.Fatalf("ListPendingApplications() error = %v", err)
	}

	if len(apps) != 1 {
		t.Fatalf("expected 1 pending application, got %d", len(apps))
	}

	if apps[0].Status != types.ApplicationStatusManualReview {
		t.Fatalf("expected status = %s, got %s", types.ApplicationStatusManualReview, apps[0].Status)
	}
}

func TestOperatorService_ListPendingApplications_WrongRole(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)
	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := authctx.SetAuthContext(
		context.Background(),
		clientID.String(),
		testAppPhone,
		types.RoleClient,
	)

	_, err := svc.OperatorService.ListPendingApplications(ctx)
	if err == nil {
		t.Fatal("expected permission error for non-operator role")
	}
}

func TestOperatorService_GetApplicationForOperator_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	app := createManualReviewApplication(t, svc, clientID, testAppPhone)

	gotApp, scoring, verification, decision, err := svc.OperatorService.GetApplicationForOperator(
		operatorCtx(operatorID),
		app.ID.String(),
	)
	if err != nil {
		t.Fatalf("GetApplicationForOperator() error = %v", err)
	}

	if gotApp == nil {
		t.Fatal("expected application")
	}
	if gotApp.ID != app.ID {
		t.Fatalf("expected application id = %s, got %s", app.ID, gotApp.ID)
	}
	if scoring == nil {
		t.Fatal("expected scoring result")
	}
	if verification != nil {
		t.Fatal("expected nil verification before submit")
	}
	if decision != nil {
		t.Fatal("expected nil decision before submit")
	}
}

func TestOperatorService_GetApplicationForOperator_InvalidApplicationID(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	_, _, _, _, err := svc.OperatorService.GetApplicationForOperator(operatorCtx(operatorID), "invalid-id")
	if err == nil {
		t.Fatal("expected invalid application id error")
	}
}

func TestOperatorService_GetApplicationForOperator_NotFound(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	_, _, _, _, err := svc.OperatorService.GetApplicationForOperator(operatorCtx(operatorID), uuid.New().String())
	if err == nil {
		t.Fatal("expected not found error")
	}
}

func TestOperatorService_SubmitManualVerification_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	app := createManualReviewApplication(t, svc, clientID, testAppPhone)

	err := svc.OperatorService.SubmitManualVerification(
		operatorCtx(operatorID),
		app.ID.String(),
		string(types.ManualVerificationResultCorrect),
		"Данные подтверждены",
	)
	if err != nil {
		t.Fatalf("SubmitManualVerification() error = %v", err)
	}

	verification, err := svc.ManualVerificationRepo.GetLatestByApplicationID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("GetLatestByApplicationID() verification error = %v", err)
	}

	if verification.Result != types.ManualVerificationResultCorrect {
		t.Fatalf("expected result = %s, got %s", types.ManualVerificationResultCorrect, verification.Result)
	}
}

func TestOperatorService_SubmitManualVerification_InvalidResult(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	err := svc.OperatorService.SubmitManualVerification(
		operatorCtx(operatorID),
		uuid.New().String(),
		"invalid_result",
		"test",
	)
	if err == nil {
		t.Fatal("expected invalid manual verification result error")
	}
}

func TestOperatorService_SubmitApplicationDecision_Approved(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	app := createManualReviewApplication(t, svc, clientID, testAppPhone)

	decision, err := svc.OperatorService.SubmitApplicationDecision(
		operatorCtx(operatorID),
		app.ID.String(),
		string(types.FinalDecisionApproved),
		"Одобрено оператором",
	)
	if err != nil {
		t.Fatalf("SubmitApplicationDecision() error = %v", err)
	}

	if decision == nil {
		t.Fatal("expected decision record")
	}

	if decision.Decision != types.FinalDecisionApproved {
		t.Fatalf("expected decision = %s, got %s", types.FinalDecisionApproved, decision.Decision)
	}

	storedApp, err := svc.OperatorApplicationRepo.GetByID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if storedApp.Status != types.ApplicationStatusApproved {
		t.Fatalf("expected application status = %s, got %s", types.ApplicationStatusApproved, storedApp.Status)
	}
}

func TestOperatorService_SubmitApplicationDecision_Rejected(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	app := createManualReviewApplication(t, svc, clientID, testAppPhone)

	_, err := svc.OperatorService.SubmitApplicationDecision(
		operatorCtx(operatorID),
		app.ID.String(),
		string(types.FinalDecisionRejected),
		"Отклонено оператором",
	)
	if err != nil {
		t.Fatalf("SubmitApplicationDecision() error = %v", err)
	}

	storedApp, err := svc.OperatorApplicationRepo.GetByID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if storedApp.Status != types.ApplicationStatusRejected {
		t.Fatalf("expected application status = %s, got %s", types.ApplicationStatusRejected, storedApp.Status)
	}
}

func TestOperatorService_SubmitApplicationDecision_InvalidDecision(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	_, err := svc.OperatorService.SubmitApplicationDecision(
		operatorCtx(operatorID),
		uuid.New().String(),
		"invalid_decision",
		"test",
	)
	if err == nil {
		t.Fatal("expected invalid final decision error")
	}
}

func TestOperatorService_ListReports_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	app := createManualReviewApplication(t, svc, clientID, testAppPhone)

	_, err := svc.OperatorService.SubmitApplicationDecision(
		operatorCtx(operatorID),
		app.ID.String(),
		string(types.FinalDecisionApproved),
		"Одобрено оператором",
	)
	if err != nil {
		t.Fatalf("SubmitApplicationDecision() error = %v", err)
	}

	reports, err := svc.OperatorService.ListReports(operatorCtx(operatorID))
	if err != nil {
		t.Fatalf("ListReports() error = %v", err)
	}

	if len(reports) == 0 {
		t.Fatal("expected at least one report")
	}
}

func TestOperatorService_GetReportByApplicationID_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)

	clientID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	app := createManualReviewApplication(t, svc, clientID, testAppPhone)

	_, err := svc.OperatorService.SubmitApplicationDecision(
		operatorCtx(operatorID),
		app.ID.String(),
		string(types.FinalDecisionApproved),
		"Одобрено оператором",
	)
	if err != nil {
		t.Fatalf("SubmitApplicationDecision() error = %v", err)
	}

	report, err := svc.OperatorService.GetReportByApplicationID(operatorCtx(operatorID), app.ID.String())
	if err != nil {
		t.Fatalf("GetReportByApplicationID() error = %v", err)
	}

	if report == nil {
		t.Fatal("expected report")
	}

	if report.ApplicationID != app.ID.String() {
		t.Fatalf("expected application id = %s, got %s", app.ID.String(), report.ApplicationID)
	}
}

func TestOperatorService_GetReportByApplicationID_InvalidApplicationID(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	_, err := svc.OperatorService.GetReportByApplicationID(operatorCtx(operatorID), "invalid-id")
	if err == nil {
		t.Fatal("expected invalid application id error")
	}
}

func TestOperatorService_GetReportByApplicationID_NotFound(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newOperatorTestServices(t, cfg, pool)
	operatorID := createOperatorUser(t, svc.UserRepo, testOperatorPhone)

	_, err := svc.OperatorService.GetReportByApplicationID(operatorCtx(operatorID), uuid.New().String())
	if err == nil {
		t.Fatal("expected report not found error")
	}
}
