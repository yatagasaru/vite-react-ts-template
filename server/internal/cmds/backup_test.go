package cmds

import (
	"testing"
	"time"
)

func TestBackupFileName(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"myname", "myname.zip"},
		{"myname.zip", "myname.zip"},
		{"/tmp/elsewhere.zip", "elsewhere.zip"},
	} {
		if got := backupFileName(tc.in); got != tc.want {
			t.Fatalf("backupFileName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNewestNewBackup(t *testing.T) {
	old := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 11, 28, 11, 0, 0, 0, time.UTC)

	t.Run("returns the newly created backup", func(t *testing.T) {
		before := []backupFile{{name: "a.zip", modTime: old}}
		after := []backupFile{{name: "a.zip", modTime: old}, {name: "b.zip", modTime: newer}}
		got := newestNewBackup(before, after)
		if got == nil || got.name != "b.zip" {
			t.Fatalf("newestNewBackup() = %+v, want b.zip", got)
		}
	})

	t.Run("newest wins when several new files appear", func(t *testing.T) {
		after := []backupFile{
			{name: "a.zip", modTime: old},
			{name: "c.zip", modTime: newer},
			{name: "b.zip", modTime: old},
		}
		got := newestNewBackup(nil, after)
		if got == nil || got.name != "c.zip" {
			t.Fatalf("newestNewBackup() = %+v, want c.zip", got)
		}
	})

	t.Run("nil when an existing name was overwritten", func(t *testing.T) {
		before := []backupFile{{name: "a.zip", modTime: old}}
		after := []backupFile{{name: "a.zip", modTime: newer}}
		if got := newestNewBackup(before, after); got != nil {
			t.Fatalf("newestNewBackup() = %+v, want nil", got)
		}
	})
}

func TestHumanBytes(t *testing.T) {
	for _, tc := range []struct {
		in   int64
		want string
	}{
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{5 * 1024 * 1024, "5.0 MB"},
	} {
		if got := humanBytes(tc.in); got != tc.want {
			t.Fatalf("humanBytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
