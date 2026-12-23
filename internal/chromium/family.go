package chromium

import "time"

// waitOrKill returns once the family has gone. The browser's own process is the last to matter
// but not the last to go: a helper that is still there can be holding a file in the profile,
// and the next browser needs it.
func waitOrKill(f *family, patience time.Duration) {
	for deadline := time.Now().Add(patience); f.alive(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			f.kill()
			// Being ended takes a moment too, but never this long.
			for last := time.Now().Add(2 * time.Second); f.alive() && time.Now().Before(last); {
				time.Sleep(10 * time.Millisecond)
			}
			return
		}
	}
}
