# Contributing to PRQ

Thanks for helping improve PRQ. Please read the
[Code of Conduct](CODE_OF_CONDUCT.md) before participating.

## Development environment

PRQ v1 is developed and tested on macOS with Go 1.26. Runtime use requires an
authenticated GitHub CLI, but the automated test suite uses local fakes and
does not require GitHub credentials.

Fork and clone the repository, then install dependencies:

```bash
go mod download
```

## Make a change

Keep changes focused and follow the existing package boundaries. Add or update
tests for every behavior change. New dependencies should have a concrete
benefit that reduces application code or risk.

GitHub access is intentionally read-only. Any change to `internal/github`, its
interfaces, GraphQL documents, command arguments, or related tests requires an
explicit review of the read-only query guard. PRQ must never gain a GitHub write
path. GraphQL variables must remain separate from fixed query documents.

## Check your work

Run these commands before opening a pull request:

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./cmd/prq
```

CI also runs the test suite with the race detector:

```bash
go test -race ./...
```

## Change how the dashboard looks

After an intended visual change, update the text and color golden files and
check their diff:

```bash
UPDATE_GOLDEN=1 go test ./internal/tui
```

The README screenshots use invented pull requests from `internal/demo`.
Regenerate them with [freeze](https://github.com/charmbracelet/freeze)
installed:

```bash
./scripts/screenshots.sh
```

To view one screen in your terminal, pass a scenario name, a width, a height, and
`dark` or `light`:

```bash
go run ./internal/demo/preview focus-ready 100 20 dark
```

### Glance check

To test whether the dashboard answers its question at a glance, hand the
keyboard to someone who has never seen PRQ and run:

```bash
go run ./internal/demo/glance
```

It asks "Which pull request can you merge?" about five screens of invented pull
requests, in a terminal at least 80 columns by 24 rows. Say nothing about
colors, groups, or keys beforehand. It times each screen until they press Enter,
then checks the number they type. A good result is five right answers, a first
look under 10 seconds, and a median under 3. Those limits are a starting point,
not a standard. A wrong answer matters more than a slow one: ask what they
looked at.

## Open a pull request

Describe the user-visible result and the tests you ran. Call out any change
that touches GitHub access, local storage, subprocess execution, clipboard
content, or URL handling. Keep logs and screenshots free of personal
organizations, repositories, usernames, tokens, and local paths.
