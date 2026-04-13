package external

import (
	"context"
	"fmt"
	"time"

	fssppb "ScoringApp/gen/genproto/external/fssp"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type FSSPClient struct {
	conn    *grpc.ClientConn
	client  fssppb.FSSPServiceClient
	timeout time.Duration
}

func NewFSSPClient(address string, timeout time.Duration) (*FSSPClient, error) {
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial fssp service: %w", err)
	}

	return &FSSPClient{
		conn:    conn,
		client:  fssppb.NewFSSPServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *FSSPClient) CheckDebts(
	ctx context.Context,
	lastName string,
	firstName string,
	middleName string,
	birthDate string,
	region string,
) (*fssppb.CheckDebtsResponse, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.CheckDebts(timeoutCtx, &fssppb.CheckDebtsRequest{
		LastName:   lastName,
		FirstName:  firstName,
		MiddleName: middleName,
		BirthDate:  birthDate,
		Region:     region,
	})
	if err != nil {
		return nil, fmt.Errorf("check debts in fssp: %w", err)
	}

	return resp, nil
}

func (c *FSSPClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
