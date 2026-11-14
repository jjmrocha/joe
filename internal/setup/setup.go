package setup

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"

	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
)

func BuildIfNeeded(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ensureProfile(in, out); err != nil {
		return err
	}

	return ensureCodingSkills(ctx, out)
}

func ensureProfile(in io.Reader, out io.Writer) error {
	profilePath, err := config.ProfilePath(config.DefaultProfile)
	if err != nil {
		return err
	}

	found, err := exists(profilePath)
	if err != nil || found {
		return err
	}

	dir, err := config.Dir()
	if err != nil {
		return err
	}

	return build(dir, in, out)
}

func build(dir string, in io.Reader, out io.Writer) error {
	if err := createConfigDir(dir); err != nil {
		return err
	}

	if err := writeProfile(in, out); err != nil {
		return err
	}

	if err := createSkillsDir(); err != nil {
		return err
	}

	return instructions.CreateAgentsFile(dir)
}

func createConfigDir(dir string) error {
	return os.MkdirAll(dir, 0o750)
}

func ensureCodingSkills(ctx context.Context, out io.Writer) error {
	codingSkillsDir, err := config.CodingSkillsDir()
	if err != nil {
		return err
	}

	found, err := exists(codingSkillsDir)
	if err != nil {
		return err
	}

	if !found {
		return cloneSkills(ctx, out)
	}

	installed, err := skillsInstalled()
	if err != nil || installed {
		return err
	}

	return updateSkills(ctx, out)
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return err == nil, err
}
