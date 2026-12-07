package cmds

import (
	"github.com/spf13/cobra"
)

// RegisterHelp swaps PocketBase's hidden help stub for newHelpCommand and
// overrides the root HelpFunc so `app help`, bare `app`, and `--help`/-h print
// the same custom listing.
func RegisterHelp(root *cobra.Command) {
	defaultHelp := root.HelpFunc()
	helpCmd := newHelpCommand(root)
	root.SetHelpCommand(helpCmd)
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd != root {
			defaultHelp(cmd, args)
			return
		}
		// helpCmd as target so the listing skips it, matching `app help`.
		printRootHelp(helpCmd, root)
	})
}

// newHelpCommand replaces cobra's default help command, which PocketBase
// hides. No args prints a compact reference; with a command arg it delegates
// to that command's default cobra help.
func newHelpCommand(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:   "help [command]",
		Short: "Show the command reference or help for a specific command.",
		// The returned error propagates to main's log.Fatal; keep cobra from
		// also printing this command's usage on it.
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				printRootHelp(cmd, root)
				return nil
			}
			target, _, err := root.Find(args)
			if err != nil {
				return err
			}
			target.InitDefaultHelpFlag()
			target.InitDefaultVersionFlag()
			return target.Help()
		},
	}
}

func printRootHelp(cmd *cobra.Command, root *cobra.Command) {
	out := cmd.OutOrStdout()
	name := root.Name()

	writef(out, "%s - full-stack web application\n\n", name)
	writef(out, "Usage:\n  %s [command]\n\n", name)

	writef(out, "Commands:\n")
	for _, c := range root.Commands() {
		if c.Hidden || c == cmd {
			continue
		}
		writef(out, "  %-10s %s\n", c.Name(), c.Short)
	}

	writef(out, "\nGlobal Flags:\n")
	writef(out, "%s", root.PersistentFlags().FlagUsages())

	writef(out, "\nConfiguration:\n")
	writef(out, "  All PocketBase flags are supported; \"%s help serve\" is the full reference.\n", name)
	writef(out, "  %-15s listen address, e.g. 0.0.0.0:8090 (env: APP_HTTP or PORT; default 127.0.0.1:8090)\n", "--http <addr>")
	writef(out, "  %-15s data directory (env: APP_DIR; default follows the invocation path)\n", "--dir <path>")
	writef(out, "  %-15s automatic HTTPS via Let's Encrypt (ports 80/443, HTTP -> HTTPS redirect)\n", "serve <domain>")
	writef(out, "  Precedence: flags > env vars > defaults.\n")

	writef(out, "\nExamples:\n  %s serve\n  %s serve --http=0.0.0.0:8090\n  %s superuser upsert\n", name, name, name)
	writef(out, "\nUse \"%s help [command]\" for more information about a command.\n", name)
}
