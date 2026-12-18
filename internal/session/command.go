package session

import (
	"fmt"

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
	store *Store
	src   Source
}

func (s *Store) ExportCommand(src Source) command.Command {
	return exportCmd{store: s, src: src}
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

	id, err := c.store.export(c.src, msgs)
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}

	ctx.Info(fmt.Sprintf("Session %s exported", id))

	return nil
}
