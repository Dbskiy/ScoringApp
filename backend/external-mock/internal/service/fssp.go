package service

import (
	"context"
	"strings"

	fssppb "ScoringApp/gen/genproto/external/fssp"
)

type FSSPService struct {
	fssppb.UnimplementedFSSPServiceServer
}

func NewFSSPService() *FSSPService {
	return &FSSPService{}
}

func (s *FSSPService) CheckDebts(
	ctx context.Context,
	req *fssppb.CheckDebtsRequest,
) (*fssppb.CheckDebtsResponse, error) {
	_ = ctx

	lastName := strings.ToLower(strings.TrimSpace(req.GetLastName()))

	switch lastName {
	case "иванов":
		return &fssppb.CheckDebtsResponse{
			DebtsFound: false,
			DebtsCount: 0,
			TotalDebt:  0,
			Records:    nil,
		}, nil

	case "петров":
		return &fssppb.CheckDebtsResponse{
			DebtsFound: true,
			DebtsCount: 1,
			TotalDebt:  20028.12,
			Records: []*fssppb.DebtRecord{
				{
					ProcessTitle:    "197000/21/54007-ИП",
					ProcessDate:     "26.11.2021",
					Subject:         "Задолженность по кредитным платежам (кроме ипотеки)",
					Amount:          20028.12,
					DepartmentTitle: "ОСП по Куйбышевскому и Барабинскому районам",
					OfficerName:     "Иванов И. И.",
				},
			},
		}, nil

	case "сидоров":
		return &fssppb.CheckDebtsResponse{
			DebtsFound: true,
			DebtsCount: 2,
			TotalDebt:  85000.50,
			Records: []*fssppb.DebtRecord{
				{
					ProcessTitle:    "111111/24/77001-ИП",
					ProcessDate:     "10.01.2024",
					Subject:         "Задолженность по кредитным платежам (кроме ипотеки)",
					Amount:          50000.00,
					DepartmentTitle: "ОСП по Центральному району",
					OfficerName:     "Петров П. П.",
				},
				{
					ProcessTitle:    "222222/24/77001-ИП",
					ProcessDate:     "14.02.2024",
					Subject:         "Исполнительский сбор",
					Amount:          35000.50,
					DepartmentTitle: "ОСП по Центральному району",
					OfficerName:     "Петров П. П.",
				},
			},
		}, nil

	default:
		return &fssppb.CheckDebtsResponse{
			DebtsFound: false,
			DebtsCount: 0,
			TotalDebt:  0,
			Records:    nil,
		}, nil
	}
}
