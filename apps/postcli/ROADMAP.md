# postcli Roadmap

postcli is a terminal API client, similar to Postman. It uses Go and Bubble Tea. Every part works with the keyboard only, or with the mouse.

## Product principles

1. **Keyboard first.** Every action has a key binding.
2. **Mouse always.** Every action also works with a click, a scroll or a drag.
3. **Configurable.** Key bindings, themes, layout, behavior and defaults are configurable.
4. **Files, not a cloud.** Collections are plain text files. They work with Git.
5. **Scriptable.** The same engine runs in the TUI and in a headless CLI (for CI).
6. **Fast.** Start time is below 200 ms. The UI never blocks on network I/O.

## Technical decisions (Bubble Tea v2 and module name confirmed in Phase 0)

| Area | Choice | Reason |
|---|---|---|
| Language | Go 1.23 or later | Single binary, easy cross-compile |
| TUI framework | `charm.land/bubbletea/v2` (v2) | Requested. Decided in Phase 0 |
| Components | `charmbracelet/bubbles` | List, viewport, textinput, textarea, table, help |
| Styling | `charmbracelet/lipgloss` | Themes and layout |
| Mouse zones | Own registry (`internal/ui/mouse`) | Click areas for each element. Rectangles come from the layout |
| CLI | `spf13/cobra` | Sub-commands for headless mode |
| Config | `knadh/koanf` (YAML, TOML, JSON, env) | Layered configuration |
| HTTP | `net/http` + `quic-go` for HTTP/3 | Standard library first |
| Scripting | `dop251/goja` (JavaScript) | Postman-style scripts |
| Syntax highlight | `alecthomas/chroma` | Body and response colors |
| Query | `itchyny/gojq`, JSONPath | Response filter |
| Tests | Direct `Update` calls, golden files, `httptest` | TUI and engine tests |

## Architecture

```
cmd/postcli/          entry point (TUI and headless commands)
internal/
  app/                root Bubble Tea model, routing, focus manager
  ui/                 views (sidebar, request, response, env, history ...)
  ui/components/      shared widgets (tabs, modal, table, editor, tree)
  ui/keymap/          key binding registry and parser
  ui/mouse/           zone registry, hit testing, drag handling
  ui/theme/           theme loader and style tokens
  core/               request, response, collection, environment types
  engine/             HTTP, WebSocket, SSE, gRPC clients
  script/             JavaScript runtime and test API
  store/              file storage, history, cache
  importer/           Postman, Insomnia, OpenAPI, curl, HAR
  exporter/           curl, code snippets, Postman, OpenAPI
  config/             configuration loading and validation
docs/
```

Rules:
- `core`, `engine`, `script`, `store` do not import UI packages. The headless mode uses them directly.
- Network calls run as `tea.Cmd` values. They return messages.
- One focus manager owns the focus. Keyboard and mouse both call it.

## Input model (keyboard and mouse)

Each interactive element must satisfy this checklist:

- [ ] It has a focus state that is visible.
- [ ] It has a key binding to reach it (direct key and Tab order).
- [ ] It has a mouse zone (click to focus, click to activate).
- [ ] It scrolls with the mouse wheel when the content is longer than the area.
- [ ] It appears in the help bar and in the command palette.
- [ ] A test covers the keyboard path and the mouse path.

Global input features:
- Command palette (`ctrl+p`) lists all actions with their keys.
- Vim-style and arrow-key navigation, selectable in configuration.
- Click on tabs, tree nodes, table rows, buttons, checkboxes, fields.
- Drag the pane borders to resize panes. Keys `ctrl+arrow` do the same.
- Double click opens an item. Right click opens a context menu.
- Mouse can be disabled in configuration (`ui.mouse: false`).

---

## Phase 0 - Foundation (week 1-2)

Goal: a running skeleton with the input model.

- [x] Repository, Go module (`postcli`), Makefile, lint config (`.golangci.yml`), CI (GitHub Actions).
  `golangci-lint` is not installed on the dev machine. CI runs it.
- [x] Root model, message routing, window resize handling.
- [x] Focus manager (Tab, Shift+Tab, direct pane keys, click).
- [x] Mouse layer: zone registry with IDs, click, double click, wheel, drag. It uses an own registry (`internal/ui/mouse`) instead of `bubblezone`, because the layout is computed and the rectangles are known.
- [x] Key binding registry with named actions, and an optional YAML key file (`--keymap`).
- [x] Layout engine: sidebar, request pane, response pane, status bar, help bar.
- [x] Minimum terminal size check (40x12) and a clear message.
- [x] Test harness: tests send key and mouse messages to the model. A smoke test runs the real program with a fake terminal. (`teatest` is not used. Tests call `Update` directly.)

**Status: done (2026-12-09).** Exit criteria: three empty panes. User moves focus with keys and with clicks. Pane resize works with both.

## Phase 1 - Core request/response (week 3-5)

Goal: send a request and read the response.

