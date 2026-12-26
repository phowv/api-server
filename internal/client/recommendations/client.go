package recommendations

import (
	"context"
	"fmt"
	"time"

	pb "github.com/phowv/contracts/gen/go/recommendations/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn    *grpc.ClientConn
	client  pb.RecommendationServiceClient
	timeout time.Duration
}

func NewClient(addr string, timeout time.Duration) (*Client, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		return nil, fmt.Errorf("error create recommendation client: %w", err)
	}

	return &Client{
		conn:    conn,
		client:  pb.NewRecommendationServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) GetRecommendations(ctx context.Context, userId *uuid.UUID, offset uint64, limit uint32) ([]uuid.UUID, int, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &pb.GetRecommendationsRequest{
		Offset: offset,
		Limit:  limit,
	}

	if userId != nil {
		id := userId.String()
		req.UserId = &id
	}

	res, err := c.client.GetRecommendations(ctx, req)

	if err != nil {
		return nil, 0, fmt.Errorf("error get recommendations: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(res.PhotoIds))

	for _, id := range res.PhotoIds {
		parsed, err := uuid.Parse(id)

		if err != nil {
			return nil, 0, fmt.Errorf("error parse recommended photo id: %w", err)
		}

		ids = append(ids, parsed)
	}

	return ids, int(res.GetTotal()), nil
}
