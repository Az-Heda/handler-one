# Configuration

postcli has a setting for each behavior of the interface. This page describes how to set them.

## Layers

The app reads settings from these layers. A later layer overrides an earlier layer.

1. Built-in defaults.
2. Common file: `config/common.*` next to the executable (`theme` and `mouse`), then the user file: `config/postcli/config.yaml`, `.json` or `.toml` next to the executable.
3. Project file: `.postcli/config.*` (JSON, YAML or TOML). The app searches the current folder and its parent folders. Commit this file to share settings with a team.
4. Profile: the section `profiles.<name>` of the files above. See [Profiles](#profiles).
5. Environment variables: `POSTCLI_<SETTING>`. See the table below for the name of each setting.
6. Flags: `--set key=value`, `--no-mouse`, `--keymap <file>`.

Maps (`keys`, `request.headers`) are merged key by key. Lists and single values replace the old value.

## Validation

The file `internal/config/schema.json` is a JSON Schema. It describes all settings. The app checks each layer when it loads it. A wrong file does not start the app. A wrong file does not replace a working configuration at a live reload. Each error message has the file, the line and the key:

```
config.yaml:4: ui.sidebar.width: must be at most 120 (got 500)
config.yaml:5: ui.sidebar: unknown setting "positon" (did you mean "position"?)
```

Use `handler-one postcli config validate` to check the files, the theme and the key bindings without the interface. To use the schema in an editor, add this line at the top of the YAML file: `# yaml-language-server: $schema=<path to schema.json>`. Use `handler-one postcli config schema` to print the schema.

## Example

```yaml
ui:
  theme: dracula
  keymap: vim
  layout: vertical        # request and response side by side
  sidebar:
    position: right
    width: 36

keys:
  send: ["ctrl+j", "ctrl+enter"]
  save: ["ctrl+s", "ctrl+x ctrl+s"]   # a chord: two keys in a row

request:
  timeout: 10s
  headers:
    X-Client: postcli

network:
  proxy: http://proxy.corp:3128
  no_proxy: [localhost, .corp.example]

profiles:
  home:
    network:
      proxy: ""
```

## Settings

The table is generated from the schema. A test checks that it is up to date.
Environment variables: a list is a text with commas (`a.com,b.com`). A map is a YAML mapping (`{X-A: 1}`).

<!-- settings:start -->
| Setting | Type | Default | Environment variable | Description |
|---|---|---|---|---|
| `profile` | string | `(empty)` | `POSTCLI_PROFILE` | Name of the active profile. A profile is a set of settings in the profiles section. |
| `editor.external` | string | `(empty)` | `POSTCLI_EDITOR_EXTERNAL` | Command of the external editor. Empty uses $VISUAL or $EDITOR. |
| `editor.line_numbers` | boolean | `false` | `POSTCLI_EDITOR_LINE_NUMBERS` | Show line numbers in the body editor. |
| `editor.tab_width` | integer | `4` | `POSTCLI_EDITOR_TAB_WIDTH` | Spaces inserted by the insert_tab action and for each tab of pasted text. |
| `editor.word_wrap` | boolean | `false` | `POSTCLI_EDITOR_WORD_WRAP` | Wrap long lines in the body editor. |
| `history.exclude` | array | `(empty)` | `POSTCLI_HISTORY_EXCLUDE` | Regular expressions. A request with a URL that matches is not saved in the history. Not used yet. |
| `history.max_entries` | integer | `1000` | `POSTCLI_HISTORY_MAX_ENTRIES` | Maximum number of history entries. History is not available yet. The setting is stored for a later version. |
| `history.retention_days` | integer | `30` | `POSTCLI_HISTORY_RETENTION_DAYS` | Days to keep history entries. 0 means no limit. Not used yet. |
| `keys` | object | `(empty)` | `POSTCLI_KEYS` | Key bindings. The name is an action. The value is a list of keys. A key can have a scope (sidebar:n) or several keys for a chord (ctrl+x ctrl+s). |
| `mouse.double_click_ms` | integer | `400` | `POSTCLI_MOUSE_DOUBLE_CLICK_MS` | Maximum time between the two clicks of a double click, in milliseconds. |
| `mouse.right_click_menu` | boolean | `true` | `POSTCLI_MOUSE_RIGHT_CLICK_MENU` | Open the context menu with the right button. |
| `mouse.scroll_speed` | integer | `3` | `POSTCLI_MOUSE_SCROLL_SPEED` | Lines for each wheel step. |
| `network.ca_file` | string | `(empty)` | `POSTCLI_NETWORK_CA_FILE` | PEM file with extra root certificates. |
| `network.client_cert` | string | `(empty)` | `POSTCLI_NETWORK_CLIENT_CERT` | PEM file of the client certificate. |
| `network.client_key` | string | `(empty)` | `POSTCLI_NETWORK_CLIENT_KEY` | PEM file of the client key. |
| `network.http_version` | auto \| 1.1 \| 2 | `auto` | `POSTCLI_NETWORK_HTTP_VERSION` | HTTP version. |
| `network.no_proxy` | array | `localhost,127.0.0.1` | `POSTCLI_NETWORK_NO_PROXY` | Hosts without proxy: a name, .suffix, a CIDR range or *. |
| `network.proxy` | string | `(empty)` | `POSTCLI_NETWORK_PROXY` | Proxy URL (http://, https:// or socks5://). Empty uses the proxy variables of the environment. |
| `profile` | string | `(empty)` | `POSTCLI_PROFILE` | Name of the active profile. A profile is a set of settings in the profiles section. |
| `request.follow_redirects` | boolean | `true` | `POSTCLI_REQUEST_FOLLOW_REDIRECTS` | Follow redirects. |
| `request.headers` | object | `(empty)` | `POSTCLI_REQUEST_HEADERS` | Headers sent with each request. A header of the request has priority. |
| `request.max_redirects` | integer | `10` | `POSTCLI_REQUEST_MAX_REDIRECTS` | Maximum number of redirects. |
| `request.timeout` | string | `30s` | `POSTCLI_REQUEST_TIMEOUT` | Default timeout, for example 10s or 2m. |
| `request.user_agent` | string | `postcli` | `POSTCLI_REQUEST_USER_AGENT` | Value of the User-Agent header. |
| `request.verify_tls` | boolean | `true` | `POSTCLI_REQUEST_VERIFY_TLS` | Verify TLS certificates. |
| `response.auto_format` | boolean | `true` | `POSTCLI_RESPONSE_AUTO_FORMAT` | Pretty print JSON and XML bodies. |
| `response.auto_pager_lines` | integer | `0` | `POSTCLI_RESPONSE_AUTO_PAGER_LINES` | Open the pager when a body has more lines than this value. 0 means never. |
| `response.binary` | placeholder \| hex | `placeholder` | `POSTCLI_RESPONSE_BINARY` | Show a binary body as a short message or as a hex dump. |
| `response.max_body_mb` | integer | `50` | `POSTCLI_RESPONSE_MAX_BODY_MB` | Maximum size of a response body in MB. The app keeps the first part of a larger body. |
| `response.pager` | string | `(empty)` | `POSTCLI_RESPONSE_PAGER` | Command of the pager, for example less. Empty disables the pager. |
| `ui.color_profile` | auto \| truecolor \| 256 \| 16 \| ascii | `auto` | `POSTCLI_UI_COLOR_PROFILE` | Number of colors. auto detects the terminal. |
| `ui.keymap` | default \| vim \| emacs | `default` | `POSTCLI_UI_KEYMAP` | Key preset. The keys section changes single actions on top of the preset. |
| `ui.layout` | horizontal \| vertical | `horizontal` | `POSTCLI_UI_LAYOUT` | horizontal: the request pane is above the response pane. vertical: the panes are side by side. |
| `ui.message_seconds` | integer | `4` | `POSTCLI_UI_MESSAGE_SECONDS` | Seconds that a message stays in the status bar. |
| `ui.mouse` | boolean | `true` | `POSTCLI_UI_MOUSE` | Enable the mouse. |
| `ui.request_share` | number | `0.45` | `POSTCLI_UI_REQUEST_SHARE` | Share of the main area used by the request pane. |
| `ui.resize_step` | integer | `2` | `POSTCLI_UI_RESIZE_STEP` | Columns or rows for each press of a resize key. |
| `ui.show_help_bar` | boolean | `true` | `POSTCLI_UI_SHOW_HELP_BAR` | Show the help bar. |
| `ui.show_response` | boolean | `true` | `POSTCLI_UI_SHOW_RESPONSE` | Show the response pane. |
| `ui.show_status_bar` | boolean | `true` | `POSTCLI_UI_SHOW_STATUS_BAR` | Show the status bar. |
| `ui.sidebar.position` | left \| right | `left` | `POSTCLI_UI_SIDEBAR_POSITION` | Side of the sidebar. |
| `ui.sidebar.visible` | boolean | `true` | `POSTCLI_UI_SIDEBAR_VISIBLE` | Show the sidebar. |
| `ui.sidebar.width` | integer | `30` | `POSTCLI_UI_SIDEBAR_WIDTH` | Width of the sidebar in columns. |
| `ui.theme` | string | `default` | `POSTCLI_UI_THEME` | Theme name. Built-in: default, nord, dracula, gruvbox, solarized, tokyonight, catppuccin, rosepine, everforest, kanagawa, onedark, blossom-pink, pollen-gold, spring-sky. A file named <theme>.yaml in the theme folder has priority. |
| `ui.theme_dir` | string | `(empty)` | `POSTCLI_UI_THEME_DIR` | Folder with user themes. Empty means the themes folder next to the user config file. |
| `ui.watch_interval_ms` | integer | `1500` | `POSTCLI_UI_WATCH_INTERVAL_MS` | Milliseconds between two checks for changed files (collections and configuration). |
| `ui.zen` | boolean | `false` | `POSTCLI_UI_ZEN` | Zen mode: hide the sidebar, the status bar and the help bar. |
| `workspace` | string | `(empty)` | `POSTCLI_WORKSPACE` | Folder with the collections. Empty means the workspace folder next to the user config file. |
<!-- settings:end -->

## Key bindings

The `keys` section changes the keys of single actions. `ui.keymap` selects a preset first. See [keys.md](keys.md) for the list of actions, the scopes and the presets.

- An action has a list of keys. The list replaces all keys of the action. An empty list removes all keys.
- A key can have a scope: `sidebar:n` works only when the sidebar has the focus. `nontext:` works when no text field has the focus. No scope means a global key.
- A chord has several keys, separated by a space: `ctrl+x ctrl+s`. The status bar shows the keys that wait for the next key. Press `esc` or any key that does not continue the chord to cancel it.
- Two actions cannot use the same key in the same scope. The app shows the error.

## Themes

`ui.theme` is a built-in name (see the table above) or the name of a user theme. A user theme is a YAML file `<name>.yaml` in `ui.theme_dir` (default: the `themes` folder next to the user file).

```yaml
name: my-theme
base: nord            # optional: start from a built-in theme
colors:
  accent: "#ff8800"   # #rrggbb, #rgb or a number from 0 to 255
  good: 10
```

Color keys: `border_focus`, `border`, `title`, `text`, `muted`, `status_bg`, `status_fg`, `help_key`, `help_bg`, `warning`, `accent`, `good`, `bad`, `info`, `sel_bg`, `sel_fg`, `json_key`, `json_str`, `json_num`, `json_lit`, `tag`.

`ui.color_profile` forces the number of colors (`truecolor`, `256`, `16`, `ascii`). The default `auto` detects the terminal. The app converts the colors of a theme to the colors that the terminal supports.

## Layout

- `ui.layout`: `horizontal` puts the request pane above the response pane. `vertical` puts them side by side.
- `ui.sidebar.position`, `ui.sidebar.width`, `ui.sidebar.visible`: the sidebar.
- `ui.show_response`, `ui.show_status_bar`, `ui.show_help_bar`: hide the panes that you do not need.
- `ui.zen` or the `zen` action (`alt+z`): zen mode hides the sidebar, the status bar and the help bar.
- `ui.request_share`: the share of the main area for the request pane. Drag the border with the mouse, or use `ctrl+up` and `ctrl+down`, to change it for the session.

## Profiles

A profile is a named set of settings. Put it in the `profiles` section. Select it with `--profile <name>`, with `POSTCLI_PROFILE`, or with the `profile` setting. The settings of the profile override the files. Environment variables and flags override the profile.

## Settings screen

Press `ctrl+,` (or use the `settings` action) to open the settings screen. It has one page for each section. It edits the user file and keeps the comments of the file. A setting that an environment variable, a flag, the project file or a profile overrides shows the layer that wins. The app applies a saved change at once.

## Live reload

The app watches the configuration files. A change applies at once, without restart. The files that the app reads are the user file, the project file, the key file of `--keymap`, and the theme file in use. If the new file has an error, the app keeps the old settings and shows the error in the status bar.

## Commands

```
handler-one postcli config list                 all settings, values and layers
handler-one postcli config get ui.theme         the effective value of one setting
handler-one postcli config set ui.theme nord    write a setting into the user file
handler-one postcli config set --project ui.layout vertical
handler-one postcli config validate             check the files, the theme and the keys
handler-one postcli config edit                 open the user file in the editor
handler-one postcli config path                 the paths of the files
handler-one postcli config schema               print the JSON Schema
```

Global flags for all commands: `--config <file>` (use another user file), `--profile <name>`, `--set key=value` (repeat the flag).

## Not available yet

The `history.*` settings are in the schema. History comes in a later version. The app stores the values and does not use them yet.
