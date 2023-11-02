package notification

import "context"

// NotificationServer implements the generated NotificationService.
type NotificationServer struct{}

func (s *NotificationServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *NotificationServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// check perf here
// revisit later
// revisit later
