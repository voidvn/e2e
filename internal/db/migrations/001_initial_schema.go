package migrations

import (
	_ "time"

	authModels "s4s-backend/internal/modules/auth/models"
	connectionModels "s4s-backend/internal/modules/connection/models"
	notificationModels "s4s-backend/internal/modules/notification/models"
	subscriptionModels "s4s-backend/internal/modules/subscription/models"
	workflowModels "s4s-backend/internal/modules/workflow/models"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var InitialSchema = []*gormigrate.Migration{
	{
		ID: "20251117_001_initial_schema",
		Migrate: func(db *gorm.DB) error {

			return db.Transaction(func(tx *gorm.DB) error {
				// Enable required extensions
				if err := tx.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
					return err
				}
				if err := tx.Exec("CREATE EXTENSION IF NOT EXISTS \"pgcrypto\"").Error; err != nil {
					return err
				}

				return tx.AutoMigrate(
					// 1. Users (no dependencies)
					&authModels.User{},

					// 2. Subscriptions (depends on users)
					&subscriptionModels.Subscription{},

					// 3. Notification Settings (depends on users)
					&notificationModels.NotificationSettings{},

					// 4. Connections (depends on users)
					&connectionModels.Connection{},

					// 5. Workflows (depends on users)
					&workflowModels.Workflow{},

					// 6. Executions (depends on workflows)
					&workflowModels.Execution{},

					// 7. Templates (no dependencies)
					&workflowModels.Template{},
				)
			})
		},
		Rollback: func(db *gorm.DB) error {
			return db.Transaction(func(tx *gorm.DB) error {
				tables := []string{
					"notifications",
					"templates",
					"executions",
					"workflows",
					"connections",
					"subscriptions",
					"users",
				}

				for _, table := range tables {
					if err := tx.Migrator().DropTable(table); err != nil {
						return err
					}
				}

				// Drop extensions
				tx.Exec("DROP EXTENSION IF EXISTS \"pgcrypto\"")
				return tx.Exec("DROP EXTENSION IF EXISTS \"uuid-ossp\"").Error
			})
		},
	},
}
