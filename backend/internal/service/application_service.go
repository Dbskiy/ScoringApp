package service

import (
	"context"
	"time"

	"ScoringApp/internal/apperror"
	"ScoringApp/internal/authctx"
	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"
	"ScoringApp/internal/validation"

	"github.com/google/uuid"
)

type ApplicationService struct {
	applicationRepo             *repository.ApplicationRepository
	scoringRepo                 *repository.ScoringRepository
	scoringService              *ScoringService
	auditService                *AuditService
	externalVerificationService *ExternalVerificationService
}

func NewApplicationService(
	applicationRepo *repository.ApplicationRepository,
	scoringRepo *repository.ScoringRepository,
	scoringService *ScoringService,
	auditService *AuditService,
	externalVerificationService *ExternalVerificationService,
) *ApplicationService {
	return &ApplicationService{
		applicationRepo:             applicationRepo,
		scoringRepo:                 scoringRepo,
		scoringService:              scoringService,
		auditService:                auditService,
		externalVerificationService: externalVerificationService,
	}
}

type CreateApplicationInput struct {
	CreditAmount    float64
	CreditTermYears int32
	Purpose         string
	FullName        string
	Phone           string
	Consent         bool

	Passport       string
	BirthDate      string
	BirthPlace     string
	DepartmentCode string
	IssueDate      string
	IssuedBy       string
	PostalCode     string
	Region         string
	Street         string
	House          string
	Building       string
	Apartment      string

	EmploymentType   string
	Organization     string
	Position         string
	ExperienceYears  int32
	ExperienceMonths int32
	ExperienceDays   int32
	WorkAddress      string

	MonthlyIncome float64
	FamilyStatus  string
	SNILS         string
	Education     string
}

