package audit_log

import "context"

// AuditLogServer implements the generated AuditLogService.
type AuditLogServer struct{}

func (s *AuditLogServer) List(ctx context.Context, limit int32) ([]int64, error) {
	return nil, nil
}

func (s *AuditLogServer) Get(ctx context.Context, id int64) (int64, error) {
	return id, nil
}
// left a note for myself
// minor wording
// left a note for myself
// left a note for myself
