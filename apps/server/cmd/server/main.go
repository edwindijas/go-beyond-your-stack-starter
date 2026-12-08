// Command server is the entry point of the backend HTTP server.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // lets time.LoadLocation work in minimal images

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app"
)

func main() {
	os.Exit(run())
}

// run builds and runs the App and returns the process exit code: 0 on a
// clean shutdown, 1 on any startup or runtime error.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a, err := app.New(ctx)
	if err != nil {
		log.Printf("failed to initialise app: %v", err)
		return 1
	}

	if err := a.Run(ctx); err != nil {
		log.Printf("server error: %v", err)
		return 1
	}
	return 0
}
