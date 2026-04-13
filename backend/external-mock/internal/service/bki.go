package service

import (
	"context"
	"fmt"
	"strings"

	bkipb "ScoringApp/gen/genproto/external/bki"
)

type BKIService struct {
	bkipb.UnimplementedBKIServiceServer
}

func NewBKIService() *BKIService {
	return &BKIService{}
}

func (s *BKIService) GetCreditHistory(
	ctx context.Context,
	req *bkipb.GetCreditHistoryRequest,
) (*bkipb.GetCreditHistoryResponse, error) {
	_ = ctx

	snils := strings.TrimSpace(req.GetSnils())
	fmt.Println("BKI CALLED:", snils)
	switch snils {
	case "111-111-111 11":
		return &bkipb.GetCreditHistoryResponse{
			BureauLoansCount:     0,
			BureauActiveLoans:    0,
			BureauTotalCreditSum: 0,
			BureauTotalDebt:      0,
			BureauTotalOverdue:   0,
		}, nil

	case "222-222-222 22":
		return &bkipb.GetCreditHistoryResponse{
			BureauLoansCount:     5,
			BureauActiveLoans:    2,
			BureauTotalCreditSum: 450000,
			BureauTotalDebt:      140000,
			BureauTotalOverdue:   8000,
		}, nil

	case "333-333-333 33":
		return &bkipb.GetCreditHistoryResponse{
			BureauLoansCount:     7,
			BureauActiveLoans:    4,
			BureauTotalCreditSum: 700000,
			BureauTotalDebt:      420000,
			BureauTotalOverdue:   70000,
		}, nil

	default:
		return &bkipb.GetCreditHistoryResponse{
			BureauLoansCount:     1,
			BureauActiveLoans:    1,
			BureauTotalCreditSum: 150000,
			BureauTotalDebt:      10000,
			BureauTotalOverdue:   0,
		}, nil
	}
}
