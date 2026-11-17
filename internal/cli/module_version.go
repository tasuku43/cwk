package cli

import (
	"regexp"
	"runtime/debug"
	"strings"
)

const modulePath = "github.com/tasuku43/cwk"

var moduleVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-([0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*))?$`)

// ResolveVersion selects validated Go module metadata only when release metadata is absent.
func ResolveVersion(injected string) string {
	info, _ := debug.ReadBuildInfo()
	return resolvedVersion(injected, info)
}

func resolvedVersion(injected string, info *debug.BuildInfo) string {
	if injected != "dev" {
		return injected
	}
	if info == nil || info.Main.Path != modulePath || info.Main.Replace != nil || !strings.HasPrefix(info.Main.Version, "v") {
		return "dev"
	}
	value := strings.TrimPrefix(info.Main.Version, "v")
	if len(value) == 0 || len(value) > 128 {
		return "dev"
	}
	match := moduleVersionPattern.FindStringSubmatch(value)
	if match == nil {
		return "dev"
	}
	for _, identifier := range strings.Split(match[5], ".") {
		if len(identifier) < 2 || identifier[0] != '0' {
			continue
		}
		numeric := true
		for _, c := range identifier {
			if c < '0' || c > '9' {
				numeric = false
				break
			}
		}
		if numeric {
			return "dev"
		}
	}
	return value
}
