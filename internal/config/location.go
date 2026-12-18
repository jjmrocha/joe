package config

import (
	"os"
	"path/filepath"
)

const (
	DefaultProfile     = "default"
	skillsFolder       = "skills"
	codingSkillsFolder = "coding-skills"
	sessionsFolder     = "sessions"
	debugFolder        = "debug"
)

type Dirs struct {
	Config       string
	Skills       string
	CodingSkills string
	Sessions     string
	Debug        string
}

func ResolveDirs() (Dirs, error) {
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		return DirsAt(filepath.Join(base, "joe")), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}, err
	}

	return DirsAt(filepath.Join(home, ".config", "joe")), nil
}

func DirsAt(root string) Dirs {
	return Dirs{
		Config:       root,
		Skills:       filepath.Join(root, skillsFolder),
		CodingSkills: filepath.Join(root, codingSkillsFolder),
		Sessions:     filepath.Join(root, sessionsFolder),
		Debug:        filepath.Join(root, debugFolder),
	}
}

func (d Dirs) Profile(name string) string {
	return filepath.Join(d.Config, name+".json")
}
