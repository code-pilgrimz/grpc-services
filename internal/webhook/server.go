package webhook

import "context"

// WebhookServer implements the generated WebhookService.
type WebhookServer struct{}

func (s *WebhookServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *WebhookServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// check perf here
// off-by-one, fixed
