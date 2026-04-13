package client

import (
	"context"
	"fmt"
	"time"

	"ScoringApp/config"
	mlpb "ScoringApp/gen/genproto/ml"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MLClient struct {
	conn    *grpc.ClientConn
	client  mlpb.MLServiceClient
	timeout time.Duration
}

func NewMLClient(cfg *config.Config) (*MLClient, error) {
	conn, err := grpc.Dial(
		cfg.ML.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("dial ml service: %w", err)
	}

	client := mlpb.NewMLServiceClient(conn)

	return &MLClient{
		conn:    conn,
		client:  client,
		timeout: cfg.ML.Timeout,
	}, nil
}

func (c *MLClient) Predict(
	ctx context.Context,
	req *mlpb.PredictRequest,
) (*mlpb.PredictResponse, error) {

	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.Predict(timeoutCtx, req)
	if err != nil {
		return nil, fmt.Errorf("ml predict: %w", err)
	}

	return resp, nil
}

func (c *MLClient) Health(ctx context.Context) (*mlpb.HealthResponse, error) {

	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.Health(timeoutCtx, &mlpb.HealthRequest{})
	if err != nil {
		return nil, fmt.Errorf("ml health: %w", err)
	}

	return resp, nil
}

func (c *MLClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
