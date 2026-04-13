package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	authpb "ScoringApp/gen/genproto/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockAuthClient struct {
	startRegisterFn        func(ctx context.Context, in *authpb.StartRegisterRequest, opts ...grpc.CallOption) (*authpb.StartRegisterResponse, error)
	verifyRegisterCodeFn   func(ctx context.Context, in *authpb.VerifyRegisterCodeRequest, opts ...grpc.CallOption) (*authpb.VerifyRegisterCodeResponse, error)
	completeRegisterFn     func(ctx context.Context, in *authpb.CompleteRegisterRequest, opts ...grpc.CallOption) (*authpb.CompleteRegisterResponse, error)
	checkPhoneExistsFn     func(ctx context.Context, in *authpb.CheckPhoneExistsRequest, opts ...grpc.CallOption) (*authpb.CheckPhoneExistsResponse, error)
	startLoginFn           func(ctx context.Context, in *authpb.StartLoginRequest, opts ...grpc.CallOption) (*authpb.StartLoginResponse, error)
	verifyLoginCodeFn      func(ctx context.Context, in *authpb.VerifyLoginCodeRequest, opts ...grpc.CallOption) (*authpb.VerifyLoginCodeResponse, error)
	loginWithPasswordFn    func(ctx context.Context, in *authpb.LoginWithPasswordRequest, opts ...grpc.CallOption) (*authpb.LoginWithPasswordResponse, error)
	refreshTokenFn         func(ctx context.Context, in *authpb.RefreshTokenRequest, opts ...grpc.CallOption) (*authpb.RefreshTokenResponse, error)
	logoutFn               func(ctx context.Context, in *authpb.LogoutRequest, opts ...grpc.CallOption) (*authpb.LogoutResponse, error)
	startPasswordResetFn   func(ctx context.Context, in *authpb.StartPasswordResetRequest, opts ...grpc.CallOption) (*authpb.StartPasswordResetResponse, error)
	confirmPasswordResetFn func(ctx context.Context, in *authpb.ConfirmPasswordResetRequest, opts ...grpc.CallOption) (*authpb.ConfirmPasswordResetResponse, error)
}

func (m *mockAuthClient) StartRegister(ctx context.Context, in *authpb.StartRegisterRequest, opts ...grpc.CallOption) (*authpb.StartRegisterResponse, error) {
	if m.startRegisterFn != nil {
		return m.startRegisterFn(ctx, in, opts...)
	}
	return &authpb.StartRegisterResponse{}, nil
}

func (m *mockAuthClient) VerifyRegisterCode(ctx context.Context, in *authpb.VerifyRegisterCodeRequest, opts ...grpc.CallOption) (*authpb.VerifyRegisterCodeResponse, error) {
	if m.verifyRegisterCodeFn != nil {
		return m.verifyRegisterCodeFn(ctx, in, opts...)
	}
	return &authpb.VerifyRegisterCodeResponse{}, nil
}

func (m *mockAuthClient) CompleteRegister(ctx context.Context, in *authpb.CompleteRegisterRequest, opts ...grpc.CallOption) (*authpb.CompleteRegisterResponse, error) {
	if m.completeRegisterFn != nil {
		return m.completeRegisterFn(ctx, in, opts...)
	}
	return &authpb.CompleteRegisterResponse{}, nil
}

func (m *mockAuthClient) CheckPhoneExists(ctx context.Context, in *authpb.CheckPhoneExistsRequest, opts ...grpc.CallOption) (*authpb.CheckPhoneExistsResponse, error) {
	if m.checkPhoneExistsFn != nil {
		return m.checkPhoneExistsFn(ctx, in, opts...)
	}
	return &authpb.CheckPhoneExistsResponse{}, nil
}

func (m *mockAuthClient) StartLogin(ctx context.Context, in *authpb.StartLoginRequest, opts ...grpc.CallOption) (*authpb.StartLoginResponse, error) {
	if m.startLoginFn != nil {
		return m.startLoginFn(ctx, in, opts...)
	}
	return &authpb.StartLoginResponse{}, nil
}

