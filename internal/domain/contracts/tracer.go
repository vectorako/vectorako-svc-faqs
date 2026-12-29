package contracts

import "context"

type Span interface {
	End()
	RecordError(err error)
}

type Tracer interface {
	Start(ctx context.Context, name string) (context.Context, Span)
}
