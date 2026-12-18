// Package version holds the build-time reed release version.
package version

// Version is stamped at build time via:
//
//	-ldflags "-s -w -X github.com/Jiksi/reed/apps/server/internal/version.Version=X.Y.Z"
//
// A plain `go build` without ldflags reports "0.0.0-dev".
var Version = "0.0.0-dev"
