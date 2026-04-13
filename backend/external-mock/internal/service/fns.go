package service

import (
	"context"
	"strings"

	fnspb "ScoringApp/gen/genproto/external/fns"
)

type FNSEmployerService struct {
	fnspb.UnimplementedFNSEmployerServiceServer
}

func NewFNSEmployerService() *FNSEmployerService {
	return &FNSEmployerService{}
}

func (s *FNSEmployerService) CheckEmployer(
	ctx context.Context,
	req *fnspb.CheckEmployerRequest,
) (*fnspb.CheckEmployerResponse, error) {
	_ = ctx

	orgName := strings.ToLower(strings.TrimSpace(req.GetOrganizationName()))
	employmentType := strings.ToLower(strings.TrimSpace(req.GetEmploymentType()))

	if employmentType == "self-employed" {
		return &fnspb.CheckEmployerResponse{
			OrganizationFound:  false,
			OrganizationActive: false,
			StatusText:         "Самозанятость не проверяется через организацию",
			TaxDebtTotal:       0,
			EmployeesCountAvg:  0,
		}, nil
	}

	switch {
	case strings.Contains(orgName, "ооо ромашка"):
		return &fnspb.CheckEmployerResponse{
			OrganizationFound:  true,
			OrganizationActive: true,
			StatusText:         "Действующая организация",
			TaxDebtTotal:       0,
			EmployeesCountAvg:  12,
		}, nil

	case strings.Contains(orgName, "ликвид"):
		return &fnspb.CheckEmployerResponse{
			OrganizationFound:  true,
			OrganizationActive: false,
			StatusText:         "Деятельность прекращена",
			TaxDebtTotal:       25000,
			EmployeesCountAvg:  0,
		}, nil

	case strings.Contains(orgName, "банкрот"):
		return &fnspb.CheckEmployerResponse{
			OrganizationFound:  true,
			OrganizationActive: false,
			StatusText:         "В процессе банкротства",
			TaxDebtTotal:       150000,
			EmployeesCountAvg:  3,
		}, nil

	default:
		return &fnspb.CheckEmployerResponse{
			OrganizationFound:  false,
			OrganizationActive: false,
			StatusText:         "Организация не найдена",
			TaxDebtTotal:       0,
			EmployeesCountAvg:  0,
		}, nil
	}
}
