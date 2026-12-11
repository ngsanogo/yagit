package watch

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

// An event that arrives as the quiet period ends finds the timer fired and its
// announcement waiting for the mutex. Restarting that timer ran the
// announcement twice, so one burst read the whole history twice over.
func TestAnEventAsTheQuietPeriodEndsIsAnnouncedOnce(t *testing.T) {
	watcher, err := New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		if err := watcher.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	const window = 20 * time.Millisecond
	watcher.SetDebounceWindow(window)

	watcher.mutex.Lock()
	watcher.debounceLocked("repo-1")
	// Held across the window, as the event loop holds it handling an event:
	// the timer fires and its announcement blocks on the lock.
	time.Sleep(5 * window)
	watcher.debounceLocked("repo-1")
	watcher.mutex.Unlock()

	select {
	case <-watcher.Changes():
	case <-time.After(5 * time.Second):
		t.Fatal("no change announced")
	}
	select {
	case change := <-watcher.Changes():
		t.Fatalf("the same burst was announced twice, for %q", change.RepositoryID)
	case <-time.After(10 * window):
	}
}
