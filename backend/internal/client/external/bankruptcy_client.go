package external

import (
	"context"
	"fmt"
	"time"

	bankruptcypb "ScoringApp/gen/genproto/external/bankruptcy"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type BankruptcyClient struct {
	conn    *grpc.ClientConn
	client  bankruptcypb.BankruptcyServiceClient
	timeout time.Duration
}

func NewBankruptcyClient(address string, timeout time.Duration) (*BankruptcyClient, error) {
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial bankruptcy service: %w", err)
	}

	return &BankruptcyClient{
		conn:    conn,
		client:  bankruptcypb.NewBankruptcyServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *BankruptcyClient) CheckBankruptcy(
	ctx context.Context,
	fullName string,
	birthDate string,
	snils string,
) (*bankruptcypb.CheckBankruptcyResponse, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.CheckBankruptcy(timeoutCtx, &bankruptcypb.CheckBankruptcyRequest{
		FullName:  fullName,
		BirthDate: birthDate,
		Snils:     snils,
	})
	if err != nil {
		return nil, fmt.Errorf("check bankruptcy: %w", err)
	}

	return resp, nil
}

func (c *BankruptcyClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