func (s *ApplicationService) CreateApplication(ctx context.Context, input CreateApplicationInput) (*model.CreditApplication, error) {
	userIDStr, ok := authctx.GetUserID(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user id not found in context")
	}

	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleClient {
		return nil, apperror.New(apperror.KindPermissionDenied, "only client can create applications")
	}

	if err := validation.ValidateApplicationStep1(
		input.CreditAmount,
		input.CreditTermYears,
		input.Purpose,
		input.FullName,
		input.Phone,
		input.Consent,
	); err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	if err := validation.ValidateApplicationStep2(
		input.Passport,
		input.BirthDate,
		input.BirthPlace,
		input.DepartmentCode,
		input.IssueDate,
		input.IssuedBy,
		input.PostalCode,
		input.Region,
		input.Street,
		input.House,
		input.Building,
		input.Apartment,
	); err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	if err := validation.ValidateApplicationStep3(
		input.EmploymentType,
		input.Organization,
		input.Position,
		input.ExperienceYears,
		input.ExperienceMonths,
		input.ExperienceDays,
		input.WorkAddress,
	); err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	if err := validation.ValidateApplicationStep4(
		input.MonthlyIncome,
		input.FamilyStatus,
		input.SNILS,
		input.Education,
	); err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, err.Error())
	}

	clientID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to parse client id", err)
	}

	now := time.Now()

	app := &model.CreditApplication{
		ID:                uuid.New(),
		ClientID:          clientID,
		ApplicationNumber: repository.GenerateApplicationNumber(now),
		Status:            types.ApplicationStatusManualReview,

		CreditAmount:    input.CreditAmount,
		CreditTermYears: int(input.CreditTermYears),
		Purpose:         input.Purpose,
		FullName:        input.FullName,
		Phone:           input.Phone,
		Consent:         input.Consent,

		Passport:       input.Passport,
		BirthDate:      input.BirthDate,
		BirthPlace:     input.BirthPlace,
		DepartmentCode: input.DepartmentCode,
		IssueDate:      input.IssueDate,
		IssuedBy:       input.IssuedBy,
		PostalCode:     input.PostalCode,
		Region:         input.Region,
		Street:         input.Street,
		House:          input.House,
		Building:       input.Building,
		Apartment:      input.Apartment,

		EmploymentType:   types.EmploymentType(input.EmploymentType),
		Organization:     input.Organization,
		Position:         input.Position,
		ExperienceYears:  int(input.ExperienceYears),
		ExperienceMonths: int(input.ExperienceMonths),
		ExperienceDays:   int(input.ExperienceDays),
		WorkAddress:      input.WorkAddress,

		MonthlyIncome: input.MonthlyIncome,
		FamilyStatus:  types.FamilyStatus(input.FamilyStatus),
		SNILS:         input.SNILS,
		Education:     types.EducationLevel(input.Education),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.applicationRepo.Create(ctx, app); err != nil {
		_ = s.auditService.Log(ctx, &clientID, ptrUserRoleForApp(types.RoleClient), types.AuditActionCreateApplication, types.AuditEntityTypeApplication, nil, types.AuditResultFailure)
		return nil, apperror.Wrap(apperror.KindInternal, "failed to create application", err)
	}

	bundle, err := s.externalVerificationService.RunAllChecks(ctx, app)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to run external verification", err)
	}

	if s.scoringService != nil {
		scoringResult, err := s.scoringService.RunInitialScoring(ctx, app, bundle.CreditHistory)
		if err != nil {
			_ = s.auditService.Log(ctx, &clientID, ptrUserRoleForApp(types.RoleClient), types.AuditActionRunScoring, types.AuditEntityTypeScoring, &app.ID, types.AuditResultFailure)
			return nil, apperror.Wrap(apperror.KindInternal, "failed to run initial scoring", err)
		}

		switch scoringResult.PreliminaryDecision {
		case types.PreliminaryDecisionApproved:
			app.Status = types.ApplicationStatusApproved
		case types.PreliminaryDecisionRejected:
			app.Status = types.ApplicationStatusRejected
		case types.PreliminaryDecisionManualReview:
			app.Status = types.ApplicationStatusManualReview
		default:
			app.Status = types.ApplicationStatusManualReview
		}

		if err := s.applicationRepo.UpdateStatus(ctx, app.ID, app.Status); err != nil {
			return nil, apperror.Wrap(apperror.KindInternal, "failed to update application status after scoring", err)
		}

		_ = s.auditService.Log(ctx, &clientID, ptrUserRoleForApp(types.RoleClient), types.AuditActionRunScoring, types.AuditEntityTypeScoring, &app.ID, types.AuditResultSuccess)
	}

	_ = s.auditService.Log(ctx, &clientID, ptrUserRoleForApp(types.RoleClient), types.AuditActionCreateApplication, types.AuditEntityTypeApplication, &app.ID, types.AuditResultSuccess)

	return app, nil
}

func (s *ApplicationService) GetMyApplicationByID(ctx context.Context, applicationID string) (*model.CreditApplication, *model.ScoringResult, error) {
	userIDStr, ok := authctx.GetUserID(ctx)
	if !ok {
		return nil, nil, apperror.New(apperror.KindUnauthenticated, "user id not found in context")
	}

	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleClient {
		return nil, nil, apperror.New(apperror.KindPermissionDenied, "only client can access own applications")
	}

	clientID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, nil, apperror.Wrap(apperror.KindInternal, "failed to parse client id", err)
	}

	appID, err := uuid.Parse(applicationID)
	if err != nil {
		return nil, nil, apperror.New(apperror.KindInvalidArgument, "invalid application id")
	}

	app, err := s.applicationRepo.GetByIDAndClientID(ctx, appID, clientID)
	if err != nil {
		return nil, nil, apperror.New(apperror.KindNotFound, "application not found")
	}

	scoring, err := s.scoringRepo.GetLatestByApplicationID(ctx, app.ID)
	if err != nil {
		return app, nil, nil
	}

	return app, scoring, nil
}

func (s *ApplicationService) ListMyApplications(ctx context.Context) ([]*model.CreditApplication, error) {
	userIDStr, ok := authctx.GetUserID(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user id not found in context")
	}

	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleClient {
		return nil, apperror.New(apperror.KindPermissionDenied, "only client can list own applications")
	}

	clientID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to parse client id", err)
	}

	apps, err := s.applicationRepo.ListByClientID(ctx, clientID)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list applications", err)
	}

	return apps, nil
}

func ptrUserRoleForApp(role types.UserRole) *types.UserRole {
	return &role
}