- [x] URL bar with method selector (GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS, custom).
- [x] Request tabs: Params, Headers, Body, Auth, Settings.
- [x] Key-value table editor with enable/disable checkbox, add and delete row. The URL and the Params table are not synced.
- [x] Body types: none, raw (JSON, XML, text, HTML), form-urlencoded, multipart, binary file, GraphQL.
- [x] Built-in text editor for the body (multi-line, undo, search).
- [x] Auth: none, basic, bearer, API key, digest.
- [x] Response viewer: Body, Headers, Cookies, Timing, Raw.
- [x] Pretty print and syntax highlight (JSON, XML, HTML). An own colorizer is used instead of `chroma`.
- [x] Status code, time, size in the status bar.
- [x] Cancel a running request (`esc`).
- [x] Copy response to the clipboard (OSC 52 and system clipboard).
- [x] Save response to a file.

**Status: done (2026-12-09).** Tests cover the keyboard path and the mouse path of each feature. The real TUI was not run in an interactive terminal in this environment.

Exit criteria: user sends all common request types and reads the result with keyboard or mouse.

## Phase 2 - Collections and environments (week 6-8)

Goal: organize and reuse requests.

- [x] Collection tree in the sidebar (folders, requests). Expand with key or click.
- [x] Create, rename, duplicate, move, delete. Drag and drop with the mouse, `alt+up/down` with keys.
- [x] Storage format: one YAML file per request, one folder per collection.
- [x] Environments: global, collection, local. Quick switch (`ctrl+e`).
- [x] Variables with `{{name}}` syntax. Highlight unresolved variables.
- [x] Secret variables (masked, stored in a separate `*.secrets.yaml` file with mode 0600 and a generated `.gitignore`). The OS keyring is not used.
- [x] Dynamic variables (`{{$uuid}}`, `{{$timestamp}}`, `{{$randomInt}}`).
- [x] Inheritance: collection and folder level headers, auth and variables.
- [x] Fuzzy search over all requests (`/`).
- [x] Tabs for many open requests. Close, reorder, pin.
- [x] File watcher: reload when files change on disk (Git pull). It polls a fingerprint of the workspace (no `fsnotify`).

**Status: done (2026-12-09).**

Exit criteria: a team shares a collection through Git and uses it without loss of data.

## Phase 3 - Configuration system (week 9-10)

Goal: make every part configurable. This is a core feature.

- [x] Config file locations: user (`~/.config/postcli/config.yaml`), project (`.postcli/config.yaml`), environment variables, flags. Later layers override earlier layers.
- [x] JSON Schema for the config file. Validation with clear error messages.
- [x] Live reload on file change.
- [x] In-app settings screen. It edits the same file. Works with keys and mouse.
- [x] Key bindings: rebind any action, multiple keys per action, chord keys, presets (default, vim, emacs).
- [x] Themes: built-in (dark, light, high contrast, solarized, dracula, nord). User themes in YAML. Color profile detection (16, 256, true color).
- [x] Layout options: horizontal or vertical split, sidebar position and width, hide panes, zen mode.
- [x] Request defaults: timeout, redirects, max redirects, TLS verify, user agent, default headers.
- [x] Network: proxy (HTTP, HTTPS, SOCKS5), no-proxy list, client certificates, custom CA, HTTP version.
- [x] Editor options: tab width, line numbers, word wrap, external editor (`$EDITOR`) for the body.
- [x] Response options: max body size, auto format, auto open in pager, binary handling.
- [x] History options: size limit, retention days, exclude patterns.
- [x] Mouse options: enable, scroll speed, double-click time, right-click menu.
- [x] Profiles: named configuration sets (`--profile work`).
- [x] `postcli config` commands: `get`, `set`, `list`, `edit`, `validate`, `path`.

Exit criteria: every behavior in the UI has a documented setting. A test checks that the schema and the docs match.

**Status: done (2026-12-09).** Notes: `postcli config edit` and the settings screen edit the user file and keep its comments. History settings are in the schema and are not used until Phase 6. HTTP version 3 is not supported. The roadmap item "auto open in pager" is the `response.pager` and `response.auto_pager_lines` settings.

## Phase 4 - Scripting and tests (week 11-13)

- [ ] Pre-request scripts and post-response scripts (JavaScript with `goja`).
- [ ] API compatible with the common Postman `pm` object where practical.
- [ ] Set and read variables from scripts.
- [ ] Assertions and a test result panel (pass, fail, duration).
- [ ] Declarative assertions without code (status, header, JSONPath, response time).
- [ ] Response filter bar with JSONPath and `jq` expressions.
- [ ] Extract values from a response into a variable (click a JSON node, press `v`).
- [ ] Script console panel.
- [ ] Sandbox limits: time limit, no file system access by default.

## Phase 5 - Runner and headless CLI (week 14-15)

