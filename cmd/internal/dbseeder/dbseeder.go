package dbseeder

import (
	"fmt"
	"oms_project/internal/config"
	"oms_project/internal/formatters"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"oms_project/internal/infrastructure/database"
)

const sqlDir = "./cmd/internal/dbseeder/sql"

func NewCommand(cfg *config.Config) *cobra.Command {
	return &cobra.Command{ //nolint:exhaustruct
		Use:  "dbseeder",
		RunE: walker(cfg, sqlDir),
	}
}

func walker(cfg *config.Config, path string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, _ []string) error {
		ctx := cmd.Context()

		dbConn, err := database.NewConnection(ctx, formatters.EnvToMasterDBConfig(&cfg.DBConfig.MasterDBConfig))
		if err != nil {
			return fmt.Errorf("dbseeder.walker: %w", err)
		}

		defer database.CloseConnection(dbConn)

		// все sql файлы пройти
		err = filepath.Walk(path, func(path string, info os.FileInfo, _ error) error {
			if !info.IsDir() && strings.HasSuffix(info.Name(), ".sql") {
				content, readErr := os.ReadFile(path)
				if readErr != nil {
					return fmt.Errorf("execution file error: %w", readErr)
				}

				queries := strings.Split(string(content), ";") //nolint:modernize

				for _, query := range queries {
					// Execute query
					_, execErr := dbConn.Exec(cmd.Context(), query)
					if execErr != nil {
						return fmt.Errorf("execution query = [ %s ] error: %w", query, execErr)
					}
				}
			}

			return nil
		})
		if err != nil {
			return fmt.Errorf("dbseeder.walker: filepath.Walk : %w", err)
		}

		return nil
	}
}
