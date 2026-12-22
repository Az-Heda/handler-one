# handler-one

One executable for several terminal applications: `handler-one <application>`.

## Layout

| Path | Content |
|------|---------|
| `main.go` | Entry point. |
| `cmd/` | Root command. |
| `apps/` | One folder for each application. |
| `shared/` | Code that two or more applications use. |

## Build

```
make          # build bin/handler-one
make check    # build, vet, format check and tests
```

Other targets: `test`, `vet`, `fmt`, `bench`, `clean`.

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

## Applications

| Command | Description | Code |
|---------|-------------|------|
| `handler-one gitlane [options] [path]` | Terminal Git client. | `apps/gitlane/` |
| `handler-one postcli [flags]` | Terminal API client. | `apps/postcli/` |
| `handler-one postcli config <command>` | postcli settings. | `apps/postcli/` |
| `handler-one ssh` | SSH connection manager. | `apps/ssh/` |

The documents in `apps/gitlane/`, `apps/postcli/` and `apps/ssh/` come from the standalone projects. Their build commands and paths are not updated.

To set the version that `gitlane --version` and `postcli --version` print, use `make build VERSION=v1.2.3`.
