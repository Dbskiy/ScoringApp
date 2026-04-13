package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	adminpb "ScoringApp/gen/genproto/admin"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type mockAdminClient struct {
	listUsersFn             func(ctx context.Context, in *adminpb.ListUsersRequest, opts ...grpc.CallOption) (*adminpb.ListUsersResponse, error)
	updateUserFn            func(ctx context.Context, in *adminpb.UpdateUserRequest, opts ...grpc.CallOption) (*adminpb.UpdateUserResponse, error)
	deleteUserFn            func(ctx context.Context, in *adminpb.DeleteUserRequest, opts ...grpc.CallOption) (*adminpb.DeleteUserResponse, error)
	listDeletedUsersFn      func(ctx context.Context, in *adminpb.ListDeletedUsersRequest, opts ...grpc.CallOption) (*adminpb.ListDeletedUsersResponse, error)
	restoreDeletedUserFn    func(ctx context.Context, in *adminpb.RestoreDeletedUserRequest, opts ...grpc.CallOption) (*adminpb.RestoreDeletedUserResponse, error)
	deleteUserPermanentlyFn func(ctx context.Context, in *adminpb.DeleteUserPermanentlyRequest, opts ...grpc.CallOption) (*adminpb.DeleteUserPermanentlyResponse, error)
	listAuditLogsFn         func(ctx context.Context, in *adminpb.ListAuditLogsRequest, opts ...grpc.CallOption) (*adminpb.ListAuditLogsResponse, error)
}

func (m *mockAdminClient) ListUsers(ctx context.Context, in *adminpb.ListUsersRequest, opts ...grpc.CallOption) (*adminpb.ListUsersResponse, error) {
	if m.listUsersFn != nil {
		return m.listUsersFn(ctx, in, opts...)
	}
	return &adminpb.ListUsersResponse{}, nil
}

func (m *mockAdminClient) UpdateUser(ctx context.Context, in *adminpb.UpdateUserRequest, opts ...grpc.CallOption) (*adminpb.UpdateUserResponse, error) {
	if m.updateUserFn != nil {
		return m.updateUserFn(ctx, in, opts...)
	}
	return &adminpb.UpdateUserResponse{}, nil
}

func (m *mockAdminClient) DeleteUser(ctx context.Context, in *adminpb.DeleteUserRequest, opts ...grpc.CallOption) (*adminpb.DeleteUserResponse, error) {
	if m.deleteUserFn != nil {
		return m.deleteUserFn(ctx, in, opts...)
	}
	return &adminpb.DeleteUserResponse{}, nil
}

func (m *mockAdminClient) ListDeletedUsers(ctx context.Context, in *adminpb.ListDeletedUsersRequest, opts ...grpc.CallOption) (*adminpb.ListDeletedUsersResponse, error) {
	if m.listDeletedUsersFn != nil {
		return m.listDeletedUsersFn(ctx, in, opts...)
	}
	return &adminpb.ListDeletedUsersResponse{}, nil
}

func (m *mockAdminClient) RestoreDeletedUser(ctx context.Context, in *adminpb.RestoreDeletedUserRequest, opts ...grpc.CallOption) (*adminpb.RestoreDeletedUserResponse, error) {
	if m.restoreDeletedUserFn != nil {
		return m.restoreDeletedUserFn(ctx, in, opts...)
	}
	return &adminpb.RestoreDeletedUserResponse{}, nil
}

func (m *mockAdminClient) DeleteUserPermanently(ctx context.Context, in *adminpb.DeleteUserPermanentlyRequest, opts ...grpc.CallOption) (*adminpb.DeleteUserPermanentlyResponse, error) {
	if m.deleteUserPermanentlyFn != nil {
		return m.deleteUserPermanentlyFn(ctx, in, opts...)
	}
	return &adminpb.DeleteUserPermanentlyResponse{}, nil
}