func (m *mockAuthClient) VerifyLoginCode(ctx context.Context, in *authpb.VerifyLoginCodeRequest, opts ...grpc.CallOption) (*authpb.VerifyLoginCodeResponse, error) {
	if m.verifyLoginCodeFn != nil {
		return m.verifyLoginCodeFn(ctx, in, opts...)
	}
	return &authpb.VerifyLoginCodeResponse{}, nil
}

func (m *mockAuthClient) LoginWithPassword(ctx context.Context, in *authpb.LoginWithPasswordRequest, opts ...grpc.CallOption) (*authpb.LoginWithPasswordResponse, error) {
	if m.loginWithPasswordFn != nil {
		return m.loginWithPasswordFn(ctx, in, opts...)
	}
	return &authpb.LoginWithPasswordResponse{}, nil
}

func (m *mockAuthClient) RefreshToken(ctx context.Context, in *authpb.RefreshTokenRequest, opts ...grpc.CallOption) (*authpb.RefreshTokenResponse, error) {
	if m.refreshTokenFn != nil {
		return m.refreshTokenFn(ctx, in, opts...)
	}
	return &authpb.RefreshTokenResponse{}, nil
}

func (m *mockAuthClient) Logout(ctx context.Context, in *authpb.LogoutRequest, opts ...grpc.CallOption) (*authpb.LogoutResponse, error) {
	if m.logoutFn != nil {
		return m.logoutFn(ctx, in, opts...)
	}
	return &authpb.LogoutResponse{}, nil
}

func (m *mockAuthClient) StartPasswordReset(ctx context.Context, in *authpb.StartPasswordResetRequest, opts ...grpc.CallOption) (*authpb.StartPasswordResetResponse, error) {
	if m.startPasswordResetFn != nil {
		return m.startPasswordResetFn(ctx, in, opts...)
	}
	return &authpb.StartPasswordResetResponse{}, nil
}

func (m *mockAuthClient) ConfirmPasswordReset(ctx context.Context, in *authpb.ConfirmPasswordResetRequest, opts ...grpc.CallOption) (*authpb.ConfirmPasswordResetResponse, error) {
	if m.confirmPasswordResetFn != nil {
		return m.confirmPasswordResetFn(ctx, in, opts...)
	}
	return &authpb.ConfirmPasswordResetResponse{}, nil
}

func newTestGatewayServer(authClient authpb.AuthServiceClient) *Server {
	return NewServer(authClient, nil, nil, nil)
}

