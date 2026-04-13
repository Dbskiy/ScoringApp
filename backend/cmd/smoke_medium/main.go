package main

import (
	"context"
	"fmt"
	"log"
	"time"

	apppb "ScoringApp/gen/genproto/application"
	authpb "ScoringApp/gen/genproto/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const backendAddr = "localhost:50051"

func main() {
	conn, err := grpc.Dial(
		backendAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("dial backend: %v", err)
	}
	defer conn.Close()

	authClient := authpb.NewAuthServiceClient(conn)
	appClient := apppb.NewApplicationServiceClient(conn)

	phone := "+7 (921) 123-12-12"
	password := "TestPassword123!"

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("1. StartRegister")
	_, err = authClient.StartRegister(ctx, &authpb.StartRegisterRequest{
		Phone: phone,
	})
	if err != nil {
		log.Fatalf("StartRegister failed: %v", err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var code string
	fmt.Println("2. VerifyRegisterCode")
	fmt.Print("Enter register verification code: ")
	_, err = fmt.Scanln(&code)
	if err != nil {
		log.Fatal(err)
	}
	_, err = authClient.VerifyRegisterCode(ctx, &authpb.VerifyRegisterCodeRequest{
		Phone: phone,
		Code:  code,
	})
	if err != nil {
		log.Fatalf("VerifyRegisterCode failed: %v", err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("3. CompleteRegister")
	_, err = authClient.CompleteRegister(ctx, &authpb.CompleteRegisterRequest{
		Phone:      phone,
		Password:   password,
		LastName:   "Дмитриев",
		FirstName:  "Димон",
		MiddleName: "Димонович",
	})
	if err != nil {
		log.Printf("CompleteRegister returned error (maybe user already exists): %v", err)
	} else {
		fmt.Println("   OK")
	}

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("4. StartLogin")
	_, err = authClient.StartLogin(ctx, &authpb.StartLoginRequest{
		Phone: phone,
	})
	if err != nil {
		log.Fatalf("StartLogin failed: %v", err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("5. VerifyLoginCode")
	fmt.Print("Enter login verification code: ")
	_, err = fmt.Scanln(&code)
	if err != nil {
		log.Fatal(err)
	}
	_, err = authClient.VerifyLoginCode(ctx, &authpb.VerifyLoginCodeRequest{
		Phone: phone,
		Code:  code,
	})
	if err != nil {
		log.Fatalf("VerifyLoginCode failed: %v", err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("6. LoginWithPassword")
	loginResp, err := authClient.LoginWithPassword(ctx, &authpb.LoginWithPasswordRequest{
		Phone:    phone,
		Password: password,
	})
	if err != nil {
		log.Fatalf("LoginWithPassword failed: %v", err)
	}
	fmt.Println("   OK")

	accessToken := loginResp.GetAccessToken()
	if accessToken == "" {
		log.Fatal("empty access token")
	}

	fmt.Println("7. CreateApplication")

	appCtx, appCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer appCancel()

	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	appCtx = metadata.NewOutgoingContext(appCtx, md)

	createResp, err := appClient.CreateApplication(appCtx, &apppb.CreateApplicationRequest{
		CreditAmount:    480000,
		CreditTermYears: 3,
		Purpose:         "Покупка бытовой техники",
		FullName:        "Петров Петр Петрович",
		Phone:           phone,
		Consent:         true,

		Passport:       "22 22 222222",
		BirthDate:      "15.07.1992",
		BirthPlace:     "Самара",
		DepartmentCode: "631-002",
		IssueDate:      "20.08.2012",
		IssuedBy:       "ОВД Самара",
		PostalCode:     "443000",
		Region:         "Самарская область",
		Street:         "Ленинская",
		House:          "15",
		Building:       "",
		Apartment:      "24",

		EmploymentType:   "official",
		Organization:     "ООО Вектор",
		Position:         "Менеджер",
		ExperienceYears:  3,
		ExperienceMonths: 3,
		ExperienceDays:   0,
		WorkAddress:      "Самара",

		MonthlyIncome: 100000,
		FamilyStatus:  "married",
		Snils:         "222-222-222 22",
		Education:     "professional",
	})
	if err != nil {
		log.Fatalf("CreateApplication failed: %v", err)
	}

	fmt.Println("   OK")
	fmt.Printf("Application ID: %s\n", createResp.GetApplicationId())
	fmt.Printf("Application Number: %s\n", createResp.GetApplicationNumber())
	fmt.Printf("Status: %s\n", createResp.GetStatus())

	fmt.Println("Smoke medium flow finished successfully.")
}
