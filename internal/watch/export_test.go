package watch

import "time"

// SetDebounceWindow widens the quiet period for a test that must tell one
// burst from two, where 100 ms is less than a loaded machine can stall for.
func (w *Watcher) SetDebounceWindow(window time.Duration) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.window = window
}
