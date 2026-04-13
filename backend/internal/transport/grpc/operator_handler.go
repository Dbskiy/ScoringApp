package grpc

import (
	"ScoringApp/internal/apperror"
	"context"

	operatorpb "ScoringApp/gen/genproto/operator"
	"ScoringApp/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OperatorHandler struct {
	operatorpb.UnimplementedOperatorServiceServer
	operatorService *service.OperatorService
}

func NewOperatorHandler(operatorService *service.OperatorService) *OperatorHandler {
	return &OperatorHandler{
		operatorService: operatorService,
	}
}

func (h *OperatorHandler) ListPendingApplications(
	ctx context.Context,
	req *operatorpb.ListPendingApplicationsRequest,
) (*operatorpb.ListPendingApplicationsResponse, error) {
	apps, err := h.operatorService.ListPendingApplications(ctx)
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}

	items := make([]*operatorpb.PendingApplicationItem, 0, len(apps))
	for _, app := range apps {
		items = append(items, &operatorpb.PendingApplicationItem{
			Id:                app.ID.String(),
			ApplicationNumber: app.ApplicationNumber,
			ClientFullName:    app.FullName,
			CreditAmount:      app.CreditAmount,
			CreditTermYears:   int32(app.CreditTermYears),
			Purpose:           app.Purpose,
			Status:            string(app.Status),
			CreatedAt:         app.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &operatorpb.ListPendingApplicationsResponse{
		Applications: items,
	}, nil
}

func (h *OperatorHandler) GetApplicationForOperator(
	ctx context.Context,
	req *operatorpb.GetApplicationForOperatorRequest,
) (*operatorpb.GetApplicationForOperatorResponse, error) {
	if req.GetApplicationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "application_id is required")
	}

	app, scoring, verification, _, err := h.operatorService.GetApplicationForOperator(ctx, req.GetApplicationId())
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	resp := &operatorpb.OperatorApplicationDetails{
		Id:                app.ID.String(),
		ApplicationNumber: app.ApplicationNumber,
		Status:            string(app.Status),
		CreatedAt:         app.CreatedAt.Format("2006-01-02 15:04:05"),

		CreditAmount:    app.CreditAmount,
		CreditTermYears: int32(app.CreditTermYears),
		Purpose:         app.Purpose,
		FullName:        app.FullName,
		Phone:           app.Phone,

		Passport:       app.Passport,
		BirthDate:      app.BirthDate,
		BirthPlace:     app.BirthPlace,
		DepartmentCode: app.DepartmentCode,
		IssueDate:      app.IssueDate,
		IssuedBy:       app.IssuedBy,
		PostalCode:     app.PostalCode,
		Region:         app.Region,
		Street:         app.Street,
		House:          app.House,
		Building:       app.Building,
		Apartment:      app.Apartment,

		EmploymentType:   string(app.EmploymentType),
		Organization:     app.Organization,
		Position:         app.Position,
		ExperienceYears:  int32(app.ExperienceYears),
		ExperienceMonths: int32(app.ExperienceMonths),
		ExperienceDays:   int32(app.ExperienceDays),
		WorkAddress:      app.WorkAddress,

		MonthlyIncome: app.MonthlyIncome,
		FamilyStatus:  string(app.FamilyStatus),
		Snils:         app.SNILS,
		Education:     string(app.Education),
	}

	if scoring != nil {
		resp.DefaultProbability = scoring.DefaultProbability
		resp.Score = int32(scoring.Score)
		resp.RiskCategory = string(scoring.RiskCategory)
		resp.PreliminaryDecision = string(scoring.PreliminaryDecision)
	}

	if verification != nil {
		resp.ManualVerificationResult = string(verification.Result)
	}

	return &operatorpb.GetApplicationForOperatorResponse{
		Application: resp,
	}, nil
}

func (h *OperatorHandler) SubmitManualVerification(
	ctx context.Context,
	req *operatorpb.SubmitManualVerificationRequest,
) (*operatorpb.SubmitManualVerificationResponse, error) {
	if req.GetApplicationId() == "" || req.GetResult() == "" {
		return nil, status.Error(codes.InvalidArgument, "application_id and result are required")
	}

	if err := h.operatorService.SubmitManualVerification(
		ctx,
		req.GetApplicationId(),
		req.GetResult(),
		req.GetComment(),
	); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &operatorpb.SubmitManualVerificationResponse{
		Message: "manual verification saved",
	}, nil
}

func (h *OperatorHandler) SubmitApplicationDecision(
	ctx context.Context,
	req *operatorpb.SubmitApplicationDecisionRequest,
) (*operatorpb.SubmitApplicationDecisionResponse, error) {
	if req.GetApplicationId() == "" || req.GetDecision() == "" {
		return nil, status.Error(codes.InvalidArgument, "application_id and decision are required")
	}

	decision, err := h.operatorService.SubmitApplicationDecision(
		ctx,
		req.GetApplicationId(),
		req.GetDecision(),
		req.GetComment(),
	)
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &operatorpb.SubmitApplicationDecisionResponse{
		Message: "application decision saved",
		Status:  string(decision.Decision),
	}, nil
}

func (h *OperatorHandler) ListReports(
	ctx context.Context,
	req *operatorpb.ListReportsRequest,
) (*operatorpb.ListReportsResponse, error) {
	items, err := h.operatorService.ListReports(ctx)
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	respItems := make([]*operatorpb.ReportListItem, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, &operatorpb.ReportListItem{
			ApplicationId:     item.ApplicationID,
			ApplicationNumber: item.ApplicationNumber,
			ClientFullName:    item.ClientFullName,
			Status:            item.Status,
			Score:             int32(item.Score),
			RiskCategory:      item.RiskCategory,
			Decision:          item.Decision,
			CreatedAt:         item.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &operatorpb.ListReportsResponse{
		Reports: respItems,
	}, nil
}

func (h *OperatorHandler) GetReportByApplicationId(
	ctx context.Context,
	req *operatorpb.GetReportByApplicationIdRequest,
) (*operatorpb.GetReportByApplicationIdResponse, error) {
	if req.GetApplicationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "application_id is required")
	}

	report, err := h.operatorService.GetReportByApplicationID(ctx, req.GetApplicationId())
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	resp := &operatorpb.ReportDetails{
		ApplicationId:     report.ApplicationID,
		ApplicationNumber: report.ApplicationNumber,
		ClientFullName:    report.ClientFullName,
		Status:            report.Status,
		Score:             int32(report.Score),
		RiskCategory:      report.RiskCategory,
		Decision:          report.Decision,
		OperatorComment:   report.OperatorComment,
		GeneratedAt:       report.GeneratedAt.Format("2006-01-02 15:04:05"),
	}

	if report.DecisionTime != nil {
		resp.DecisionTime = report.DecisionTime.Format("2006-01-02 15:04:05")
	}

	return &operatorpb.GetReportByApplicationIdResponse{
		Report: resp,
	}, nil
}
