# handler-one

One executable for several terminal applications, written in Go with
[Bubble Tea](https://charm.land) and [cobra](https://github.com/spf13/cobra).

| Command | Application | Documentation |
|---------|-------------|---------------|
| `handler-one gitlane [flags] [path]` | Git client with a commit graph | [apps/gitlane](apps/gitlane/README.md) |
| `handler-one postcli [flags]` | API client, like Postman (early development) | [apps/postcli](apps/postcli/README.md) |
| `handler-one postcli config <command>` | postcli settings | [apps/postcli](apps/postcli/README.md#configuration) |
| `handler-one ssh` | SSH connection manager | [apps/ssh](apps/ssh/README.md) |

## Build

Requirements: the Go version in `go.mod`. gitlane also needs `git` in `PATH`.

```
make          # build bin/handler-one
make check    # build, vet, format check and tests
./bin/handler-one --help
```

Other targets: `test`, `vet`, `fmt`, `bench`, `clean`. To set the version that
`gitlane --version` and `postcli --version` print, use `make build VERSION=v1.2.3`.

## Release

Push a tag such as `v1.0.0` that points to a commit of `main`. GitHub Actions runs the checks
and creates a release with builds for Linux and Windows (amd64).

```
git tag v1.0.0
git push origin v1.0.0
```

## Layout

| Path | Content |
|------|---------|
| `main.go`, `cmd/` | Entry point and root command. |
| `apps/` | One folder for each application. |
| `shared/` | Code that two or more applications use: configuration and themes. |
| `.claude/` | Rules for Claude Code. |

## Configuration and data

Each application keeps its files in `config/<application>/` next to the executable.
With `make`, this is `bin/config/`. Git ignores it.

| Application | Files |
|-------------|-------|
| gitlane | `config.yaml`, `config.json` or `config.toml` |
| postcli | `config.yaml`, `config.json` or `config.toml`; `themes/`, `workspace/` |
| ssh | `config.yaml`, `config.json` or `config.toml`; `.sqlite3`, `.secrets` (only without an OS keyring) |

The folder of the executable must be writable.

All applications accept JSON, YAML and TOML. Keep only one `config.*` file in a folder. They
save in the format of that file, and make `config.yaml` if there is none. The same applies to
the postcli project folder `.postcli/`. postcli keeps the comments of YAML files. Other saves
remove comments. postcli themes and workspace files stay YAML.

## Common file

`config/common.yaml` (or `.json`, `.toml`) holds settings for all applications:

```yaml
theme: nord
mouse: true
```

The order is: built-in defaults, the common file, the file of the application. postcli then
applies its project file, environment variables and flags. ssh uses only `theme`. To make an
application follow the common file again, delete the setting from its own file.

## Themes

All applications use the themes of `shared/theme`: `default`, `nord`, `dracula`, `gruvbox`,
`solarized`, `tokyonight`, `catppuccin`, `rosepine`, `everforest`, `kanagawa`, `onedark`,
`blossom-pink`, `pollen-gold` and `spring-sky`. Each theme has colors for light and dark
terminals. Each application still has its own theme setting.

