package external

import (
	"fmt"
	"strings"
)

func SplitPassport(passport string) (string, string, error) {
	cleaned := strings.ReplaceAll(passport, " ", "")
	if len(cleaned) != 10 {
		return "", "", fmt.Errorf("passport must contain 10 digits")
	}

	series := cleaned[:4]
	number := cleaned[4:]

	return series, number, nil
}

func SplitFullName(fullName string) (string, string, string, error) {
	parts := strings.Fields(strings.TrimSpace(fullName))
	if len(parts) < 2 || len(parts) > 3 {
		return "", "", "", fmt.Errorf("full_name must contain surname and name, middle name optional")
	}

	lastName := parts[0]
	firstName := parts[1]
	middleName := ""

	if len(parts) == 3 {
		middleName = parts[2]
	}

	return lastName, firstName, middleName, nil
}
