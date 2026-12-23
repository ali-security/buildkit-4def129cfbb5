//go:build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tmpdir := t.TempDir()
	root := filepath.Join(tmpdir, "executor")
	require.NoError(t, os.MkdirAll(root, 0o700))
	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}

	// container ids may come from a frontend and are used as the bundle
	// directory below the executor root, so path traversal must be rejected.
	for _, id := range []string{"..", "../escape", "a/../../escape", "abc-123"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
	}

	_, err := os.Lstat(filepath.Join(tmpdir, "escape"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
