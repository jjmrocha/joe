package setup

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jjmrocha/joe/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const olderVersion = "v0.4.0"

func skillsFixture(t *testing.T) string {
	t.Helper()

	repo := t.TempDir()
	runGit(t, repo, "init", "--quiet")
	addSkill(t, repo, "analyze-code")
	runGit(t, repo, "tag", skillsVersion)

	origin := skillsRepo
	skillsRepo = repo

	t.Cleanup(func() { skillsRepo = origin })

	return repo
}

func addSkill(t *testing.T, repo, name string) {
	t.Helper()

	skill := filepath.Join(repo, name)
	if err := os.MkdirAll(skill, 0o750); err != nil {
		t.Fatalf("MkdirAll(%s): %v", skill, err)
	}

	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte(name), 0o600); err != nil {
		t.Fatalf("WriteFile(%s): %v", skill, err)
	}

	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=joe", "-c", "user.email=joe@test", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=", "commit", "--quiet", "-m", name)
}

func runGit(t *testing.T, repo string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = repo

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func cloneAt(t *testing.T, dir, repo, version string) {
	t.Helper()

	runGit(t, dir, "-c", "advice.detachedHead=false", "clone", "--quiet", "--branch", version, "--", repo, "coding-skills")
}

func olderVersionFixture(t *testing.T) string {
	t.Helper()

	repo := skillsFixture(t)
	runGit(t, repo, "tag", "--delete", skillsVersion)
	runGit(t, repo, "tag", olderVersion)

	return repo
}

func unreachableSkills(t *testing.T) {
	t.Helper()

	origin := skillsRepo
	skillsRepo = filepath.Join(t.TempDir(), "missing")

	t.Cleanup(func() { skillsRepo = origin })
}

func existingConfigDir(t *testing.T) string {
	t.Helper()

	dir := configDir(t)
	require.NoError(t, os.MkdirAll(dir, 0o750))

	return dir
}

func TestSyncSkills(t *testing.T) {
	t.Run("clones the skills into their folder", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		skillsFixture(t)

		var out bytes.Buffer
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), &out)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "coding-skills", "analyze-code", "SKILL.md"))
		assert.Contains(t, out.String(), "Cloning skills from "+skillsRepo)
	})

	t.Run("clones into a folder whose name starts with a dash", func(t *testing.T) {
		// given
		t.Chdir(t.TempDir())
		dir := filepath.Join("-config", "joe")
		require.NoError(t, os.MkdirAll(dir, 0o750))
		skillsFixture(t)
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "coding-skills", "analyze-code", "SKILL.md"))
	})

	t.Run("clones the pinned version, not a later commit", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := skillsFixture(t)
		addSkill(t, repo, "brainstorm")
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "coding-skills", "analyze-code", "SKILL.md"))
		assert.NoFileExists(t, filepath.Join(dir, "coding-skills", "brainstorm", "SKILL.md"))
	})

	t.Run("leaves nothing behind when the pinned version is missing", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := skillsFixture(t)
		runGit(t, repo, "tag", "--delete", skillsVersion)
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "clone skills: ")

		result, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("leaves nothing behind when the clone fails", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		unreachableSkills(t)
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.Error(t, err)

		result, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("leaves a clone on the pinned version alone without the network", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := skillsFixture(t)
		cloneAt(t, dir, repo, skillsVersion)
		require.NoError(t, os.RemoveAll(repo))

		var out bytes.Buffer
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), &out)
		// then
		require.NoError(t, err)
		assert.NotContains(t, out.String(), "Updating skills")
	})

	t.Run("leaves a clone alone when its commit has a second tag", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := skillsFixture(t)
		runGit(t, repo, "-c", "user.name=joe", "-c", "user.email=joe@test", "-c", "tag.gpgsign=false", "tag", "--annotate", "--message", "second tag", "v99.0.0")
		cloneAt(t, dir, repo, skillsVersion)
		require.NoError(t, os.RemoveAll(repo))

		var out bytes.Buffer
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), &out)
		// then
		require.NoError(t, err)
		assert.NotContains(t, out.String(), "Updating skills")
	})

	t.Run("moves a clone on an older version to the pinned version", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := olderVersionFixture(t)
		cloneAt(t, dir, repo, olderVersion)
		addSkill(t, repo, "designing-top-down")
		runGit(t, repo, "tag", skillsVersion)

		var out bytes.Buffer
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), &out)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "coding-skills", "designing-top-down", "SKILL.md"))
		assert.Contains(t, out.String(), "to "+skillsVersion)
	})

	t.Run("moves a branch clone from an earlier joe to the pinned version", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := skillsFixture(t)
		addSkill(t, repo, "designing-top-down")
		runGit(t, dir, "clone", "--quiet", "--", repo, "coding-skills")
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(dir, "coding-skills", "analyze-code", "SKILL.md"))
		assert.NoFileExists(t, filepath.Join(dir, "coding-skills", "designing-top-down", "SKILL.md"))
	})

	t.Run("keeps a clone where it was when the pinned version cannot be fetched", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		repo := olderVersionFixture(t)
		cloneAt(t, dir, repo, olderVersion)
		require.NoError(t, os.RemoveAll(repo))
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "update skills: ")
		assert.FileExists(t, filepath.Join(dir, "coding-skills", "analyze-code", "SKILL.md"))
	})

	t.Run("reports a skills folder it cannot update", func(t *testing.T) {
		// given
		dir := existingConfigDir(t)
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "coding-skills"), 0o750))
		// when
		err := SyncSkills(t.Context(), config.DirsAt(dir), io.Discard)
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "update skills: ")
	})
}
