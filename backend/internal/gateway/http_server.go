package gateway

import (
	"net/http"

	adminpb "ScoringApp/gen/genproto/admin"
	apppb "ScoringApp/gen/genproto/application"
	authpb "ScoringApp/gen/genproto/auth"
	operatorpb "ScoringApp/gen/genproto/operator"
)

type Server struct {
	authClient     authpb.AuthServiceClient
	appClient      apppb.ApplicationServiceClient
	operatorClient operatorpb.OperatorServiceClient
	adminClient    adminpb.AdminServiceClient
	mux            *http.ServeMux
}

func NewServer(
	authClient authpb.AuthServiceClient,
	appClient apppb.ApplicationServiceClient,
	operatorClient operatorpb.OperatorServiceClient,
	adminClient adminpb.AdminServiceClient,
) *Server {
	s := &Server{
		authClient:     authClient,
		appClient:      appClient,
		operatorClient: operatorClient,
		adminClient:    adminClient,
		mux:            http.NewServeMux(),
	}

	s.registerRoutes()

	return s
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	s.mux.HandleFunc("/api/auth/register/start", s.handleStartRegister)
	s.mux.HandleFunc("/api/auth/register/verify", s.handleVerifyRegisterCode)
	s.mux.HandleFunc("/api/auth/register/complete", s.handleCompleteRegister)
	s.mux.HandleFunc("/api/auth/check-phone", s.handleCheckPhone)

	s.mux.HandleFunc("/api/auth/login/start", s.handleStartLogin)
	s.mux.HandleFunc("/api/auth/login/verify", s.handleVerifyLoginCode)
	s.mux.HandleFunc("/api/auth/login/password", s.handleLoginWithPassword)
	s.mux.HandleFunc("/api/auth/refresh", s.handleRefreshToken)

	s.mux.HandleFunc("/api/client/applications", s.handleApplications)
	s.mux.HandleFunc("/api/client/applications/", s.handleApplicationByID)

	s.mux.HandleFunc("/api/operator/applications", s.handleOperatorApplications)
	s.mux.HandleFunc("/api/operator/applications/", s.handleOperatorApplicationAction)
	s.mux.HandleFunc("/api/operator/reports", s.handleOperatorReports)
	s.mux.HandleFunc("/api/operator/reports/", s.handleOperatorReportByID)

	s.mux.HandleFunc("/api/admin/users", s.handleAdminUsers)
	s.mux.HandleFunc("/api/admin/users/update", s.handleAdminUpdateUser)
	s.mux.HandleFunc("/api/admin/users/delete", s.handleAdminDeleteUser)

	s.mux.HandleFunc("/api/admin/deleted-users", s.handleAdminDeletedUsers)
	s.mux.HandleFunc("/api/admin/deleted-users/restore", s.handleAdminRestoreDeletedUser)
	s.mux.HandleFunc("/api/admin/deleted-users/delete-permanently", s.handleAdminDeleteUserPermanently)

	s.mux.HandleFunc("/api/admin/audit-log", s.handleAdminAuditLog)

	s.mux.HandleFunc("/api/auth/password-reset/start", s.handleStartPasswordReset)
	s.mux.HandleFunc("/api/auth/password-reset/confirm", s.handleConfirmPasswordReset)
}

func (s *Server) Handler() http.Handler {
	return withCORS(s.mux)
}
