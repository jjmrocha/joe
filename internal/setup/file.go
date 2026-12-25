package setup

import (
	"errors"
	"io/fs"
	"os"
)

func createFile(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // callers pass fixed names under the config folder
	if err != nil {
		return err
	}

	_, writeErr := file.Write(content)

	err = errors.Join(writeErr, file.Close())
	if err != nil {
		_ = os.Remove(path)
	}

	return err
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return err == nil, err
}
