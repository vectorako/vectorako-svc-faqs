package contracts

import "context"

type Metrics interface {
	RecordRequest(ctx context.Context, transport, operation, status string, durationMs float64)
}
