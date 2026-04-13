package service

import (
	"math"
	"testing"
	"time"
)

func TestConvertBirthDateToAgeDays_ValidDate(t *testing.T) {
	birthDate := "01.01.2000"

	got := convertBirthDateToAgeDays(birthDate)

	parsed, err := time.Parse("02.01.2006", birthDate)
	if err != nil {
		t.Fatalf("failed to parse birth date in test: %v", err)
	}

	expected := float64(-int(time.Since(parsed).Hours() / 24))

	// Делаем допуск в 1 день, чтобы тест не был хрупким из-за времени выполнения.
	if math.Abs(got-expected) > 1 {
		t.Fatalf("expected about %.0f, got %.0f", expected, got)
	}
}

func TestConvertBirthDateToAgeDays_InvalidDate(t *testing.T) {
	got := convertBirthDateToAgeDays("invalid-date")

	if got != -14000 {
		t.Fatalf("expected -14000 for invalid date, got %v", got)
	}
}

func TestConvertExperienceToEmploymentDays(t *testing.T) {
	got := convertExperienceToEmploymentDays(2, 3, 10)

	expected := float64(-(2*365 + 3*30 + 10))
	if got != expected {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestEstimateMonthlyPayment_NormalCase(t *testing.T) {
	got := estimateMonthlyPayment(120000, 2)

	expected := 5000.0 // 120000 / 24
	if got != expected {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestEstimateMonthlyPayment_ZeroTerm(t *testing.T) {
	got := estimateMonthlyPayment(120000, 0)

	if got != 0 {
		t.Fatalf("expected 0 for zero term, got %v", got)
	}
}

func TestEstimateGoodsPrice(t *testing.T) {
	got := estimateGoodsPrice(100000)

	expected := 93000.0
	if got != expected {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestMLMappings(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "education higher",
			got:  mapEducationToML("higher"),
			want: "Higher education",
		},
		{
			name: "education default",
			got:  mapEducationToML("unknown"),
			want: "Secondary / secondary special",
		},
		{
			name: "family married",
			got:  mapFamilyStatusToML("married"),
			want: "Married",
		},
		{
			name: "family default",
			got:  mapFamilyStatusToML("other"),
			want: "Single / not married",
		},
		{
			name: "employment self-employed",
			got:  mapEmploymentTypeToML("self-employed"),
			want: "Self-employed",
		},
		{
			name: "employment unemployed",
			got:  mapEmploymentTypeToML("unemployed"),
			want: "Unemployed",
		},
		{
			name: "employment default",
			got:  mapEmploymentTypeToML("other"),
			want: "Working",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, tt.got)
			}
		})
	}
}
