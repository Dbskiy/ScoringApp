package gateway

import (
	"net/http"
	"strings"

	apppb "ScoringApp/gen/genproto/application"
)

func (s *Server) handleApplications(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreateApplication(w, r)
	case http.MethodGet:
		s.handleListMyApplications(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
	}
}

func (s *Server) handleApplicationByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/client/applications/")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "application id is required"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.appClient.GetMyApplicationById(ctx, &apppb.GetMyApplicationByIdRequest{
		ApplicationId: id,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	app := resp.GetApplication()
	writeJSON(w, http.StatusOK, CreditApplicationResponse{
		ID:                  app.GetId(),
		ApplicationNumber:   app.GetApplicationNumber(),
		Status:              app.GetStatus(),
		CreatedAt:           app.GetCreatedAt(),
		CreditAmount:        app.GetCreditAmount(),
		CreditTermYears:     app.GetCreditTermYears(),
		Purpose:             app.GetPurpose(),
		FullName:            app.GetFullName(),
		Phone:               app.GetPhone(),
		Passport:            app.GetPassport(),
		BirthDate:           app.GetBirthDate(),
		BirthPlace:          app.GetBirthPlace(),
		DepartmentCode:      app.GetDepartmentCode(),
		IssueDate:           app.GetIssueDate(),
		IssuedBy:            app.GetIssuedBy(),
		PostalCode:          app.GetPostalCode(),
		Region:              app.GetRegion(),
		Street:              app.GetStreet(),
		House:               app.GetHouse(),
		Building:            app.GetBuilding(),
		Apartment:           app.GetApartment(),
		EmploymentType:      app.GetEmploymentType(),
		Organization:        app.GetOrganization(),
		Position:            app.GetPosition(),
		ExperienceYears:     app.GetExperienceYears(),
		ExperienceMonths:    app.GetExperienceMonths(),
		ExperienceDays:      app.GetExperienceDays(),
		WorkAddress:         app.GetWorkAddress(),
		MonthlyIncome:       app.GetMonthlyIncome(),
		FamilyStatus:        app.GetFamilyStatus(),
		Snils:               app.GetSnils(),
		Education:           app.GetEducation(),
		DefaultProbability:  app.GetDefaultProbability(),
		Score:               app.GetScore(),
		RiskCategory:        app.GetRiskCategory(),
		PreliminaryDecision: app.GetPreliminaryDecision(),
	})
}

func (s *Server) handleCreateApplication(w http.ResponseWriter, r *http.Request) {
	var req CreateApplicationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.appClient.CreateApplication(ctx, &apppb.CreateApplicationRequest{
		CreditAmount:     req.CreditAmount,
		CreditTermYears:  req.CreditTermYears,
		Purpose:          req.Purpose,
		FullName:         req.FullName,
		Phone:            req.Phone,
		Consent:          req.Consent,
		Passport:         req.Passport,
		BirthDate:        req.BirthDate,
		BirthPlace:       req.BirthPlace,
		DepartmentCode:   req.DepartmentCode,
		IssueDate:        req.IssueDate,
		IssuedBy:         req.IssuedBy,
		PostalCode:       req.PostalCode,
		Region:           req.Region,
		Street:           req.Street,
		House:            req.House,
		Building:         req.Building,
		Apartment:        req.Apartment,
		EmploymentType:   req.EmploymentType,
		Organization:     req.Organization,
		Position:         req.Position,
		ExperienceYears:  req.ExperienceYears,
		ExperienceMonths: req.ExperienceMonths,
		ExperienceDays:   req.ExperienceDays,
		WorkAddress:      req.WorkAddress,
		MonthlyIncome:    req.MonthlyIncome,
		FamilyStatus:     req.FamilyStatus,
		Snils:            req.Snils,
		Education:        req.Education,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, CreateApplicationResponse{
		ApplicationID:     resp.GetApplicationId(),
		ApplicationNumber: resp.GetApplicationNumber(),
		Status:            resp.GetStatus(),
	})
}

func (s *Server) handleListMyApplications(w http.ResponseWriter, r *http.Request) {
	ctx := grpcContextFromRequest(r)

	resp, err := s.appClient.ListMyApplications(ctx, &apppb.ListMyApplicationsRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	items := make([]ApplicationListItemResponse, 0, len(resp.GetApplications()))
	for _, app := range resp.GetApplications() {
		items = append(items, ApplicationListItemResponse{
			ID:                app.GetId(),
			ApplicationNumber: app.GetApplicationNumber(),
			CreatedAt:         app.GetCreatedAt(),
			Status:            app.GetStatus(),
			CreditAmount:      app.GetCreditAmount(),
			CreditTermYears:   app.GetCreditTermYears(),
			Purpose:           app.GetPurpose(),
		})
	}

	writeJSON(w, http.StatusOK, items)
}
