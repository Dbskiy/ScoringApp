package gateway

import (
	"net/http"
	"strings"

	operatorpb "ScoringApp/gen/genproto/operator"
)

type manualVerificationRequest struct {
	Result  string `json:"result"`
	Comment string `json:"comment"`
}

type decisionRequest struct {
	Decision string `json:"decision"`
	Comment  string `json:"comment"`
}

func (s *Server) handleOperatorApplications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.operatorClient.ListPendingApplications(ctx, &operatorpb.ListPendingApplicationsRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	items := make([]map[string]any, 0, len(resp.GetApplications()))
	for _, app := range resp.GetApplications() {
		items = append(items, map[string]any{
			"id":                app.GetId(),
			"applicationNumber": app.GetApplicationNumber(),
			"clientFullName":    app.GetClientFullName(),
			"creditAmount":      app.GetCreditAmount(),
			"creditTermYears":   app.GetCreditTermYears(),
			"purpose":           app.GetPurpose(),
			"status":            app.GetStatus(),
			"createdAt":         app.GetCreatedAt(),
		})
	}

	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleOperatorApplicationAction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/operator/applications/")
	path = strings.Trim(path, "/")

	if path == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "application id is required"})
		return
	}

	parts := strings.Split(path, "/")
	id := parts[0]

	if len(parts) == 1 && r.Method == http.MethodGet {
		s.handleOperatorApplicationByID(w, r, id)
		return
	}

	if len(parts) == 2 && parts[1] == "manual-verification" && r.Method == http.MethodPost {
		s.handleSubmitManualVerification(w, r, id)
		return
	}

	if len(parts) == 2 && parts[1] == "decision" && r.Method == http.MethodPost {
		s.handleSubmitDecision(w, r, id)
		return
	}

	writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not found"})
}

func (s *Server) handleOperatorApplicationByID(w http.ResponseWriter, r *http.Request, id string) {
	ctx := grpcContextFromRequest(r)

	resp, err := s.operatorClient.GetApplicationForOperator(ctx, &operatorpb.GetApplicationForOperatorRequest{
		ApplicationId: id,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	app := resp.GetApplication()

	writeJSON(w, http.StatusOK, map[string]any{
		"id":                       app.GetId(),
		"applicationNumber":        app.GetApplicationNumber(),
		"status":                   app.GetStatus(),
		"createdAt":                app.GetCreatedAt(),
		"creditAmount":             app.GetCreditAmount(),
		"creditTermYears":          app.GetCreditTermYears(),
		"purpose":                  app.GetPurpose(),
		"fullName":                 app.GetFullName(),
		"phone":                    app.GetPhone(),
		"passport":                 app.GetPassport(),
		"birthDate":                app.GetBirthDate(),
		"birthPlace":               app.GetBirthPlace(),
		"departmentCode":           app.GetDepartmentCode(),
		"issueDate":                app.GetIssueDate(),
		"issuedBy":                 app.GetIssuedBy(),
		"postalCode":               app.GetPostalCode(),
		"region":                   app.GetRegion(),
		"street":                   app.GetStreet(),
		"house":                    app.GetHouse(),
		"building":                 app.GetBuilding(),
		"apartment":                app.GetApartment(),
		"employmentType":           app.GetEmploymentType(),
		"organization":             app.GetOrganization(),
		"position":                 app.GetPosition(),
		"experienceYears":          app.GetExperienceYears(),
		"experienceMonths":         app.GetExperienceMonths(),
		"experienceDays":           app.GetExperienceDays(),
		"workAddress":              app.GetWorkAddress(),
		"monthlyIncome":            app.GetMonthlyIncome(),
		"familyStatus":             app.GetFamilyStatus(),
		"snils":                    app.GetSnils(),
		"education":                app.GetEducation(),
		"defaultProbability":       app.GetDefaultProbability(),
		"score":                    app.GetScore(),
		"riskCategory":             app.GetRiskCategory(),
		"preliminaryDecision":      app.GetPreliminaryDecision(),
		"manualVerificationResult": app.GetManualVerificationResult(),
	})
}

func (s *Server) handleSubmitManualVerification(w http.ResponseWriter, r *http.Request, id string) {
	var req manualVerificationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.operatorClient.SubmitManualVerification(ctx, &operatorpb.SubmitManualVerificationRequest{
		ApplicationId: id,
		Result:        req.Result,
		Comment:       req.Comment,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": resp.GetMessage(),
	})
}

func (s *Server) handleSubmitDecision(w http.ResponseWriter, r *http.Request, id string) {
	var req decisionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.operatorClient.SubmitApplicationDecision(ctx, &operatorpb.SubmitApplicationDecisionRequest{
		ApplicationId: id,
		Decision:      req.Decision,
		Comment:       req.Comment,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": resp.GetMessage(),
		"status":  resp.GetStatus(),
	})
}

func (s *Server) handleOperatorReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.operatorClient.ListReports(ctx, &operatorpb.ListReportsRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	items := make([]map[string]any, 0, len(resp.GetReports()))
	for _, item := range resp.GetReports() {
		items = append(items, map[string]any{
			"applicationId":     item.GetApplicationId(),
			"applicationNumber": item.GetApplicationNumber(),
			"clientFullName":    item.GetClientFullName(),
			"status":            item.GetStatus(),
			"score":             item.GetScore(),
			"riskCategory":      item.GetRiskCategory(),
			"decision":          item.GetDecision(),
			"createdAt":         item.GetCreatedAt(),
		})
	}

	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleOperatorReportByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/operator/reports/")
	id = strings.Trim(id, "/")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "application id is required"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.operatorClient.GetReportByApplicationId(ctx, &operatorpb.GetReportByApplicationIdRequest{
		ApplicationId: id,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	report := resp.GetReport()

	writeJSON(w, http.StatusOK, map[string]any{
		"applicationId":     report.GetApplicationId(),
		"applicationNumber": report.GetApplicationNumber(),
		"clientFullName":    report.GetClientFullName(),
		"status":            report.GetStatus(),
		"score":             report.GetScore(),
		"riskCategory":      report.GetRiskCategory(),
		"decision":          report.GetDecision(),
		"operatorComment":   report.GetOperatorComment(),
		"decisionTime":      report.GetDecisionTime(),
		"generatedAt":       report.GetGeneratedAt(),
	})
}
