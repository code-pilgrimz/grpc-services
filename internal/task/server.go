package task

import "context"

// TaskServer implements the generated TaskService.
type TaskServer struct{}

func (s *TaskServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *TaskServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// left a note for myself
// tidy up
// TODO clean this
// minor wording
// tidy up
// minor wording
// off-by-one, fixed
// off-by-one, fixed
// TODO clean this
// TODO clean this
// off-by-one, fixed
// wip: stale-cache
