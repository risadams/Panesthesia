// Package version exposes the application version.
package version

// Version is set by every build, to what scripts/version.mjs works out (docs/RELEASING.md):
//
//	-ldflags "-X github.com/risadams/panesthesia/internal/version.Version=0.1.0"
//
// This is what a build says before the first release, and one that nothing set it for.
var Version = "0.1.0-dev"
