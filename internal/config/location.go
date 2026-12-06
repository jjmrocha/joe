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

func ProfilePath(name string) (string, error) {
	return configPath(name + ".json")
}

func Dir() (string, error) {
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		return filepath.Join(base, "joe"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".config", "joe"), nil
}

func SkillsDir() (string, error) {
	return configPath(skillsFolder)
}

func CodingSkillsDir() (string, error) {
	return configPath(codingSkillsFolder)
}

func SessionsDir() (string, error) {
	return configPath(sessionsFolder)
}

func DebugDir() (string, error) {
	return configPath(debugFolder)
}

func configPath(name string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, name), nil
}
