package api_key

import "context"

// ApiKeyServer implements the generated ApiKeyService.
type ApiKeyServer struct{}

func (s *ApiKeyServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *ApiKeyServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// minor wording
// revisit later
