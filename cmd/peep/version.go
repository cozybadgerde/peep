package main

import (
	"context"
	"io"

	"github.com/urfave/cli/v3"
)

func runVersion(_ context.Context, cmd *cli.Command) error {
	printVersion(cmd.Root().Writer)
	return nil
}

func printVersion(w io.Writer) {
	fprintln(w, "peep", version)
}
