package matching

import "context"

// Backlog is the matching worker's queue for the operator dashboard.
type Backlog struct {
	Pending       int   `json:"pending"`
	Retrying      int   `json:"retrying"`
	OldestSeconds int64 `json:"oldest_seconds"`
}

func (s *Service) Backlog(ctx context.Context) (Backlog, error) {
	b, err := s.q.MatchQueueBacklog(ctx)
	if err != nil {
		return Backlog{}, err
	}
	return Backlog{Pending: int(b.Pending), Retrying: int(b.Retrying), OldestSeconds: b.OldestSeconds}, nil
}
