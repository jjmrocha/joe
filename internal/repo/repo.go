package repo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Path(ctx context.Context) (string, error) {
	out, err := gitCommand(ctx, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		if isOutsideRepository(err) {
			return os.Getwd()
		}

		return "", fmt.Errorf("git rev-parse: %w", err)
	}

	repoPath := strings.TrimSpace(string(out))
	if repoPath == "" {
		return os.Getwd()
	}

	return repoPath, nil
}

func gitCommand(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // callers pass fixed git subcommands; the path is the workspace folder from Path
	cmd.Env = append(os.Environ(), "LC_ALL=C")

	return cmd
}

func isOutsideRepository(err error) bool {
	if errors.Is(err, exec.ErrNotFound) {
		return true
	}

	var exitErr *exec.ExitError

	return errors.As(err, &exitErr) && bytes.Contains(exitErr.Stderr, []byte("not a git repository"))
}
