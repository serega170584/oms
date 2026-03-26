package database

import (
	"github.com/jackc/pgx/v5/pgconn"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	ConnName   string

	Options ConfigOptions
}

type ConfigOptions struct {
	// Retries default value 6 times
	Retries uint8
	// RetryTimeout default value 5 seconds
	RetryTimeout uint8
	// SessionAttr pgconn ValidateConnectFunc for support target_session_attrs. Nil means `any`
	SessionAttr pgconn.ValidateConnectFunc
}
