package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sandgorgon/9p/client"
)

// TestP9FSLockTellsContentionFromFailure: over 9P2000.u a held lock is
// os.ErrExist and any other failure is not, so withRefLock reports it
// at once. Over plain 9P2000 the server's error has no errno, so every
// failure is still contention.
func TestP9FSLockTellsContentionFromFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	for _, unix := range []bool{true, false} {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "ro"), 0o555); err != nil {
			t.Fatal(err)
		}
		var opts []client.Option
		if unix {
			opts = append(opts, client.WithUnixExtensions())
		}
		fs := NewP9(dialDirfs(t, root, opts...), "")

		if err := fs.Lock("lock"); err != nil {
			t.Fatal(err)
		}
		if err := fs.Lock("lock"); !errors.Is(err, os.ErrExist) {
			t.Errorf(".u=%v: Lock while held = %v, want os.ErrExist", unix, err)
		}

		err := fs.Lock("ro/lock")
		if err == nil {
			t.Fatalf(".u=%v: Lock in a read-only directory succeeded", unix)
		}
		if got := errors.Is(err, os.ErrExist); got == unix {
			t.Errorf(".u=%v: Lock in a read-only directory = %v; os.ErrExist %v, want %v", unix, err, got, !unix)
		}
		if unix && !errors.Is(err, os.ErrPermission) {
			t.Errorf("Lock in a read-only directory = %v, want os.ErrPermission", err)
		}

		err = fs.Lock("missing/lock")
		if unix && !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Lock in a missing directory = %v, want os.ErrNotExist", err)
		}
		if !unix && !errors.Is(err, os.ErrExist) {
			t.Errorf("plain: Lock in a missing directory = %v, want the os.ErrExist fallback", err)
		}
	}
}
