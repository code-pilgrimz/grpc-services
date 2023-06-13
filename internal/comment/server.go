package comment

import "context"

// CommentServer implements the generated CommentService.
type CommentServer struct{}

func (s *CommentServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *CommentServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// check perf here
// off-by-one, fixed
