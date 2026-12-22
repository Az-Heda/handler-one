# CLAUDE.md

Guidance for Claude Code in this repository.

## Project

postcli is a terminal API client (like Postman). It uses Go and Bubble Tea. See [ROADMAP.md](ROADMAP.md) for the plan and [README.md](README.md) for user documentation.

Status: Phases 0, 1, 2 and 3 are done. Phase 4 is next. Check the roadmap for the current phase before you start work.

## Core requirements

1. **Keyboard and mouse.** Every interactive element must work with the keyboard only and with the mouse. Do not add a feature that works with only one input type.
2. **Configurable.** Each behavior, key, color and default must be configurable. Do not hard-code values. Add a setting to the config schema and to the docs in the same change.
3. **Headless parity.** Logic lives in `core`, `engine`, `script` and `store`. These packages must not import `internal/ui`.
4. **Plain files.** Collections and config are text files that work with Git.

## Commands

```
make build     # go build -o bin-test/postcli(.exe) ./cmd/postcli
make run       # build and run
make test      # go test ./...
make vet       # go vet ./...
make lint      # golangci-lint run (not installed on the dev machine, CI runs it)
make fmt       # gofmt -w .
```

**Build output rule:** build only into the `bin-test` folder. Other folders can trigger the antivirus on the dev machine. See `CLAUDE.local.md`.

The real TUI needs a terminal. In a non-interactive session, use the tests and `bin-test/postcli.exe --version`.

Run a single test: `go test ./internal/core -run TestName`.

## Layout

```
cmd/postcli/          entry point, flags
internal/app/          root model (model, view, nav, mouse, modals, overlay, treeops, envs), one Doc for each open request
internal/ui/keymap/   named actions, scoped bindings ("key" or "scope:key"), YAML override
internal/ui/mouse/    zone registry (zones are registered while the view renders)
internal/ui/layout/   pane sizes and hit areas
internal/ui/components/ editor, kvtable, form, tabs, fuzzy picker, modal, viewer, highlight
internal/ui/theme/    built-in themes, user theme files
internal/core/         types, variables, inheritance, request preparation
internal/engine/       HTTP engine
internal/store/        workspace files, environments, secrets, fingerprint
internal/script/       JavaScript runtime (Phase 4)
internal/importer/     importers (Phase 6)
internal/exporter/     exporters (Phase 6)
internal/config/       layers, schema.json, validation, env and flags, file edit (no UI imports)
```

## Bubble Tea rules

- The project uses Bubble Tea **v2**: `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/bubbles/v2`. `View()` returns `tea.View`. Keys are `tea.KeyPressMsg`. Mouse messages are `tea.MouseClickMsg`, `MouseReleaseMsg`, `MouseWheelMsg`, `MouseMotionMsg`.
- Use the Elm pattern: `Init`, `Update`, `View`. `Update` never blocks.
- Run network and disk I/O in a `tea.Cmd`. Return the result as a message.
- Do not start goroutines that write to the model. Use `tea.Cmd` or `program.Send`.
- Keep each view as its own model. The root model only routes messages.
- Pass `tea.WindowSizeMsg` to all children. Never assume a fixed terminal size.
- Use `lipgloss` styles from the theme. Do not use raw color codes in views.

## Keyboard and mouse rules

- Define each action by name in `ui/keymap`. Views use action names, not key strings.
- Use `bubbles/key` bindings and `bubbles/help` for the help bar.
- Register every clickable element as a zone with a stable ID in `internal/ui/mouse`. Build zones from the layout result in `relayout`.
- Handle `tea.MouseMsg` for: left click, double click, right click, wheel, drag.
- The focus manager is the only owner of focus. A click calls the same function as the key that moves focus.
- Enable the mouse in `View()` with `v.MouseMode = tea.MouseModeCellMotion`. Respect the mouse option (`--no-mouse`, later `ui.mouse: false`).
- Add each new action to the command palette.
- Write a test for the keyboard path and a test for the mouse path.

## Configuration rules

- Config layers, from low to high priority: defaults, user file, project file, environment variables (`POSTCLI_*`), flags.
- The JSON Schema in `internal/config/schema.json` is the source of truth. Update it with each new setting. It needs a default and a description. Add the field to the `Config` struct in `internal/config/config.go`.
- Document each new setting in `docs/configuration.md`. The table in that file is generated. Run `go test ./internal/config -update` to refresh it. Tests fail when the schema, the struct or the docs do not match.
- A new action goes into `internal/ui/keymap/defaults.go`. Refresh `docs/keys.md` with `POSTCLI_UPDATE_DOCS=1 go test ./internal/ui/keymap`.
- Checks that need UI packages (theme exists, key map is valid, network values) are in `app.BuildRuntime`. Run it for each new setting that has a rule beyond the schema.
- Validate on load. Show the file, line and key in each error message.

## Code style

- Follow standard Go style. Run `gofmt` and `golangci-lint` before you finish.
- Keep functions short. Return errors. Wrap them with `%w`.
- Pass `context.Context` as the first argument to functions that do I/O.
- Use the standard library first. Add a dependency only when it gives clear value. Tell the user when you add one.
- Name types and files after the domain (`Request`, `Collection`, `Environment`).
- Write code comments in English.

## Testing

- Table-driven unit tests for `core`, `engine`, `store`, `importer`.
- Use `httptest.Server` for HTTP tests. Do not use the real network.
- Test the TUI by sending `tea.KeyPressMsg` and mouse messages to `Model.Update`. `internal/app/program_test.go` runs the real program with a fake terminal.
- Mouse zones exist only after a render. In tests, call the render (`h.view()`) before you send a mouse message. The harness helpers do this.
- Use golden files for rendered views. Update them with `go test ./... -update`.
- Do not mark a task as done if the tests fail.

## Security

- Never log or print secret values. Mask them in the UI and in history.
- Write secret files with permission 0600.
- TLS verification is on by default. Make any change explicit in the UI.
- Script sandbox has a time limit and no file system access by default.

## Writing rules

Use short sentences in docs and comments. Use the same term for the same thing. Technical accuracy has priority over short text.

## Workflow

1. Read the roadmap phase for the task.
2. Make a small change. Keep one concern for each change.
3. Add or update tests and docs.
4. Run `make fmt lint test`.
5. Update the roadmap checkboxes when a task is complete.
