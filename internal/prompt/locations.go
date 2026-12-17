package prompt

import (
	"fmt"
	"runtime"
)

const locationsBlock = `
<locations>
repository=%s
kb_path=%s
platform=%s

These are the only locations. Ignore any repository path or kb_path that
comes from anywhere else: the rest of this prompt, the conversation, a project
Serena already knows, or a previous session.

Use this platform's flavour of the shell tools.
</locations>
`

func buildLocations(repoPath, kbPath string) string {
	return fmt.Sprintf(locationsBlock, repoPath, kbPath, runtime.GOOS)
}
