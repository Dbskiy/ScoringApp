package main

import (
	"context"
	"fmt"
	"log"
	"time"

	adminpb "ScoringApp/gen/genproto/admin"
	apppb "ScoringApp/gen/genproto/application"
	authpb "ScoringApp/gen/genproto/auth"
	operatorpb "ScoringApp/gen/genproto/operator"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const (
	backendAddr = "localhost:50051"
	postgresDSN = "postgres://postgres:postgres@localhost:5432/credit_db?sslmode=disable"
)

type SmokeUser struct {
	Phone      string
	Password   string
	LastName   string
	FirstName  string
	MiddleName string
	Role       string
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

	dbPool, err := pgxpool.New(context.Background(), postgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer dbPool.Close()

	authClient := authpb.NewAuthServiceClient(conn)
	appClient := apppb.NewApplicationServiceClient(conn)
	operatorClient := operatorpb.NewOperatorServiceClient(conn)
	adminClient := adminpb.NewAdminServiceClient(conn)

	clientUser := SmokeUser{
		Phone:      "+7 (999) 123-10-01",
		Password:   "TestPassword123!",
		LastName:   "Иванов",
		FirstName:  "Иван",
		MiddleName: "Иванович",
		Role:       "client",
	}

	operatorUser := SmokeUser{
		Phone:      "+7 (999) 123-10-02",
		Password:   "TestPassword123!",
		LastName:   "Петров",
		FirstName:  "Петр",
		MiddleName: "Петрович",
		Role:       "operator",
	}

	adminUser := SmokeUser{
		Phone:      "+7 (999) 123-10-03",
		Password:   "TestPassword123!",
		LastName:   "Сидоров",
		FirstName:  "Сидор",
		MiddleName: "Сидорович",
		Role:       "admin",
	}

	dummyUser := SmokeUser{
		Phone:      "+7 (999) 123-10-04",
		Password:   "TestPassword123!",
		LastName:   "Тестов",
		FirstName:  "Тест",
		MiddleName: "Тестович",
		Role:       "client",
	}

	fmt.Println("=== REGISTER USERS ===")
	registerUser(authClient, clientUser)
	registerUser(authClient, operatorUser)
	registerUser(authClient, adminUser)
	registerUser(authClient, dummyUser)

	fmt.Println("=== PROMOTE ROLES IN DB ===")
	mustUpdateUserRole(dbPool, operatorUser.Phone, "operator")
	mustUpdateUserRole(dbPool, adminUser.Phone, "admin")

	fmt.Println("=== LOGIN USERS ===")
	clientAccessToken := loginUser(authClient, clientUser)
	operatorAccessToken := loginUser(authClient, operatorUser)
	adminAccessToken := loginUser(authClient, adminUser)

	fmt.Println("=== CLIENT FLOW ===")
	applicationID := createApplication(appClient, clientAccessToken, clientUser.Phone)
	listMyApplications(appClient, clientAccessToken)
	getMyApplicationByID(appClient, clientAccessToken, applicationID)

	fmt.Println("=== OPERATOR FLOW ===")
	listPendingApplications(operatorClient, operatorAccessToken)
	getApplicationForOperator(operatorClient, operatorAccessToken, applicationID)
	submitManualVerification(operatorClient, operatorAccessToken, applicationID, "correct", "Данные проверены")
	submitApplicationDecision(operatorClient, operatorAccessToken, applicationID, "approved", "Одобрено после проверки")
	listReports(operatorClient, operatorAccessToken)
	getReportByApplicationID(operatorClient, operatorAccessToken, applicationID)

	fmt.Println("=== ADMIN FLOW ===")
	listUsers(adminClient, adminAccessToken)
	updateDummyUser(adminClient, adminAccessToken, dbPool, dummyUser.Phone)
	deleteDummyUser(adminClient, adminAccessToken, dbPool, dummyUser.Phone)
	listDeletedUsers(adminClient, adminAccessToken)
	restoreDummyUser(adminClient, adminAccessToken, dbPool, dummyUser.Phone)
	deleteDummyUser(adminClient, adminAccessToken, dbPool, dummyUser.Phone)
	deleteDummyUserPermanently(adminClient, adminAccessToken, dbPool, dummyUser.Phone)
	listAuditLogs(adminClient, adminAccessToken)

	fmt.Println("=== SMOKE FULL FINISHED SUCCESSFULLY ===")
}

func registerUser(authClient authpb.AuthServiceClient, user SmokeUser) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	fmt.Printf("StartRegister: %s\n", user.Phone)
	_, err := authClient.StartRegister(ctx, &authpb.StartRegisterRequest{
		Phone: user.Phone,
	})
	if err != nil {
		log.Fatalf("StartRegister(%s): %v", user.Phone, err)
	}

	code := promptCode(fmt.Sprintf("Enter register OTP for %s", user.Phone))

	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	_, err = authClient.VerifyRegisterCode(ctx, &authpb.VerifyRegisterCodeRequest{
		Phone: user.Phone,
		Code:  code,
	})
	if err != nil {
		log.Fatalf("VerifyRegisterCode(%s): %v", user.Phone, err)
	}

	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	_, err = authClient.CompleteRegister(ctx, &authpb.CompleteRegisterRequest{
		Phone:      user.Phone,
		Password:   user.Password,
		LastName:   user.LastName,
		FirstName:  user.FirstName,
		MiddleName: user.MiddleName,
	})
	if err != nil {
		log.Printf("CompleteRegister(%s) returned error (maybe already exists): %v", user.Phone, err)
	} else {
		fmt.Printf("CompleteRegister OK: %s\n", user.Phone)
	}
}

func loginUser(authClient authpb.AuthServiceClient, user SmokeUser) string {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	fmt.Printf("StartLogin: %s\n", user.Phone)
	_, err := authClient.StartLogin(ctx, &authpb.StartLoginRequest{
		Phone: user.Phone,
	})
	if err != nil {
		log.Fatalf("StartLogin(%s): %v", user.Phone, err)
	}

	code := promptCode(fmt.Sprintf("Enter login OTP for %s", user.Phone))

	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	_, err = authClient.VerifyLoginCode(ctx, &authpb.VerifyLoginCodeRequest{
		Phone: user.Phone,
		Code:  code,
	})
	if err != nil {
		log.Fatalf("VerifyLoginCode(%s): %v", user.Phone, err)
	}

	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	resp, err := authClient.LoginWithPassword(ctx, &authpb.LoginWithPasswordRequest{
		Phone:    user.Phone,
		Password: user.Password,
	})
	if err != nil {
		log.Fatalf("LoginWithPassword(%s): %v", user.Phone, err)
	}

	fmt.Printf("LoginWithPassword OK: %s (role=%s)\n", user.Phone, resp.GetRole())

	if resp.GetAccessToken() == "" {
		log.Fatalf("empty access token for %s", user.Phone)
	}

	return resp.GetAccessToken()
}

func createApplication(appClient apppb.ApplicationServiceClient, accessToken string, phone string) string {
	ctx, cancel := authorizedCtx(accessToken, 25*time.Second)
	defer cancel()

	resp, err := appClient.CreateApplication(ctx, &apppb.CreateApplicationRequest{
		CreditAmount:    300000,
		CreditTermYears: 3,
		Purpose:         "Покупка техники",
		FullName:        "Иванов Иван Иванович",
		Phone:           phone,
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
	})
	if err != nil {
		log.Fatalf("CreateApplication: %v", err)
	}

	fmt.Printf("CreateApplication OK: id=%s, number=%s, status=%s\n",
		resp.GetApplicationId(),
		resp.GetApplicationNumber(),
		resp.GetStatus(),
	)

	return resp.GetApplicationId()
}

func listMyApplications(appClient apppb.ApplicationServiceClient, accessToken string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := appClient.ListMyApplications(ctx, &apppb.ListMyApplicationsRequest{})
	if err != nil {
		log.Fatalf("ListMyApplications: %v", err)
	}

	fmt.Printf("ListMyApplications OK: count=%d\n", len(resp.GetApplications()))
}

func getMyApplicationByID(appClient apppb.ApplicationServiceClient, accessToken string, applicationID string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := appClient.GetMyApplicationById(ctx, &apppb.GetMyApplicationByIdRequest{
		ApplicationId: applicationID,
	})
	if err != nil {
		log.Fatalf("GetMyApplicationById: %v", err)
	}

	fmt.Printf("GetMyApplicationById OK: status=%s, score=%d\n",
		resp.GetApplication().GetStatus(),
		resp.GetApplication().GetScore(),
	)
}

func listPendingApplications(client operatorpb.OperatorServiceClient, accessToken string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.ListPendingApplications(ctx, &operatorpb.ListPendingApplicationsRequest{})
	if err != nil {
		log.Fatalf("ListPendingApplications: %v", err)
	}

	fmt.Printf("ListPendingApplications OK: count=%d\n", len(resp.GetApplications()))
}

func getApplicationForOperator(client operatorpb.OperatorServiceClient, accessToken string, applicationID string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.GetApplicationForOperator(ctx, &operatorpb.GetApplicationForOperatorRequest{
		ApplicationId: applicationID,
	})
	if err != nil {
		log.Fatalf("GetApplicationForOperator: %v", err)
	}

	fmt.Printf("GetApplicationForOperator OK: applicant=%s, score=%d\n",
		resp.GetApplication().GetFullName(),
		resp.GetApplication().GetScore(),
	)
}

func submitManualVerification(client operatorpb.OperatorServiceClient, accessToken string, applicationID string, result string, comment string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.SubmitManualVerification(ctx, &operatorpb.SubmitManualVerificationRequest{
		ApplicationId: applicationID,
		Result:        result,
		Comment:       comment,
	})
	if err != nil {
		log.Fatalf("SubmitManualVerification: %v", err)
	}

	fmt.Printf("SubmitManualVerification OK: %s\n", resp.GetMessage())
}

func submitApplicationDecision(client operatorpb.OperatorServiceClient, accessToken string, applicationID string, decision string, comment string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.SubmitApplicationDecision(ctx, &operatorpb.SubmitApplicationDecisionRequest{
		ApplicationId: applicationID,
		Decision:      decision,
		Comment:       comment,
	})
	if err != nil {
		log.Fatalf("SubmitApplicationDecision: %v", err)
	}

	fmt.Printf("SubmitApplicationDecision OK: message=%s, status=%s\n",
		resp.GetMessage(),
		resp.GetStatus(),
	)
}

func listReports(client operatorpb.OperatorServiceClient, accessToken string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.ListReports(ctx, &operatorpb.ListReportsRequest{})
	if err != nil {
		log.Fatalf("ListReports: %v", err)
	}

	fmt.Printf("ListReports OK: count=%d\n", len(resp.GetReports()))
}

func getReportByApplicationID(client operatorpb.OperatorServiceClient, accessToken string, applicationID string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.GetReportByApplicationId(ctx, &operatorpb.GetReportByApplicationIdRequest{
		ApplicationId: applicationID,
	})
	if err != nil {
		log.Fatalf("GetReportByApplicationId: %v", err)
	}

	fmt.Printf("GetReportByApplicationId OK: decision=%s, score=%d\n",
		resp.GetReport().GetDecision(),
		resp.GetReport().GetScore(),
	)
}

func listUsers(client adminpb.AdminServiceClient, accessToken string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.ListUsers(ctx, &adminpb.ListUsersRequest{})
	if err != nil {
		log.Fatalf("ListUsers: %v", err)
	}

	fmt.Printf("ListUsers OK: count=%d\n", len(resp.GetUsers()))
}

func updateDummyUser(client adminpb.AdminServiceClient, accessToken string, db *pgxpool.Pool, phone string) {
	userID := mustGetUserIDByPhone(db, phone)

	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.UpdateUser(ctx, &adminpb.UpdateUserRequest{
		UserId:     userID.String(),
		LastName:   "Обновлённый",
		FirstName:  "Тест",
		MiddleName: "Тестович",
		Phone:      phone,
		Role:       "client",
	})
	if err != nil {
		log.Fatalf("UpdateUser: %v", err)
	}

	fmt.Printf("UpdateUser OK: %s\n", resp.GetMessage())
}

func deleteDummyUser(client adminpb.AdminServiceClient, accessToken string, db *pgxpool.Pool, phone string) {
	userID := mustGetUserIDByPhone(db, phone)

	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.DeleteUser(ctx, &adminpb.DeleteUserRequest{
		UserId: userID.String(),
	})
	if err != nil {
		log.Fatalf("DeleteUser: %v", err)
	}

	fmt.Printf("DeleteUser OK: %s\n", resp.GetMessage())
}

func listDeletedUsers(client adminpb.AdminServiceClient, accessToken string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.ListDeletedUsers(ctx, &adminpb.ListDeletedUsersRequest{})
	if err != nil {
		log.Fatalf("ListDeletedUsers: %v", err)
	}

	fmt.Printf("ListDeletedUsers OK: count=%d\n", len(resp.GetUsers()))
}

func restoreDummyUser(client adminpb.AdminServiceClient, accessToken string, db *pgxpool.Pool, phone string) {
	userID := mustGetUserIDByPhone(db, phone)

	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.RestoreDeletedUser(ctx, &adminpb.RestoreDeletedUserRequest{
		UserId: userID.String(),
	})
	if err != nil {
		log.Fatalf("RestoreDeletedUser: %v", err)
	}

	fmt.Printf("RestoreDeletedUser OK: %s\n", resp.GetMessage())
}

func deleteDummyUserPermanently(client adminpb.AdminServiceClient, accessToken string, db *pgxpool.Pool, phone string) {
	userID := mustGetUserIDByPhone(db, phone)

	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.DeleteUserPermanently(ctx, &adminpb.DeleteUserPermanentlyRequest{
		UserId: userID.String(),
	})
	if err != nil {
		log.Fatalf("DeleteUserPermanently: %v", err)
	}

	fmt.Printf("DeleteUserPermanently OK: %s\n", resp.GetMessage())
}

func listAuditLogs(client adminpb.AdminServiceClient, accessToken string) {
	ctx, cancel := authorizedCtx(accessToken, 20*time.Second)
	defer cancel()

	resp, err := client.ListAuditLogs(ctx, &adminpb.ListAuditLogsRequest{})
	if err != nil {
		log.Fatalf("ListAuditLogs: %v", err)
	}

	fmt.Printf("ListAuditLogs OK: count=%d\n", len(resp.GetLogs()))
}

func mustUpdateUserRole(db *pgxpool.Pool, phone string, role string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := db.Exec(ctx, `UPDATE users SET role = $2, updated_at = NOW() WHERE phone = $1`, phone, role)
	if err != nil {
		log.Fatalf("update role for %s to %s: %v", phone, role, err)
	}

	fmt.Printf("Role updated in DB: %s -> %s\n", phone, role)
}

func mustGetUserIDByPhone(db *pgxpool.Pool, phone string) uuid.UUID {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var id uuid.UUID
	err := db.QueryRow(ctx, `SELECT id FROM users WHERE phone = $1 LIMIT 1`, phone).Scan(&id)
	if err != nil {
		log.Fatalf("get user id by phone %s: %v", phone, err)
	}

	return id
}

func authorizedCtx(token string, timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	md := metadata.New(map[string]string{
		"authorization": "Bearer " + token,
	})
	return metadata.NewOutgoingContext(ctx, md), cancel
}

func promptCode(label string) string {
	var code string
	fmt.Printf("%s: ", label)
	_, err := fmt.Scanln(&code)
	if err != nil {
		log.Fatalf("read code: %v", err)
	}
	return code
}
