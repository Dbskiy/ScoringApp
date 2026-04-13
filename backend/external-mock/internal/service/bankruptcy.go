package service

import (
	"context"
	"strings"

	bankruptcypb "ScoringApp/gen/genproto/external/bankruptcy"
)

type BankruptcyService struct {
	bankruptcypb.UnimplementedBankruptcyServiceServer
}

func NewBankruptcyService() *BankruptcyService {
	return &BankruptcyService{}
}

func (s *BankruptcyService) CheckBankruptcy(
	ctx context.Context,
	req *bankruptcypb.CheckBankruptcyRequest,
) (*bankruptcypb.CheckBankruptcyResponse, error) {
	_ = ctx

	snils := strings.TrimSpace(req.GetSnils())

	switch snils {
	case "111-111-111 11":
		return &bankruptcypb.CheckBankruptcyResponse{
			BankruptcyFound: false,
			RecordsCount:    0,
			Records:         nil,
		}, nil

	case "222-222-222 22":
		return &bankruptcypb.CheckBankruptcyResponse{
			BankruptcyFound: true,
			RecordsCount:    1,
			Records: []*bankruptcypb.BankruptcyRecord{
				{
					FullName:   req.GetFullName(),
					Snils:      req.GetSnils(),
					Status:     "Производство по делу завершено",
					StatusCode: "ProceedingsFinished",
					CaseNumber: "А72-00000/0000",
					UpdateDate: "2022-06-06T00:01:01",
					IsActive:   false,
				},
			},
		}, nil

	case "333-333-333 33":
		return &bankruptcypb.CheckBankruptcyResponse{
			BankruptcyFound: true,
			RecordsCount:    1,
			Records: []*bankruptcypb.BankruptcyRecord{
				{
					FullName:   req.GetFullName(),
					Snils:      req.GetSnils(),
					Status:     "Производство по делу открыто",
					StatusCode: "ProceedingsActive",
					CaseNumber: "А40-11111/2025",
					UpdateDate: "2025-11-10T10:00:00",
					IsActive:   true,
				},
			},
		}, nil

	default:
		return &bankruptcypb.CheckBankruptcyResponse{
			BankruptcyFound: false,
			RecordsCount:    0,
			Records:         nil,
		}, nil
	}
}
