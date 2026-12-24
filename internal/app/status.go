package app

import (
	"path/filepath"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/joe/internal/routing"
)

type repoState interface {
	Branch() string
	Changed() bool
}

func statusFormatter(profileName, repoPath string, state repoState, levels routing.Levels) chat.StatusFormatter {
	folder := filepath.Base(repoPath)

	return func(info chat.StatusInfo) string {
		line := "profile: " + profileName + " · " + folderLabel(folder, state) + " · " + levels.ContextUse(info.Tokens)
		if info.Subagents != "" {
			line += " · " + info.Subagents
		}

		return line
	}
}

func folderLabel(folder string, state repoState) string {
	branch := state.Branch()
	if branch == "" {
		return folder
	}

	if state.Changed() {
		branch += "*"
	}

	return folder + " (" + branch + ")"
}
