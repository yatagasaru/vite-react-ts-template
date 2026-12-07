package cmds

import (
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"

	"app/server/internal/envcfg"
)

// NewInfoCommand returns the support-info command: versions and the effective
// configuration in one paste-able block.
func NewInfoCommand(app core.App, stampedVersion string) *cobra.Command {
	dir := app.DataDir()
	// Stat now: Execute() bootstraps (creating the dir) before RunE.
	_, statErr := os.Stat(dir)
	dirExisted := statErr == nil

	return &cobra.Command{
		Use:   "info",
		Short: "Print versions and the effective configuration for support reports.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()

			dirState := "existed"
			if !dirExisted {
				dirState = "created on bootstrap"
			}
			pbv := PBVersion()
			if pbv == "" {
				pbv = "(unknown)"
			}
			devMode := "off"
			if app.IsDev() {
				devMode = "on"
			}
			httpAddr, httpSource := envcfg.HTTPAddrWithDefault()

			writef(out, "app version:      %s\n", AppVersion(stampedVersion))
			writef(out, "pocketbase:       %s\n", pbv)
			writef(out, "data dir:         %s (%s)\n", dir, dirState)
			writef(out, "listen address:   %s (%s)\n", httpAddr, httpSource)
			writef(out, "spa source:       %s\n", spaSource())
			writef(out, "dev mode:         %s\n", devMode)
			return nil
		},
	}
}

// HasDiskSPA reports whether a ./pb_public directory exists in the CWD, which
// overrides the embedded SPA assets.
func HasDiskSPA() bool {
	info, err := os.Stat("./pb_public")
	return err == nil && info.IsDir()
}

func spaSource() string {
	if HasDiskSPA() {
		return "disk override"
	}
	return "embedded"
}
