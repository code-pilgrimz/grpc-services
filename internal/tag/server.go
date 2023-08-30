package tag

import "context"

// TagServer implements the generated TagService.
type TagServer struct{}

func (s *TagServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *TagServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// off-by-one, fixed
// TODO clean this
// revisit later
// minor wording
// check perf here
// left a note for myself
