# apprun-showcase

Example CLI demonstrating [apprun](https://github.com/dowhaus/apprun) and
[appconf](https://github.com/dowhaus/appconf) with layered configuration,
subcommands, persistent flags, default dry-run mode (`--update` / `-u`),
structured `slog` logging, run summaries, piped stdin, and signal handling.

## Usage

```sh
go test -race -cover ./...

# Help & version (auto-registered on every command level)
go run ./cmd/showcase help
go run ./cmd/showcase sync help
go run ./cmd/showcase --version
go run ./cmd/showcase version

# Precedence: CLI flags > config file > env var > .env > default
# Default is dry-run; pass -u / --update to apply writes
SHOWCASE_ENV=from-env go run ./cmd/showcase --config showcase.yaml --env prod
SHOWCASE_ENV=from-env go run ./cmd/showcase --config showcase.yaml --env prod -u

# Multi-value plural flags
go run ./cmd/showcase sync --tags core net --limit 3 -u

# JSON summary on stdout (logs stay on stderr)
go run ./cmd/showcase sync --config showcase.json --summary-format json -u 2>/dev/null | jq .

# Panic recovery still flushes partial summary counts
go run ./cmd/showcase sync --crash-after 2 --summary-format json -u

# Piped stdin
printf "alpha\nbeta\n" | go run ./cmd/showcase pipe -U

# Signal handling (Ctrl-C cancels context and flushes summary)
go run ./cmd/showcase serve --interval 300ms
```

## License

BSD 2-Clause. See [LICENSE](LICENSE).