func TestGateway_HandleStartRegister_Success(t *testing.T) {
	var gotPhone string

	authClient := &mockAuthClient{
		startRegisterFn: func(ctx context.Context, in *authpb.StartRegisterRequest, opts ...grpc.CallOption) (*authpb.StartRegisterResponse, error) {
			gotPhone = in.GetPhone()
			return &authpb.StartRegisterResponse{Message: "verification code sent"}, nil
		},
	}

	server := newTestGatewayServer(authClient)

	body := []byte(`{"phone":"+7 (999) 123-45-67"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register/start", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	if gotPhone != "+7 (999) 123-45-67" {
		t.Fatalf("expected phone to be forwarded, got %q", gotPhone)
	}

	var resp MessageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Message != "verification code sent" {
		t.Fatalf("expected message %q, got %q", "verification code sent", resp.Message)
	}
}

func TestGateway_HandleStartRegister_InvalidJSON(t *testing.T) {
	authClient := &mockAuthClient{}
	server := newTestGatewayServer(authClient)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/register/start", bytes.NewBufferString(`{"phone":`))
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

func TestGateway_HandleStartRegister_ConflictFromGRPC(t *testing.T) {
	authClient := &mockAuthClient{
		startRegisterFn: func(ctx context.Context, in *authpb.StartRegisterRequest, opts ...grpc.CallOption) (*authpb.StartRegisterResponse, error) {
			return nil, status.Error(codes.AlreadyExists, "user with this phone already exists")
		},
	}

	server := newTestGatewayServer(authClient)

	body := []byte(`{"phone":"+7 (999) 123-45-67"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register/start", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusConflict, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "user with this phone already exists" {
		t.Fatalf("expected grpc error message to be forwarded, got %q", resp.Error)
	}
}

func TestGateway_HandleLoginWithPassword_Success(t *testing.T) {
	authClient := &mockAuthClient{
		loginWithPasswordFn: func(ctx context.Context, in *authpb.LoginWithPasswordRequest, opts ...grpc.CallOption) (*authpb.LoginWithPasswordResponse, error) {
			if in.GetPhone() != "+7 (999) 123-45-67" {
				t.Fatalf("unexpected phone: %q", in.GetPhone())
			}
			if in.GetPassword() != "ValidPass123!" {
				t.Fatalf("unexpected password: %q", in.GetPassword())
			}

			return &authpb.LoginWithPasswordResponse{
				AccessToken:  "access-token",
				RefreshToken: "refresh-token",
				Role:         "client",
			}, nil
		},
	}

	server := newTestGatewayServer(authClient)

	body := []byte(`{"phone":"+7 (999) 123-45-67","password":"ValidPass123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login/password", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp AuthTokensResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.AccessToken != "access-token" {
		t.Fatalf("expected access token %q, got %q", "access-token", resp.AccessToken)
	}
	if resp.RefreshToken != "refresh-token" {
		t.Fatalf("expected refresh token %q, got %q", "refresh-token", resp.RefreshToken)
	}
	if resp.Role != "client" {
		t.Fatalf("expected role %q, got %q", "client", resp.Role)
	}
}

func TestGateway_HandleLoginWithPassword_InvalidJSON(t *testing.T) {
	authClient := &mockAuthClient{}
	server := newTestGatewayServer(authClient)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login/password", bytes.NewBufferString(`{"phone":"x","password":`))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleLoginWithPassword_UnauthenticatedFromGRPC(t *testing.T) {
	authClient := &mockAuthClient{
		loginWithPasswordFn: func(ctx context.Context, in *authpb.LoginWithPasswordRequest, opts ...grpc.CallOption) (*authpb.LoginWithPasswordResponse, error) {
			return nil, status.Error(codes.Unauthenticated, "invalid password")
		},
	}

	server := newTestGatewayServer(authClient)

	body := []byte(`{"phone":"+7 (999) 123-45-67","password":"WrongPass123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login/password", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusUnauthorized, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "invalid password" {
		t.Fatalf("expected error %q, got %q", "invalid password", resp.Error)
	}
}

func TestGateway_HandleConfirmPasswordReset_Success(t *testing.T) {
	authClient := &mockAuthClient{
		confirmPasswordResetFn: func(ctx context.Context, in *authpb.ConfirmPasswordResetRequest, opts ...grpc.CallOption) (*authpb.ConfirmPasswordResetResponse, error) {
			if in.GetPhone() != "+7 (999) 123-45-67" {
				t.Fatalf("unexpected phone: %q", in.GetPhone())
			}
			if in.GetCode() != "1234" {
				t.Fatalf("unexpected code: %q", in.GetCode())
			}
			if in.GetNewPassword() != "NewPass123!" {
				t.Fatalf("unexpected new password: %q", in.GetNewPassword())
			}

			return &authpb.ConfirmPasswordResetResponse{
				Message: "password updated successfully",
			}, nil
		},
	}

	server := newTestGatewayServer(authClient)

	body := []byte(`{"phone":"+7 (999) 123-45-67","code":"1234","newPassword":"NewPass123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/password-reset/confirm", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp MessageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Message != "password updated successfully" {
		t.Fatalf("expected message %q, got %q", "password updated successfully", resp.Message)
	}
}

func TestGateway_HandleConfirmPasswordReset_InvalidArgumentFromGRPC(t *testing.T) {
	authClient := &mockAuthClient{
		confirmPasswordResetFn: func(ctx context.Context, in *authpb.ConfirmPasswordResetRequest, opts ...grpc.CallOption) (*authpb.ConfirmPasswordResetResponse, error) {
			return nil, status.Error(codes.InvalidArgument, "code is required")
		},
	}

	server := newTestGatewayServer(authClient)

	body := []byte(`{"phone":"+7 (999) 123-45-67","code":"","newPassword":"NewPass123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/password-reset/confirm", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	var resp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if resp.Error != "code is required" {
		t.Fatalf("expected error %q, got %q", "code is required", resp.Error)
	}
}

func TestGateway_AuthHandlers_MethodNotAllowed(t *testing.T) {
	authClient := &mockAuthClient{}
	server := newTestGatewayServer(authClient)

	req := httptest.NewRequest(http.MethodGet, "/api/auth/register/start", nil)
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
