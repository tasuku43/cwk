package cli

import (
	"bytes"
	"context"
	"runtime/debug"
	"strings"
	"testing"
)

func TestResolvedVersion(t *testing.T) {
	for _, tt := range []struct {
		name, injected, path, version, want string
		missing                             bool
	}{
		{name: "release wins", injected: "1.2.3", path: modulePath, version: "v9.9.9", want: "1.2.3"},
		{name: "valid tag", injected: "dev", path: modulePath, version: "v0.4.0", want: "0.4.0"},
		{name: "prerelease", injected: "dev", path: modulePath, version: "v1.2.3-rc.1", want: "1.2.3-rc.1"},
		{name: "pseudo", injected: "dev", path: modulePath, version: "v0.0.0-20260101000000-abcdef123456", want: "0.0.0-20260101000000-abcdef123456"},
		{name: "development", injected: "dev", path: modulePath, version: "(devel)", want: "dev"},
		{name: "wrong module", injected: "dev", path: "example.com/other", version: "v1.2.3", want: "dev"},
		{name: "missing", injected: "dev", want: "dev", missing: true},
		{name: "bad numeric identifier", injected: "dev", path: modulePath, version: "v1.2.3-rc.01", want: "dev"},
		{name: "build metadata", injected: "dev", path: modulePath, version: "v1.2.3+meta", want: "dev"},
		{name: "escape", injected: "dev", path: modulePath, version: "v1.2.3\x1b[31m", want: "dev"},
		{name: "exact limit", injected: "dev", path: modulePath, version: "v1.2.3-" + strings.Repeat("a", 122), want: "1.2.3-" + strings.Repeat("a", 122)},
		{name: "oversize", injected: "dev", path: modulePath, version: "v1.2.3-" + strings.Repeat("a", 123), want: "dev"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var info *debug.BuildInfo
			if !tt.missing {
				info = &debug.BuildInfo{Main: debug.Module{Path: tt.path, Version: tt.version}}
			}
			if got := resolvedVersion(tt.injected, info); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestResolvedVersionRejectsReplacedMainModule(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.2.3", Replace: &debug.Module{Path: "example.com/replacement", Version: "v1.2.3"}}}
	if got := resolvedVersion("dev", info); got != "dev" {
		t.Fatalf("replaced module version = %q", got)
	}
}

func TestModuleVersionFallbackDoesNotInventCommit(t *testing.T) {
	var out, errOut bytes.Buffer
	command := newCLI(strings.NewReader(""), &out, &errOut, DefaultCatalog(), passingInspector("unused"))
	command.Version = resolvedVersion("dev", &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.2.3"}})
	if code := command.RunContext(context.Background(), []string{"version"}); code != ExitOK || out.String() != "cwk 1.2.3\n" {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
}
