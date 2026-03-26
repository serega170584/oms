package main

import (
	"context"
	"github.com/spf13/cobra"
	"oms_project/cmd"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancelFn := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGQUIT,
	)

	defer cancelFn()

	cobra.CheckErr(cmd.Execute(ctx))
}
