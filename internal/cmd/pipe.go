package cmd

import (
	"errors"

	"github.com/dowhaus/apprun"
	"github.com/dowhaus/apprun-showcase/internal/pipe"
)

func pipeCmd(c *apprun.Cmd) func() error {
	upper := c.RegisterBool("upper", "U", false, "uppercase piped lines")

	return func() error {
		if !c.HasPipedStdin() {
			return errors.New("pipe subcommand requires piped stdin (e.g. printf 'a\\nb\\n' | go run ./cmd/showcase pipe)")
		}
		lines, err := c.ReadStdinLines()
		if err != nil {
			return err
		}
		runner, err := pipe.New(c.Summary(), pipe.WithUpper(upper))
		if err != nil {
			return err
		}
		return runner.Run(c.Context(), lines)
	}
}
