package cmd

import (
	"github.com/dowhaus/apprun"
	"github.com/dowhaus/apprun-showcase/internal/get"
	"github.com/dowhaus/apprun-showcase/internal/set"
	"github.com/dowhaus/apprun-showcase/internal/sync"
)

func syncCmd(c *apprun.Cmd) func() error {
	return func() error {
		env := c.GetString("env")
		update := c.GetBool("update")
		tags := c.GetStrings("tags")
		limit := c.GetInt("limit")
		delay := c.GetDuration("delay")
		crashAfter := c.GetInt("crash-after")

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
			c.Summary(),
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
