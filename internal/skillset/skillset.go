package skillset

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/jjmrocha/ai-toolkit/skills"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/joe/internal/config"
)

const (
	AddressingFindings       = "addressing-findings"
	AnalyzeCode              = "analyze-code"
	Brainstorm               = "brainstorm"
	CodingDiscipline         = "coding-discipline"
	DesigningInterfaces      = "designing-interfaces"
	DesigningTopDown         = "designing-top-down"
	GuidingManualTesting     = "guiding-manual-testing"
	KnowledgeBase            = "knowledge-base"
	Research                 = "research"
	StyleChecker             = "style-checker"
	UsingSoftwareSpecialists = "using-software-specialists"
	WritingUnitTests         = "writing-unit-tests"
)

const NoSkill = "none"

var skillNames = []string{
	AddressingFindings,
	AnalyzeCode,
	Brainstorm,
	CodingDiscipline,
	DesigningInterfaces,
	DesigningTopDown,
	GuidingManualTesting,
	KnowledgeBase,
	Research,
	StyleChecker,
	UsingSoftwareSpecialists,
	WritingUnitTests,
}

func IsBuiltIn(name string) bool {
	return slices.Contains(skillNames, name)
}

func Load(dirs config.Dirs, extra []string) (*skills.Collection, error) {
	skillCollection := skills.NewCollection()

	ownProblems := addFrom(skillCollection, dirs.CodingSkills, skillNames)

	extraProblems := fn.Map(extra, func(skillName string) error {
		if IsBuiltIn(skillName) {
			return fmt.Errorf("%w: %s", ErrReservedSkill, skillName)
		}

		return skillCollection.Add(filepath.Join(dirs.Skills, skillName))
	})

	if err := errors.Join(slices.Concat(ownProblems, extraProblems)...); err != nil {
		return nil, err
	}

	if slices.Contains(skillCollection.Skills(), NoSkill) {
		return nil, fmt.Errorf("%w: %s", ErrReservedName, NoSkill)
	}

	return skillCollection, nil
}

func LoadBuiltIn(dirs config.Dirs, names ...string) (*skills.Collection, error) {
	skillCollection := skills.NewCollection()

	problems := addFrom(skillCollection, dirs.CodingSkills, names)

	if err := errors.Join(problems...); err != nil {
		return nil, err
	}

	return skillCollection, nil
}

func addFrom(skillCollection *skills.Collection, dir string, names []string) []error {
	return fn.Map(names, func(skillName string) error {
		return skillCollection.Add(filepath.Join(dir, skillName))
	})
}
