package invoice

import "context"

// InvoiceServer implements the generated InvoiceService.
type InvoiceServer struct{}

func (s *InvoiceServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *InvoiceServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// TODO clean this
// check perf here
// left a note for myself
// TODO clean this
