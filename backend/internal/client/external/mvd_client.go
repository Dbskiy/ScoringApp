package external

import (
	"context"
	"fmt"
	"time"

	mvdpb "ScoringApp/gen/genproto/external/mvd"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MVDClient struct {
	conn    *grpc.ClientConn
	client  mvdpb.MVDServiceClient
	timeout time.Duration
}

func NewMVDClient(address string, timeout time.Duration) (*MVDClient, error) {
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial mvd service: %w", err)
	}

	return &MVDClient{
		conn:    conn,
		client:  mvdpb.NewMVDServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *MVDClient) CheckPassport(
	ctx context.Context,
	passportSeries string,
	passportNumber string,
) (*mvdpb.CheckPassportResponse, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.CheckPassport(timeoutCtx, &mvdpb.CheckPassportRequest{
		PassportSeries: passportSeries,
		PassportNumber: passportNumber,
	})
	if err != nil {
		return nil, fmt.Errorf("check passport in mvd: %w", err)
	}

	return resp, nil
}

func (c *MVDClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
