// flair asks Flair's cloud API about a home's rooms, vents and pucks and
// drives them; the command is internal/cli.
package main

import (
	"context"
	"os"
	"time"

	"github.com/mycophonic/primordium/app"
	"github.com/mycophonic/primordium/app/shutdown"
	"go.farcloser.world/xhttp"

	"github.com/duncanite/go-flair/internal/cli"
)

// requestTimeout bounds one request to Flair's servers.
const requestTimeout = 30 * time.Second

func main() {
	app.Main(&app.Options{Name: "flair"}, func(ctx context.Context) error {
		// The strictest Flair's servers take: TLS 1.2, and the keys a
		// public authority issues.
		client := xhttp.NewClient(xhttp.Config{TLS: xhttp.Legacy, Certificates: xhttp.AnyKeys})
		client.Timeout = requestTimeout

		if code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, client, os.Getenv); code != cli.ExitOK {
			return shutdown.ExitError(code)
		}

		return nil
	})
}
