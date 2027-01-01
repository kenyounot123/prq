<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
  <img alt="prq" src="docs/assets/wordmark-light.svg" height="84">
</picture>

**See which of your pull requests you can merge right now.**

<br>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/dashboard-dark.svg">
  <img alt="prq showing nine open pull requests: three ready to merge in a green lane, then three blocked, two waiting on review and one draft" src="docs/assets/dashboard-light.svg">
</picture>

</div>

<br>

prq is a terminal dashboard for your open GitHub pull requests, sorted by what you can do next.

```bash
go install github.com/kenyounot123/prq/cmd/prq@latest
```

You need macOS, Go 1.26, and [`gh`](https://cli.github.com/) signed in with `gh auth login`. Your Go binary directory must be on your `PATH`.

Run `prq`. The first run asks for one organization and the repositories to watch, and prq queries only those. Run `prq setup` to change them.

## What can I merge?

The green lane. It stays on screen while the other groups scroll beneath it. When nothing is ready, the lane says so.

<p>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/ready-dark.svg">
  <img alt="The ready lane with three pull requests, two approved and one that needs no review" src="docs/assets/ready-light.svg">
</picture>
</p>

## What is stopping the rest?

The column beside each PR number tells you. A single failing check is named in the row.

<p>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/blocked-dark.svg">
  <img alt="Three blocked pull requests: one failing lint / PR Title, one with three failing checks, one with changes requested" src="docs/assets/blocked-light.svg">
</picture>
</p>

Press <kbd>d</kbd> for the review state and the failing checks by name. At 132 columns and wider, this card stays open beside the list.

<p>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/inspector-dark.svg">
  <img alt="The inspector for web#96, listing its three failing checks by name" src="docs/assets/inspector-light.svg">
</picture>
</p>

## How do I ask for a review?

Select pull requests with <kbd>Space</kbd>, then press <kbd>c</kbd>. prq copies one URL per line, ready to paste into a message.

<p>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/selection-dark.svg">
  <img alt="Two pull requests checked, with the footer offering to copy or open both" src="docs/assets/selection-light.svg">
</picture>
</p>

## Can it change anything on GitHub?

No. prq calls `gh` with a fixed set of read-only queries and refuses everything else. It does not store your token.

## Reference

<details>
<summary><b>All keys</b></summary>

| Key | Action |
| --- | --- |
| <kbd>↑</kbd> <kbd>↓</kbd> | Move the highlight |
| <kbd>Space</kbd> | Check or uncheck the highlighted pull request |
| <kbd>a</kbd> | Check all |
| <kbd>Esc</kbd> | Uncheck all |
| <kbd>o</kbd> | Open the highlighted pull request in the browser |
| <kbd>O</kbd> | Open every checked pull request in the browser |
| <kbd>c</kbd> | Copy checked URLs, or the highlighted one when none are checked |
| <kbd>C</kbd> | Copy all URLs |
| <kbd>r</kbd> | Refresh from GitHub |
| <kbd>d</kbd> | Show or hide the inspector |
| <kbd>?</kbd> | Show or hide help |
| <kbd>q</kbd> | Quit |

</details>

<details>
<summary><b>Commands</b></summary>

```text
prq                                          open the dashboard
prq setup                                    choose the organization and repositories
prq export [--org ORG] [--account LOGIN]     print your pull requests as JSON
prq --help
prq --version
```

`prq export` prints the same data the dashboard shows and exits. It does not write the cache. With `--org`, it covers every repository in that organization.

```bash
prq export --org other-org --account other-login
```

`--account` uses the token of another account that `gh` is already signed in to, for that command only. Your active account stays the same.

</details>

<details>
<summary><b>Files on disk</b></summary>

| File | Contents |
| --- | --- |
| `~/Library/Application Support/prq/config.json` | The organization and repositories you chose |
| `~/Library/Caches/prq/pull-requests.json` | The last successful result and when it was fetched |

Neither file contains a GitHub token. prq shows the cached result first, then refreshes from GitHub. If a refresh fails, the cached result stays on screen with the error under the header.

</details>

<details>
<summary><b>Not in version 1</b></summary>

- Linux, Windows, or GitHub Enterprise Server
- Homebrew
- More than one organization at a time
- Search or filtering
- Notifications or Slack integration
- Merged or closed pull requests
- Pull request descriptions

</details>

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT License](LICENSE)
