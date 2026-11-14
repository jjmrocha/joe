package guard

import (
	"context"

	"github.com/jjmrocha/ai-toolkit/decision"
)

type Paths struct {
	Repo string
	KB   string
}

type classifier interface {
	Ask(ctx context.Context, req decision.Request) (*decision.Response, error)
}