func (m *mockAdminClient) ListAuditLogs(ctx context.Context, in *adminpb.ListAuditLogsRequest, opts ...grpc.CallOption) (*adminpb.ListAuditLogsResponse, error) {
	if m.listAuditLogsFn != nil {
		return m.listAuditLogsFn(ctx, in, opts...)
	}
	return &adminpb.ListAuditLogsResponse{}, nil
}

func newTestGatewayServerWithAdmin(adminClient adminpb.AdminServiceClient) *Server {
	return NewServer(nil, nil, nil, adminClient)
}

func TestGateway_HandleAdminUsers_Success(t *testing.T) {
	var gotAuth string

	adminClient := &mockAdminClient{
		listUsersFn: func(ctx context.Context, in *adminpb.ListUsersRequest, opts ...grpc.CallOption) (*adminpb.ListUsersResponse, error) {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("expected outgoing metadata")
			}
			authVals := md.Get("authorization")
			if len(authVals) == 0 {
				t.Fatal("expected authorization metadata")
			}
			gotAuth = authVals[0]

			return &adminpb.ListUsersResponse{
				Users: []*adminpb.UserItem{
					{
						Id:         "user-1",
						LastName:   "Иванов",
						FirstName:  "Иван",
						MiddleName: "Иванович",
						Phone:      "+7 (999) 123-45-67",
						Role:       "client",
						CreatedAt:  "2026-04-06 10:00:00",
					},
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
	req.Header.Set("Authorization", "Bearer admin-token")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotAuth != "Bearer admin-token" {
		t.Fatalf("expected auth %q, got %q", "Bearer admin-token", gotAuth)
	}

	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 user, got %d", len(resp))
	}
}

func TestGateway_HandleAdminUsers_ForbiddenFromGRPC(t *testing.T) {
	adminClient := &mockAdminClient{
		listUsersFn: func(ctx context.Context, in *adminpb.ListUsersRequest, opts ...grpc.CallOption) (*adminpb.ListUsersResponse, error) {
			return nil, status.Error(codes.PermissionDenied, "only admin can perform this action")
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusForbidden, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleAdminUpdateUser_Success(t *testing.T) {
	var gotReq *adminpb.UpdateUserRequest
	var gotAuth string

	adminClient := &mockAdminClient{
		updateUserFn: func(ctx context.Context, in *adminpb.UpdateUserRequest, opts ...grpc.CallOption) (*adminpb.UpdateUserResponse, error) {
			gotReq = in

			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("expected outgoing metadata")
			}
			authVals := md.Get("authorization")
			if len(authVals) == 0 {
				t.Fatal("expected authorization metadata")
			}
			gotAuth = authVals[0]

			return &adminpb.UpdateUserResponse{Message: "user updated"}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	body := []byte(`{
		"userId":"user-1",
		"lastName":"Петров",
		"firstName":"Петр",
		"middleName":"Петрович",
		"phone":"+7 (999) 555-55-55",
		"role":"operator"
	}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/users/update", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer admin-token")
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotReq == nil {
		t.Fatal("expected UpdateUser to be called")
	}
	if gotReq.GetUserId() != "user-1" {
		t.Fatalf("expected userId %q, got %q", "user-1", gotReq.GetUserId())
	}
	if gotAuth != "Bearer admin-token" {
		t.Fatalf("expected auth %q, got %q", "Bearer admin-token", gotAuth)
	}
}

func TestGateway_HandleAdminUpdateUser_InvalidJSON(t *testing.T) {
	adminClient := &mockAdminClient{}
	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodPost, "/api/admin/users/update", bytes.NewBufferString(`{"userId":`))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleAdminDeleteUser_Success(t *testing.T) {
	var gotUserID string

	adminClient := &mockAdminClient{
		deleteUserFn: func(ctx context.Context, in *adminpb.DeleteUserRequest, opts ...grpc.CallOption) (*adminpb.DeleteUserResponse, error) {
			gotUserID = in.GetUserId()
			return &adminpb.DeleteUserResponse{Message: "user deleted"}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	body := []byte(`{"userId":"user-1"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/users/delete", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotUserID != "user-1" {
		t.Fatalf("expected userId %q, got %q", "user-1", gotUserID)
	}
}

func TestGateway_HandleAdminDeletedUsers_Success(t *testing.T) {
	adminClient := &mockAdminClient{
		listDeletedUsersFn: func(ctx context.Context, in *adminpb.ListDeletedUsersRequest, opts ...grpc.CallOption) (*adminpb.ListDeletedUsersResponse, error) {
			return &adminpb.ListDeletedUsersResponse{
				Users: []*adminpb.DeletedUserItem{
					{
						Id:         "user-2",
						LastName:   "Сидоров",
						FirstName:  "Сидор",
						MiddleName: "Сидорович",
						Phone:      "+7 (999) 666-66-66",
						Role:       "client",
						DeletedAt:  "2026-04-06 10:10:00",
					},
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/deleted-users", nil)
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
		t.Fatalf("expected 1 deleted user, got %d", len(resp))
	}
}

func TestGateway_HandleAdminRestoreDeletedUser_Success(t *testing.T) {
	var gotUserID string

	adminClient := &mockAdminClient{
		restoreDeletedUserFn: func(ctx context.Context, in *adminpb.RestoreDeletedUserRequest, opts ...grpc.CallOption) (*adminpb.RestoreDeletedUserResponse, error) {
			gotUserID = in.GetUserId()
			return &adminpb.RestoreDeletedUserResponse{Message: "user restored"}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	body := []byte(`{"userId":"user-2"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/deleted-users/restore", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotUserID != "user-2" {
		t.Fatalf("expected userId %q, got %q", "user-2", gotUserID)
	}
}

func TestGateway_HandleAdminDeleteUserPermanently_Success(t *testing.T) {
	var gotUserID string

	adminClient := &mockAdminClient{
		deleteUserPermanentlyFn: func(ctx context.Context, in *adminpb.DeleteUserPermanentlyRequest, opts ...grpc.CallOption) (*adminpb.DeleteUserPermanentlyResponse, error) {
			gotUserID = in.GetUserId()
			return &adminpb.DeleteUserPermanentlyResponse{Message: "user permanently deleted"}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	body := []byte(`{"userId":"user-2"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/deleted-users/delete-permanently", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if gotUserID != "user-2" {
		t.Fatalf("expected userId %q, got %q", "user-2", gotUserID)
	}
}

func TestGateway_HandleAdminAuditLog_Success(t *testing.T) {
	adminClient := &mockAdminClient{
		listAuditLogsFn: func(ctx context.Context, in *adminpb.ListAuditLogsRequest, opts ...grpc.CallOption) (*adminpb.ListAuditLogsResponse, error) {
			return &adminpb.ListAuditLogsResponse{
				Logs: []*adminpb.AuditLogItem{
					{
						Id:         "log-1",
						UserId:     "user-1",
						Role:       "admin",
						Action:     "delete_user",
						EntityType: "user",
						EntityId:   "user-2",
						Result:     "success",
						CreatedAt:  "2026-04-06 10:15:00",
					},
				},
			}, nil
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-log", nil)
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
		t.Fatalf("expected 1 audit log item, got %d", len(resp))
	}
}

func TestGateway_HandleAdminAuditLog_ForbiddenFromGRPC(t *testing.T) {
	adminClient := &mockAdminClient{
		listAuditLogsFn: func(ctx context.Context, in *adminpb.ListAuditLogsRequest, opts ...grpc.CallOption) (*adminpb.ListAuditLogsResponse, error) {
			return nil, status.Error(codes.PermissionDenied, "only admin can perform this action")
		},
	}

	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-log", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusForbidden, rec.Code, rec.Body.String())
	}
}

func TestGateway_HandleAdminUsers_MethodNotAllowed(t *testing.T) {
	adminClient := &mockAdminClient{}
	server := newTestGatewayServerWithAdmin(adminClient)

	req := httptest.NewRequest(http.MethodPost, "/api/admin/users", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d, body=%s", http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
	}
}
