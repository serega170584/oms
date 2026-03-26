package box

import (
	"context"

	"oms_project/internal/config"
)

type Env struct{}

func New(ctx context.Context, cfg *config.Config) (*Env, error) {
	return &Env{}, nil
}
