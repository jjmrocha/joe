package session

import (
	"fmt"
	"time"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/llm"
)

type Source interface {
	Messages() []llm.Message
	SessionID() string
	ModelInfo() *llm.ModelInfo
	Effort() llm.Effort
}

type exportCmd struct {
	src      Source
	repoPath string
	now      func() time.Time
}

func ExportCommand(src Source, repoPath string) command.Command {
	return exportCmd{src: src, repoPath: repoPath, now: time.Now}
}

func (exportCmd) Name() string {
	return "export"
}

func (exportCmd) Help() string {
	return "Export session"
}

func (c exportCmd) Run(ctx command.Context, _ string) error {
	msgs := c.src.Messages()
	if len(msgs) == 0 {
		ctx.Info("No session to export.")
		return nil
	}

	tok, err := export(c.src, c.repoPath, msgs, c.now())
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}

	ctx.Info(fmt.Sprintf("Session %s exported", tok))

	return nil
}
