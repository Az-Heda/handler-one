# postcli

A terminal API client, like Postman. Written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

> **Status:** early development. Phase 0 (interface skeleton), Phase 1 (send requests, read responses) and Phase 2 (collections, environments, variables, tabs, search) and Phase 3 (configuration) are done. Scripts, the command palette, the runner, history, import and other protocols are not done yet. See [ROADMAP.md](ROADMAP.md). The sections below describe the target for version 1.0 unless they say otherwise.

## Features

- Send HTTP requests: all methods, headers, query parameters, body types, authentication.
- Collections and folders, stored as plain files. Share them with Git.
- Environments and variables (`{{name}}`), with secret values.
- Pre-request scripts, post-response scripts and tests (JavaScript).
- Collection runner and headless mode for CI.
- History, import (Postman, Insomnia, OpenAPI, curl, HAR) and export.
- Code generation (curl, Go, Python, JavaScript and more).
- GraphQL, WebSocket, Server-Sent Events and gRPC.
- Full configuration: key bindings, themes, layout, network, defaults.
- **Keyboard and mouse.** Use the keyboard only, or click, scroll and drag. Both work in every part of the interface.

## Install

Planned methods:

```sh
# Go
go install github.com/<owner>/postcli/cmd/postcli@latest

# Homebrew
brew install postcli

# Scoop (Windows)
scoop install postcli
```

Build from source:

```sh
git clone https://github.com/<owner>/postcli
cd postcli
make build
./bin/postcli
```

Requirements: Go 1.23 or later. Use a terminal with mouse support to use the mouse.

## Quick start

1. Run `postcli`.
2. Type a URL in the URL bar. Example: `https://httpbin.org/get`.
3. Press `ctrl+r` or `enter` in the URL bar (or click `Send`). Press `esc` to cancel a running request.
4. Read the response in the response pane.

Headless mode:

```sh
postcli send GET https://httpbin.org/get
postcli run ./collections/my-api --env staging --reporter junit
```

## Interface

```
+-----------+------------------------------------------+
| Sidebar   | [GET v] https://api.example.com/users [Send]
| Collections|  Params | Headers | Body | Auth | Settings
| History   |  ...request editor...                    |
|           +------------------------------------------+
|           |  Body | Headers | Cookies | Timing       |
|           |  ...response viewer...                   |
+-----------+------------------------------------------+
| status: 200 OK  142 ms  1.2 KB     env: staging      |
+------------------------------------------------------+
| help bar                                             |
+------------------------------------------------------+
```

## Keyboard and mouse

Every action has a key and a mouse equivalent. Default keys:

| Action | Key | Mouse |
|---|---|---|
| Next / previous pane | `tab` / `shift+tab` | Click the pane |
| Send request | `ctrl+r`, `ctrl+enter`, or `enter` in the URL bar | Click `Send` |
| Save request | `ctrl+s` | Tab menu |
| Command palette | `ctrl+p` | Click the title bar |
| Search requests | `ctrl+k`, or `/` outside text fields | - |
| Switch environment | `ctrl+e` | Click the environment label |
| Edit variables | `alt+e` | Environment menu |
| Next / previous request tab | `alt+.` / `alt+,` | Click the tab |
| Pin tab | `alt+p` | Tab menu |
| Copy response | `alt+c` or `y` in the response | - |
| Save response to a file | `alt+o` or `w` in the response | - |
| Move a tree item | `alt+arrows` | Drag and drop |
| New request | `ctrl+n` | Click `+` |
| Close tab | `ctrl+w` | Click `x` on the tab |
| Resize pane | `ctrl+arrows` | Drag the border |
| Toggle sidebar | `ctrl+b` | Click the sidebar toggle |
| Settings screen | `ctrl+,` or `f10` | Click `settings` in the status bar |
| Zen mode | `alt+z` | Tab menu |
| Help | `?` | Click `Help` |
| Quit | `ctrl+q` | - |

Other mouse actions: wheel to scroll, double click to open, right click for a context menu.

The command palette (`ctrl+p`) is not done yet. The help bar shows the keys of the focused element. Tree keys: `n` new request, `N` new folder, `C` new collection, `r` rename, `D` duplicate, `x` delete, `m` menu.

## Configuration

