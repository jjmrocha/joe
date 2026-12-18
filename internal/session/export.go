package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/jjmrocha/ai-toolkit/llm"
)

func (s *Store) export(src Source, msgs []llm.Message) (string, error) {
	info := src.ModelInfo()
	session := file{
		Session:  src.SessionID(),
		Exported: s.now().UTC().Truncate(time.Second),
		Repo:     s.repoPath,
		Provider: string(info.Provider),
		Model:    info.Name,
		Effort:   string(src.Effort()),
		Messages: toMessages(msgs),
	}

	if err := writeJSON(s.dirs.Sessions, session.Session, &session); err != nil {
		return "", err
	}

	return session.Session, nil
}

func writeJSON(dir, name string, content any) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	out, err := os.CreateTemp(dir, name+".*.tmp")
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)

	err = errors.Join(encoder.Encode(content), out.Close())
	if err == nil {
		err = os.Rename(out.Name(), filepath.Join(dir, name+".json"))
	}

	if err != nil {
		_ = os.Remove(out.Name())
	}

	return err
}
