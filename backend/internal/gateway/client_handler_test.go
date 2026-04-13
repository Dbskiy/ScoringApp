package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	apppb "ScoringApp/gen/genproto/application"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type mockApplicationClient struct {
	createApplicationFn  func(ctx context.Context, in *apppb.CreateApplicationRequest, opts ...grpc.CallOption) (*apppb.CreateApplicationResponse, error)
	getMyApplicationFn   func(ctx context.Context, in *apppb.GetMyApplicationByIdRequest, opts ...grpc.CallOption) (*apppb.GetMyApplicationByIdResponse, error)
	listMyApplicationsFn func(ctx context.Context, in *apppb.ListMyApplicationsRequest, opts ...grpc.CallOption) (*apppb.ListMyApplicationsResponse, error)
}

func (m *mockApplicationClient) CreateApplication(ctx context.Context, in *apppb.CreateApplicationRequest, opts ...grpc.CallOption) (*apppb.CreateApplicationResponse, error) {
	if m.createApplicationFn != nil {
		return m.createApplicationFn(ctx, in, opts...)
	}
	return &apppb.CreateApplicationResponse{}, nil
}

func (m *mockApplicationClient) GetMyApplicationById(ctx context.Context, in *apppb.GetMyApplicationByIdRequest, opts ...grpc.CallOption) (*apppb.GetMyApplicationByIdResponse, error) {
	if m.getMyApplicationFn != nil {
		return m.getMyApplicationFn(ctx, in, opts...)
	}
	return &apppb.GetMyApplicationByIdResponse{}, nil
}

func (m *mockApplicationClient) ListMyApplications(ctx context.Context, in *apppb.ListMyApplicationsRequest, opts ...grpc.CallOption) (*apppb.ListMyApplicationsResponse, error) {
	if m.listMyApplicationsFn != nil {
		return m.listMyApplicationsFn(ctx, in, opts...)
	}
	return &apppb.ListMyApplicationsResponse{}, nil
}

func newTestGatewayServerWithApp(appClient apppb.ApplicationServiceClient) *Server {
	return NewServer(nil, appClient, nil, nil)
}

