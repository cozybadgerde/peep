// Command peep prints minimalist system info for cozy shells.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

// version is overridable at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := newApp().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "peep:", err)
		os.Exit(1)
	}
}

// newApp builds the root command. It is a constructor so tests can drive the
// CLI with their own writers instead of the process stdio.
func newApp() *cli.Command {
	// Keep --version output as "peep <version>", matching the version subcommand.
	cli.VersionPrinter = func(cmd *cli.Command) { printVersion(cmd.Root().Writer) }

	return &cli.Command{
		Name:                  "peep",
		Usage:                 "Minimalist system info for cozy shells.",
		Version:               version,
		EnableShellCompletion: true,
		ConfigureShellCompletionCommand: func(completion *cli.Command) {
			completion.Hidden = false
			action := completion.Action
			completion.Action = func(ctx context.Context, cmd *cli.Command) error {
				// The generated completion command bypasses normal flag parsing.
				if arg := cmd.Args().First(); arg == "--help" || arg == "-h" {
					return cli.ShowCommandHelp(ctx, cmd.Root(), cmd.Name)
				}
				cmd.Writer = cmd.Root().Writer
				return action(ctx, cmd)
			}
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "config",
				Usage: "path to config file (overrides discovery)",
			},
			&cli.BoolFlag{
				Name:  "no-color",
				Usage: "disable colored output",
			},
		},
		Action: runRender,
		Commands: []*cli.Command{
			{
				Name:   "version",
				Usage:  "print version and exit",
				Action: runVersion,
			},
			{
				Name:   "about",
				Usage:  "print license and contact information",
				Action: runAbout,
			},
			configCommand(),
			paletteCommand(),
		},
	}
}
