# ensure-push

Find out and report all the dirty repositories.

![](./demo.png)

Recursively scan a directory tree for git repositories and report the ones that need attention, such as repositories with no remote, or with local commits that have not been pushed.

## Install

```sh
# with nix flake
nix run github:abiriadev/ensure-push -- --help

# with go
go install github.com/abiriadev/ensure-push@latest
```

## Usage

```
ensure-push [flags] [paths...]
```

Scans each `PATH` (default: the current directory) recursively for git repositories and prints those matching the filter.

```sh
# Everything needing attention under the current directory
ensure-push

# Only repositories with no remote configured
ensure-push --filter no-remote ~/code

# Repositories with a remote but unpushed/untracked branches
ensure-push --filter unpushed,no-upstream ~/code

# Every repository, machine-readable
ensure-push --all -o json ~/code | jq '.[] | select(.dirty)'

# Just the paths (e.g. to feed another command)
ensure-push -q ~/code
```

## Filter categories

A repository is tagged with one or more categories; `--filter` selects on them.

| Category      | Meaning                                                                        |
| ------------- | ------------------------------------------------------------------------------ |
| `no-remote`   | No remotes configured.                                                         |
| `no-upstream` | Has a remote, but some local branch tracks nothing.                            |
| `unpushed`    | A branch is ahead of its upstream (local commits not pushed).                  |
| `behind`      | A branch is behind its upstream (needs `--fetch` to be current).               |
| `diverged`    | A branch is both ahead and behind.                                             |
| `dirty`       | Uncommitted changes / untracked files in the working tree.                     |
| `clean`       | Has a remote, all branches pushed, working tree clean.                         |
| `attention`   | Default. Union of `no-remote`, `no-upstream`, `unpushed`, `diverged`, `dirty`. |
| `all`         | Every repository, regardless of state.                                         |

Note that it works offline by default; ahead/behind is computed against the local remote-tracking refs. Pass `--fetch` to update remotes first (network); this is required for `behind` to be meaningful.

## Flags

ilkajfka

| Flag                   | Description                                             | Default        |
| ---------------------- | ------------------------------------------------------- | -------------- |
| `-f, --filter strings` | Categories to show (comma-separated or repeated).       | `attention`    |
| `-a, --all`            | Show every repository (alias for `--filter all`).       |                |
| `-d, --max-depth int`  | Max directory depth to descend; `-1` = unlimited.       | `-1`           |
| `-j, --jobs int`       | Repositories inspected concurrently.                    | number of CPUs |
| `-o, --output string`  | Output format: `table`, `json`, `paths`.                | `table`        |
| `--fetch`              | Fetch remotes before computing status (network access). |                |
| `--include-hidden`     | Descend into hidden directories.                        |                |
| `--exclude strings`    | Glob patterns of paths to skip (repeatable).            |                |
| `-q, --quiet`          | Print only matching repo paths (same as `-o paths`).    |                |
| `-v, --verbose`        | Show per-branch ahead/behind detail.                    |                |
| `--no-color`           | Disable colored output.                                 |                |

## Exit codes

| Code | Meaning                                             |
| ---- | --------------------------------------------------- |
| `0`  | Scan completed; no repositories matched the filter. |
| `1`  | Scan completed; one or more repositories matched.   |
| `2`  | Usage error.                                        |
| `3`  | Fatal error (e.g. a root path does not exist).      |

The `0`/`1` split makes `ensure-push` convenient in git hooks and CI:

```sh
ensure-push -q || echo "you have repositories with unpushed work"
```

## Developing

```sh
nix build .#ensure-push
./result/bin/ensure-push
```

## License

[MIT](./LICENSE)
