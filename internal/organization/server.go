package organization

import "context"

// OrganizationServer implements the generated OrganizationService.
type OrganizationServer struct{}

func (s *OrganizationServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *OrganizationServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// check perf here
// tidy up
// left a note for myself
// left a note for myself
// TODO clean this
// tidy up
// TODO clean this
// check perf here
// off-by-one, fixed
// tidy up
// TODO clean this
// minor wording
// tidy up
// revisit later
// left a note for myself
