package cmd

import (
	"context"
	"fmt"
	"oms_project/cmd/internal/dbseeder"
	"oms_project/internal/formatters"
	dbmigrator "oms_project/internal/infrastructure/database/db_migrator"
	camundamigrator "oms_project/internal/pkg/camunda/camunda_migrator"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"oms_project/internal/box"
	"oms_project/internal/config"
)

//nolint:contextcheck
func Execute(ctx context.Context) error {
	rootCmd := &cobra.Command{ //nolint:exhaustruct
		Use:           "oms",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cfg, err := config.FromEnv()
	if err != nil {
		return fmt.Errorf("Execute: failed to read config: %w", err)
	}

	envBox, err := box.New(ctx, cfg)
	if err != nil {
		return fmt.Errorf("Execute: create box: %w", err)
	}

	defer shutdown(ctx, envBox)

	// camunda migrator
	rootCmd.AddCommand(camundamigrator.NewCommand(formatters.ProjectOMSConfigToCamundaConfig(&cfg.Camunda)))
	// database migrator
	rootCmd.AddCommand(dbmigrator.NewCommand(formatters.EnvToMasterDBConfig(&cfg.DBConfig.MasterDBConfig), cfg.DBConfig.MigrationPath))
	// dbseeder
	rootCmd.AddCommand(dbseeder.NewCommand(cfg))

	err = rootCmd.ExecuteContext(ctx)
	if err != nil {
		return fmt.Errorf("Execute: rootCmd.ExecuteContext: %w", err)
	}

	return nil
}

func shutdown(ctx context.Context, envBox *box.Env) {
	_, cancel := context.WithTimeout(context.Background(), 30*time.Second) //nolint:mnd
	defer cancel()

	var shutdownWg sync.WaitGroup

	shutdownOtherFunc := []func(){}

	shutdownWg.Add(len(shutdownOtherFunc))

	for _, shutdown := range shutdownOtherFunc {
		go shutdown()
	}

	shutdownWg.Wait()
}
