package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveDirs(t *testing.T) {
	t.Run("uses XDG_CONFIG_HOME when it is set", func(t *testing.T) {
		// given
		t.Setenv("XDG_CONFIG_HOME", "/srv/config")
		// when
		result, err := ResolveDirs()
		// then
		require.NoError(t, err)
		assert.Equal(t, "/srv/config/joe", result.Config)
	})

	t.Run("falls back to the home config folder", func(t *testing.T) {
		// given
		home := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", home)
		// when
		result, err := ResolveDirs()
		// then
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(home, ".config", "joe"), result.Config)
	})
}

func TestDirsAt(t *testing.T) {
	t.Run("places every folder inside the config folder", func(t *testing.T) {
		// given
		root := "/srv/config/joe"
		expected := Dirs{
			Config:       root,
			Skills:       filepath.Join(root, "skills"),
			CodingSkills: filepath.Join(root, "coding-skills"),
			Sessions:     filepath.Join(root, "sessions"),
			Debug:        filepath.Join(root, "debug"),
		}
		// when
		result := DirsAt(root)
		// then
		assert.Equal(t, expected, result)
	})
}

func TestDirs_Profile(t *testing.T) {
	t.Run("names the profile's file inside the config folder", func(t *testing.T) {
		// given
		dirs := DirsAt("/srv/config/joe")
		// when
		result := dirs.Profile("work")
		// then
		assert.Equal(t, "/srv/config/joe/work.json", result)
	})
}
