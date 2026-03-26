package dbmigrator

import (
	"fmt"
	"oms_project/internal/infrastructure/database"

	"github.com/spf13/cobra"
)

func NewCommand(cfg *database.Config, migrationPath string) *cobra.Command {
	var mg *migrator

	cmd := &cobra.Command{ //nolint:exhaustruct
		Use:   "migrate <action>",
		Short: "migrate cmd is used for database migration",
		Long:  "migrate cmd is used for database migration: migrate < up | down >",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			dbConn, err := database.NewConnection(cmd.Context(), cfg)
			if err != nil {
				return fmt.Errorf("migrate: database.NewConnection: %w", err)
			}

			mg, err = newMigrator(cmd.Context(), dbConn, migrationPath)
			if err != nil {
				return fmt.Errorf("migrate: newMigrator: %w", err)
			}

			return nil
		},
	}

	updCommand := &cobra.Command{ //nolint:exhaustruct
		Use:   "up",
		Short: "migrate up",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return mg.Up(cmd.Context())
		},
	}

	downCommand := &cobra.Command{ //nolint:exhaustruct
		Use:   "down",
		Short: "migrate down",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return mg.down(cmd.Context())
		},
	}

	cmd.AddCommand(updCommand)
	cmd.AddCommand(downCommand)

	return cmd
}