- [ ] `postcli run <collection|folder|request>` with environment and data file (CSV, JSON).
- [ ] Iterations, delay, stop on failure.
- [ ] Reporters: terminal, JSON, JUnit XML, HTML.
- [ ] Exit codes for CI.
- [ ] Runner view in the TUI with live progress.
- [ ] `postcli send` for a single request from flags (curl-like).
- [ ] Shell completions (bash, zsh, fish, PowerShell).

## Phase 6 - History, import, export (week 16-17)

- [ ] History list with search and filters. Re-send, save to collection.
- [ ] Compare two responses (diff view).
- [ ] Import: Postman v2.1, Insomnia, OpenAPI 3, Swagger 2, curl command, HAR, `.http` files.
- [ ] Export: Postman, OpenAPI (basic), curl, `.http`.
- [ ] Code generation: curl, Go, Python (requests), JavaScript (fetch), Java, C#, PHP, shell.
- [ ] Paste a curl command into the URL bar to create a request.

## Phase 7 - More protocols (week 18-21)

- [ ] GraphQL: schema introspection, query editor, variables, schema browser.
- [ ] WebSocket: connect, send, message log, filter.
- [ ] Server-Sent Events: live stream view.
- [ ] gRPC: reflection and `.proto` files, unary and streaming calls.
- [ ] HTTP/2 and HTTP/3 selection.
- [ ] Cookie jar: view, edit, delete, per-domain.
- [ ] OAuth 2.0: authorization code with PKCE (local callback server), client credentials, device flow. Token refresh.
- [ ] AWS Signature v4, Hawk, NTLM, JWT signing.

## Phase 8 - Advanced tools (week 22-24)

- [ ] Mock server from a collection (`postcli mock`).
- [ ] Simple load test (`postcli bench`) with a live chart in the TUI.
- [ ] Request chaining diagram and workflow runner.
- [ ] Documentation generator from a collection (Markdown, HTML).
- [ ] Plugin system (external executables with a JSON protocol, or Lua/JS plugins).
- [ ] Git status in the sidebar (changed requests).
- [ ] Optional encrypted sync through a Git remote.

## Phase 9 - Polish and release (week 25-26)

- [ ] Accessibility: high contrast theme, no color-only signals, screen reader friendly mode.
- [ ] Windows Terminal, macOS Terminal, iTerm2, Linux terminals, tmux, SSH test matrix.
- [ ] Performance work: large responses (100 MB), virtual scrolling, lazy highlight.
- [ ] User docs site, tutorial inside the app (`postcli tour`).
- [ ] Release with GoReleaser: binaries, Homebrew, Scoop, `.deb`, `.rpm`, Docker image.
- [ ] Version 1.0.

## Cross-cutting work (all phases)

- Tests: unit tests for `core`, `engine`, `store`. Golden-file tests for views. model-level scenarios for keyboard and mouse.
- Docs: update README, config reference and key binding list in each phase.
- Security: never log secrets. Mask secrets in the UI and in history. Keep file permissions at 0600 for secret files.
- Telemetry: none by default. Any future telemetry is opt-in.

## Default key bindings (initial proposal)

| Action | Key | Mouse |
|---|---|---|
| Next / previous pane | `tab` / `shift+tab` | Click the pane |
| Send request | `ctrl+r` or `ctrl+enter` |
| Save request | `ctrl+s` | Click the save item in the tab menu | Click `Send` |
| Command palette | `ctrl+p` | Click the title bar |
| Search requests | `ctrl+k`, or `/` outside text fields | - |
| Switch environment | `ctrl+e` | Click the environment label |
| New request | `ctrl+n` | Click `+` |
| Close tab | `ctrl+w` | Click `x` on the tab |
| Resize pane | `ctrl+arrows` | Drag the border |
| Toggle sidebar | `ctrl+b` | Click the sidebar toggle |
| Settings | `ctrl+,` | Click the gear icon |
| Help | `?` | Click `Help` |
| Quit | `ctrl+q` | - |

Users can change all keys in the configuration.

## Risks

| Risk | Mitigation |
|---|---|
| Mouse support differs between terminals | Test matrix in Phase 9. Keyboard path always complete. |
| Large responses slow the UI | Virtual scrolling, limit and stream to file. |
| Text editor widget is limited | Use `bubbles/textarea` first. Add `$EDITOR` fallback. Custom editor only if needed. |
| Postman import loses data | Keep a list of unsupported fields. Show a report after import. |
| Bubble Tea v2 API changes | Isolate the framework behind `ui/components`. v2 is used from the start. |
| Scope is large | Ship each phase as a usable release. |

## Milestones

| Version | Phases | Content |
|---|---|---|
| v0.1 | 0-1 | Send requests, view responses |
| v0.2 | 2 | Collections and environments |
| v0.3 | 3 | Full configuration |
| v0.4 | 4-5 | Scripts, tests, runner, CI mode |
| v0.5 | 6 | History, import, export, code generation |
| v0.8 | 7-8 | Protocols and advanced tools |
| v1.0 | 9 | Stable release |
