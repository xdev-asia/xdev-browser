package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A container killed without a clean shutdown keeps its socket files. The wait
// must not pass on such a dead file: the wrapper would then ask a supervisord
// that is not listening yet to start Xorg, and that request is lost for good.
func TestWaitForSocketIgnoresStaleSocket(t *testing.T) {
	// Not t.TempDir(): its path can exceed the length limit of a unix socket.
	dir, err := os.MkdirTemp("/tmp", "wrapper")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "s.sock")

	stale, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	stale.SetUnlinkOnClose(false)
	stale.Close()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the stale socket file should still be there: %v", err)
	}

	const delay = 200 * time.Millisecond
	listening := make(chan net.Listener, 1)
	go func() {
		time.Sleep(delay)
		_ = os.Remove(path)
		l, err := net.Listen("unix", path)
		if err != nil {
			t.Error(err)
		}
		listening <- l
	}()

	start := time.Now()
	waitForSocket(path, 5*time.Second)
	waited := time.Since(start)
	if l := <-listening; l != nil {
		defer l.Close()
	}
	if waited < delay {
		t.Errorf("returned after %s, before anything listened on the socket", waited)
	}
	if waited > 2*time.Second {
		t.Errorf("returned after %s, long after the socket was listening", waited)
	}
}