postcli reads settings from these places. A later source overrides an earlier source.

1. Built-in defaults
2. User file: `~/.config/postcli/config.yaml` (Windows: `%APPDATA%\postcli\config.yaml`)
3. Project file: `.postcli/config.yaml` (the nearest one in the current folder or a parent folder)
4. Profile: the `profiles.<name>` section (`--profile work`)
5. Environment variables: `POSTCLI_*`, for example `POSTCLI_UI_THEME=nord`
6. Command-line flags: `--set key=value`, `--no-mouse`

A wrong value does not start the app. The message has the file, the line and the key. A change of a file applies at once, without restart. See [docs/configuration.md](docs/configuration.md) for all settings and [docs/keys.md](docs/keys.md) for all actions.

Example:

```yaml
ui:
  theme: dracula
  mouse: true
  keymap: vim          # default | vim | emacs
  layout: horizontal   # horizontal | vertical
  sidebar:
    visible: true
    width: 30

keys:
  send: ["ctrl+j", "ctrl+enter"]
  save: ["ctrl+s", "ctrl+x ctrl+s"]   # a chord

request:
  timeout: 30s
  follow_redirects: true
  max_redirects: 10
  verify_tls: true
  headers:
    User-Agent: postcli/1.0

network:
  proxy: ""
  no_proxy: ["localhost", "127.0.0.1"]
  http_version: auto   # auto | 1.1 | 2

history:
  max_entries: 1000
  retention_days: 30
```

Config commands:

```sh
postcli config list
postcli config get ui.theme
postcli config set ui.theme nord
postcli config validate
postcli config edit
postcli config path
```

You can also edit settings in the app (`ctrl+,`). The JSON Schema is `internal/config/schema.json` (`postcli config schema`).

Built-in themes: default, nord, dracula, gruvbox, solarized, tokyonight, catppuccin, rosepine, everforest, kanagawa, onedark, blossom-pink, pollen-gold, spring-sky. You can add your own themes as YAML files. Key presets: default, vim, emacs.

## Collections

A collection is a folder of YAML files. One file is one request.

The workspace is the folder that holds all collections. The default is `<user config dir>/postcli/workspace`. Use `--workspace <dir>` to change it. Other flags: `--keymap <file>`, `--no-mouse`, `--no-watch`, `--version`.

Variables are resolved in this order (first match wins): private local variables, active environment, global variables, folder variables (nearest folder first), collection variables. Dynamic variables: `{{$uuid}}`, `{{$timestamp}}`, `{{$isoTimestamp}}`, `{{$randomInt}}`. Variables marked secret are stored in `<env>.secrets.yaml` (mode 0600). The workspace `.gitignore` excludes secret and local files.

```
my-api/
  collection.yaml
  environments/
    staging.yaml
    staging.secrets.yaml   (ignored by Git)
  users/
    folder.yaml
    list.yaml
    create.yaml
```

Example request file:

```yaml
name: List users
method: GET
url: "{{base_url}}/users"
headers:
  - key: Accept
    value: application/json
auth:
  kind: bearer
  token: "{{token}}"
```

## Development

```sh
make build     # build to bin-test/
make run       # build and run
make test      # run the tests
make vet       # run go vet
make lint      # run the linter
```

Flags: `--keymap <file>` loads a key file. `--no-mouse` disables the mouse. `--version` prints the version.

Key file example (`<user config dir>/postcli/keys.yaml` is read when it exists):

```yaml
keys:
  quit: ["ctrl+q"]
  toggle_sidebar: ["ctrl+b", "f2"]
```

Action names: `quit`, `focus_next`, `focus_prev`, `focus_sidebar`, `focus_request`, `focus_response`, `toggle_sidebar`, `grow_sidebar`, `shrink_sidebar`, `grow_request`, `shrink_request`, `scroll_up`, `scroll_down`, `page_up`, `page_down`.

See [CLAUDE.md](CLAUDE.md) for the project rules and [ROADMAP.md](ROADMAP.md) for the plan.

## Contributing

1. Read [ROADMAP.md](ROADMAP.md) and select a task.
2. Make each feature work with the keyboard and with the mouse.
3. Add tests and documentation.
4. Run `make fmt lint test` before you open a pull request.

## License

To be decided.
