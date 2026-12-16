// Command cloudpilot is the CloudPilot command-line interface.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/om20an00/cloudpilot/cli"
)

// Set at build time via -ldflags.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Execute(ctx, version)
	stop()
	os.Exit(code)
}
