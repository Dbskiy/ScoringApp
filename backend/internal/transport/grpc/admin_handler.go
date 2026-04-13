package grpc

import (
	"ScoringApp/internal/apperror"
	"context"

	adminpb "ScoringApp/gen/genproto/admin"
	"ScoringApp/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AdminHandler struct {
	adminpb.UnimplementedAdminServiceServer
	adminService *service.AdminService
}

func NewAdminHandler(adminService *service.AdminService) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
	}
}

func (h *AdminHandler) ListUsers(
	ctx context.Context,
	req *adminpb.ListUsersRequest,
) (*adminpb.ListUsersResponse, error) {
	users, err := h.adminService.ListUsers(ctx)
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}

	items := make([]*adminpb.UserItem, 0, len(users))
	for _, user := range users {
		items = append(items, &adminpb.UserItem{
			Id:         user.ID.String(),
			LastName:   user.LastName,
			FirstName:  user.FirstName,
			MiddleName: user.MiddleName,
			Phone:      user.Phone,
			Role:       string(user.Role),
			CreatedAt:  user.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &adminpb.ListUsersResponse{Users: items}, nil
}

func (h *AdminHandler) UpdateUser(
	ctx context.Context,
	req *adminpb.UpdateUserRequest,
) (*adminpb.UpdateUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	if err := h.adminService.UpdateUser(
		ctx,
		req.GetUserId(),
		req.GetLastName(),
		req.GetFirstName(),
		req.GetMiddleName(),
		req.GetPhone(),
		req.GetRole(),
	); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &adminpb.UpdateUserResponse{
		Message: "user updated",
	}, nil
}

func (h *AdminHandler) DeleteUser(
	ctx context.Context,
	req *adminpb.DeleteUserRequest,
) (*adminpb.DeleteUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	if err := h.adminService.DeleteUser(ctx, req.GetUserId()); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &adminpb.DeleteUserResponse{
		Message: "user deleted",
	}, nil
}

func (h *AdminHandler) ListDeletedUsers(
	ctx context.Context,
	req *adminpb.ListDeletedUsersRequest,
) (*adminpb.ListDeletedUsersResponse, error) {
	users, err := h.adminService.ListDeletedUsers(ctx)
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}

	items := make([]*adminpb.DeletedUserItem, 0, len(users))
	for _, user := range users {
		deletedAt := ""
		if user.DeletedAt != nil {
			deletedAt = user.DeletedAt.Format("2006-01-02 15:04:05")
		}

		items = append(items, &adminpb.DeletedUserItem{
			Id:         user.ID.String(),
			LastName:   user.LastName,
			FirstName:  user.FirstName,
			MiddleName: user.MiddleName,
			Phone:      user.Phone,
			Role:       string(user.Role),
			DeletedAt:  deletedAt,
		})
	}

	return &adminpb.ListDeletedUsersResponse{Users: items}, nil
}

func (h *AdminHandler) RestoreDeletedUser(
	ctx context.Context,
	req *adminpb.RestoreDeletedUserRequest,
) (*adminpb.RestoreDeletedUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	if err := h.adminService.RestoreDeletedUser(ctx, req.GetUserId()); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &adminpb.RestoreDeletedUserResponse{
		Message: "user restored",
	}, nil
}

func (h *AdminHandler) DeleteUserPermanently(
	ctx context.Context,
	req *adminpb.DeleteUserPermanentlyRequest,
) (*adminpb.DeleteUserPermanentlyResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	if err := h.adminService.DeleteUserPermanently(ctx, req.GetUserId()); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &adminpb.DeleteUserPermanentlyResponse{
		Message: "user permanently deleted",
	}, nil
}

func (h *AdminHandler) ListAuditLogs(
	ctx context.Context,
	req *adminpb.ListAuditLogsRequest,
) (*adminpb.ListAuditLogsResponse, error) {
	logs, err := h.adminService.ListAuditLogs(ctx)
	if err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}

	items := make([]*adminpb.AuditLogItem, 0, len(logs))
	for _, logRecord := range logs {
		userID := ""
		if logRecord.UserID != nil {
			userID = logRecord.UserID.String()
		}

		role := ""
		if logRecord.Role != nil {
			role = string(*logRecord.Role)
		}

		entityID := ""
		if logRecord.EntityID != nil {
			entityID = logRecord.EntityID.String()
		}

		items = append(items, &adminpb.AuditLogItem{
			Id:         logRecord.ID.String(),
			UserId:     userID,
			Role:       role,
			Action:     string(logRecord.Action),
			EntityType: string(logRecord.EntityType),
			EntityId:   entityID,
			Result:     string(logRecord.Result),
			CreatedAt:  logRecord.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &adminpb.ListAuditLogsResponse{Logs: items}, nil
}
