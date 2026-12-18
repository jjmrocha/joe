package session

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStore(t *testing.T) {
	t.Run("saves sessions in the given folder, for the given repository, at the time its clock gives", func(t *testing.T) {
		// given
		dirs := testDirs(t)
		src := session(conversation())
		store := NewStore(dirs, "/work/other", func() time.Time { return exportedAt })
		// when
		err := store.ExportCommand(src).Run(&fakeContext{}, "")
		// then
		require.NoError(t, err)
		result, _ := readSession(t, dirs.Sessions, src.id)
		assert.Equal(t, "/work/other", result.Repo)
		assert.Equal(t, exportedAt.UTC().Truncate(time.Second), result.Exported)
	})
}
