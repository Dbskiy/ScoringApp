package server

import (
	"context"
	"fmt"
	"strings"

	"ScoringApp/internal/authctx"
	"ScoringApp/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AuthInterceptor struct {
	tokenService *service.TokenService
}

func NewAuthInterceptor(tokenService *service.TokenService) *AuthInterceptor {
	return &AuthInterceptor{
		tokenService: tokenService,
	}
}

func (i *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if isPublicMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		tokenString, err := extractBearerToken(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		claims, err := i.tokenService.ParseToken(tokenString)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid access token")
		}

		if claims.Type != "access" {
			return nil, status.Error(codes.Unauthenticated, "token is not an access token")
		}

		ctx = authctx.SetAuthContext(ctx, claims.UserID, claims.Phone, claims.Role)

		return handler(ctx, req)
	}
}

func extractBearerToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", fmt.Errorf("metadata is missing")
	}

	values := md.Get("authorization")
	if len(values) == 0 {
		return "", fmt.Errorf("authorization header is missing")
	}

	authHeader := values[0]
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid authorization header format")
	}

	if !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("authorization header must use Bearer scheme")
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", fmt.Errorf("bearer token is empty")
	}

	return token, nil
}

func isPublicMethod(fullMethod string) bool {
	publicMethods := map[string]struct{}{
		"/credit.auth.v1.AuthService/StartRegister":        {},
		"/credit.auth.v1.AuthService/VerifyRegisterCode":   {},
		"/credit.auth.v1.AuthService/CheckPhoneExists":     {},
		"/credit.auth.v1.AuthService/CompleteRegister":     {},
		"/credit.auth.v1.AuthService/StartLogin":           {},
		"/credit.auth.v1.AuthService/VerifyLoginCode":      {},
		"/credit.auth.v1.AuthService/LoginWithPassword":    {},
		"/credit.auth.v1.AuthService/RefreshToken":         {},
		"/credit.auth.v1.AuthService/StartPasswordReset":   {},
		"/credit.auth.v1.AuthService/ConfirmPasswordReset": {},
	}

	_, ok := publicMethods[fullMethod]
	return ok
}
