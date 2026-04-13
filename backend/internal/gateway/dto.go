package gateway

type ErrorResponse struct {
	Error string `json:"error"`
}

type StartRegisterRequest struct {
	Phone string `json:"phone"`
}

type VerifyCodeRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type CompleteRegisterRequest struct {
	Phone      string `json:"phone"`
	Password   string `json:"password"`
	LastName   string `json:"lastName"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
}

type StartLoginRequest struct {
	Phone string `json:"phone"`
}

type LoginWithPasswordRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type AuthTokensResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Role         string `json:"role"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type CreateApplicationRequest struct {
	CreditAmount    float64 `json:"creditAmount"`
	CreditTermYears int32   `json:"creditTermYears"`
	Purpose         string  `json:"purpose"`
	FullName        string  `json:"fullName"`
	Phone           string  `json:"phone"`
	Consent         bool    `json:"consent"`

	Passport       string `json:"passport"`
	BirthDate      string `json:"birthDate"`
	BirthPlace     string `json:"birthPlace"`
	DepartmentCode string `json:"departmentCode"`
	IssueDate      string `json:"issueDate"`
	IssuedBy       string `json:"issuedBy"`
	PostalCode     string `json:"postalCode"`
	Region         string `json:"region"`
	Street         string `json:"street"`
	House          string `json:"house"`
	Building       string `json:"building"`
	Apartment      string `json:"apartment"`

	EmploymentType   string `json:"employmentType"`
	Organization     string `json:"organization"`
	Position         string `json:"position"`
	ExperienceYears  int32  `json:"experienceYears"`
	ExperienceMonths int32  `json:"experienceMonths"`
	ExperienceDays   int32  `json:"experienceDays"`
	WorkAddress      string `json:"workAddress"`

	MonthlyIncome float64 `json:"monthlyIncome"`
	FamilyStatus  string  `json:"familyStatus"`
	Snils         string  `json:"snils"`
	Education     string  `json:"education"`
}

type CreateApplicationResponse struct {
	ApplicationID     string `json:"applicationId"`
	ApplicationNumber string `json:"applicationNumber"`
	Status            string `json:"status"`
}

type ApplicationListItemResponse struct {
	ID                string  `json:"id"`
	ApplicationNumber string  `json:"applicationNumber"`
	CreatedAt         string  `json:"createdAt"`
	Status            string  `json:"status"`
	CreditAmount      float64 `json:"creditAmount"`
	CreditTermYears   int32   `json:"creditTermYears"`
	Purpose           string  `json:"purpose"`
}

type CreditApplicationResponse struct {
	ID                string `json:"id"`
	ApplicationNumber string `json:"applicationNumber"`
	Status            string `json:"status"`
	CreatedAt         string `json:"createdAt"`

	CreditAmount    float64 `json:"creditAmount"`
	CreditTermYears int32   `json:"creditTermYears"`
	Purpose         string  `json:"purpose"`
	FullName        string  `json:"fullName"`
	Phone           string  `json:"phone"`

	Passport       string `json:"passport"`
	BirthDate      string `json:"birthDate"`
	BirthPlace     string `json:"birthPlace"`
	DepartmentCode string `json:"departmentCode"`
	IssueDate      string `json:"issueDate"`
	IssuedBy       string `json:"issuedBy"`
	PostalCode     string `json:"postalCode"`
	Region         string `json:"region"`
	Street         string `json:"street"`
	House          string `json:"house"`
	Building       string `json:"building"`
	Apartment      string `json:"apartment"`

	EmploymentType   string `json:"employmentType"`
	Organization     string `json:"organization"`
	Position         string `json:"position"`
	ExperienceYears  int32  `json:"experienceYears"`
	ExperienceMonths int32  `json:"experienceMonths"`
	ExperienceDays   int32  `json:"experienceDays"`
	WorkAddress      string `json:"workAddress"`

	MonthlyIncome       float64 `json:"monthlyIncome"`
	FamilyStatus        string  `json:"familyStatus"`
	Snils               string  `json:"snils"`
	Education           string  `json:"education"`
	DefaultProbability  float64 `json:"defaultProbability"`
	Score               int32   `json:"score"`
	RiskCategory        string  `json:"riskCategory"`
	PreliminaryDecision string  `json:"preliminaryDecision"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}
