package setup

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jjmrocha/joe/internal/config"
)

const skillsVersion = "v0.6.0"

var skillsRepo = "https://github.com/jjmrocha/coding-skills.git"

func SyncSkills(ctx context.Context, dirs config.Dirs, out io.Writer) error {
	found, err := exists(dirs.CodingSkills)
	if err != nil {
		return err
	}

	if !found {
		return cloneSkills(ctx, dirs.CodingSkills, out)
	}

	return updateSkills(ctx, dirs.CodingSkills, out)
}

func cloneSkills(ctx context.Context, target string, out io.Writer) error {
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

func updateSkills(ctx context.Context, target string, out io.Writer) error {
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
	tags, err := exec.CommandContext(ctx, "git", "-C", target, "tag", "--points-at", "HEAD").Output() //nolint:gosec // fixed git subcommand; the target is joe's own skills folder

	return err == nil && slices.Contains(strings.Fields(string(tags)), skillsVersion)
}

func git(ctx context.Context, out io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // callers pass fixed git subcommands; every path is joe's skills folder or a folder it just created
	cmd.Stdout = out
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
