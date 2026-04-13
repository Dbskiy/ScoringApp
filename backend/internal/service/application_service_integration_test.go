package service

import (
	"context"
	"testing"

	"ScoringApp/internal/authctx"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

const (
	testAppPhone = "+7 (999) 123-45-67"
)

func validApplicationInput() CreateApplicationInput {
	return CreateApplicationInput{
		CreditAmount:    150000,
		CreditTermYears: 3,
		Purpose:         "Покупка техники",
		FullName:        "Иванов Иван Иванович",
		Phone:           testAppPhone,
		Consent:         true,

		Passport:       "12 34 567890",
		BirthDate:      "01.01.1990",
		BirthPlace:     "МОСКВА",
		DepartmentCode: "123-456",
		IssueDate:      "01.01.2015",
		IssuedBy:       "ОВД МОСКВЫ",
		PostalCode:     "123456",
		Region:         "Москва",
		Street:         "Ленина",
		House:          "10",
		Building:       "",
		Apartment:      "15",

		EmploymentType:   "official",
		Organization:     "ООО Ромашка",
		Position:         "Инженер",
		ExperienceYears:  5,
		ExperienceMonths: 3,
		ExperienceDays:   10,
		WorkAddress:      "Москва, ул. Пушкина, д. 1",

		MonthlyIncome: 95000,
		FamilyStatus:  "married",
		SNILS:         "123-456-789 01",
		Education:     "higher",
	}
}

func applicationCtxWithClient(userID uuid.UUID) context.Context {
	return authctx.SetAuthContext(
		context.Background(),
		userID.String(),
		testAppPhone,
		types.RoleClient,
	)
}

func TestApplicationService_CreateApplication_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)
	input := validApplicationInput()

	app, err := svc.ApplicationService.CreateApplication(ctx, input)
	if err != nil {
		t.Fatalf("CreateApplication() error = %v", err)
	}

	if app == nil {
		t.Fatal("expected created application")
	}

	if app.ID == uuid.Nil {
		t.Fatal("expected non-empty application id")
	}

	if app.ApplicationNumber == "" {
		t.Fatal("expected non-empty application number")
	}

	if app.Status == "" {
		t.Fatal("expected non-empty application status")
	}

	storedApp, err := svc.ApplicationRepo.GetByIDAndClientID(context.Background(), app.ID, userID)
	if err != nil {
		t.Fatalf("GetByIDAndClientID() error = %v", err)
	}

	if storedApp.Purpose != input.Purpose {
		t.Fatalf("expected purpose = %q, got %q", input.Purpose, storedApp.Purpose)
	}

	scoring, err := svc.ScoringRepo.GetLatestByApplicationID(context.Background(), app.ID)
	if err != nil {
		t.Fatalf("GetLatestByApplicationID() scoring error = %v", err)
	}

	if scoring == nil {
		t.Fatal("expected scoring result")
	}

	creditHistory, err := svc.CreditHistorySnapshotRepo.GetLatestByApplicationID(context.Background(), app.ID.String())
	if err != nil {
		t.Fatalf("GetLatestByApplicationID() credit history error = %v", err)
	}

	if creditHistory == nil {
		t.Fatal("expected credit history snapshot")
	}
}

func TestApplicationService_CreateApplication_NoUserIDInContext(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)

	_, err := svc.ApplicationService.CreateApplication(context.Background(), validApplicationInput())
	if err == nil {
		t.Fatal("expected error when user id is missing in context")
	}
}

func TestApplicationService_CreateApplication_WrongRole(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)

	ctx := authctx.SetAuthContext(
		context.Background(),
		uuid.New().String(),
		testAppPhone,
		types.RoleOperator,
	)

	_, err := svc.ApplicationService.CreateApplication(ctx, validApplicationInput())
	if err == nil {
		t.Fatal("expected error when role is not client")
	}
}

