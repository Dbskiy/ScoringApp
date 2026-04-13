package external

import (
	"context"
	"fmt"
	"time"

	fnspb "ScoringApp/gen/genproto/external/fns"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type FNSEmployerClient struct {
	conn    *grpc.ClientConn
	client  fnspb.FNSEmployerServiceClient
	timeout time.Duration
}

func NewFNSEmployerClient(address string, timeout time.Duration) (*FNSEmployerClient, error) {
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial fns employer service: %w", err)
	}

	return &FNSEmployerClient{
		conn:    conn,
		client:  fnspb.NewFNSEmployerServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *FNSEmployerClient) CheckEmployer(
	ctx context.Context,
	organizationName string,
	employmentType string,
) (*fnspb.CheckEmployerResponse, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.CheckEmployer(timeoutCtx, &fnspb.CheckEmployerRequest{
		OrganizationName: organizationName,
		EmploymentType:   employmentType,
	})
	if err != nil {
		return nil, fmt.Errorf("check employer in fns: %w", err)
	}

	return resp, nil
}

func (c *FNSEmployerClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
