package service

import (
	"context"

	mvdpb "ScoringApp/gen/genproto/external/mvd"
)

type MVDService struct {
	mvdpb.UnimplementedMVDServiceServer
}

func NewMVDService() *MVDService {
	return &MVDService{}
}

func (s *MVDService) CheckPassport(
	ctx context.Context,
	req *mvdpb.CheckPassportRequest,
) (*mvdpb.CheckPassportResponse, error) {
	_ = ctx

	series := req.GetPassportSeries()
	number := req.GetPassportNumber()

	switch {
	case series == "1111" && number == "111111":
		return &mvdpb.CheckPassportResponse{
			PassportValid: true,
			StatusCode:    0,
			StatusText:    "Cреди недействительных не значится",
			RawInfo:       "Паспорт действителен",
		}, nil

	case series == "2222" && number == "222222":
		return &mvdpb.CheckPassportResponse{
			PassportValid: false,
			StatusCode:    3,
			StatusText:    "Не действителен (ЗАМЕНЕН НА НОВЫЙ)",
			RawInfo:       "Паспорт недействителен: заменен на новый",
		}, nil

	case series == "3333" && number == "333333":
		return &mvdpb.CheckPassportResponse{
			PassportValid: false,
			StatusCode:    4,
			StatusText:    "Не действителен (УТРАТА ПАСПОРТА)",
			RawInfo:       "Паспорт недействителен: утерян",
		}, nil

	case series == "4444" && number == "444444":
		return &mvdpb.CheckPassportResponse{
			PassportValid: false,
			StatusCode:    6,
			StatusText:    "Не действителен (ЧИСЛИТСЯ В РОЗЫСКЕ)",
			RawInfo:       "Паспорт недействителен: числится в розыске",
		}, nil

	default:
		return &mvdpb.CheckPassportResponse{
			PassportValid: true,
			StatusCode:    0,
			StatusText:    "Cреди недействительных не значится",
			RawInfo:       "Паспорт действителен",
		}, nil
	}
}
