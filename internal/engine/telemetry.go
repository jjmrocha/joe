package engine

import (
	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/agent"
)

func telemetryFormatter(meta agent.Metadata) string {
	line := chat.DefaultTelemetryFormatter(meta)
	if meta.Model == "" {
		return line
	}

	reply := " " + meta.Model
	if meta.Effort != "" {
		reply += " · " + string(meta.Effort)
	}
	if line == "" {
		return reply
	}
	return reply + " ·" + line
}
