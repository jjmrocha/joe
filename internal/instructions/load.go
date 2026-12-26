package instructions

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jjmrocha/joe/internal/xmltag"
)

var stripClosingTags = xmltag.ClosingTagStripper("user-instructions", "block")

func Load(kind Kind, paths Paths) ([]Block, error) {
	user, err := read([]string{kind.userFile(paths)}, readFile)
	if err != nil {
		return nil, err
	}

	repository, err := LoadRepository(kind, paths.Repo)
	if err != nil {
		return nil, err
	}

	return append(user, repository...), nil
}

func LoadRepository(kind Kind, repoPath string) ([]Block, error) {
	root, err := os.OpenRoot(repoPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}

		return nil, err
	}

	defer func() { _ = root.Close() }()

	return read(kind.repositoryFiles(repoPath), func(path string) ([]byte, error) {
		return root.ReadFile(filepath.Base(path))
	})
}

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path) //nolint:gosec // kind.userFile builds the path from a fixed name and a caller root
}

func read(files []string, readFile func(string) ([]byte, error)) ([]Block, error) {
	var blocks []Block

	for _, path := range files {
		content, err := readFile(path)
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
