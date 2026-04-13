package service

import (
	"context"
	"time"

	"ScoringApp/internal/apperror"
	"ScoringApp/internal/authctx"
	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type OperatorService struct {
	operatorAppRepo  *repository.OperatorApplicationRepository
	scoringRepo      *repository.ScoringRepository
	verificationRepo *repository.ManualVerificationRepository
	decisionRepo     *repository.ApplicationDecisionRepository
	auditService     *AuditService
}

func NewOperatorService(
	operatorAppRepo *repository.OperatorApplicationRepository,
	scoringRepo *repository.ScoringRepository,
	verificationRepo *repository.ManualVerificationRepository,
	decisionRepo *repository.ApplicationDecisionRepository,
	auditService *AuditService,
) *OperatorService {
	return &OperatorService{
		operatorAppRepo:  operatorAppRepo,
		scoringRepo:      scoringRepo,
		verificationRepo: verificationRepo,
		decisionRepo:     decisionRepo,
		auditService:     auditService,
	}
}

func (s *OperatorService) ListPendingApplications(ctx context.Context) ([]*model.CreditApplication, error) {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleOperator {
		return nil, apperror.New(apperror.KindPermissionDenied, "only operator can access pending applications")
	}

	apps, err := s.operatorAppRepo.ListPending(ctx)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list pending applications", err)
	}

	return apps, nil
}

func (s *OperatorService) GetApplicationForOperator(
	ctx context.Context,
	applicationID string,
) (*model.CreditApplication, *model.ScoringResult, *model.ManualVerification, *model.ApplicationDecision, error) {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, nil, nil, nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleOperator {
		return nil, nil, nil, nil, apperror.New(apperror.KindPermissionDenied, "only operator can access application details")
	}

	appID, err := uuid.Parse(applicationID)
	if err != nil {
		return nil, nil, nil, nil, apperror.New(apperror.KindInvalidArgument, "invalid application id")
	}

	app, err := s.operatorAppRepo.GetByID(ctx, appID)
	if err != nil {
		return nil, nil, nil, nil, apperror.New(apperror.KindNotFound, "application not found")
	}

	scoring, _ := s.scoringRepo.GetLatestByApplicationID(ctx, appID)
	verification, _ := s.verificationRepo.GetLatestByApplicationID(ctx, appID)
	decision, _ := s.decisionRepo.GetLatestByApplicationID(ctx, appID)

	return app, scoring, verification, decision, nil
}

func (s *OperatorService) SubmitManualVerification(ctx context.Context, applicationID string, result string, comment string) error {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleOperator {
		return apperror.New(apperror.KindPermissionDenied, "only operator can submit manual verification")
	}

	operatorIDStr, ok := authctx.GetUserID(ctx)
	if !ok {
		return apperror.New(apperror.KindUnauthenticated, "operator id not found in context")
	}

	operatorID, err := uuid.Parse(operatorIDStr)
	if err != nil {
		return apperror.Wrap(apperror.KindInternal, "failed to parse operator id", err)
	}

	appID, err := uuid.Parse(applicationID)
	if err != nil {
		return apperror.New(apperror.KindInvalidArgument, "invalid application id")
	}

	verificationResult := types.ManualVerificationResult(result)
	if verificationResult != types.ManualVerificationResultCorrect &&
		verificationResult != types.ManualVerificationResultIncorrect {
		return apperror.New(apperror.KindInvalidArgument, "invalid manual verification result")
	}

	verification := &model.ManualVerification{
		ID:            uuid.New(),
		ApplicationID: appID,
		OperatorID:    operatorID,
		Result:        verificationResult,
		Comment:       comment,
		CreatedAt:     time.Now(),
	}

	if err := s.verificationRepo.Create(ctx, verification); err != nil {
		_ = s.auditService.Log(ctx, &operatorID, ptrUserRoleForOperator(types.RoleOperator), types.AuditActionSubmitVerification, types.AuditEntityTypeVerification, &appID, types.AuditResultFailure)
		return apperror.Wrap(apperror.KindInternal, "failed to create manual verification", err)
	}

	if verificationResult == types.ManualVerificationResultIncorrect {
		if err := s.operatorAppRepo.UpdateStatus(ctx, appID, types.ApplicationStatusManualReview); err != nil {
			_ = s.auditService.Log(ctx, &operatorID, ptrUserRoleForOperator(types.RoleOperator), types.AuditActionSubmitVerification, types.AuditEntityTypeVerification, &appID, types.AuditResultFailure)
			return apperror.Wrap(apperror.KindInternal, "failed to update application status", err)
		}
	}

	_ = s.auditService.Log(ctx, &operatorID, ptrUserRoleForOperator(types.RoleOperator), types.AuditActionSubmitVerification, types.AuditEntityTypeVerification, &appID, types.AuditResultSuccess)

	return nil
}

