package grpc

import (
	"ScoringApp/internal/apperror"
	"context"

	applicationpb "ScoringApp/gen/genproto/application"
	"ScoringApp/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ApplicationHandler struct {
	applicationpb.UnimplementedApplicationServiceServer
	applicationService *service.ApplicationService
}

func NewApplicationHandler(applicationService *service.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{
		applicationService: applicationService,
	}
}

func (h *ApplicationHandler) CreateApplication(
	ctx context.Context,
	req *applicationpb.CreateApplicationRequest,
) (*applicationpb.CreateApplicationResponse, error) {
	app, err := h.applicationService.CreateApplication(ctx, service.CreateApplicationInput{
		CreditAmount:    req.GetCreditAmount(),
		CreditTermYears: req.GetCreditTermYears(),
		Purpose:         req.GetPurpose(),
		FullName:        req.GetFullName(),
		Phone:           req.GetPhone(),
		Consent:         req.GetConsent(),

		Passport:       req.GetPassport(),
		BirthDate:      req.GetBirthDate(),
		BirthPlace:     req.GetBirthPlace(),
		DepartmentCode: req.GetDepartmentCode(),
		IssueDate:      req.GetIssueDate(),
		IssuedBy:       req.GetIssuedBy(),
		PostalCode:     req.GetPostalCode(),
		Region:         req.GetRegion(),
		Street:         req.GetStreet(),
		House:          req.GetHouse(),
		Building:       req.GetBuilding(),
		Apartment:      req.GetApartment(),

		EmploymentType:   req.GetEmploymentType(),
		Organization:     req.GetOrganization(),
		Position:         req.GetPosition(),
		ExperienceYears:  req.GetExperienceYears(),
		ExperienceMonths: req.GetExperienceMonths(),
		ExperienceDays:   req.GetExperienceDays(),
		WorkAddress:      req.GetWorkAddress(),

		MonthlyIncome: req.GetMonthlyIncome(),
		FamilyStatus:  req.GetFamilyStatus(),
		SNILS:         req.GetSnils(),
		Education:     req.GetEducation(),
	})
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &applicationpb.CreateApplicationResponse{
		ApplicationId:     app.ID.String(),
		ApplicationNumber: app.ApplicationNumber,
		Status:            string(app.Status),
	}, nil
}

func (h *ApplicationHandler) GetMyApplicationById(
	ctx context.Context,
	req *applicationpb.GetMyApplicationByIdRequest,
) (*applicationpb.GetMyApplicationByIdResponse, error) {
	if req.GetApplicationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "application_id is required")
	}

	app, scoring, err := h.applicationService.GetMyApplicationByID(ctx, req.GetApplicationId())
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	resp := &applicationpb.CreditApplication{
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

	return &applicationpb.GetMyApplicationByIdResponse{
		Application: resp,
	}, nil
}

func (h *ApplicationHandler) ListMyApplications(
	ctx context.Context,
	req *applicationpb.ListMyApplicationsRequest,
) (*applicationpb.ListMyApplicationsResponse, error) {
	apps, err := h.applicationService.ListMyApplications(ctx)
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	items := make([]*applicationpb.ApplicationListItem, 0, len(apps))
	for _, app := range apps {
		items = append(items, &applicationpb.ApplicationListItem{
			Id:                app.ID.String(),
			ApplicationNumber: app.ApplicationNumber,
			CreatedAt:         app.CreatedAt.Format("2006-01-02 15:04:05"),
			Status:            string(app.Status),
			CreditAmount:      app.CreditAmount,
			CreditTermYears:   int32(app.CreditTermYears),
			Purpose:           app.Purpose,
		})
	}

	return &applicationpb.ListMyApplicationsResponse{
		Applications: items,
	}, nil
}
