package cmd

import (
	"log/slog"
	"time"

	"github.com/dowhaus/apprun"
	"github.com/dowhaus/apprun-showcase/internal/get"
	"github.com/dowhaus/apprun-showcase/internal/set"
	"github.com/dowhaus/apprun-showcase/internal/sync"
)

// RootCmd registers persistent flags, defer/summary hooks, and subcommands.
func RootCmd(c *apprun.Cmd) func() error {
	tags := c.RegisterPersistentStrings("tags", "t", nil, "filter items by tag")
	limit := c.RegisterPersistentInt("limit", "l", 0, "max items to process (0 = all)")
	delay := c.RegisterPersistentDuration("delay", "", 10*time.Millisecond, "simulated work delay per item")
	crashAfter := c.RegisterPersistentInt("crash-after", "", 0, "panic after N items to test summary recovery")

	c.AddSubCommand("sync", "fetch items via internal/get and apply via internal/set", syncCmd)
	c.AddSubCommand("pipe", "transform piped stdin lines and report summary", pipeCmd)
	c.AddSubCommand("serve", "tick until SIGINT/SIGTERM to demonstrate context cancellation", serveCmd)

	sum := c.AddSummary("showcase")
	sum.SetShouldEmail(func(s apprun.SummarySnapshot) bool {
		return s.Counters["applied"] > 0 || s.Counters["lines"] > 0 || s.Error != "" || len(s.Errors) > 0
	})
	c.Defer(func() {
		slog.Debug("root deferred cleanup finished")
	})

	// Default root behavior runs the sync flow when no subcommand is given.
	return func() error {
		env := c.GetString("env")
		update := c.GetBool("update")

		getter, err := get.New(get.NewSampleFeed(), get.WithTagFilter(tags), get.WithLimit(limit))
		if err != nil {
			return err
		}
		setter, err := set.New(set.NewWriterSink(c.Stderr()), set.WithUpdate(update))
		if err != nil {
			return err
		}
		runner, err := sync.New(
			getter,
			setter,
			sum,
			sync.WithUpdate(update),
			sync.WithTags(tags),
			sync.WithDelay(delay),
			sync.WithCrashAfter(crashAfter),
		)
		if err != nil {
			return err
		}
		return runner.Run(c.Context(), env)
	}
}