func (s *OperatorService) SubmitApplicationDecision(ctx context.Context, applicationID string, decision string, comment string) (*model.ApplicationDecision, error) {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleOperator {
		return nil, apperror.New(apperror.KindPermissionDenied, "only operator can submit decision")
	}

	operatorIDStr, ok := authctx.GetUserID(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "operator id not found in context")
	}

	operatorID, err := uuid.Parse(operatorIDStr)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to parse operator id", err)
	}

	appID, err := uuid.Parse(applicationID)
	if err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, "invalid application id")
	}

	finalDecision := types.FinalDecision(decision)
	if finalDecision != types.FinalDecisionApproved &&
		finalDecision != types.FinalDecisionRejected {
		return nil, apperror.New(apperror.KindInvalidArgument, "invalid final decision")
	}

	record := &model.ApplicationDecision{
		ID:            uuid.New(),
		ApplicationID: appID,
		OperatorID:    &operatorID,
		Decision:      finalDecision,
		Comment:       comment,
		CreatedAt:     time.Now(),
	}

	if err := s.decisionRepo.Create(ctx, record); err != nil {
		_ = s.auditService.Log(ctx, &operatorID, ptrUserRoleForOperator(types.RoleOperator), types.AuditActionSubmitDecision, types.AuditEntityTypeDecision, &appID, types.AuditResultFailure)
		return nil, apperror.Wrap(apperror.KindInternal, "failed to create application decision", err)
	}

	newStatus := types.ApplicationStatusRejected
	if finalDecision == types.FinalDecisionApproved {
		newStatus = types.ApplicationStatusApproved
	}

	if err := s.operatorAppRepo.UpdateStatus(ctx, appID, newStatus); err != nil {
		_ = s.auditService.Log(ctx, &operatorID, ptrUserRoleForOperator(types.RoleOperator), types.AuditActionSubmitDecision, types.AuditEntityTypeDecision, &appID, types.AuditResultFailure)
		return nil, apperror.Wrap(apperror.KindInternal, "failed to update application status", err)
	}

	_ = s.auditService.Log(ctx, &operatorID, ptrUserRoleForOperator(types.RoleOperator), types.AuditActionSubmitDecision, types.AuditEntityTypeDecision, &appID, types.AuditResultSuccess)

	return record, nil
}

func ptrUserRoleForOperator(role types.UserRole) *types.UserRole {
	return &role
}

func (s *OperatorService) ListReports(ctx context.Context) ([]*model.ReportListItem, error) {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleOperator {
		return nil, apperror.New(apperror.KindPermissionDenied, "only operator can access reports")
	}

	items, err := s.operatorAppRepo.ListReports(ctx)
	if err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to list reports", err)
	}

	return items, nil
}

func (s *OperatorService) GetReportByApplicationID(
	ctx context.Context,
	applicationID string,
) (*model.ReportDetails, error) {
	role, ok := authctx.GetRole(ctx)
	if !ok {
		return nil, apperror.New(apperror.KindUnauthenticated, "user role not found in context")
	}
	if role != types.RoleOperator {
		return nil, apperror.New(apperror.KindPermissionDenied, "only operator can access report details")
	}

	appID, err := uuid.Parse(applicationID)
	if err != nil {
		return nil, apperror.New(apperror.KindInvalidArgument, "invalid application id")
	}

	report, err := s.operatorAppRepo.GetReportByApplicationID(ctx, appID)
	if err != nil {
		return nil, apperror.New(apperror.KindNotFound, "report not found")
	}

	return report, nil
}
