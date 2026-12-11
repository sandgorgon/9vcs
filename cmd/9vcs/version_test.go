package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	mod := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	tests := []struct {
		name    string
		stamped string
		info    *debug.BuildInfo
		want    string
	}{
		{"release build", "v0.17.0", mod("(devel)"), "v0.17.0"},
		{"stamp wins over module", "v0.17.0", mod("v0.16.0"), "v0.17.0"},
		{"go install", "dev", mod("v0.17.0"), "v0.17.0"},
		{"checkout", "dev", mod("(devel)"), "dev"},
		{"no module version", "dev", mod(""), "dev"},
		{"no build info", "dev", nil, "dev"},
	}
	for _, tt := range tests {
		if got := resolveVersion(tt.stamped, tt.info); got != tt.want {
			t.Errorf("%s: resolveVersion = %q, want %q", tt.name, got, tt.want)
		}
	}
}
