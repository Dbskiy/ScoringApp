package grpc

import (
	"context"

	authpb "ScoringApp/gen/genproto/auth"
	"ScoringApp/internal/apperror"
	"ScoringApp/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	authpb.UnimplementedAuthServiceServer
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) StartRegister(ctx context.Context, req *authpb.StartRegisterRequest) (*authpb.StartRegisterResponse, error) {
	if req.GetPhone() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone is required")
	}

	if err := h.authService.StartRegister(ctx, req.GetPhone()); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.StartRegisterResponse{Message: "verification code sent"}, nil
}

func (h *AuthHandler) VerifyRegisterCode(ctx context.Context, req *authpb.VerifyRegisterCodeRequest) (*authpb.VerifyRegisterCodeResponse, error) {
	if req.GetPhone() == "" || req.GetCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone and code are required")
	}

	if err := h.authService.VerifyRegisterCode(ctx, req.GetPhone(), req.GetCode()); err != nil {
		return &authpb.VerifyRegisterCodeResponse{
			Verified: false,
			Message:  err.Error(),
		}, apperror.ToGRPC(err)
	}

	return &authpb.VerifyRegisterCodeResponse{
		Verified: true,
		Message:  "register code verified",
	}, nil
}

func (h *AuthHandler) CompleteRegister(ctx context.Context, req *authpb.CompleteRegisterRequest) (*authpb.CompleteRegisterResponse, error) {
	if req.GetPhone() == "" || req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone and password are required")
	}

	user, err := h.authService.CompleteRegister(
		ctx,
		req.GetLastName(),
		req.GetFirstName(),
		req.GetMiddleName(),
		req.GetPhone(),
		req.GetPassword(),
	)
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.CompleteRegisterResponse{
		UserId:  user.ID.String(),
		Message: "user successfully registered",
	}, nil
}

func (h *AuthHandler) StartLogin(ctx context.Context, req *authpb.StartLoginRequest) (*authpb.StartLoginResponse, error) {
	if req.GetPhone() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone is required")
	}

	if err := h.authService.StartLogin(ctx, req.GetPhone()); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.StartLoginResponse{Message: "login code sent"}, nil
}

func (h *AuthHandler) VerifyLoginCode(ctx context.Context, req *authpb.VerifyLoginCodeRequest) (*authpb.VerifyLoginCodeResponse, error) {
	if req.GetPhone() == "" || req.GetCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone and code are required")
	}

	if err := h.authService.VerifyLoginCode(ctx, req.GetPhone(), req.GetCode()); err != nil {
		return &authpb.VerifyLoginCodeResponse{
			Verified: false,
			Message:  err.Error(),
		}, apperror.ToGRPC(err)
	}

	return &authpb.VerifyLoginCodeResponse{
		Verified: true,
		Message:  "login code verified",
	}, nil
}

func (h *AuthHandler) LoginWithPassword(ctx context.Context, req *authpb.LoginWithPasswordRequest) (*authpb.LoginWithPasswordResponse, error) {
	if req.GetPhone() == "" || req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone and password are required")
	}

	tokenPair, user, err := h.authService.LoginWithPassword(ctx, req.GetPhone(), req.GetPassword())
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.LoginWithPasswordResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		Role:         string(user.Role),
	}, nil
}

func (h *AuthHandler) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (*authpb.RefreshTokenResponse, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	tokenPair, err := h.authService.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.RefreshTokenResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}, nil
}

func (h *AuthHandler) Logout(ctx context.Context, req *authpb.LogoutRequest) (*authpb.LogoutResponse, error) {
	return &authpb.LogoutResponse{Message: "logged out"}, nil
}

func (h *AuthHandler) CheckPhoneExists(
	ctx context.Context,
	req *authpb.CheckPhoneExistsRequest,
) (*authpb.CheckPhoneExistsResponse, error) {
	exists, err := h.authService.CheckPhoneExists(ctx, req.GetPhone())
	if err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.CheckPhoneExistsResponse{
		Exists: exists,
	}, nil
}

func (h *AuthHandler) StartPasswordReset(ctx context.Context, req *authpb.StartPasswordResetRequest) (*authpb.StartPasswordResetResponse, error) {
	if req.GetPhone() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone is required")
	}

	if err := h.authService.StartPasswordReset(ctx, req.GetPhone()); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.StartPasswordResetResponse{
		Message: "password reset code sent",
	}, nil
}

func (h *AuthHandler) ConfirmPasswordReset(
	ctx context.Context,
	req *authpb.ConfirmPasswordResetRequest,
) (*authpb.ConfirmPasswordResetResponse, error) {
	if req.GetPhone() == "" || req.GetCode() == "" || req.GetNewPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "phone, code and new_password are required")
	}

	if err := h.authService.ConfirmPasswordReset(
		ctx,
		req.GetPhone(),
		req.GetCode(),
		req.GetNewPassword(),
	); err != nil {
		return nil, apperror.ToGRPC(err)
	}

	return &authpb.ConfirmPasswordResetResponse{
		Message: "password updated successfully",
	}, nil
}
