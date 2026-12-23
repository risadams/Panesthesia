package chromium

// candidates lists the commands Chrome and Edge install, in the order they are preferred.
// Chromium packages count as Chrome.
func candidates() []Installed {
	return []Installed{
		{"Chrome", "google-chrome-stable"},
		{"Chrome", "google-chrome"},
		{"Chrome", "chromium"},
		{"Chrome", "chromium-browser"},
		{"Edge", "microsoft-edge-stable"},
		{"Edge", "microsoft-edge"},
	}
}