func TestGateway_HandleCreateApplication_Success(t *testing.T) {
	var gotReq *apppb.CreateApplicationRequest
	var gotAuth string

	appClient := &mockApplicationClient{
		createApplicationFn: func(ctx context.Context, in *apppb.CreateApplicationRequest, opts ...grpc.CallOption) (*apppb.CreateApplicationResponse, error) {
			gotReq = in

			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("expected outgoing metadata in context")
			}
			authVals := md.Get("authorization")
			if len(authVals) == 0 {
				t.Fatal("expected authorization metadata")
			}
			gotAuth = authVals[0]

			return &apppb.CreateApplicationResponse{
				ApplicationId:     "app-123",
				ApplicationNumber: "APP-20260406010101",
				Status:            "manual_review",
			}, nil
		},
	}

	server := newTestGatewayServerWithApp(appClient)

	body := []byte(`{
		"creditAmount":150000,
		"creditTermYears":3,
		"purpose":"Покупка техники",
		"fullName":"Иванов Иван Иванович",
		"phone":"+7 (999) 123-45-67",
		"consent":true,
		"passport":"12 34 567890",
		"birthDate":"01.01.1990",
		"birthPlace":"МОСКВА",
		"departmentCode":"123-456",
		"issueDate":"01.01.2015",
		"issuedBy":"ОВД МОСКВЫ",
		"postalCode":"123456",
		"region":"Москва",
		"street":"Ленина",
		"house":"10",
		"building":"",
		"apartment":"15",
		"employmentType":"official",
		"organization":"ООО Ромашка",
		"position":"Инженер",
		"experienceYears":5,
		"experienceMonths":3,
		"experienceDays":10,
		"workAddress":"Москва, ул. Пушкина, д. 1",
		"monthlyIncome":95000,
		"familyStatus":"married",
		"snils":"123-456-789 01",
		"education":"higher"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/client/applications", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	if gotReq == nil {
		t.Fatal("expected gRPC CreateApplication to be called")
	}

	if gotReq.GetPurpose() != "Покупка техники" {
		t.Fatalf("expected purpose to be forwarded, got %q", gotReq.GetPurpose())
	}

	if gotAuth != "Bearer test-token" {
		t.Fatalf("expected authorization metadata %q, got %q", "Bearer test-token", gotAuth)
	}

	var resp CreateApplicationResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.ApplicationID != "app-123" {
		t.Fatalf("expected applicationId %q, got %q", "app-123", resp.ApplicationID)
	}
	if resp.Status != "manual_review" {
		t.Fatalf("expected status %q, got %q", "manual_review", resp.Status)
	}
}

func TestGateway_HandleCreateApplication_InvalidJSON(t *testing.T) {
	appClient := &mockApplicationClient{}
	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodPost, "/api/client/applications", bytes.NewBufferString(`{"creditAmount":`))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "invalid json" {
		t.Fatalf("expected error %q, got %q", "invalid json", resp.Error)
	}
}

func TestGateway_HandleCreateApplication_InvalidArgumentFromGRPC(t *testing.T) {
	appClient := &mockApplicationClient{
		createApplicationFn: func(ctx context.Context, in *apppb.CreateApplicationRequest, opts ...grpc.CallOption) (*apppb.CreateApplicationResponse, error) {
			return nil, status.Error(codes.InvalidArgument, "credit_amount must be greater than 0")
		},
	}

	server := newTestGatewayServerWithApp(appClient)

	body := []byte(`{"creditAmount":0}`)
	req := httptest.NewRequest(http.MethodPost, "/api/client/applications", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "credit_amount must be greater than 0" {
		t.Fatalf("expected error %q, got %q", "credit_amount must be greater than 0", resp.Error)
	}
}

func TestGateway_HandleListMyApplications_Success(t *testing.T) {
	var gotAuth string

	appClient := &mockApplicationClient{
		listMyApplicationsFn: func(ctx context.Context, in *apppb.ListMyApplicationsRequest, opts ...grpc.CallOption) (*apppb.ListMyApplicationsResponse, error) {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("expected outgoing metadata in context")
			}
			authVals := md.Get("authorization")
			if len(authVals) == 0 {
				t.Fatal("expected authorization metadata")
			}
			gotAuth = authVals[0]

			return &apppb.ListMyApplicationsResponse{
				Applications: []*apppb.ApplicationListItem{
					{
						Id:                "app-1",
						ApplicationNumber: "APP-1",
						CreatedAt:         "2026-04-06 10:00:00",
						Status:            "manual_review",
						CreditAmount:      150000,
						CreditTermYears:   3,
						Purpose:           "Покупка техники",
					},
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodGet, "/api/client/applications", nil)
	req.Header.Set("Authorization", "Bearer user-token")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	if gotAuth != "Bearer user-token" {
		t.Fatalf("expected authorization metadata %q, got %q", "Bearer user-token", gotAuth)
	}

	var resp []ApplicationListItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if len(resp) != 1 {
		t.Fatalf("expected 1 application, got %d", len(resp))
	}

	if resp[0].ID != "app-1" {
		t.Fatalf("expected id %q, got %q", "app-1", resp[0].ID)
	}
}

func TestGateway_HandleListMyApplications_ForbiddenFromGRPC(t *testing.T) {
	appClient := &mockApplicationClient{
		listMyApplicationsFn: func(ctx context.Context, in *apppb.ListMyApplicationsRequest, opts ...grpc.CallOption) (*apppb.ListMyApplicationsResponse, error) {
			return nil, status.Error(codes.PermissionDenied, "only client can list own applications")
		},
	}

	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodGet, "/api/client/applications", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusForbidden, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "only client can list own applications" {
		t.Fatalf("expected error %q, got %q", "only client can list own applications", resp.Error)
	}
}

func TestGateway_HandleApplicationByID_Success(t *testing.T) {
	var gotID string
	var gotAuth string

	appClient := &mockApplicationClient{
		getMyApplicationFn: func(ctx context.Context, in *apppb.GetMyApplicationByIdRequest, opts ...grpc.CallOption) (*apppb.GetMyApplicationByIdResponse, error) {
			gotID = in.GetApplicationId()

			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("expected outgoing metadata in context")
			}
			authVals := md.Get("authorization")
			if len(authVals) == 0 {
				t.Fatal("expected authorization metadata")
			}
			gotAuth = authVals[0]

			return &apppb.GetMyApplicationByIdResponse{
				Application: &apppb.CreditApplication{
					Id:                  "app-42",
					ApplicationNumber:   "APP-42",
					Status:              "approved",
					CreatedAt:           "2026-04-06 10:10:00",
					CreditAmount:        250000,
					CreditTermYears:     5,
					Purpose:             "Ремонт",
					FullName:            "Иванов Иван Иванович",
					Phone:               "+7 (999) 123-45-67",
					Passport:            "12 34 567890",
					BirthDate:           "01.01.1990",
					BirthPlace:          "МОСКВА",
					DepartmentCode:      "123-456",
					IssueDate:           "01.01.2015",
					IssuedBy:            "ОВД МОСКВЫ",
					PostalCode:          "123456",
					Region:              "Москва",
					Street:              "Ленина",
					House:               "10",
					Building:            "",
					Apartment:           "15",
					EmploymentType:      "official",
					Organization:        "ООО Ромашка",
					Position:            "Инженер",
					ExperienceYears:     5,
					ExperienceMonths:    3,
					ExperienceDays:      10,
					WorkAddress:         "Москва, ул. Пушкина, д. 1",
					MonthlyIncome:       95000,
					FamilyStatus:        "married",
					Snils:               "123-456-789 01",
					Education:           "higher",
					DefaultProbability:  0.12,
					Score:               710,
					RiskCategory:        "LOW",
					PreliminaryDecision: "APPROVED",
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodGet, "/api/client/applications/app-42", nil)
	req.Header.Set("Authorization", "Bearer detail-token")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	if gotID != "app-42" {
		t.Fatalf("expected application id %q, got %q", "app-42", gotID)
	}

	if gotAuth != "Bearer detail-token" {
		t.Fatalf("expected authorization metadata %q, got %q", "Bearer detail-token", gotAuth)
	}

	var resp CreditApplicationResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.ID != "app-42" {
		t.Fatalf("expected id %q, got %q", "app-42", resp.ID)
	}
	if resp.Score != 710 {
		t.Fatalf("expected score %d, got %d", 710, resp.Score)
	}
}

func TestGateway_HandleApplicationByID_EmptyID(t *testing.T) {
	appClient := &mockApplicationClient{}
	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodGet, "/api/client/applications/", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "application id is required" {
		t.Fatalf("expected error %q, got %q", "application id is required", resp.Error)
	}
}

func TestGateway_HandleApplicationByID_NotFoundFromGRPC(t *testing.T) {
	appClient := &mockApplicationClient{
		getMyApplicationFn: func(ctx context.Context, in *apppb.GetMyApplicationByIdRequest, opts ...grpc.CallOption) (*apppb.GetMyApplicationByIdResponse, error) {
			return nil, status.Error(codes.NotFound, "application not found")
		},
	}

	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodGet, "/api/client/applications/app-404", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusNotFound, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "application not found" {
		t.Fatalf("expected error %q, got %q", "application not found", resp.Error)
	}
}

func TestGateway_HandleApplications_MethodNotAllowed(t *testing.T) {
	appClient := &mockApplicationClient{}
	server := newTestGatewayServerWithApp(appClient)

	req := httptest.NewRequest(http.MethodPatch, "/api/client/applications", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "method not allowed" {
		t.Fatalf("expected error %q, got %q", "method not allowed", resp.Error)
	}
}
