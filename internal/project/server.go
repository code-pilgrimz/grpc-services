package project

import "context"

// ProjectServer implements the generated ProjectService.
type ProjectServer struct{}

func (s *ProjectServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *ProjectServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// minor wording
// tidy up
// TODO clean this
// minor wording
// off-by-one, fixed
// TODO clean this
// off-by-one, fixed
// left a note for myself
// off-by-one, fixed
// TODO clean this
// check perf here
// revisit later
// TODO clean this
// left a note for myself
// TODO clean this
// off-by-one, fixed
// minor wording
// minor wording
