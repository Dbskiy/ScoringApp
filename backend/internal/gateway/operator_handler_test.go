package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	operatorpb "ScoringApp/gen/genproto/operator"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type mockOperatorClient struct {
	listPendingApplicationsFn   func(ctx context.Context, in *operatorpb.ListPendingApplicationsRequest, opts ...grpc.CallOption) (*operatorpb.ListPendingApplicationsResponse, error)
	getApplicationForOperatorFn func(ctx context.Context, in *operatorpb.GetApplicationForOperatorRequest, opts ...grpc.CallOption) (*operatorpb.GetApplicationForOperatorResponse, error)
	submitManualVerificationFn  func(ctx context.Context, in *operatorpb.SubmitManualVerificationRequest, opts ...grpc.CallOption) (*operatorpb.SubmitManualVerificationResponse, error)
	submitApplicationDecisionFn func(ctx context.Context, in *operatorpb.SubmitApplicationDecisionRequest, opts ...grpc.CallOption) (*operatorpb.SubmitApplicationDecisionResponse, error)
	listReportsFn               func(ctx context.Context, in *operatorpb.ListReportsRequest, opts ...grpc.CallOption) (*operatorpb.ListReportsResponse, error)
	getReportByApplicationIdFn  func(ctx context.Context, in *operatorpb.GetReportByApplicationIdRequest, opts ...grpc.CallOption) (*operatorpb.GetReportByApplicationIdResponse, error)
}

func (m *mockOperatorClient) ListPendingApplications(ctx context.Context, in *operatorpb.ListPendingApplicationsRequest, opts ...grpc.CallOption) (*operatorpb.ListPendingApplicationsResponse, error) {
	if m.listPendingApplicationsFn != nil {
		return m.listPendingApplicationsFn(ctx, in, opts...)
	}
	return &operatorpb.ListPendingApplicationsResponse{}, nil
}

func (m *mockOperatorClient) GetApplicationForOperator(ctx context.Context, in *operatorpb.GetApplicationForOperatorRequest, opts ...grpc.CallOption) (*operatorpb.GetApplicationForOperatorResponse, error) {
	if m.getApplicationForOperatorFn != nil {
		return m.getApplicationForOperatorFn(ctx, in, opts...)
	}
	return &operatorpb.GetApplicationForOperatorResponse{}, nil
}

func (m *mockOperatorClient) SubmitManualVerification(ctx context.Context, in *operatorpb.SubmitManualVerificationRequest, opts ...grpc.CallOption) (*operatorpb.SubmitManualVerificationResponse, error) {
	if m.submitManualVerificationFn != nil {
		return m.submitManualVerificationFn(ctx, in, opts...)
	}
	return &operatorpb.SubmitManualVerificationResponse{}, nil
}

func (m *mockOperatorClient) SubmitApplicationDecision(ctx context.Context, in *operatorpb.SubmitApplicationDecisionRequest, opts ...grpc.CallOption) (*operatorpb.SubmitApplicationDecisionResponse, error) {
	if m.submitApplicationDecisionFn != nil {
		return m.submitApplicationDecisionFn(ctx, in, opts...)
	}
	return &operatorpb.SubmitApplicationDecisionResponse{}, nil
}

func (m *mockOperatorClient) ListReports(ctx context.Context, in *operatorpb.ListReportsRequest, opts ...grpc.CallOption) (*operatorpb.ListReportsResponse, error) {
	if m.listReportsFn != nil {
		return m.listReportsFn(ctx, in, opts...)
	}
	return &operatorpb.ListReportsResponse{}, nil
}

func (m *mockOperatorClient) GetReportByApplicationId(ctx context.Context, in *operatorpb.GetReportByApplicationIdRequest, opts ...grpc.CallOption) (*operatorpb.GetReportByApplicationIdResponse, error) {
	if m.getReportByApplicationIdFn != nil {
		return m.getReportByApplicationIdFn(ctx, in, opts...)
	}
	return &operatorpb.GetReportByApplicationIdResponse{}, nil
}

func newTestGatewayServerWithOperator(operatorClient operatorpb.OperatorServiceClient) *Server {
	return NewServer(nil, nil, operatorClient, nil)
}

