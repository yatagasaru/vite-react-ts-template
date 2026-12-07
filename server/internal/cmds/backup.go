package cmds

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
)

// NewBackupCommand returns the backup group command over PocketBase's backup
// APIs (same code path as the admin UI). No restore subcommand: restore ends
// with app.Restart(), which would re-run the CLI command forever.
func NewBackupCommand(app core.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "backup",
		Short: "Create and list local backups of the data directory.",
	}

	command.AddCommand(newBackupCreateCommand(app))
	command.AddCommand(newBackupListCommand(app))
	return command
}

func newBackupCreateCommand(app core.App) *cobra.Command {
	return &cobra.Command{
		Use:   "create [name]",
		Short: "Create a backup of the current data directory.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()

			name := ""
			if len(args) > 0 && args[0] != "" {
				name = backupFileName(args[0])
			}

			backupsDir := filepath.Join(app.DataDir(), core.LocalBackupsDirName)
			before, err := listLocalBackups(backupsDir)
			if err != nil {
				return err
			}

			// Empty name: PocketBase auto-generates a timestamped one.
			if err := app.CreateBackup(cmd.Context(), name); err != nil {
				return err
			}

			after, err := listLocalBackups(backupsDir)
			if err != nil {
				return err
			}
			if created := newestNewBackup(before, after); created != nil {
				writef(out, "Created backup %s (%s)\n", created.name, humanBytes(created.size))
				return nil
			}
			if name != "" {
				writef(out, "Created backup %s\n", name)
				return nil
			}
			writef(out, "Backup created (not stored in the local backups dir)\n")
			return nil
		},
	}
}

func newBackupListCommand(app core.App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List local backups in the data directory.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()

			backups, err := listLocalBackups(filepath.Join(app.DataDir(), core.LocalBackupsDirName))
			if err != nil {
				return err
			}
			if len(backups) == 0 {
				writef(out, "No backups found.\n")
				return nil
			}

			sort.Slice(backups, func(i, j int) bool {
				return backups[i].modTime.After(backups[j].modTime)
			})

			nameWidth := 0
			for _, b := range backups {
				if len(b.name) > nameWidth {
					nameWidth = len(b.name)
				}
			}
			for _, b := range backups {
				writef(out, "%-*s  %8s  %s\n", nameWidth, b.name, humanBytes(b.size), b.modTime.Format("2006-01-02 15:04:05"))
			}
			return nil
		},
	}
}

// backupFileName normalizes a user-provided name to the flat "<name>.zip"
// convention the admin UI and its restore API expect.
func backupFileName(name string) string {
	name = filepath.Base(name)
	if !strings.HasSuffix(name, ".zip") {
		name += ".zip"
	}
	return name
}

type backupFile struct {
	name    string
	size    int64
	modTime time.Time
}

// listLocalBackups returns the zip files in dir; a missing dir counts as empty.
func listLocalBackups(dir string) ([]backupFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var backups []backupFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".zip") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		backups = append(backups, backupFile{name: entry.Name(), size: info.Size(), modTime: info.ModTime()})
	}
	return backups, nil
}

// newestNewBackup returns the backup present in after but not in before (the
// just-created file); nil when nothing new appeared locally.
func newestNewBackup(before, after []backupFile) *backupFile {
	prev := make(map[string]struct{}, len(before))
	for _, b := range before {
		prev[b.name] = struct{}{}
	}
	var created []backupFile
	for _, b := range after {
		if _, ok := prev[b.name]; !ok {
			created = append(created, b)
		}
	}
	if len(created) == 0 {
		return nil
	}
	sort.Slice(created, func(i, j int) bool {
		return created[i].modTime.After(created[j].modTime)
	})
	return &created[0]
}

func humanBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(1024), 0
	for m := n / 1024; m >= 1024; m /= 1024 {
		div *= 1024
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
