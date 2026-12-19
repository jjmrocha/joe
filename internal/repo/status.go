package repo

import (
	"context"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

type Status struct {
	path    string
	branch  atomic.Value
	changed atomic.Bool
}

func Watch(ctx context.Context, path string, every time.Duration) *Status {
	status := &Status{path: path}
	status.refresh(ctx)

	go status.run(ctx, every)

	return status
}

func (s *Status) Branch() string {
	branch, _ := s.branch.Load().(string)

	return branch
}

func (s *Status) Changed() bool {
	return s.changed.Load()
}

func (s *Status) run(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.refresh(ctx)
		}
	}
}

func (s *Status) refresh(ctx context.Context) {
	if branch, err := currentBranch(ctx, s.path); err == nil {
		s.branch.Store(branch)
	}

	if changed, err := hasChanges(ctx, s.path); err == nil {
		s.changed.Store(changed)
	}
}

func currentBranch(ctx context.Context, path string) (string, error) {
	branch, err := git(ctx, path, "branch", "--show-current")
	if err != nil {
		if isOutsideRepository(err) {
			return "", nil
		}

		return "", err
	}

	if branch != "" {
		return branch, nil
	}

	return git(ctx, path, "rev-parse", "--short", "HEAD")
}

func hasChanges(ctx context.Context, path string) (bool, error) {
	changes, err := git(ctx, path, "status", "--porcelain")
	if err != nil {
		if isOutsideRepository(err) {
			return false, nil
		}

		return false, err
	}

	return changes != "", nil
}

func git(ctx context.Context, path string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", path}, args...)...).Output() //nolint:gosec // callers pass fixed git subcommands; the path is the workspace folder from Path
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}