func TestGateway_HandleOperatorApplications_Success(t *testing.T) {
	var gotAuth string

	operatorClient := &mockOperatorClient{
		listPendingApplicationsFn: func(ctx context.Context, in *operatorpb.ListPendingApplicationsRequest, opts ...grpc.CallOption) (*operatorpb.ListPendingApplicationsResponse, error) {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("expected outgoing metadata")
			}
			authVals := md.Get("authorization")
			if len(authVals) == 0 {
				t.Fatal("expected authorization metadata")
			}
			gotAuth = authVals[0]

			return &operatorpb.ListPendingApplicationsResponse{
				Applications: []*operatorpb.PendingApplicationItem{
					{
						Id:                "app-1",
						ApplicationNumber: "APP-1",
						ClientFullName:    "Иванов Иван Иванович",
						CreditAmount:      150000,
						CreditTermYears:   3,
						Purpose:           "Покупка техники",
						Status:            "manual_review",
						CreatedAt:         "2026-04-06 10:00:00",
					},
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/applications", nil)
	req.Header.Set("Authorization", "Bearer operator-token")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotAuth != "Bearer operator-token" {
		t.Fatalf("expected auth %q, got %q", "Bearer operator-token", gotAuth)
	}

	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 pending application, got %d", len(resp))
	}
}

func TestGateway_HandleOperatorApplications_ForbiddenFromGRPC(t *testing.T) {
	operatorClient := &mockOperatorClient{
		listPendingApplicationsFn: func(ctx context.Context, in *operatorpb.ListPendingApplicationsRequest, opts ...grpc.CallOption) (*operatorpb.ListPendingApplicationsResponse, error) {
			return nil, status.Error(codes.PermissionDenied, "only operator can access pending applications")
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/applications", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusForbidden, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleOperatorApplicationByID_Success(t *testing.T) {
	var gotID string

	operatorClient := &mockOperatorClient{
		getApplicationForOperatorFn: func(ctx context.Context, in *operatorpb.GetApplicationForOperatorRequest, opts ...grpc.CallOption) (*operatorpb.GetApplicationForOperatorResponse, error) {
			gotID = in.GetApplicationId()

			return &operatorpb.GetApplicationForOperatorResponse{
				Application: &operatorpb.OperatorApplicationDetails{
					Id:                       "app-42",
					ApplicationNumber:        "APP-42",
					Status:                   "manual_review",
					CreatedAt:                "2026-04-06 10:10:00",
					CreditAmount:             250000,
					CreditTermYears:          5,
					Purpose:                  "Ремонт",
					FullName:                 "Иванов Иван Иванович",
					Phone:                    "+7 (999) 123-45-67",
					Passport:                 "12 34 567890",
					BirthDate:                "01.01.1990",
					BirthPlace:               "МОСКВА",
					DepartmentCode:           "123-456",
					IssueDate:                "01.01.2015",
					IssuedBy:                 "ОВД МОСКВЫ",
					PostalCode:               "123456",
					Region:                   "Москва",
					Street:                   "Ленина",
					House:                    "10",
					Building:                 "",
					Apartment:                "15",
					EmploymentType:           "official",
					Organization:             "ООО Ромашка",
					Position:                 "Инженер",
					ExperienceYears:          5,
					ExperienceMonths:         3,
					ExperienceDays:           10,
					WorkAddress:              "Москва, ул. Пушкина, д. 1",
					MonthlyIncome:            95000,
					FamilyStatus:             "married",
					Snils:                    "123-456-789 01",
					Education:                "higher",
					DefaultProbability:       0.12,
					Score:                    710,
					RiskCategory:             "LOW",
					PreliminaryDecision:      "APPROVED",
					ManualVerificationResult: "correct",
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/applications/app-42", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotID != "app-42" {
		t.Fatalf("expected application id %q, got %q", "app-42", gotID)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["id"] != "app-42" {
		t.Fatalf("expected id %q, got %v", "app-42", resp["id"])
	}
}

func TestGateway_HandleOperatorApplicationAction_EmptyID(t *testing.T) {
	operatorClient := &mockOperatorClient{}
	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/applications/", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleSubmitManualVerification_Success(t *testing.T) {
	var gotID, gotResult, gotComment string

	operatorClient := &mockOperatorClient{
		submitManualVerificationFn: func(ctx context.Context, in *operatorpb.SubmitManualVerificationRequest, opts ...grpc.CallOption) (*operatorpb.SubmitManualVerificationResponse, error) {
			gotID = in.GetApplicationId()
			gotResult = in.GetResult()
			gotComment = in.GetComment()

			return &operatorpb.SubmitManualVerificationResponse{
				Message: "manual verification saved",
			}, nil
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	body := []byte(`{"result":"correct","comment":"Данные подтверждены"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/operator/applications/app-7/manual-verification", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotID != "app-7" {
		t.Fatalf("expected application id %q, got %q", "app-7", gotID)
	}
	if gotResult != "correct" {
		t.Fatalf("expected result %q, got %q", "correct", gotResult)
	}
	if gotComment != "Данные подтверждены" {
		t.Fatalf("expected comment %q, got %q", "Данные подтверждены", gotComment)
	}
}

func TestGateway_HandleSubmitManualVerification_InvalidJSON(t *testing.T) {
	operatorClient := &mockOperatorClient{}
	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodPost, "/api/operator/applications/app-7/manual-verification", bytes.NewBufferString(`{"result":`))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleSubmitDecision_Success(t *testing.T) {
	var gotID, gotDecision, gotComment string

	operatorClient := &mockOperatorClient{
		submitApplicationDecisionFn: func(ctx context.Context, in *operatorpb.SubmitApplicationDecisionRequest, opts ...grpc.CallOption) (*operatorpb.SubmitApplicationDecisionResponse, error) {
			gotID = in.GetApplicationId()
			gotDecision = in.GetDecision()
			gotComment = in.GetComment()

			return &operatorpb.SubmitApplicationDecisionResponse{
				Message: "application decision saved",
				Status:  "approved",
			}, nil
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	body := []byte(`{"decision":"approved","comment":"Одобрено оператором"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/operator/applications/app-8/decision", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotID != "app-8" {
		t.Fatalf("expected application id %q, got %q", "app-8", gotID)
	}
	if gotDecision != "approved" {
		t.Fatalf("expected decision %q, got %q", "approved", gotDecision)
	}
	if gotComment != "Одобрено оператором" {
		t.Fatalf("expected comment %q, got %q", "Одобрено оператором", gotComment)
	}
}

func TestGateway_HandleOperatorReports_Success(t *testing.T) {
	operatorClient := &mockOperatorClient{
		listReportsFn: func(ctx context.Context, in *operatorpb.ListReportsRequest, opts ...grpc.CallOption) (*operatorpb.ListReportsResponse, error) {
			return &operatorpb.ListReportsResponse{
				Reports: []*operatorpb.ReportListItem{
					{
						ApplicationId:     "app-9",
						ApplicationNumber: "APP-9",
						ClientFullName:    "Иванов Иван Иванович",
						Status:            "approved",
						Score:             720,
						RiskCategory:      "LOW",
						Decision:          "approved",
						CreatedAt:         "2026-04-06 10:20:00",
					},
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/reports", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 report, got %d", len(resp))
	}
}

func TestGateway_HandleOperatorReportByID_Success(t *testing.T) {
	var gotID string

	operatorClient := &mockOperatorClient{
		getReportByApplicationIdFn: func(ctx context.Context, in *operatorpb.GetReportByApplicationIdRequest, opts ...grpc.CallOption) (*operatorpb.GetReportByApplicationIdResponse, error) {
			gotID = in.GetApplicationId()

			return &operatorpb.GetReportByApplicationIdResponse{
				Report: &operatorpb.ReportDetails{
					ApplicationId:     "app-10",
					ApplicationNumber: "APP-10",
					ClientFullName:    "Иванов Иван Иванович",
					Status:            "approved",
					Score:             730,
					RiskCategory:      "LOW",
					Decision:          "approved",
					OperatorComment:   "Все корректно",
					DecisionTime:      "2026-04-06 10:25:00",
					GeneratedAt:       "2026-04-06 10:30:00",
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/reports/app-10", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotID != "app-10" {
		t.Fatalf("expected application id %q, got %q", "app-10", gotID)
	}
}

func TestGateway_HandleOperatorReportByID_EmptyID(t *testing.T) {
	operatorClient := &mockOperatorClient{}
	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodGet, "/api/operator/reports/", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleOperatorApplicationAction_NotFound(t *testing.T) {
	operatorClient := &mockOperatorClient{}
	server := newTestGatewayServerWithOperator(operatorClient)

	req := httptest.NewRequest(http.MethodDelete, "/api/operator/applications/app-1", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}
