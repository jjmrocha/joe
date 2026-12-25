package agents

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/tools"
)

type ToolSet int

const (
	Coding ToolSet = iota
	CodingReadOnly
	Date
	Shell
	KnowledgeBase
	KnowledgeBaseReadOnly
	Web
	Library
)

const kbToolPrefix = "kbase"

var (
	codingTools  = packs.CodingTools
	webTools     = packs.WebTools
	libraryTools = packs.LibraryTools
)

func openToolSets(ctx context.Context, toolBox *tools.ToolBox, env Env, sets []ToolSet) ([]packs.ToolPack, error) {
	var opened []packs.ToolPack

	for _, set := range sets {
		pack, err := openToolSet(ctx, toolBox, env, set)
		if err != nil {
			closePacks(opened)
			return nil, err
		}

		opened = append(opened, pack)
	}

	return opened, nil
}

func openToolSet(ctx context.Context, toolBox *tools.ToolBox, env Env, set ToolSet) (packs.ToolPack, error) {
	switch set {
	case Coding, CodingReadOnly:
		pack, err := codingTools(ctx, toolBox, packs.CodingConfig{Project: env.RepoPath, ReadOnly: set == CodingReadOnly, NoToolPrefix: true})
		return wrapOpenError("coding tools", pack, err)
	case Date:
		pack, err := packs.DateTools(toolBox)
		return wrapOpenError("date tools", pack, err)
	case Shell:
		pack, err := packs.ShellTools(toolBox, packs.ShellConfig{Dir: env.RepoPath})
		return wrapOpenError("shell tools", pack, err)
	case KnowledgeBase, KnowledgeBaseReadOnly:
		pack, err := packs.FileTools(toolBox, packs.FileConfig{Path: env.KBPath, ReadOnly: set == KnowledgeBaseReadOnly, ToolPrefix: kbToolPrefix})
		return wrapOpenError("knowledge-base tools", pack, err)
	case Web:
		pack, err := webTools(ctx, toolBox, packs.WebConfig{NoToolPrefix: true})
		return wrapOpenError("web tools", pack, err)
	case Library:
		pack, err := libraryTools(ctx, toolBox, packs.LibraryConfig{NoToolPrefix: true})
		return wrapOpenError("library tools", pack, err)
	default:
		panic(fmt.Sprintf("unknown tool set %d", set))
	}
}

func wrapOpenError(name string, pack packs.ToolPack, err error) (packs.ToolPack, error) {
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	return pack, nil
}
