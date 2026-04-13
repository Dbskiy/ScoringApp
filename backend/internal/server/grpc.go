package server

import (
	"fmt"
	"net"

	"ScoringApp/config"
	adminpb "ScoringApp/gen/genproto/admin"
	applicationpb "ScoringApp/gen/genproto/application"
	authpb "ScoringApp/gen/genproto/auth"
	operatorpb "ScoringApp/gen/genproto/operator"
	transportgrpc "ScoringApp/internal/transport/grpc"

	"google.golang.org/grpc"
)

type Handlers struct {
	AuthHandler        *transportgrpc.AuthHandler
	ApplicationHandler *transportgrpc.ApplicationHandler
	OperatorHandler    *transportgrpc.OperatorHandler
	AdminHandler       *transportgrpc.AdminHandler
}

type Dependencies struct {
	AuthInterceptor *AuthInterceptor
}

type GRPCServer struct {
	cfg      *config.Config
	server   *grpc.Server
	handlers Handlers
	deps     Dependencies
}

func NewGRPCServer(cfg *config.Config, handlers Handlers, deps Dependencies) (*GRPCServer, error) {
	var serverOptions []grpc.ServerOption

	if deps.AuthInterceptor != nil {
		serverOptions = append(serverOptions, grpc.UnaryInterceptor(deps.AuthInterceptor.Unary()))
	}

	s := grpc.NewServer(serverOptions...)

	if handlers.AuthHandler != nil {
		authpb.RegisterAuthServiceServer(s, handlers.AuthHandler)
	}
	if handlers.ApplicationHandler != nil {
		applicationpb.RegisterApplicationServiceServer(s, handlers.ApplicationHandler)
	}
	if handlers.OperatorHandler != nil {
		operatorpb.RegisterOperatorServiceServer(s, handlers.OperatorHandler)
	}
	if handlers.AdminHandler != nil {
		adminpb.RegisterAdminServiceServer(s, handlers.AdminHandler)
	}

	return &GRPCServer{
		cfg:      cfg,
		server:   s,
		handlers: handlers,
		deps:     deps,
	}, nil
}

func (g *GRPCServer) Run() error {
	addr := fmt.Sprintf("%s:%d", g.cfg.GRPC.Host, g.cfg.GRPC.Port)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	return g.server.Serve(lis)
}

func (g *GRPCServer) Stop() {
	if g.server != nil {
		g.server.GracefulStop()
	}
}
