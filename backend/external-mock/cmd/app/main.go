package main

import (
	"log"

	"ScoringApp/external-mock/internal/server"
	"ScoringApp/external-mock/internal/service"
)

func main() {
	mvdService := service.NewMVDService()
	fsspService := service.NewFSSPService()
	bankruptcyService := service.NewBankruptcyService()
	fnsService := service.NewFNSEmployerService()
	bkiService := service.NewBKIService()

	grpcServer, err := server.NewGRPCServer(
		":9091",
		mvdService,
		fsspService,
		bankruptcyService,
		fnsService,
		bkiService,
	)
	if err != nil {
		log.Fatalf("create external mock grpc server: %v", err)
	}

	log.Println("external mock grpc server started on :9091")

	if err := grpcServer.Run(); err != nil {
		log.Fatalf("run external mock grpc server: %v", err)
	}
}
