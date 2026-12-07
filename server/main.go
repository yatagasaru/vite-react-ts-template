package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/cmd"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"

	"app/server/internal/cmds"
	"app/server/internal/envcfg"

	_ "app/server/migrations"
)

//go:embed all:pb_public
var embeddedPublic embed.FS

// version is the ldflags -X main.version target.
var version = "(untracked)"

func main() {
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir: envcfg.DataDir(),
	})
	app.RootCmd.Version = cmds.VersionString(version)

	// Go migrations only; migratecmd is registered for its `migrate`
	// subcommands (automigrate stays off). Schema edits happen live in the
	// admin UI, then `mise run db:generate` snapshots them from dev_migrations
	// into server/migrations.
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		TemplateLang: migratecmd.TemplateLangGo,
		Dir:          "dev_migrations",
	})

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		// SPA catch-all: a ./pb_public dir next to the binary wins over the
		// embedded assets. PB's own routes are more specific and win over this
		// pattern; unknown /api/* paths must return PB's JSON 404, not HTML.
		embedded, err := fs.Sub(embeddedPublic, "pb_public")
		if err != nil {
			return err
		}
		e.Router.GET("/{path...}", func(e *core.RequestEvent) error {
			if strings.HasPrefix(e.Request.URL.Path, "/api/") {
				return apis.NewNotFoundError("", nil)
			}
			if cmds.HasDiskSPA() {
				return apis.Static(os.DirFS("./pb_public"), true)(e)
			}
			return apis.Static(embedded, true)(e)
		})
		return e.Next()
	})

	cmds.RegisterHelp(app.RootCmd)
	app.RootCmd.AddCommand(cmds.NewInfoCommand(app, version))
	app.RootCmd.AddCommand(cmds.NewBackupCommand(app))
	app.RootCmd.AddCommand(cmd.NewSuperuserCommand(app))

	serveCmd := cmd.NewServeCommand(app, true)
	if addr := envcfg.HTTPAddr(); addr != "" {
		// Set before Execute: Flags() only gains "http" at execute time.
		_ = serveCmd.PersistentFlags().Set("http", addr)
	}
	app.RootCmd.AddCommand(serveCmd)

	if err := app.Execute(); err != nil {
		log.Fatal(err)
	}
}
