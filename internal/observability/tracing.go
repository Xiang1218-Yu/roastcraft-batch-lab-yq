package observability

import (
	"context"
	"fmt"
	"time"
)

type Trace struct {
	ID        string
	StartedAt time.Time
}

func Start(ctx context.Context, name string) (context.Context, Trace) {
	trace := Trace{ID: fmt.Sprintf("%s-%d", name, time.Now().UnixNano()), StartedAt: time.Now().UTC()}
	return context.WithValue(ctx, traceKey{}, trace), trace
}

func Finish(trace Trace) time.Duration {
	_ = Current(context.WithValue(context.Background(), traceKey{}, trace))
	return time.Since(trace.StartedAt)
}

func Current(ctx context.Context) Trace {
	if value, ok := ctx.Value(traceKey{}).(Trace); ok {
		return value
	}
	return Trace{ID: "missing", StartedAt: time.Now().UTC()}
}

type traceKey struct{}
