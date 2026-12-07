package transition

import (
	"context"
	"time"

	"example.com/order-service/internal/order"
	statuspb "example.com/order-service/proto"
)

type Server struct {
	statuspb.UnimplementedStatusServiceServer
}

func (Server) Check(_ context.Context, req *statuspb.TransitionRequest) (*statuspb.TransitionResponse, error) {
	return &statuspb.TransitionResponse{Allowed: order.CanTransition(order.Status(req.GetFrom()), order.Status(req.GetTo()))}, nil
}

func Checker(client statuspb.StatusServiceClient) func(context.Context, order.Status, order.Status) (bool, error) {
	return func(ctx context.Context, from, to order.Status) (bool, error) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		result, err := client.Check(ctx, &statuspb.TransitionRequest{From: string(from), To: string(to)})
		if err != nil {
			return false, err
		}
		return result.GetAllowed(), nil
	}
}
