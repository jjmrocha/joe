package repo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	refreshEvery = 5 * time.Millisecond
	waitFor      = time.Second
	quietFor     = 50 * time.Millisecond
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()

	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	require.NoError(t, err, string(out))

	return strings.TrimSpace(string(out))
}

func commit(t *testing.T, dir string) {
	t.Helper()

	runGit(t, dir, "add", ".")
	runGit(t, dir, "-c", "user.name=joe", "-c", "user.email=joe@test", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=", "commit", "--quiet", "--allow-empty", "-m", "first")
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()

	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}

func TestWatch(t *testing.T) {
	t.Run("sees a branch switch after the interval", func(t *testing.T) {
		// given
		dir := gitRepo(t)
		runGit(t, dir, "checkout", "--quiet", "-b", "main")
		status := Watch(t.Context(), dir, refreshEvery)
		expected := "fix/branch-refresh"
		// when
		runGit(t, dir, "checkout", "--quiet", "-b", expected)
		// then
		assert.Eventually(t, func() bool { return status.Branch() == expected }, waitFor, refreshEvery)
	})

	t.Run("keeps the last values when git fails", func(t *testing.T) {
		// given
		dir := t.TempDir()
		failing := filepath.Join(t.TempDir(), "failing")
		fakeGit(t, "if [ -e "+failing+" ]; then exit 1; fi\ncase \"$4\" in status) echo '?? notes.md';; *) echo main;; esac\n")
		status := Watch(t.Context(), dir, refreshEvery)
		expected := "main"
		// when
		require.NoError(t, os.WriteFile(failing, nil, 0o600))
		// then
		assert.Never(t, func() bool { return status.Branch() != expected || !status.Changed() }, quietFor, refreshEvery)
	})

	t.Run("stops refreshing when the context ends", func(t *testing.T) {
		// given
		dir := gitRepo(t)
		runGit(t, dir, "checkout", "--quiet", "-b", "main")
		ctx, cancel := context.WithCancel(t.Context())
		status := Watch(ctx, dir, refreshEvery)
		expected := "main"
		// when
		cancel()
		runGit(t, dir, "checkout", "--quiet", "-b", "after-exit")
		// then
		assert.Never(t, func() bool { return status.Branch() != expected }, quietFor, refreshEvery)
	})
}

func TestStatus_Branch(t *testing.T) {
	t.Run("returns the branch of a repository", func(t *testing.T) {
		// given
		dir := gitRepo(t)
		runGit(t, dir, "checkout", "--quiet", "-b", "feature/status-line")
		status := Watch(t.Context(), dir, refreshEvery)
		expected := "feature/status-line"
		// when
		result := status.Branch()
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("returns the short commit hash on a detached HEAD", func(t *testing.T) {
		// given
		dir := gitRepo(t)
		commit(t, dir)
		runGit(t, dir, "checkout", "--quiet", "--detach")
		expected := runGit(t, dir, "rev-parse", "--short", "HEAD")
		status := Watch(t.Context(), dir, refreshEvery)
		// when
		result := status.Branch()
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("returns no branch outside a repository", func(t *testing.T) {
		// given
		status := Watch(t.Context(), t.TempDir(), refreshEvery)
		// when
		result := status.Branch()
		// then
		assert.Empty(t, result)
	})

	t.Run("returns no branch when git is not installed", func(t *testing.T) {
		// given
		dir := t.TempDir()
		t.Setenv("PATH", "")
		status := Watch(t.Context(), dir, refreshEvery)
		// when
		result := status.Branch()
		// then
		assert.Empty(t, result)
	})
}

func TestStatus_Changed(t *testing.T) {
	testCases := []struct {
		name     string
		prepare  func(t *testing.T, dir string)
		expected bool
	}{
		{
			name:     "reports no changes in a clean repository",
			prepare:  func(*testing.T, string) {},
			expected: false,
		},
		{
			name: "reports a changed tracked file",
			prepare: func(t *testing.T, dir string) {
				writeFile(t, dir, "main.go", "package main\n\nfunc main() {}\n")
			},
			expected: true,
		},
		{
			name: "reports a new file that git does not track",
			prepare: func(t *testing.T, dir string) {
				writeFile(t, dir, "notes.md", "# Notes\n")
			},
			expected: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			dir := gitRepo(t)
			writeFile(t, dir, "main.go", "package main\n")
			commit(t, dir)
			testCase.prepare(t, dir)
			status := Watch(t.Context(), dir, refreshEvery)
			// when
			result := status.Changed()
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}

	t.Run("reports no changes outside a repository", func(t *testing.T) {
		// given
		dir := t.TempDir()
		writeFile(t, dir, "notes.md", "# Notes\n")
		status := Watch(t.Context(), dir, refreshEvery)
		// when
		result := status.Changed()
		// then
		assert.False(t, result)
	})

	t.Run("reads the changes without locking the index", func(t *testing.T) {
		// given
		dir := t.TempDir()
		fakeGit(t, "case \"$*\" in --no-optional-locks*status*) echo ' M main.go';; *status*) ;; *) echo main;; esac\n")
		status := Watch(t.Context(), dir, refreshEvery)
		// when
		result := status.Changed()
		// then
		assert.True(t, result)
	})

	t.Run("sees a change after the interval", func(t *testing.T) {
		// given
		dir := gitRepo(t)
		writeFile(t, dir, "main.go", "package main\n")
		commit(t, dir)
		status := Watch(t.Context(), dir, refreshEvery)
		// when
		writeFile(t, dir, "notes.md", "# Notes\n")
		// then
		assert.Eventually(t, status.Changed, waitFor, refreshEvery)
	})
}
