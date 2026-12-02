// Package version holds the build identity that the linker fills in.
package version

// These are set by -ldflags at release time.
var (
	// Version is the semantic version without a leading v.
	Version = "dev"
	// Commit is the short commit hash.
	Commit = "none"
	// Date is the commit date.
	Date = "unknown"
)
