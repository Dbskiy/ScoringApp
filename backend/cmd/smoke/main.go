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

type borrowerCase struct {
	Label      string
	Phone      string
	Password   string
	LastName   string
	FirstName  string
	MiddleName string

	CreateReq *apppb.CreateApplicationRequest
}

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

	cases := []borrowerCase{
		{
			Label:      "GOOD borrower",
			Phone:      "+7 (999) 123-99-91",
			Password:   "TestPassword123!",
			LastName:   "Иванов",
			FirstName:  "Иван",
			MiddleName: "Иванович",
			CreateReq: &apppb.CreateApplicationRequest{
				CreditAmount:    300000,
				CreditTermYears: 3,
				Purpose:         "Покупка техники",
				FullName:        "Иванов Иван Иванович",
				Phone:           "+7 (999) 123-99-91",
				Consent:         true,

				Passport:       "11 11 111111",
				BirthDate:      "01.01.1990",
				BirthPlace:     "Москва",
				DepartmentCode: "770-001",
				IssueDate:      "01.01.2010",
				IssuedBy:       "ОВД Москва",
				PostalCode:     "101000",
				Region:         "Москва",
				Street:         "Тверская",
				House:          "1",
				Building:       "",
				Apartment:      "10",

				EmploymentType:   "official",
				Organization:     "ООО Ромашка",
				Position:         "Разработчик",
				ExperienceYears:  5,
				ExperienceMonths: 0,
				ExperienceDays:   0,
				WorkAddress:      "Москва",

				MonthlyIncome: 180000,
				FamilyStatus:  "married",
				Snils:         "111-111-111 11",
				Education:     "higher",
			},
		},
		{
			Label:      "MEDIUM borrower",
			Phone:      "+7 (999) 123-99-92",
			Password:   "TestPassword123!",
			LastName:   "Петров",
			FirstName:  "Петр",
			MiddleName: "Петрович",
			CreateReq: &apppb.CreateApplicationRequest{
				// Адаптация первого JSON-профиля под твой smoke:
				// доход нормальный, занятость официальная, но кредитная нагрузка заметная.
				CreditAmount:    480000,
				CreditTermYears: 3,
				Purpose:         "Покупка бытовой техники",
				FullName:        "Петров Петр Петрович",
				Phone:           "+7 (999) 123-99-92",
				Consent:         true,

				Passport:       "22 22 222222",
				BirthDate:      "15.07.1992", // ~33 года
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

				EmploymentType:   "official", // из Working
				Organization:     "ООО Вектор",
				Position:         "Менеджер",
				ExperienceYears:  3, // ~1200 дней
				ExperienceMonths: 3,
				ExperienceDays:   0,
				WorkAddress:      "Самара",

				MonthlyIncome: 100000,
				FamilyStatus:  "married", // из Married
				Snils:         "222-222-222 22",
				Education:     "professional", // ближе всего к Secondary / secondary special
			},
		},
		{
			Label:      "BAD borrower",
			Phone:      "+7 (999) 123-99-93",
			Password:   "TestPassword123!",
			LastName:   "Сидоров",
			FirstName:  "Сидор",
			MiddleName: "Сидорович",
			CreateReq: &apppb.CreateApplicationRequest{
				// Адаптация второго JSON-профиля под твой smoke:
				// низкий доход, безработный, большой кредит, слабое образование.
				CreditAmount:    700000,
				CreditTermYears: 2,
				Purpose:         "Потребительские нужды",
				FullName:        "Сидоров Сидор Сидорович",
				Phone:           "+7 (999) 123-99-93",
				Consent:         true,

				Passport:       "33 33 333333",
				BirthDate:      "10.11.2003", // ~22 года
				BirthPlace:     "Тула",
				DepartmentCode: "710-003",
				IssueDate:      "10.12.2021",
				IssuedBy:       "ОВД Тула",
				PostalCode:     "300000",
				Region:         "Тульская область",
				Street:         "Советская",
				House:          "8",
				Building:       "",
				Apartment:      "5",

				EmploymentType:   "unemployed", // из Unemployed
				Organization:     "Безработный",
				Position:         "Без должности",
				ExperienceYears:  0,
				ExperienceMonths: 0,
				ExperienceDays:   0,
				WorkAddress:      "-",

				MonthlyIncome: 45000,
				FamilyStatus:  "single", // из Single / not married
				Snils:         "333-333-333 33",
				Education:     "basic", // ближе всего к Lower secondary
			},
		},
	}

	for i, c := range cases {
		fmt.Printf("\n================ CASE %d: %s ================\n", i+1, c.Label)

		registerAndLoginResp := runAuthFlow(authClient, c)

		createApplication(appClient, registerAndLoginResp.GetAccessToken(), c)
	}

	fmt.Println("\nSmoke flow finished successfully.")
}

