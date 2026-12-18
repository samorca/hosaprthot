package audit

import (
	"context"
	"sync/atomic"
)

type activityScopeKey struct{}

// ActivityScope lets a more specific domain audit event suppress the generic
// request-level event for the same operation.
type ActivityScope struct {
	recorded atomic.Bool
}

func WithActivityScope(ctx context.Context) (context.Context, *ActivityScope) {
	scope := &ActivityScope{}
	return context.WithValue(ctx, activityScopeKey{}, scope), scope
}

func MarkActivityRecorded(ctx context.Context) {
	if scope, ok := ctx.Value(activityScopeKey{}).(*ActivityScope); ok && scope != nil {
		scope.recorded.Store(true)
	}
}

func (s *ActivityScope) Recorded() bool {
	return s != nil && s.recorded.Load()
}
