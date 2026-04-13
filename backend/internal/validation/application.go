package validation

import (
	"fmt"
	"strings"
	"time"
)

var allowedEmploymentTypes = map[string]struct{}{
	"official":      {},
	"self-employed": {},
	"unofficial":    {},
	"unemployed":    {},
}

var allowedFamilyStatuses = map[string]struct{}{
	"married": {},
	"single":  {},
}

var allowedEducationLevels = map[string]struct{}{
	"basic":        {},
	"secondary":    {},
	"professional": {},
	"higher":       {},
}

func ValidateApplicationStep1(
	creditAmount float64,
	creditTermYears int32,
	purpose string,
	fullName string,
	phone string,
	consent bool,
) error {
	if creditAmount <= 0 {
		return fmt.Errorf("credit_amount must be greater than 0")
	}
	if creditTermYears < 1 || creditTermYears > 30 {
		return fmt.Errorf("credit_term_years must be between 1 and 30")
	}
	if err := ValidateSimpleText(purpose, "purpose", 200); err != nil {
		return err
	}
	if err := ValidateFullName(fullName); err != nil {
		return err
	}
	if err := ValidatePhone(phone); err != nil {
		return err
	}
	if !consent {
		return fmt.Errorf("consent must be accepted")
	}

	return nil
}

func ValidateApplicationStep2(
	passport string,
	birthDate string,
	birthPlace string,
	departmentCode string,
	issueDate string,
	issuedBy string,
	postalCode string,
	region string,
	street string,
	house string,
	building string,
	apartment string,
) error {
	if err := ValidatePassport(passport); err != nil {
		return err
	}
	if err := ValidateDate(birthDate, "birth_date"); err != nil {
		return err
	}
	if err := ValidateCyrillicText(birthPlace, "birth_place", 150); err != nil {
		return err
	}
	if err := ValidateDepartmentCode(departmentCode); err != nil {
		return err
	}
	if err := ValidateDate(issueDate, "issue_date"); err != nil {
		return err
	}
	if err := ValidateSimpleText(issuedBy, "issued_by", 150); err != nil {
		return err
	}
	if err := ValidatePostalCode(postalCode); err != nil {
		return err
	}
	if err := ValidateSimpleText(region, "region", 100); err != nil {
		return err
	}
	if err := ValidateSimpleText(street, "street", 150); err != nil {
		return err
	}
	if err := ValidateSimpleText(house, "house", 30); err != nil {
		return err
	}
	if building != "" && len(strings.TrimSpace(building)) > 30 {
		return fmt.Errorf("building must contain at most 30 characters")
	}
	if apartment != "" && len(strings.TrimSpace(apartment)) > 30 {
		return fmt.Errorf("apartment must contain at most 30 characters")
	}

	bDate, err := ParseDate(birthDate)
	if err != nil {
		return fmt.Errorf("birth_date is invalid")
	}
	iDate, err := ParseDate(issueDate)
	if err != nil {
		return fmt.Errorf("issue_date is invalid")
	}

	if calculateAge(bDate, time.Now()) < 18 {
		return fmt.Errorf("borrower age must be at least 18")
	}
	if iDate.Before(bDate) {
		return fmt.Errorf("issue_date cannot be earlier than birth_date")
	}

	return nil
}

func ValidateApplicationStep3(
	employmentType string,
	organization string,
	position string,
	experienceYears int32,
	experienceMonths int32,
	experienceDays int32,
	workAddress string,
) error {
	if _, ok := allowedEmploymentTypes[employmentType]; !ok {
		return fmt.Errorf("invalid employment_type")
	}
	if err := ValidateSimpleText(organization, "organization", 150); err != nil {
		return err
	}
	if err := ValidateSimpleText(position, "position", 100); err != nil {
		return err
	}
	if experienceYears < 0 || experienceYears > 99 {
		return fmt.Errorf("experience_years must be between 0 and 99")
	}
	if experienceMonths < 0 || experienceMonths > 11 {
		return fmt.Errorf("experience_months must be between 0 and 11")
	}
	if experienceDays < 0 || experienceDays > 31 {
		return fmt.Errorf("experience_days must be between 0 and 31")
	}
	if err := ValidateSimpleText(workAddress, "work_address", 200); err != nil {
		return err
	}

	return nil
}

func ValidateApplicationStep4(
	monthlyIncome float64,
	familyStatus string,
	snils string,
	education string,
) error {
	if monthlyIncome <= 0 {
		return fmt.Errorf("monthly_income must be greater than 0")
	}
	if _, ok := allowedFamilyStatuses[familyStatus]; !ok {
		return fmt.Errorf("invalid family_status")
	}
	if _, ok := allowedEducationLevels[education]; !ok {
		return fmt.Errorf("invalid education")
	}
	if err := ValidateSNILS(snils); err != nil {
		return err
	}

	return nil
}

func ValidateFullName(value string) error {
	value = NormalizeSpaces(value)
	if value == "" {
		return fmt.Errorf("full_name is required")
	}

	parts := strings.Split(value, " ")
	if len(parts) < 2 || len(parts) > 3 {
		return fmt.Errorf("full_name must contain surname and name, middle name optional")
	}

	for _, part := range parts {
		if err := ValidateCyrillicName(part, "full_name_part", 2, 100); err != nil {
			return fmt.Errorf("invalid full_name")
		}
	}

	return nil
}

func calculateAge(birthDate time.Time, now time.Time) int {
	age := now.Year() - birthDate.Year()

	if now.Month() < birthDate.Month() ||
		(now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}

	return age
}