func runAuthFlow(authClient authpb.AuthServiceClient, c borrowerCase) *authpb.LoginWithPasswordResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("1. StartRegister")
	_, err := authClient.StartRegister(ctx, &authpb.StartRegisterRequest{
		Phone: c.Phone,
	})
	if err != nil {
		log.Fatalf("[%s] StartRegister failed: %v", c.Label, err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var code string
	fmt.Println("2. VerifyRegisterCode")
	fmt.Printf("Enter register verification code for %s: ", c.Phone)
	_, err = fmt.Scanln(&code)
	if err != nil {
		log.Fatal(err)
	}
	_, err = authClient.VerifyRegisterCode(ctx, &authpb.VerifyRegisterCodeRequest{
		Phone: c.Phone,
		Code:  code,
	})
	if err != nil {
		log.Fatalf("[%s] VerifyRegisterCode failed: %v", c.Label, err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("3. CompleteRegister")
	_, err = authClient.CompleteRegister(ctx, &authpb.CompleteRegisterRequest{
		Phone:      c.Phone,
		Password:   c.Password,
		LastName:   c.LastName,
		FirstName:  c.FirstName,
		MiddleName: c.MiddleName,
	})
	if err != nil {
		log.Printf("[%s] CompleteRegister returned error (maybe user already exists): %v", c.Label, err)
	} else {
		fmt.Println("   OK")
	}

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("4. StartLogin")
	_, err = authClient.StartLogin(ctx, &authpb.StartLoginRequest{
		Phone: c.Phone,
	})
	if err != nil {
		log.Fatalf("[%s] StartLogin failed: %v", c.Label, err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("5. VerifyLoginCode")
	fmt.Printf("Enter login verification code for %s: ", c.Phone)
	_, err = fmt.Scanln(&code)
	if err != nil {
		log.Fatal(err)
	}
	_, err = authClient.VerifyLoginCode(ctx, &authpb.VerifyLoginCodeRequest{
		Phone: c.Phone,
		Code:  code,
	})
	if err != nil {
		log.Fatalf("[%s] VerifyLoginCode failed: %v", c.Label, err)
	}
	fmt.Println("   OK")

	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("6. LoginWithPassword")
	loginResp, err := authClient.LoginWithPassword(ctx, &authpb.LoginWithPasswordRequest{
		Phone:    c.Phone,
		Password: c.Password,
	})
	if err != nil {
		log.Fatalf("[%s] LoginWithPassword failed: %v", c.Label, err)
	}
	fmt.Println("   OK")

	if loginResp.GetAccessToken() == "" {
		log.Fatalf("[%s] empty access token", c.Label)
	}

	return loginResp
}

func createApplication(
	appClient apppb.ApplicationServiceClient,
	accessToken string,
	c borrowerCase,
) {
	fmt.Println("7. CreateApplication")

	appCtx, appCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer appCancel()

	md := metadata.New(map[string]string{
		"authorization": "Bearer " + accessToken,
	})
	appCtx = metadata.NewOutgoingContext(appCtx, md)

	createResp, err := appClient.CreateApplication(appCtx, c.CreateReq)
	if err != nil {
		log.Fatalf("[%s] CreateApplication failed: %v", c.Label, err)
	}

	fmt.Println("   OK")
	fmt.Printf("[%s] Application ID: %s\n", c.Label, createResp.GetApplicationId())
	fmt.Printf("[%s] Application Number: %s\n", c.Label, createResp.GetApplicationNumber())
	fmt.Printf("[%s] Status: %s\n", c.Label, createResp.GetStatus())
}
