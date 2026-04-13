package gateway

import (
	"net/http"

	adminpb "ScoringApp/gen/genproto/admin"
)

type updateUserRequest struct {
	UserID     string `json:"userId"`
	LastName   string `json:"lastName"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
	Phone      string `json:"phone"`
	Role       string `json:"role"`
}

type userIDRequest struct {
	UserID string `json:"userId"`
}

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.ListUsers(ctx, &adminpb.ListUsersRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	items := make([]map[string]any, 0, len(resp.GetUsers()))
	for _, user := range resp.GetUsers() {
		items = append(items, map[string]any{
			"id":         user.GetId(),
			"lastName":   user.GetLastName(),
			"firstName":  user.GetFirstName(),
			"middleName": user.GetMiddleName(),
			"phone":      user.GetPhone(),
			"role":       user.GetRole(),
			"createdAt":  user.GetCreatedAt(),
		})
	}

	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	var req updateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.UpdateUser(ctx, &adminpb.UpdateUserRequest{
		UserId:     req.UserID,
		LastName:   req.LastName,
		FirstName:  req.FirstName,
		MiddleName: req.MiddleName,
		Phone:      req.Phone,
		Role:       req.Role,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": resp.GetMessage(),
	})
}

func (s *Server) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	var req userIDRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.DeleteUser(ctx, &adminpb.DeleteUserRequest{
		UserId: req.UserID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": resp.GetMessage(),
	})
}

func (s *Server) handleAdminDeletedUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.ListDeletedUsers(ctx, &adminpb.ListDeletedUsersRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	items := make([]map[string]any, 0, len(resp.GetUsers()))
	for _, user := range resp.GetUsers() {
		items = append(items, map[string]any{
			"id":         user.GetId(),
			"lastName":   user.GetLastName(),
			"firstName":  user.GetFirstName(),
			"middleName": user.GetMiddleName(),
			"phone":      user.GetPhone(),
			"role":       user.GetRole(),
			"deletedAt":  user.GetDeletedAt(),
		})
	}

	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAdminRestoreDeletedUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	var req userIDRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.RestoreDeletedUser(ctx, &adminpb.RestoreDeletedUserRequest{
		UserId: req.UserID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": resp.GetMessage(),
	})
}

func (s *Server) handleAdminDeleteUserPermanently(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	var req userIDRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid json"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.DeleteUserPermanently(ctx, &adminpb.DeleteUserPermanentlyRequest{
		UserId: req.UserID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": resp.GetMessage(),
	})
}

func (s *Server) handleAdminAuditLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	ctx := grpcContextFromRequest(r)

	resp, err := s.adminClient.ListAuditLogs(ctx, &adminpb.ListAuditLogsRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	items := make([]map[string]any, 0, len(resp.GetLogs()))
	for _, logItem := range resp.GetLogs() {
		items = append(items, map[string]any{
			"id":         logItem.GetId(),
			"userId":     logItem.GetUserId(),
			"role":       logItem.GetRole(),
			"action":     logItem.GetAction(),
			"entityType": logItem.GetEntityType(),
			"entityId":   logItem.GetEntityId(),
			"result":     logItem.GetResult(),
			"createdAt":  logItem.GetCreatedAt(),
		})
	}

	writeJSON(w, http.StatusOK, items)
}
