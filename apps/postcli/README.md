# postcli

A terminal API client, like Postman. Written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

> **Status:** early development. The interface, sending requests, collections, environments, variables, tabs, search and configuration are done. Scripts, the command palette, the runner, history, import and other protocols are not done yet. See [the roadmap](../../.claude/apps/postcli-roadmap.md).
>
> postcli is part of [handler-one](../../README.md). Start it with `handler-one postcli` or the standalone executable `postcli`.

## Features

- Send HTTP requests: all methods, headers, query parameters, body types, authentication.
- Collections and folders, stored as plain files. Share them with Git.
- Environments and variables (`{{name}}`), with secret values.
- Full configuration: key bindings, themes, layout, network, defaults.
- **Keyboard and mouse.** Use the keyboard only, or click, scroll and drag.

Planned: scripts and tests (JavaScript), collection runner and headless mode, history, import and export, code generation, GraphQL, WebSocket, Server-Sent Events and gRPC.

## Install

Build `handler-one` as described in the [main README](../../README.md). Use a terminal with mouse support to use the mouse.

## Quick start

1. Run `handler-one postcli`.
2. Type a URL in the URL bar. Example: `https://httpbin.org/get`.
3. Press `ctrl+r` or `enter` in the URL bar (or click `Send`). Press `esc` to cancel a running request.
4. Read the response in the response pane.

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
2. Common file `config/common.*` next to the executable (`theme` and `mouse`)
3. User file: `config/postcli/config.yaml`, `.json` or `.toml` next to the executable, or `--config <file>`
4. Project file: `.postcli/config.*` (the nearest one in the current folder or a parent folder)
5. Profile: the `profiles.<name>` section (`--profile work`)
6. Environment variables: `POSTCLI_*`, for example `POSTCLI_UI_THEME=nord`
7. Command-line flags: `--set key=value`, `--no-mouse`

Keep only one `config.*` file in a folder. A wrong value does not start the app. A change of a file applies at once, without restart. See [docs/configuration.md](docs/configuration.md) for all settings and [docs/keys.md](docs/keys.md) for all actions.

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
```

Config commands:

```sh
handler-one postcli config list
handler-one postcli config get ui.theme
handler-one postcli config set ui.theme nord
handler-one postcli config validate
handler-one postcli config edit
handler-one postcli config path
handler-one postcli config schema
```

You can also edit settings in the app (`f10`, or `ctrl+,`). The themes are shared with the other applications. You can add your own themes as YAML files. Key presets: default, vim, emacs.

## Collections

A collection is a folder of YAML files. One file is one request.

The workspace is the folder that holds all collections. The default is the `workspace` folder next to the user file (`config/postcli/workspace`). Use `--workspace <dir>` to change it. Other flags: `--keymap <file>`, `--no-mouse`, `--no-watch`, `--version`.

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

## Key file

`--keymap <file>` loads a JSON, YAML or TOML file with a `keys` section:

```yaml
keys:
  quit: ["ctrl+q"]
  toggle_sidebar: ["ctrl+b", "f2"]
```

See [docs/keys.md](docs/keys.md) for the action names.

## Development

Run `make check` in the repository root. It builds, checks the format, and runs the tests.

