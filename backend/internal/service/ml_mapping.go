package service

import (
	"time"
)

func convertBirthDateToAgeDays(birthDate string) float64 {
	parsed, err := time.Parse("02.01.2006", birthDate)
	if err != nil {
		return -14000
	}

	days := int(time.Since(parsed).Hours() / 24)
	return float64(-days)
}

func convertExperienceToEmploymentDays(years, months, days int) float64 {
	totalDays := years*365 + months*30 + days
	return float64(-totalDays)
}

func estimateMonthlyPayment(creditAmount float64, creditTermYears int) float64 {
	months := creditTermYears * 12
	if months <= 0 {
		return 0
	}
	return creditAmount / float64(months)
}

func estimateGoodsPrice(creditAmount float64) float64 {
	return creditAmount * 0.93
}

func mapEducationToML(frontValue string) string {
	switch frontValue {
	case "higher":
		return "Higher education"
	case "professional":
		return "Secondary / secondary special"
	case "secondary":
		return "Secondary / secondary special"
	case "basic":
		return "Lower secondary"
	default:
		return "Secondary / secondary special"
	}
}

func mapFamilyStatusToML(frontValue string) string {
	switch frontValue {
	case "married":
		return "Married"
	case "single":
		return "Single / not married"
	default:
		return "Single / not married"
	}
}

func mapEmploymentTypeToML(frontValue string) string {
	switch frontValue {
	case "official":
		return "Working"
	case "self-employed":
		return "Self-employed"
	case "unofficial":
		return "Working"
	case "unemployed":
		return "Unemployed"
	default:
		return "Working"
	}
}
