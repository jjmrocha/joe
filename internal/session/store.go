package session

import (
	"time"

	"github.com/jjmrocha/joe/internal/config"
)

type Store struct {
	dirs     config.Dirs
	repoPath string
	now      func() time.Time
}

func NewStore(dirs config.Dirs, repoPath string, now func() time.Time) *Store {
	return &Store{dirs: dirs, repoPath: repoPath, now: now}
}
