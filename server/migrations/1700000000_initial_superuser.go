package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	// Seed the default superuser so the template login works out of the box.
	m.Register(func(app core.App) error {
		superusers, err := app.FindCollectionByNameOrId("_superusers")
		if err != nil {
			return err
		}

		record := core.NewRecord(superusers)
		record.Set("email", "admin@local.gg")
		record.Set("password", "admin123")

		return app.Save(record)
	}, func(app core.App) error {
		record, err := app.FindAuthRecordByEmail("_superusers", "admin@local.gg")
		if err != nil {
			return nil
		}

		return app.Delete(record)
	})
}
