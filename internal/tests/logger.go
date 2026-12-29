package tests

import "context"

type StubLogger struct{}

func NewStubLogger() StubLogger {
	return StubLogger{}
}

func (l StubLogger) InfoContext(ctx context.Context, msg string, attrs ...any) {

}
func (l StubLogger) WarnContext(ctx context.Context, msg string, attrs ...any) {

}
func (l StubLogger) ErrorContext(ctx context.Context, msg string, attrs ...any) {

}
