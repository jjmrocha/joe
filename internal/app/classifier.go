package app

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/joe/internal/guard"
)

type countingClassifier struct {
	next     guard.Classifier
	failures atomic.Int64
}

func newCountingClassifier(next guard.Classifier) *countingClassifier {
	return &countingClassifier{next: next}
}

func (c *countingClassifier) Ask(ctx context.Context, req decision.Request) (*decision.Response, error) {
	resp, err := c.next.Ask(ctx, req)
	if err != nil && !errors.Is(ctx.Err(), context.Canceled) {
		c.failures.Add(1)
	}

	return resp, err
}

func (c *countingClassifier) warning() string {
	failures := c.failures.Load()
	if failures == 0 {
		return ""
	}

	return fmt.Sprintf("classifier failures: %d", failures)
}
