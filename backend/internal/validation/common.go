package validation

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	phoneRegex           = regexp.MustCompile(`^\+7 \(\d{3}\) \d{3}-\d{2}-\d{2}$`)
	passwordAllowedRegex = regexp.MustCompile(`^[A-Za-z\d!@#$%^&*]+$`)
	passwordLowerRegex   = regexp.MustCompile(`[a-z]`)
	passwordUpperRegex   = regexp.MustCompile(`[A-Z]`)
	passwordDigitRegex   = regexp.MustCompile(`\d`)
	passwordSpecialRegex = regexp.MustCompile(`[!@#$%^&*]`)

	passportRegex       = regexp.MustCompile(`^\d{2}\s\d{2}\s\d{6}$`)
	dateRegex           = regexp.MustCompile(`^(0[1-9]|[12][0-9]|3[01])\.(0[1-9]|1[0-2])\.\d{4}$`)
	departmentCodeRegex = regexp.MustCompile(`^\d{3}-\d{3}$`)
	postalCodeRegex     = regexp.MustCompile(`^\d{6}$`)
	snilsRegex          = regexp.MustCompile(`^\d{3}-\d{3}-\d{3}\s\d{2}$`)
	cyrillicNameRegex   = regexp.MustCompile(`^[А-ЯЁа-яё -]+$`)
	cyrillicTextRegex   = regexp.MustCompile(`^[А-ЯЁа-яё\s-]+$`)
)

func NormalizeSpaces(value string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(value), " "))
}

func ValidateRequired(value string, field string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	return nil
}

func ValidatePhone(value string) error {
	if err := ValidateRequired(value, "phone"); err != nil {
		return err
	}
	if !phoneRegex.MatchString(strings.TrimSpace(value)) {
		return fmt.Errorf("phone must be in format +7 (XXX) XXX-XX-XX")
	}
	return nil
}

func ValidatePassword(value string) error {
	value = strings.TrimSpace(value)

	if value == "" {
		return fmt.Errorf("password is required")
	}
	if len(value) < 8 {
		return fmt.Errorf("password must contain at least 8 characters")
	}
	if len(value) > 50 {
		return fmt.Errorf("password must contain at most 50 characters")
	}
	if !passwordAllowedRegex.MatchString(value) {
		return fmt.Errorf("password contains invalid characters")
	}
	if !passwordLowerRegex.MatchString(value) {
		return fmt.Errorf("password must contain at least one lowercase latin letter")
	}
	if !passwordUpperRegex.MatchString(value) {
		return fmt.Errorf("password must contain at least one uppercase latin letter")
	}
	if !passwordDigitRegex.MatchString(value) {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !passwordSpecialRegex.MatchString(value) {
		return fmt.Errorf("password must contain at least one special symbol !@#$%^&*")
	}

	return nil
}

func ValidatePassport(value string) error {
	if err := ValidateRequired(value, "passport"); err != nil {
		return err
	}
	if !passportRegex.MatchString(strings.TrimSpace(value)) {
		return fmt.Errorf("passport must be in format XX XX YYYYYY")
	}
	return nil
}

func ValidateDate(value string, field string) error {
	value = strings.TrimSpace(value)

	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if !dateRegex.MatchString(value) {
		return fmt.Errorf("%s must be in format DD.MM.YYYY", field)
	}
	if _, err := ParseDate(value); err != nil {
		return fmt.Errorf("%s is invalid", field)
	}
	return nil
}

func ParseDate(value string) (time.Time, error) {
	return time.Parse("02.01.2006", value)
}

func ValidateDepartmentCode(value string) error {
	if err := ValidateRequired(value, "department_code"); err != nil {
		return err
	}
	if !departmentCodeRegex.MatchString(strings.TrimSpace(value)) {
		return fmt.Errorf("department_code must be in format XXX-XXX")
	}
	return nil
}

func ValidatePostalCode(value string) error {
	if err := ValidateRequired(value, "postal_code"); err != nil {
		return err
	}
	if !postalCodeRegex.MatchString(strings.TrimSpace(value)) {
		return fmt.Errorf("postal_code must contain 6 digits")
	}
	return nil
}

func ValidateSNILS(value string) error {
	if err := ValidateRequired(value, "snils"); err != nil {
		return err
	}
	if !snilsRegex.MatchString(strings.TrimSpace(value)) {
		return fmt.Errorf("snils must be in format XXX-XXX-XXX YY")
	}
	return nil
}

func ValidateCyrillicName(value string, field string, minLen int, maxLen int) error {
	value = NormalizeSpaces(value)

	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) < minLen {
		return fmt.Errorf("%s must contain at least %d characters", field, minLen)
	}
	if len(value) > maxLen {
		return fmt.Errorf("%s must contain at most %d characters", field, maxLen)
	}
	if !cyrillicNameRegex.MatchString(value) {
		return fmt.Errorf("%s must contain only cyrillic letters, spaces or hyphen", field)
	}
	return nil
}

func ValidateCyrillicText(value string, field string, maxLen int) error {
	value = NormalizeSpaces(value)

	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) > maxLen {
		return fmt.Errorf("%s must contain at most %d characters", field, maxLen)
	}
	if !cyrillicTextRegex.MatchString(value) {
		return fmt.Errorf("%s must contain only cyrillic letters", field)
	}
	return nil
}

func ValidateSimpleText(value string, field string, maxLen int) error {
	value = NormalizeSpaces(value)

	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) > maxLen {
		return fmt.Errorf("%s must contain at most %d characters", field, maxLen)
	}
	return nil
}
