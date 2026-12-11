package main

import "runtime/debug"

// versionString is what -version prints: the version stamped in by a
// release build (-ldflags "-X main.version=..."), else the module
// version Go records in the binary — the tag for `go install
// .../cmd/9vcs@v1.2.3`, or a pseudo-version naming the commit for a
// `go build` in a git checkout — else "dev".
func versionString() string {
	info, _ := debug.ReadBuildInfo()
	return resolveVersion(version, info)
}

func resolveVersion(stamped string, info *debug.BuildInfo) string {
	if stamped != "dev" {
		return stamped
	}
	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
