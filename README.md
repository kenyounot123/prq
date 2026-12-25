# PRQ

PRQ is a keyboard-first terminal dashboard for the open pull requests you
authored across a selected set of GitHub repositories.

## What PRQ does

PRQ restores pull request context without making you keep a browser dashboard
open. It shows open pull requests authored by the current GitHub user, grouped
by what you can do about them: ready to merge, blocked, waiting on review, and
drafts. Ready comes first. Each pull request takes one row. A fixed `why` column
right after the PR label says why it can merge (`✓ approved`, `no review
needed`), what is waiting (`review required`, `◌ checks pending`), or which
check is blocking it. Checkboxes let you select a subset to copy, and the header
and footer show the selection.

The dashboard only queries the organization and repository allowlist chosen
during setup; it does not scan local checkouts or discover other repositories.
Run `prq setup` to replace the selection.

On terminals 132 columns and wider, a compact inspector card beside the list
follows the highlighted pull request. It shows its review state, check state,
and the names of failing checks. The dashboard fills the terminal width between
one-column page margins: the list takes the remaining space beside the fixed
37-column inspector, and the `why` column stays anchored next to the PR label
instead of drifting to the far right. Descriptions still live in GitHub: press
`o` to open the highlighted pull request.

The dashboard displays cached results immediately, refreshes from GitHub in the
background, and keeps usable cached data visible if a refresh fails.

![PRQ filling a 220-column terminal](docs/assets/prq-wide.svg)

Below 132 columns the inspector is hidden and the list uses the full width.
Press `d` to open the same inspector as a detail page. The header drops the
open count and then lower-priority group counts, and the footer drops hints
before it truncates:

![PRQ at 80 columns with the narrow list layout](docs/assets/prq-narrow.svg)

## Status: macOS-only v1

PRQ v1 supports macOS. It uses the macOS `pbcopy` and `open` commands for
clipboard and browser actions.

Version 1 does not include:

- GitHub mutations such as comments, reviews, labels, assignments, state
  changes, merges, or edits
- Slack API or webhook integration
- Reminder tracking or scheduled notifications
- AI-generated summaries
- A general-purpose `list`, `copy`, or `open` subcommand
- A native menu-bar or SwiftUI application
- Linux or Windows support
- GitHub Enterprise Server support
- Dashboard search or filtering
- Automatic local-repository discovery
- Multiple organizations in one configuration
- Recently merged or closed pull requests
- Reviewer-specific status
- Rich Markdown rendering of pull request descriptions
- Homebrew distribution

## Prerequisites: Go 1.26 and authenticated gh

You need:

