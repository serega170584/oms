package formatters

import (
	"github.com/jackc/pgx/v5/pgconn"
	"oms_project/internal/infrastructure/database"

	"oms_project/internal/config"
)

func EnvToMasterDBConfig(cfg *config.MasterDBConfig) *database.Config {
	return &database.Config{
		DBHost:     cfg.Host,
		DBPort:     cfg.Port,
		DBName:     cfg.Name,
		DBUser:     cfg.User,
		DBPassword: cfg.Password,
		ConnName:   cfg.ConnName,
		Options: database.ConfigOptions{
			Retries:      cfg.Retries,
			RetryTimeout: cfg.RetryTimeout,
			SessionAttr:  pgconn.ValidateConnectTargetSessionAttrsReadWrite,
		},
	}
}
