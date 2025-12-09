package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Template struct {
	gorm.Model
	UserID       string `gorm:"type:uuid;not null;index:idx_templates_user_id"`
	PreviewText  string `gorm:"type:text"`
	PreviewImage string `gorm:"type:text"`
	Description  string `gorm:"type:text"`
}

var AddTemplateFields = &gormigrate.Migration{
	ID: "20251209_002_add_template_fields",
	Migrate: func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			// Create the table if it doesn't exist
			if !tx.Migrator().HasTable(&Template{}) {
				if err := tx.Migrator().CreateTable(&Template{}); err != nil {
					return err
				}
				return nil
			}

			// Add new columns if they don't exist
			columns := map[string]string{
				"UserID":       "type:uuid;not null",
				"PreviewText":  "type:text",
				"PreviewImage": "type:text",
				"Description":  "type:text",
			}

			for column := range columns {
				if !tx.Migrator().HasColumn(&Template{}, column) {
					if err := tx.Migrator().AddColumn(&Template{}, column); err != nil {
						return err
					}
				}
			}

			// Create index if it doesn't exist
			if !tx.Migrator().HasIndex(&Template{}, "idx_templates_user_id") {
				if err := tx.Migrator().CreateIndex(&Template{}, "UserID"); err != nil {
					return err
				}
			}

			return nil
		})
	},
	Rollback: func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			// Drop the index
			if tx.Migrator().HasIndex(&Template{}, "idx_templates_user_id") {
				if err := tx.Migrator().DropIndex(&Template{}, "UserID"); err != nil {
					return err
				}
			}

			// Drop columns
			columnsToDrop := []string{"UserID", "PreviewText", "PreviewImage", "Description"}
			for _, column := range columnsToDrop {
				if tx.Migrator().HasColumn(&Template{}, column) {
					if err := tx.Migrator().DropColumn(&Template{}, column); err != nil {
						return err
					}
				}
			}

			return nil
		})
	},
}
