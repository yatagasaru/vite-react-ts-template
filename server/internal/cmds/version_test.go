package cmds

import (
	"strings"
	"testing"
)

func TestAppVersion(t *testing.T) {
	t.Run("stamped version is used verbatim", func(t *testing.T) {
		if got := AppVersion("v1.2.3"); got != "v1.2.3" {
			t.Fatalf("AppVersion() = %q, want %q", got, "v1.2.3")
		}
	})
}

func TestVersionString(t *testing.T) {
	t.Run("composes stamped version with the pinned pocketbase module", func(t *testing.T) {
		got := VersionString("v1.2.3")
		if !strings.HasPrefix(got, "v1.2.3 (pocketbase v") {
			t.Fatalf("VersionString() = %q, want it to start with %q", got, "v1.2.3 (pocketbase v")
		}
	})
}

func TestPBVersion(t *testing.T) {
	// The test binary is built from this module, which pins pocketbase.
	if got := PBVersion(); got != "v0.42.3" {
		t.Fatalf("PBVersion() = %q, want %q", got, "v0.42.3")
	}
}
