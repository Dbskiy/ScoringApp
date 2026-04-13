package types

type UserRole string

const (
	RoleClient   UserRole = "client"
	RoleOperator UserRole = "operator"
	RoleAdmin    UserRole = "admin"
)

type OTPPurpose string

const (
	OTPPurposeRegister      OTPPurpose = "register"
	OTPPurposeLogin         OTPPurpose = "login"
	OTPPurposePasswordReset OTPPurpose = "password_reset"
)

type ApplicationStatus string

const (
	ApplicationStatusUnderReview  ApplicationStatus = "under_review"
	ApplicationStatusManualReview ApplicationStatus = "manual_review"
	ApplicationStatusApproved     ApplicationStatus = "approved"
	ApplicationStatusRejected     ApplicationStatus = "rejected"
)

type EmploymentType string

const (
	EmploymentTypeOfficial     EmploymentType = "official"
	EmploymentTypeSelfEmployed EmploymentType = "self-employed"
	EmploymentTypeUnofficial   EmploymentType = "unofficial"
	EmploymentTypeUnemployed   EmploymentType = "unemployed"
)

type FamilyStatus string

const (
	FamilyStatusMarried FamilyStatus = "married"
	FamilyStatusSingle  FamilyStatus = "single"
)

type EducationLevel string

const (
	EducationLevelBasic        EducationLevel = "basic"
	EducationLevelSecondary    EducationLevel = "secondary"
	EducationLevelProfessional EducationLevel = "professional"
	EducationLevelHigher       EducationLevel = "higher"
)

type RiskCategory string

const (
	RiskCategoryLow    RiskCategory = "LOW"
	RiskCategoryMedium RiskCategory = "MEDIUM"
	RiskCategoryHigh   RiskCategory = "HIGH"
)

type PreliminaryDecision string

const (
	PreliminaryDecisionApproved     PreliminaryDecision = "APPROVED"
	PreliminaryDecisionManualReview PreliminaryDecision = "MANUAL_REVIEW"
	PreliminaryDecisionRejected     PreliminaryDecision = "REJECTED"
)

type ManualVerificationResult string

const (
	ManualVerificationResultCorrect   ManualVerificationResult = "correct"
	ManualVerificationResultIncorrect ManualVerificationResult = "incorrect"
)

type FinalDecision string

const (
	FinalDecisionApproved FinalDecision = "approved"
	FinalDecisionRejected FinalDecision = "rejected"
)

type AuditEntityType string

const (
	AuditEntityTypeUser         AuditEntityType = "user"
	AuditEntityTypeApplication  AuditEntityType = "application"
	AuditEntityTypeOTP          AuditEntityType = "otp"
	AuditEntityTypeScoring      AuditEntityType = "scoring"
	AuditEntityTypeVerification AuditEntityType = "verification"
	AuditEntityTypeDecision     AuditEntityType = "decision"
	AuditEntityTypeReport       AuditEntityType = "report"
	AuditEntityTypeAuth         AuditEntityType = "auth"
)

type AuditAction string

const (
	AuditActionRegister              AuditAction = "register"
	AuditActionLogin                 AuditAction = "login"
	AuditActionLogout                AuditAction = "logout"
	AuditActionResetPassword         AuditAction = "reset_password"
	AuditActionCreateApplication     AuditAction = "create_application"
	AuditActionRunScoring            AuditAction = "run_scoring"
	AuditActionSubmitVerification    AuditAction = "submit_manual_verification"
	AuditActionSubmitDecision        AuditAction = "submit_application_decision"
	AuditActionUpdateUser            AuditAction = "update_user"
	AuditActionDeleteUser            AuditAction = "delete_user"
	AuditActionRestoreUser           AuditAction = "restore_user"
	AuditActionDeleteUserPermanently AuditAction = "delete_user_permanently"
)

type AuditResult string

const (
	AuditResultSuccess AuditResult = "success"
	AuditResultFailure AuditResult = "failure"
)
