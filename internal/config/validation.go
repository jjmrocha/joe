package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/sets"
)

var bareNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var (
	providers           = sets.New(llm.ProviderOpenRouter, llm.ProviderOllama, llm.ProviderAnthropic, llm.ProviderLlamaCpp)
	classifierProviders = sets.New(decision.ProviderOpenRouter, decision.ProviderOllama, decision.ProviderLlamaCpp)
	keylessProviders    = sets.New(string(llm.ProviderOllama), string(llm.ProviderLlamaCpp))
)

func Providers() []llm.Provider {
	return slices.Sorted(providers.Values())
}

func ClassifierProviders() []decision.Provider {
	return slices.Sorted(classifierProviders.Values())
}

func RequiresAPIKey[P ~string](provider P) bool {
	return !keylessProviders.Contains(string(provider))
}

func isBareName(name string) bool {
	return bareNamePattern.MatchString(name)
}

func validate(cfg *Config) error {
	var problems []error

	if err := cfg.Instructions.Validate(); err != nil {
		problems = append(problems, err)
	}

	if cfg.KBPath != "" && !filepath.IsAbs(cfg.KBPath) {
		problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidKBPath, cfg.KBPath))
	}

	problems = append(problems, validateLLM(cfg.LLM)...)
	problems = append(problems, validateClassifier(cfg.Classifier)...)

	for _, skillName := range cfg.Skills {
		if !isBareName(skillName) {
			problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidSkillName, skillName))
		}
	}

	for _, name := range cfg.MCPsOn {
		if _, ok := cfg.MCPs[name]; !ok {
			problems = append(problems, fmt.Errorf("%w: %s", ErrUnknownMCP, name))
		}
	}

	return errors.Join(problems...)
}

func validateLLM(cfg LLM) []error {
	var problems []error

	if !providers.Contains(cfg.Provider) {
		problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidProvider, cfg.Provider))
	}

	problems = append(problems, validateModels(cfg.Models)...)

	if apiKeyMissing(cfg.Provider, cfg.APIKeyEnv) {
		problems = append(problems, fmt.Errorf("%w: %s", ErrMissingAPIKey, cfg.APIKeyEnv))
	}

	return problems
}

func validateModels(models Models) []error {
	var problems []error

	levels := []struct {
		name  string
		model string
	}{
		{"simple", models.Simple},
		{"standard", models.Standard},
		{"complex", models.Complex},
	}

	for _, level := range levels {
		if level.model == "" {
			problems = append(problems, fmt.Errorf("llm.models.%s: %w", level.name, ErrMissingModel))
		}
	}

	return problems
}

func validateClassifier(cfg Classifier) []error {
	var problems []error

	if !classifierProviders.Contains(cfg.Provider) {
		problems = append(problems, fmt.Errorf("classifier: %w: %s", ErrInvalidClassifierProvider, cfg.Provider))
	}

	if cfg.Model == "" {
		problems = append(problems, fmt.Errorf("classifier: %w", ErrMissingModel))
	}

	if apiKeyMissing(cfg.Provider, cfg.APIKeyEnv) {
		problems = append(problems, fmt.Errorf("classifier: %w: %s", ErrMissingAPIKey, cfg.APIKeyEnv))
	}

	return problems
}

func apiKeyMissing[P ~string](provider P, envName string) bool {
	if string(provider) == string(llm.ProviderOllama) {
		return false
	}

	if envName == "" {
		return RequiresAPIKey(provider)
	}

	return os.Getenv(envName) == ""
}