func TestApplicationService_CreateApplication_InvalidStep1(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)
	input := validApplicationInput()
	input.CreditAmount = 0

	_, err := svc.ApplicationService.CreateApplication(ctx, input)
	if err == nil {
		t.Fatal("expected validation error for step 1")
	}
}

func TestApplicationService_CreateApplication_InvalidStep2(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)
	input := validApplicationInput()
	input.Passport = "123"

	_, err := svc.ApplicationService.CreateApplication(ctx, input)
	if err == nil {
		t.Fatal("expected validation error for step 2")
	}
}

func TestApplicationService_CreateApplication_InvalidStep3(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)
	input := validApplicationInput()
	input.EmploymentType = "invalid"

	_, err := svc.ApplicationService.CreateApplication(ctx, input)
	if err == nil {
		t.Fatal("expected validation error for step 3")
	}
}

func TestApplicationService_CreateApplication_InvalidStep4(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)
	input := validApplicationInput()
	input.SNILS = "123"

	_, err := svc.ApplicationService.CreateApplication(ctx, input)
	if err == nil {
		t.Fatal("expected validation error for step 4")
	}
}

func TestApplicationService_GetMyApplicationByID_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)
	createdApp, err := svc.ApplicationService.CreateApplication(ctx, validApplicationInput())
	if err != nil {
		t.Fatalf("CreateApplication() error = %v", err)
	}

	app, scoring, err := svc.ApplicationService.GetMyApplicationByID(ctx, createdApp.ID.String())
	if err != nil {
		t.Fatalf("GetMyApplicationByID() error = %v", err)
	}

	if app == nil {
		t.Fatal("expected application")
	}

	if app.ID != createdApp.ID {
		t.Fatalf("expected application id = %s, got %s", createdApp.ID, app.ID)
	}

	if scoring == nil {
		t.Fatal("expected scoring result")
	}
}

func TestApplicationService_GetMyApplicationByID_InvalidApplicationID(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)

	_, _, err := svc.ApplicationService.GetMyApplicationByID(ctx, "invalid-uuid")
	if err == nil {
		t.Fatal("expected error for invalid application id")
	}
}

func TestApplicationService_GetMyApplicationByID_NotFound(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)

	_, _, err := svc.ApplicationService.GetMyApplicationByID(ctx, uuid.New().String())
	if err == nil {
		t.Fatal("expected not found error")
	}
}

func TestApplicationService_ListMyApplications_Success(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)
	userID := createApplicationClientUser(t, svc.UserRepo, testAppPhone)

	ctx := applicationCtxWithClient(userID)

	_, err := svc.ApplicationService.CreateApplication(ctx, validApplicationInput())
	if err != nil {
		t.Fatalf("CreateApplication() first error = %v", err)
	}

	input2 := validApplicationInput()
	input2.Purpose = "Покупка автомобиля"
	input2.Passport = "22 33 123456"
	input2.SNILS = "321-654-987 10"

	_, err = svc.ApplicationService.CreateApplication(ctx, input2)
	if err != nil {
		t.Fatalf("CreateApplication() second error = %v", err)
	}

	apps, err := svc.ApplicationService.ListMyApplications(ctx)
	if err != nil {
		t.Fatalf("ListMyApplications() error = %v", err)
	}

	if len(apps) != 2 {
		t.Fatalf("expected 2 applications, got %d", len(apps))
	}
}

func TestApplicationService_ListMyApplications_WrongRole(t *testing.T) {
	cfg, pool := setupTestDB(t)
	truncateApplicationTables(t, pool)

	svc := newApplicationTestServices(t, cfg, pool)

	ctx := authctx.SetAuthContext(
		context.Background(),
		uuid.New().String(),
		testAppPhone,
		types.RoleAdmin,
	)

	_, err := svc.ApplicationService.ListMyApplications(ctx)
	if err == nil {
		t.Fatal("expected permission error for non-client role")
	}
}
