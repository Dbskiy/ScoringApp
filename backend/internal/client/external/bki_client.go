package external

import (
	"context"
	"fmt"
	"time"

	bkipb "ScoringApp/gen/genproto/external/bki"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type BKIClient struct {
	conn    *grpc.ClientConn
	client  bkipb.BKIServiceClient
	timeout time.Duration
}

func NewBKIClient(address string, timeout time.Duration) (*BKIClient, error) {
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial bki service: %w", err)
	}

	return &BKIClient{
		conn:    conn,
		client:  bkipb.NewBKIServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *BKIClient) GetCreditHistory(
	ctx context.Context,
	fullName string,
	birthDate string,
	passport string,
	snils string,
) (*bkipb.GetCreditHistoryResponse, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.GetCreditHistory(timeoutCtx, &bkipb.GetCreditHistoryRequest{
		FullName:  fullName,
		BirthDate: birthDate,
		Passport:  passport,
		Snils:     snils,
	})
	if err != nil {
		return nil, fmt.Errorf("get credit history from bki: %w", err)
	}

	return resp, nil
}

func (c *BKIClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
