package skillset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jjmrocha/joe/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func configDirs(t *testing.T) config.Dirs {
	t.Helper()

	return config.DirsAt(t.TempDir())
}

func writeSkill(t *testing.T, dir, name string) {
	t.Helper()

	folder := filepath.Join(dir, name)
	if err := os.MkdirAll(folder, 0o750); err != nil {
		t.Fatalf("MkdirAll(%s): %v", folder, err)
	}

	content := "---\nname: " + name + "\ndescription: " + name + " skill\n---\n\nBody.\n"
	if err := os.WriteFile(filepath.Join(folder, "SKILL.md"), []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%s): %v", folder, err)
	}
}

func TestLoad(t *testing.T) {
	t.Run("reports every missing skill in one pass", func(t *testing.T) {
		// given
		dirs := configDirs(t)
		// when
		_, err := Load(dirs, nil)
		// then
		require.Error(t, err)

		for _, expected := range skillNames {
			assert.Contains(t, err.Error(), expected)
		}
	})

	t.Run("names a missing extra skill beside the missing built-ins", func(t *testing.T) {
		// given
		dirs := configDirs(t)
		// when
		_, err := Load(dirs, []string{"removing-ai-tells"})
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), "removing-ai-tells")
	})

	t.Run("loads every skill the profile names", func(t *testing.T) {
		// given
		dirs := configDirs(t)

		for _, name := range skillNames {
			writeSkill(t, dirs.CodingSkills, name)
		}

		writeSkill(t, dirs.Skills, "removing-ai-tells")
		// when
		result, err := Load(dirs, []string{"removing-ai-tells"})
		// then
		require.NoError(t, err)

		catalog := result.Catalog()
		for _, name := range append(skillNames, "removing-ai-tells") {
			assert.Contains(t, catalog, "<name>"+name+"</name>")
		}
	})

	t.Run("rejects an extra skill that is one of joe's own", func(t *testing.T) {
		// given
		dirs := configDirs(t)

		for _, name := range skillNames {
			writeSkill(t, dirs.CodingSkills, name)
		}

		writeSkill(t, dirs.Skills, "brainstorm")
		// when
		_, err := Load(dirs, []string{"brainstorm"})
		// then
		require.ErrorIs(t, err, ErrReservedSkill)
		assert.Contains(t, err.Error(), "brainstorm")
	})

	t.Run("rejects a skill named none", func(t *testing.T) {
		// given
		dirs := configDirs(t)

		for _, name := range skillNames {
			writeSkill(t, dirs.CodingSkills, name)
		}

		writeSkill(t, dirs.Skills, NoSkill)
		// when
		result, err := Load(dirs, []string{NoSkill})
		// then
		require.ErrorIs(t, err, ErrReservedName)
		assert.Nil(t, result)
	})
}

func TestLoadBuiltIn(t *testing.T) {
	t.Run("loads only the named skills", func(t *testing.T) {
		// given
		dirs := configDirs(t)

		for _, name := range skillNames {
			writeSkill(t, dirs.CodingSkills, name)
		}
		// when
		result, err := LoadBuiltIn(dirs, KnowledgeBase)
		// then
		require.NoError(t, err)
		assert.Equal(t, []string{KnowledgeBase}, result.Skills())
	})

	t.Run("reports a skill that is not installed", func(t *testing.T) {
		// given
		dirs := configDirs(t)
		// when
		_, err := LoadBuiltIn(dirs, KnowledgeBase)
		// then
		require.Error(t, err)
		assert.Contains(t, err.Error(), KnowledgeBase)
	})
}

func TestIsBuiltIn(t *testing.T) {
	t.Run("is true for every skill joe ships", func(t *testing.T) {
		for _, name := range skillNames {
			t.Run(name, func(t *testing.T) {
				// when
				result := IsBuiltIn(name)
				// then
				assert.True(t, result)
			})
		}
	})

	t.Run("is false for a skill the user adds", func(t *testing.T) {
		// when
		result := IsBuiltIn("removing-ai-tells")
		// then
		assert.False(t, result)
	})
}
