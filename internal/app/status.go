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
		return "profile: " + profileName + " · " + place(folder, state) + " · " + levels.StatusLine(info.Tokens)
	}
}

func place(folder string, state repoState) string {
	branch := state.Branch()
	if branch == "" {
		return folder
	}

	if state.Changed() {
		branch += "*"
	}

	return folder + " (" + branch + ")"
}
