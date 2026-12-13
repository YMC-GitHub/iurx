# iurx

Alpine apk mirror source switcher.

`iurx` lists, switches, and restores Alpine `apk` mirror sources. It supports
both preset mirrors and custom URLs, backs up the original repositories file
before switching, and runs `apk update` after a successful change.

- Language: Go (single `main` package)
- Platform: Alpine / Linux
- Binary fallback name: `iurx`

---

## Features

- **List presets** — show the supported preset mirrors
  (`aliyun qinghua ustc huawei tencent alpine`)
- **Show current** — print the current `/etc/apk/repositories`
- **Use a preset** — switch to a preset mirror by name
- **Use a custom URL** — switch to any custom mirror URL (multi-line supported)
- **Restore default** — restore from the backup, or fall back to the official
  Alpine mirror if no backup exists
- **Automatic backup** — the original repositories file is backed up to
  `/etc/apk/repositories.backup` before any change
- **Auto `apk update`** — runs `apk update` after a successful change
- **Dry-run everywhere** — preview file content and commands without writing

---

## Installation

```bash
# Build from source
go build -o iurx .

# Or install into $GOBIN / $GOPATH/bin
go install .
```

The tool must run on Alpine (or a compatible environment) and requires the
`apk` command. It reads `/etc/alpine-release` to detect the Alpine version and
uses the first two segments (e.g. `3.20`).

> **Note:** Writing to `/etc/apk/repositories` and running `apk update`
> typically require root. Run with `sudo` (or as root) as needed.

---

## Usage

```
iurx --cmd <command> [options]
iurx help <command>
```

### Commands

| Command | Description |
|---|---|
| `repo/list` | List the supported preset mirrors |
| `repo/current` | Show the current mirror sources |
| `repo/use` | Use a preset mirror (`--name`) |
| `repo/set` | Use a custom mirror (`--url`) |
| `repo/restore` | Restore the default mirror from backup |

### Shared options

| Option | Description | Default |
|---|---|---|
| `-c, --cmd <cmd>` | Command to run | `repo/list` |
| `--name <name>` | Preset mirror name (used by `repo/use`) | — |
| `--url <url>` | Custom mirror URL (used by `repo/set`, multi-line supported) | — |
| `--dry-run` | Preview only, do not write or execute | `false` |
| `-h, --help` | Show help | — |
| `-v, --version` | Show version | — |
| `--author` | Show author | — |

### Preset mirror names

`aliyun` · `qinghua` · `ustc` · `huawei` · `tencent` · `alpine`

Each preset generates two lines (`main` and `community`) for the detected
Alpine version, e.g.:

```
https://mirrors.aliyun.com/alpine/v3.20/main
https://mirrors.aliyun.com/alpine/v3.20/community
```

---

## Examples

### List presets

```bash
iurx --cmd repo/list
```

### Show the current mirror

```bash
iurx --cmd repo/current
```

### Use a preset mirror

```bash
# Use the Tsinghua mirror
iurx --cmd repo/use --name qinghua

# Preview only
iurx --cmd repo/use --name aliyun --dry-run
```

### Use a custom mirror

```bash
# Single line
iurx --cmd repo/set --url "https://example.com/alpine/v3.20/main"

# Multiple lines
iurx --cmd repo/set --url "https://example.com/alpine/v3.20/main
https://example.com/alpine/v3.20/community"

# Preview only
iurx --cmd repo/set --url "https://example.com/alpine/v3.20/main" --dry-run
```

### Restore the default mirror

```bash
# Restore from /etc/apk/repositories.backup (or fall back to official)
iurx --cmd repo/restore

# Preview only
iurx --cmd repo/restore --dry-run
```

### Help and version

```bash
# General help
iurx help

# Command-specific help
iurx help repo/use

# Version
iurx --version

# Author
iurx --author
```

---

## Behavior details

### Backup

Before writing `/etc/apk/repositories`, the tool checks for
`/etc/apk/repositories.backup`:

- If it **does not exist**, the current `/etc/apk/repositories` is copied to
  the backup file.
- If it **already exists**, it is left untouched (so the backup always reflects
  the original state).

This is equivalent to:

```sh
[ ! -f "$BACKUP_FILE" ] && cp /etc/apk/repositories "$BACKUP_FILE"
```

### Restore

- If `/etc/apk/repositories.backup` exists, it is copied back to
  `/etc/apk/repositories`.
- If it does **not** exist, the tool falls back to the official Alpine mirror
  (`https://dl-cdn.alpinelinux.org/alpine/v<ver>/main` and `/community`).

### `apk update`

After a successful write (in `repo/use`, `repo/set`, or `repo/restore`), the
tool runs:

```bash
apk update
```

In `--dry-run` mode, the write and `apk update` are **not** performed; the
target path and content are printed for preview.

---

## Alpine version detection

The tool reads `/etc/alpine-release` and uses the first two dot-separated
segments, equivalent to:

```sh
ALPINE_VERSION=$(cat /etc/alpine-release | cut -d. -f1,2)
```

If the file cannot be read, it falls back to `3.20`.

---

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Invalid arguments (e.g. missing `--name` / `--url`, unknown preset name) |

Note that individual failures (e.g. `apk update` failing due to permissions)
are printed inline but do not necessarily abort the run.

---

## Version

`v2026.12.13`

## Author

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)

---

## Notes

- Intended for Alpine / Linux. Writing to `/etc/apk/repositories` and running
  `apk update` usually require root privileges.
- `--dry-run` prints the target path and content, but does **not** write files,
  **does not** create the backup, and **does not** run `apk update`.
- UTF-16 output decoding is included for compatibility with Windows-style
  tools; `apk` on Alpine normally emits UTF-8.