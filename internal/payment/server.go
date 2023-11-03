package payment

import "context"

// PaymentServer implements the generated PaymentService.
type PaymentServer struct{}

func (s *PaymentServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *PaymentServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// revisit later
// wip: memory-leak
