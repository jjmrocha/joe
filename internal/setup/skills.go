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

	cmd := exec.CommandContext(ctx, "git", "-c", "advice.detachedHead=false", "clone", "--quiet", "--branch", skillsVersion, "--", skillsRepo, tmp) //nolint:gosec // fixed git subcommand; the url is skillsRepo and the target is a folder we just created
	cmd.Stdout = out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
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

	fetch := exec.CommandContext(ctx, "git", "-C", target, "fetch", "--quiet", "origin", "tag", skillsVersion) //nolint:gosec // fixed git subcommand; the target is joe's own skills folder
	fetch.Stdout = out
	fetch.Stderr = os.Stderr

	if err := fetch.Run(); err != nil {
		return fmt.Errorf("update skills: %w", err)
	}

	checkout := exec.CommandContext(ctx, "git", "-C", target, "-c", "advice.detachedHead=false", "checkout", "--quiet", skillsVersion) //nolint:gosec // fixed git subcommand; the target is joe's own skills folder
	checkout.Stdout = out
	checkout.Stderr = os.Stderr

	if err := checkout.Run(); err != nil {
		return fmt.Errorf("update skills: %w", err)
	}

	return nil
}

func onPinnedVersion(ctx context.Context, target string) bool {
	tag, err := exec.CommandContext(ctx, "git", "-C", target, "describe", "--tags", "--exact-match", "HEAD").Output() //nolint:gosec // fixed git subcommand; the target is joe's own skills folder

	return err == nil && strings.TrimSpace(string(tag)) == skillsVersion
}
