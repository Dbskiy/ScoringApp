package main

import (
	"log"
	"net/http"
	"os"

	adminpb "ScoringApp/gen/genproto/admin"
	apppb "ScoringApp/gen/genproto/application"
	authpb "ScoringApp/gen/genproto/auth"
	operatorpb "ScoringApp/gen/genproto/operator"
	"ScoringApp/internal/gateway"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	backendAddr := os.Getenv("BACKEND_ADDR")
	if backendAddr == "" {
		backendAddr = "localhost:50051"
	}

	httpAddr := os.Getenv("GATEWAY_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	conn, err := grpc.Dial(
		backendAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect backend: %v", err)
	}
	defer conn.Close()

	authClient := authpb.NewAuthServiceClient(conn)
	appClient := apppb.NewApplicationServiceClient(conn)
	operatorClient := operatorpb.NewOperatorServiceClient(conn)
	adminClient := adminpb.NewAdminServiceClient(conn)

	server := gateway.NewServer(authClient, appClient, operatorClient, adminClient)

	log.Printf("HTTP gateway started on %s", httpAddr)

	if err := http.ListenAndServe(httpAddr, server.Handler()); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
