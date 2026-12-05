package cmd

import (
	"time"

	"github.com/dowhaus/apprun"
	"github.com/dowhaus/apprun-showcase/internal/serve"
)

func serveCmd(c *apprun.Cmd) func() error {
	interval := c.RegisterDuration("interval", "i", 500*time.Millisecond, "heartbeat interval")

	return func() error {
		runner, err := serve.New(interval, c.Summary())
		if err != nil {
			return err
		}
		return runner.Run(c.Context())
	}
}
