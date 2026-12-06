package instructions

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/jjmrocha/joe/internal/xmltag"
)

var stripClosingTags = xmltag.ClosingTagStripper("user-instructions", "block")

func Load(kind Kind, paths Paths) ([]Block, error) {
	return read(kind.files(paths))
}

func LoadRepository(kind Kind, repoPath string) ([]Block, error) {
	return read(kind.repositoryFiles(repoPath))
}

func read(files []string) ([]Block, error) {
	var blocks []Block

	for _, path := range files {
		content, err := os.ReadFile(path) //nolint:gosec // kind.files builds every path from fixed names and caller roots
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}

			return nil, err
		}

		blocks = append(blocks, Block{
			Path:    path,
			Content: sanitize(content),
		})
	}

	return blocks, nil
}

func sanitize(content []byte) string {
	str := string(content)
	body := strings.TrimRight(str, "\n")
	return stripClosingTags(body)
}
