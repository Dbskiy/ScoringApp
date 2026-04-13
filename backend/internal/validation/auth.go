package validation

import "fmt"

func ValidateStartRegister(phone string) error {
	return ValidatePhone(phone)
}

func ValidateCompleteRegister(
	lastName string,
	firstName string,
	middleName string,
	phone string,
	password string,
) error {
	if err := ValidateCyrillicName(lastName, "last_name", 2, 100); err != nil {
		return err
	}
	if err := ValidateCyrillicName(firstName, "first_name", 2, 100); err != nil {
		return err
	}
	if middleName != "" {
		if err := ValidateCyrillicName(middleName, "middle_name", 2, 100); err != nil {
			return err
		}
	}
	if err := ValidatePhone(phone); err != nil {
		return err
	}
	if err := ValidatePassword(password); err != nil {
		return err
	}

	return nil
}

func ValidateStartLogin(phone string) error {
	return ValidatePhone(phone)
}

func ValidateStartPasswordReset(phone string) error {
	return ValidatePhone(phone)
}

func ValidateConfirmPasswordReset(phone, code, newPassword string) error {
	if err := ValidatePhone(phone); err != nil {
		return err
	}
	if code == "" {
		return fmt.Errorf("code is required")
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	return nil
}
