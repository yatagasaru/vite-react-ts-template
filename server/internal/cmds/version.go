// Package cmds implements the app commands registered on the PocketBase root
// command: help, info, and backup.
package cmds

import "runtime/debug"

const pbModulePath = "ganigeorgiev.com/pocketbase/pocketbase"

// AppVersion resolves the app version for display: the ldflags-stamped value,
// or the build's VCS revision (+"-dirty") for unstamped builds.
func AppVersion(stamped string) string {
	if stamped != "" && stamped != "(untracked)" {
		return stamped
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return stamped
	}
	var rev string
	var dirty bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return stamped
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "-dirty"
	}
	return rev
}

// PBVersion returns the PocketBase module version the binary was built against.
func PBVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, d := range bi.Deps {
		if d.Path == pbModulePath {
			return d.Version
		}
	}
	return ""
}

// VersionString composes the --version string, e.g.
// "v1.2.3 (pocketbase v0.42.3)".
func VersionString(stamped string) string {
	v := AppVersion(stamped)
	if pbv := PBVersion(); pbv != "" {
		return v + " (pocketbase " + pbv + ")"
	}
	return v
}