- macOS
- Go 1.26
- [GitHub CLI](https://cli.github.com/) available as `gh`
- An authenticated GitHub CLI session with access to the organization and
  repositories you want to view

Check authentication with:

```bash
gh auth status --hostname github.com
```

If needed, authenticate before starting PRQ:

```bash
gh auth login
```

## Install: go install github.com/kenyounot123/prq/cmd/prq@latest

```bash
go install github.com/kenyounot123/prq/cmd/prq@latest
```

Ensure the Go binary directory is on your `PATH`, then confirm the installation:

```bash
prq --version
```

## First run

Run:

```bash
prq
```

When no valid configuration exists, PRQ starts setup automatically. Choose one
GitHub organization, then select one or more repositories. After the prompts
succeed, PRQ atomically commits the selection and opens the dashboard. Cleanup
of an older cache is best effort: every cache is bound to the normalized
selection that produced it, so PRQ ignores a leftover cache rather than showing
pull requests from a different configuration.

Run `prq setup` whenever you want to replace the organization and repository
selection. The available command surface is:

```text
prq
prq setup
prq export [--org ORG] [--account LOGIN]
prq --help
prq --version
```

PRQ does not run `gh auth login` for you.

## Export for scripts

`prq export` fetches your open pull requests once, prints them as JSON, and
exits. It never opens the dashboard and never writes the cache, so scripts and
other dashboards can use the same data PRQ shows.

```sh
prq export                                         # configured organization and repositories
prq export --org other-org                         # every repository in other-org
prq export --org other-org --account other-login   # with another gh account's token
```

`--account` uses the token of a `gh` account you are already logged in to, for
that one command only. It never runs `gh auth switch`, so the active account in
your other terminals stays the same. Each pull request includes its repository,
number, title, body, URL, branch, draft state, review state, check state, the
names of any failing checks, how many checks ran, and timestamps.

## Keyboard controls

| Key | Action |
| --- | --- |
| `↑` / `↓` | Move the highlighted pull request |
| `Space` | Check or uncheck the highlighted pull request |
| `a` | Check all pull requests |
| `Esc` | Clear all checkboxes |
| `o` | Open the highlighted pull request in the default browser |
| `c` | Copy checked pull request URLs; when none are checked, copy the highlighted URL |
| `C` | Copy all pull request URLs |
| `r` | Refresh from GitHub |
| `d` | Toggle the review/checks inspector (a right rail at 132+ columns, a detail page below that) |
| `?` | Toggle full key help |
| `q` | Quit |

Moving the highlight does not change any checkboxes or the selection. The
inspector follows the highlighted pull request and is on by default when the
terminal is wide enough; `d` toggles it. Checkboxes stay checked after copying
and refreshing; PRs that disappear from the refreshed list are removed from the
selection. Selections last for the current session. The header shows `N picked`,
and the footer shows whether `c` will copy a URL or selected URLs.

Selected and bulk copy follow the grouped dashboard order (ready to merge,
blocked, waiting on review, then drafts) and produce one URL per line:

```text
https://github.com/acme/api/pull/184
```

Descriptions are not included in copied text.

## Data and privacy

PRQ stores two private, versioned JSON files:

- Configuration: `~/Library/Application Support/prq/config.json`
- Cache: `~/Library/Caches/prq/pull-requests.json`

The paths are derived from Go's platform directory APIs. Configuration contains
the selected organization and repository allowlist. The cache contains the last
successful normalized pull request result and its fetch time. Neither file
contains a GitHub token. Writes use a temporary file and atomic rename, with
user-only permissions where the platform supports them.

PRQ also writes copied text to the system clipboard. Opening a pull request
delegates its validated `https://github.com` URL to the macOS browser.

## Read-only GitHub guarantee

PRQ shells out to your authenticated `gh`; it does not persist or log GitHub
tokens. The only token it reads is the one `prq export --account` asks `gh auth
token` for, which it passes to its own `gh` subprocesses and then discards. The GitHub boundary exposes only authentication status and fixed,
named GraphQL `query` documents. User-controlled values are passed as GraphQL
variables, never inserted into operation text.

Every `gh` invocation is checked against an allowlist. The runner accepts only
`gh auth status` and the fixed PRQ GraphQL queries (plus the one
`gh auth token --user` lookup for `--account`), and refuses mutation
operations, unrecognized documents, flags, or variables. Tests enumerate the
queries and inspect subprocess arguments to preserve this invariant. GraphQL
uses HTTP POST as transport, but every operation is a read-only `query`.

PRQ writes only to its local configuration, local cache, and the system
clipboard. Opening a URL is a local browser action, not a GitHub API write.

## Development

The complete test suite uses fixtures and fake `gh`, `pbcopy`, and `open`
executables. It requires no GitHub credentials and performs no external writes.

```bash
go mod download
gofmt -w .
go vet ./...
go test ./...
go build ./cmd/prq
```

CI runs formatting, vet, race-enabled tests, and a build on macOS.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) for the local
workflow and review expectations. By participating, you agree to follow the
[Code of Conduct](CODE_OF_CONDUCT.md). Please report security concerns according
to [SECURITY.md](SECURITY.md).

## License

PRQ is available under the [MIT License](LICENSE).
