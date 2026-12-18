package setup

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/instructions"
)

var (
	modelPattern  = regexp.MustCompile(`^[a-zA-Z0-9._:/-]+$`)
	keyEnvPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	researchTools = []string{"donsetch", "npx"}
	lookPath      = exec.LookPath
)

type answers struct {
	instructions        instructions.Kind
	provider            llm.Provider
	models              config.Models
	apiKeyEnv           string
	kbPath              string
	classifierProvider  decision.Provider
	classifierModel     string
	classifierAPIKeyEnv string
	researchTools       bool
}

func EnsureProfile(dirs config.Dirs, in io.Reader, out io.Writer) error {
	found, err := exists(dirs.Profile(config.DefaultProfile))
	if err != nil {
		return err
	}

	if found {
		return nil
	}

	if err := os.MkdirAll(dirs.Config, 0o750); err != nil {
		return err
	}

	if err := writeProfile(dirs, in, out); err != nil {
		return err
	}

	if err := os.MkdirAll(dirs.Skills, 0o750); err != nil {
		return err
	}

	return instructions.CreateAgentsFile(dirs.Config)
}

func writeProfile(dirs config.Dirs, in io.Reader, out io.Writer) error {
	if err := printIntro(dirs, out); err != nil {
		return err
	}

	given, err := askProfile(bufio.NewReader(in), out)
	if err != nil {
		return err
	}

	given.researchTools = fn.All(researchTools, func(tool string) bool {
		_, lookErr := lookPath(tool)
		return lookErr == nil
	})

	content, err := renderProfile(given)
	if err != nil {
		return err
	}

	return createFile(dirs.Profile(config.DefaultProfile), content)
}

func askProfile(in *bufio.Reader, out io.Writer) (answers, error) {
	var given answers

	var err error

	given.provider, err = askChoice(in, out, "Provider", config.Providers())
	if err != nil {
		return given, err
	}

	given.models.Simple, err = askMatching(in, out, "Simple model", modelPattern)
	if err != nil {
		return given, err
	}

	given.models.Standard, err = askMatching(in, out, "Standard model", modelPattern)
	if err != nil {
		return given, err
	}

	given.models.Complex, err = askMatching(in, out, "Complex model", modelPattern)
	if err != nil {
		return given, err
	}

	if given.provider != llm.ProviderOllama && given.provider != llm.ProviderLlamaCpp {
		given.apiKeyEnv, err = askMatching(in, out, "Name of the API key variable", keyEnvPattern)
		if err != nil {
			return given, err
		}
	}

	given.instructions, err = askChoice(in, out, "Instructions", instructions.Kinds())
	if err != nil {
		return given, err
	}

	_, _ = fmt.Fprintln(out)

	given.kbPath, err = askKBPath(in, out)
	if err != nil {
		return given, err
	}

	_, _ = fmt.Fprintln(out)

	if err = askClassifier(in, out, &given); err != nil {
		return given, err
	}

	return given, nil
}

func askKBPath(in *bufio.Reader, out io.Writer) (string, error) {
	wanted, err := askChoice(in, out, "Knowledge base", []string{"yes", "no"})
	if err != nil {
		return "", err
	}

	if wanted == "no" {
		return "", nil
	}

	return askPath(in, out, "Knowledge base folder")
}

func askClassifier(in *bufio.Reader, out io.Writer, given *answers) error {
	var err error

	given.classifierProvider, err = askChoice(in, out, "Classifier provider", config.ClassifierProviders())
	if err != nil {
		return err
	}

	given.classifierModel, err = askMatching(in, out, "Classifier model name", modelPattern)
	if err != nil {
		return err
	}

	if given.classifierProvider == decision.ProviderOllama || given.classifierProvider == decision.ProviderLlamaCpp {
		return nil
	}

	given.classifierAPIKeyEnv, err = askMatching(in, out, "Name of the classifier API key variable", keyEnvPattern)

	return err
}

func renderProfile(given answers) ([]byte, error) {
	cfg := config.Config{
		Instructions: given.instructions,
		KBPath:       given.kbPath,
		LLM: config.LLM{
			Provider:  given.provider,
			APIKeyEnv: given.apiKeyEnv,
			Models:    given.models,
		},
		Skills: []string{},
		MCPs:   map[string]config.MCP{},
		MCPsOn: []string{},
		Classifier: config.Classifier{
			Provider:  given.classifierProvider,
			APIKeyEnv: given.classifierAPIKeyEnv,
			Model:     given.classifierModel,
		},
		Subagents: config.Subagents{
			Explorer:   config.Subagent{Enabled: true},
			Reviewer:   config.Subagent{Enabled: true},
			Researcher: config.Subagent{Enabled: given.researchTools},
		},
	}

	return json.MarshalIndent(cfg, "", "  ")
}

func askChoice[T ~string](in *bufio.Reader, out io.Writer, question string, options []T) (T, error) {
	names := strings.Join(fn.Map(options, func(option T) string { return string(option) }), ", ")

	return askUntilValid(in, out, fmt.Sprintf("%s [%s]: ", question, names), func(answer string) (T, error) {
		if slices.Contains(options, T(answer)) {
			return T(answer), nil
		}

		return "", fmt.Errorf("%q is not one of: %s", answer, names)
	})
}

func askPath(in *bufio.Reader, out io.Writer, question string) (string, error) {
	return askUntilValid(in, out, question+": ", func(answer string) (string, error) {
		path := expandHome(answer)
		if filepath.IsAbs(path) && isDir(path) {
			return path, nil
		}

		return "", fmt.Errorf("%q is not an existing folder", answer)
	})
}

func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}

	return filepath.Join(home, strings.TrimPrefix(path, "~"))
}

func isDir(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

func askMatching(in *bufio.Reader, out io.Writer, question string, pattern *regexp.Regexp) (string, error) {
	return askUntilValid(in, out, question+": ", func(answer string) (string, error) {
		if pattern.MatchString(answer) {
			return answer, nil
		}

		return "", fmt.Errorf("%q is not a valid answer", answer)
	})
}

func askUntilValid[T any](in *bufio.Reader, out io.Writer, prompt string, parse func(answer string) (T, error)) (T, error) {
	for {
		answer, err := readAnswer(in, out, prompt)
		if err != nil {
			var zero T
			return zero, err
		}

		value, rejected := parse(answer)
		if rejected == nil {
			return value, nil
		}

		_, _ = fmt.Fprintln(out, rejected)
	}
}

func readAnswer(in *bufio.Reader, out io.Writer, prompt string) (string, error) {
	_, _ = fmt.Fprint(out, prompt)

	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return "", ErrNoAnswer
	}

	return strings.TrimSpace(line), nil
}

func printIntro(dirs config.Dirs, out io.Writer) error {
	_, err := fmt.Fprintf(out, `
    ╔═══╗ ╔═══════╗ ╔═══════╗ 
    ╚═╗ ║ ║ ╔═══╗ ║ ║ ╔═════╝ 
      ║ ║ ║ ║   ║ ║ ║ ╚═══╗   
╔═╗   ║ ║ ║ ║   ║ ║ ║ ╔═══╝   
║ ╚═══╝ ║ ║ ╚═══╝ ║ ║ ╚═════╗ 
╚═══════╝ ╚═══════╝ ╚═══════╝

First run: a few questions to set up your profile, saved to

  %s

which you can edit later. Then joe clones its skills into

  %s

`, dirs.Profile(config.DefaultProfile), dirs.CodingSkills)

	return err
}
