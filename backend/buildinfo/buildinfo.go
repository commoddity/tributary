// Package buildinfo reports the binary version.
package buildinfo

// version is the stamp a release build sets with -ldflags -X.
var version = "dev"

// Version is the version this binary was built as, or "dev" when nothing
// stamped it. A debug bundle records it so a run can be traced to a commit.
func Version() string {
	if version == "" {
		return "dev"
	}
	return version
}
