package setup

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jjmrocha/joe/internal/config"
)

const skillsVersion = "v0.5.0"

var skillsRepo = "https://github.com/jjmrocha/coding-skills.git"

func createSkillsDir() error {
	dir, err := config.SkillsDir()
	if err != nil {
		return err
	}

	return os.MkdirAll(dir, 0o750)
}

func cloneSkills(ctx context.Context, out io.Writer) error {
	target, err := config.CodingSkillsDir()
	if err != nil {
		return fmt.Errorf("clone skills: %w", err)
	}

	_, _ = fmt.Fprintf(out, "Cloning skills from %s …\n", skillsRepo)

	tmp, err := os.MkdirTemp(filepath.Dir(target), "coding-skills.tmp-")
	if err != nil {
		return fmt.Errorf("clone skills: %w", err)
	}

	if err := git(ctx, out, "-c", "advice.detachedHead=false", "clone", "--quiet", "--branch", skillsVersion, "--", skillsRepo, tmp); err != nil {
		_ = os.RemoveAll(tmp)

		return fmt.Errorf("clone skills: %w", err)
	}

	if err := os.Rename(tmp, target); err != nil {
		_ = os.RemoveAll(tmp)

		return fmt.Errorf("clone skills: %w", err)
	}

	return nil
}

func updateSkills(ctx context.Context, out io.Writer) error {
	target, err := config.CodingSkillsDir()
	if err != nil {
		return fmt.Errorf("update skills: %w", err)
	}

	if onPinnedVersion(ctx, target) {
		return nil
	}

	_, _ = fmt.Fprintf(out, "Updating skills in %s to %s …\n", target, skillsVersion)

	if err := git(ctx, out, "-C", target, "fetch", "--quiet", "origin", "tag", skillsVersion); err != nil {
		return fmt.Errorf("update skills: %w", err)
	}

	if err := git(ctx, out, "-C", target, "-c", "advice.detachedHead=false", "checkout", "--quiet", skillsVersion); err != nil {
		return fmt.Errorf("update skills: %w", err)
	}

	return nil
}

func onPinnedVersion(ctx context.Context, target string) bool {
	tag, err := exec.CommandContext(ctx, "git", "-C", target, "describe", "--tags", "--exact-match", "HEAD").Output() //nolint:gosec // fixed git subcommand; the target is joe's own skills folder

	return err == nil && strings.TrimSpace(string(tag)) == skillsVersion
}

func git(ctx context.Context, out io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // callers pass fixed git subcommands; every path is joe's skills folder or a folder it just created
	cmd.Stdout = out
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
