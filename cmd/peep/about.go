package main

import (
	"context"

	"github.com/urfave/cli/v3"
)

// Project metadata shown by `peep about`. Kept here as the one place that names
// the homepage, support contact, and license.
const (
	homepageURL = "https://github.com/cozybadgerde/peep"
	issuesURL   = "https://github.com/cozybadgerde/peep/issues"
	contactMail = "hello@cozybadger.de"
	licenseLine = "BSD 3-Clause (c) 2026 Daniel Schier"
)

// runAbout prints what Peep is, where it lives, and how to get help - the
// "what is this and who do I contact" a server operator asks of an unfamiliar
// binary. Static text only; no system probing.
func runAbout(_ context.Context, cmd *cli.Command) error {
	w := cmd.Root().Writer
	fprintf(w, "peep %s\n", version)
	fprintf(w, "%s\n\n", cmd.Root().Usage)
	fprintf(w, "Homepage:  %s\n", homepageURL)
	fprintf(w, "Issues:    %s\n", issuesURL)
	fprintf(w, "Contact:   %s\n", contactMail)
	fprintf(w, "License:   %s\n", licenseLine)
	return nil
}
