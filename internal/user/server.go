package user

import "context"

// UserServer implements the generated UserService.
type UserServer struct{}

func (s *UserServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *UserServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// off-by-one, fixed
// off-by-one, fixed
// tidy up
// tidy up
// tidy up
// off-by-one, fixed
// tidy up
// revisit later
// TODO clean this
// off-by-one, fixed
// off-by-one, fixed
// tidy up
// TODO clean this
// left a note for myself
// minor wording
// tidy up
// revisit later
// tidy up
// off-by-one, fixed
// minor wording
// check perf here
// left a note for myself
