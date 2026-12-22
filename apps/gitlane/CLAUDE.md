# CLAUDE.md

Rules for Claude Code in this repository.

## Project

`gitlane` (MIT) is a terminal Git client like GitKraken. It uses Go and Bubble Tea v2. Read [README.md](README.md) for goals. Read [ROADMAP.md](ROADMAP.md) for the current phase. Work only on the current phase unless the user asks otherwise.

## Commands

The environment has an aggressive antivirus. **Never run `go run`.** Build the executable first. Then start it.

```powershell
go build -o gitlane.exe ./cmd/gitlane
./gitlane.exe
go test ./...
go vet ./...
gofmt -l .
```

- Run `gofmt`, `go vet` and `go test ./...` before you report a task as done.
- The TUI needs a real terminal. Test logic with unit tests. Do not start the TUI in a non-interactive shell.

## Dependencies

Use the v2 import paths. Do not use the old `github.com/charmbracelet/...` paths.

```go
import (
    tea "charm.land/bubbletea/v2"
    "charm.land/bubbles/v2/viewport"
    "charm.land/lipgloss/v2"
)
```

Bubble Tea v2 has API changes from v1. Check the installed module source or the official documentation before you write code. Do not rely on memory for these items:

- The `View()` return type.
- Key message types and key bindings.
- Program options and terminal features (alternate screen, mouse).

Add a new dependency only when the standard library or the Charm packages cannot do the task. Tell the user why.

## Architecture

```
cmd/gitlane/   main.go only: parse flags, create the program
internal/git/     Run git, parse output. No UI code.
internal/graph/   Convert commits into graph rows. Pure functions.
internal/ui/      Bubble Tea models and views. No direct git calls.
internal/config/  Settings and key bindings
```

Rules:

1. Access Git through the `git` executable with `os/exec`. Use porcelain and machine-readable formats (`--porcelain=v2`, `-z`, `--format`). Do not parse human-readable output.
2. Hide Git behind an interface in `internal/git`. The UI depends on the interface. Tests use a fake.
3. Run every Git command inside a `tea.Cmd`. Never block `Update` or `View`.
4. Pass a `context.Context` to every Git command. Support cancel and timeout.
5. Send results back as typed messages (for example `commitsLoadedMsg`, `gitErrMsg`).
6. Keep one root model. Give each pane its own child model with its own `Update` and `View`.
7. Keep `View` free of side effects. Keep graph and parser code pure and covered by unit tests.
8. Load large lists in pages (commits, diff lines). Do not load a full history at start.
9. Set `LC_ALL=C` and `GIT_OPTIONAL_LOCKS=0` for read-only Git commands.

## Safety

Git operations can destroy work. Follow these rules in the application code:

- Ask for confirmation before any destructive action (force push, hard reset, branch delete, discard changes, drop stash).
- Never use `--force` when `--force-with-lease` is enough.
- Show the exact Git command and its error output to the user when a command fails.
- Never run tests against the repository of this project. Create a temporary repository with `t.TempDir()` and `git init`.

## Code style

- Follow standard Go conventions and `gofmt`.
- Return errors. Wrap them with `fmt.Errorf("...: %w", err)`. Do not use `panic` for normal errors.
- Keep functions short. Keep one responsibility for each package.
- Write table-driven tests.
- Keep Windows paths and line endings in mind. Use `filepath` for paths. Handle `\r\n` in Git output.
- Add comments only when they explain non-obvious behavior or mark something important (for example a workaround).
- Make colors adaptive: support dark and light terminals.

## Key bindings

Define all key bindings in `internal/config`, not in the views. Show them in a help bar built from the bindings. Do not add a binding without an entry in the help view.

## Language

- Answer in the language of the user's message.
- Write code, identifiers, commit messages and documents in English unless the user asks otherwise.
- Use short, direct sentences (see the user's global writing rules).

## Workflow

1. Read the current phase in `ROADMAP.md`.
2. Make small changes. Build and test after each change.
3. Mark finished tasks in `ROADMAP.md` (`[x]`).
4. Do not commit unless the user asks.

## Notes from implementation

- `git diff-tree` ignores `--first-parent`. `internal/git` finds the first parent with `rev-list --parents` and diffs against it.
- Commit lists use `--topo-order`. The default date order is not stable for commits with the same timestamp.
- The diff pane uses `viewport.Model` through its methods (`ScrollDown`, `ScrollLeft`, ...). Key handling stays in `internal/config`.
- UI tests use a fake `git.Client` and a `drain` helper that runs commands and feeds the messages back to the model.
- Write operations return an `opMsg`. The handler shows errors in a dialog and refreshes the status.
- Hunk staging builds a patch from the raw diff text and sends it to `git apply --cached --recount`. Do not change line endings in this text.
- Dialogs use `textarea` and `textinput` with the cursor blink turned off. A blinking cursor creates timer messages without end, and the test helper `drain` would never finish.
- Tests of the changes view use real temporary repositories. Call `SetPollInterval(0)` in these tests to disable polling.
- `git log` uses `--exclude=refs/stash --all`, so stash commits do not appear in the graph.
- Remote operations (`fetch`, `pull`, `push`) use `Runner.RunStream`. Git writes progress to stderr. The UI shows the last lines in a dialog (`startRemote`). `esc` cancels the context.
- A merge, cherry-pick or revert that stops with conflicts returns `*git.ConflictError`. `Repo.InProgress` reads the Git directory and starts no process, so the UI can call it often.
- `git.Error` contains stdout and stderr. Git prints `CONFLICT` lines on stdout.
- Deleting an unmerged branch first uses `-d`. After the error `IsNotMerged`, the UI asks again before `-D`.
- Pull modes come from `git.pull_mode` (`ff-only` is the default, then `merge` and `rebase`). `git.PullArgs` builds the arguments, `Repo.Pull(ctx, mode, onLine)` runs them with `GIT_EDITOR=true`. A pull that stops with conflicts returns `*git.ConflictError` with the operation from `InProgress`. The pull mode list exists in `config.PullModes` and `git.PullModes`. A test keeps both lists equal.
- `Repo.Reword` amends the message with `commit --amend --only` for HEAD. For an older commit it runs `rebase -i --autostash` with the action `reword` and `GIT_EDITOR="cp '<message file>'"`. `Repo.interactive` is the shared code of `InteractiveRebase` and `Reword`. The rebase editor does not offer `reword`.
- Undo is `PlanUndo` (pure part: `planUndo`) and `Undo`. `Undo` plans again and compares with the plan, so a changed reflog is refused. The UI asks for confirmation and shows `UndoPlan.Command()`. A rebase is one undo step: `planUndo` skips all `rebase` entries.
- Git opens an editor for `rebase --continue`, squash and `rebase -i`. Without a terminal this hangs. `Repo` runs these commands with `GIT_EDITOR=true`. `InteractiveRebase` writes the todo list to a temporary file and sets `GIT_SEQUENCE_EDITOR="cp '<file>'"` (forward slashes). Git for Windows runs it with its own `sh`.
- `Runner.Env` adds environment variables. Copy the runner for one call (`rr := *r.runner`).
- Full-screen views (reflog, search, file history, blame, submodules, rebase editor, conflict view) use one `screen` struct in `internal/ui/screen.go`. `App.screen` is non-nil while one is open. The screen handles keys before the global keys. `q` and `esc` close it.
- Bindings with `Screen: true` work only inside a full-screen view. The palette does not list them. `KeyMap.CheckDuplicates` checks global and screen keys as two separate groups.
- A conflict is parsed by `git.ParseConflicts`. Every line keeps its line ending, so joining the segments gives the original text.
- The configuration is JSON (`internal/config`). `DisallowUnknownFields` finds typos. Binding names come from the `KeyMap` field names in snake case (reflection). `App.ApplyConfig` must run before the program starts.
- The command palette sends the first key of a binding through `onKey`. `keyMsg` builds the key message. A test checks that `keyMsg(k).String() == k` for every default key.
- `View` must not change the model. Clamp scroll values in the key handler, not in `View`.
- Mouse events work only with `"mouse": true`. `historyMouse`, `workMouse` and `screenMouse` convert the position with the same layout functions as the views.
- Benchmarks: `go test ./internal/git ./internal/ui -run XXX -bench .`. `gittest.ImportLinear(n)` builds a big repository with `git fast-import`.
- Tests that need `ctrl+...` or arrow keys use `press` in `app_test.go`. Add new key names there.
- Settings, color picker and projects are screens (`settings.go`, `projects.go`). `App.changeConfig` copies the config, applies it with `ApplyConfig` and saves it with `config.Save` (`SetConfigPath`). Never write to `a.cfg` maps in place.
- The Tailwind palette in `tailwind.go` comes from tailwindcss v3.4.17 `src/public/colors.js`. A test checks the shape of the data.
- `switchRepo` builds a fresh `App` state, keeps configuration, size and theme, and raises all sequence counters so late messages of the old repository are ignored. The `Opener` (`App.open`) can be replaced in tests.
- Without a repository (`ui.NewPicker`) `App.noRepo` is true and `App.repo` is a stub where only `Root` works. Only the projects view and the settings that open from it (`screen.back`) are reachable. `switchRepo` builds a normal `App`.
- The graph filter is `git.RefFilter`. `FilteredCommits` builds the revision arguments: `--exclude=refs/stash --all` without a filter, else `--branches`, `--remotes`, `--tags` (with `--exclude` for single refs, relative to the kind) plus `HEAD`. `Only` passes one full ref name. `App.filter` is not saved to the configuration. `reload` keeps it.
- Jump: `startJump` selects the commit or sets `App.jumpTarget` and loads pages. `onCommits` calls `continueJump` after each page. `onKey` clears `jumpTarget`, so any key cancels. `jumpToHash` (screens) and `jumpToRef` use it.
- Pinned refs are in `Config.Pinned` (project root to full ref names). `App.setRefs` keeps the git order in `refsGit` and sorts a copy. Never sort `a.refs` in place. Change the map with `pinnedWith`, which copies it.
- Compare: `Repo.Compare(from, to)` returns the commits `from..to` (shown with `+`) and `to..from` (shown with `-`). `DiffRange` is `git diff from to`. The compare screen (`screenCompare`) uses row 0 for the whole diff. `App.cmpBase` holds the first side.
- Markdown files in the working tree can have CRLF line endings (`core.autocrlf`). Match text with both endings when you edit them by script.
- Syntax colors come from `internal/ui/code.go`, a line-based lexer (no dependency). Word diff uses `wordSpans` (token LCS). Both keep the text unchanged: only styles differ. A test strips ANSI and compares. `diffView.marks` and `hl` mark line-mode lines in `renderDiff`.
- `DiffOptions{IgnoreSpace}` goes to `Diff`, `WorkDiff` and `DiffRange`. `App.ignoreWS` (key `i`) is part of every diff cache key (`wsKey`). Hunk and line staging refuse while it is on, because the patch would not apply.
- Line staging: `FilePatch.LinePatch(selected, reverse)` builds the patch from patch line indexes (`ChangedLines`). Unselected `-` lines become context when staging. Unselected `+` lines become context when unstaging. `internal/ui/linestage.go` holds the line mode of the changes view.
- Inline merge tool: `ResolveConflictsCustom` with `ChooseCustom`. `screen.custom` holds the text. The `modalEdit` dialog uses a textarea. `NormalizeLines` converts the text to the line ending of the conflict.
- Git merges conflicts that are less than 4 lines apart into one. Tests with two conflicts need a gap of more lines.
- Presets: `config.ThemePresets` and `config.KeyPresets` are lists with a validation. Theme data is in `config/themes.go` (one palette of 11 slots for each variant). `Config.EffectiveColors()` is the preset with the own colors on top. `newTheme` and `effectiveColor` use it. A test checks that every preset has every color name of `ColorNames()`. Add a color name to the `palette.colors()` map when you add one to `colorTargets()`.
- Key presets change bindings by name (`keyPreset`). `ApplyKeys` applies the preset, then `keys`, then checks duplicates. A test checks `keyMsg(k).String() == k` for the keys of every preset.
- Custom commands: `internal/usercmd` runs `cmd /C` (Windows, `SysProcAttr.CmdLine`) or `sh -c`. The command gets data through `GITLANE_*` variables, never through text replacement. The palette item has the key `cmd:<index>` (`customIndex`). `App.cmdOK` holds the commands confirmed in this session. A child process can keep the output pipe open after a cancel: `Run` sets `WaitDelay`. Tests must not use `t.TempDir()` as folder for a command that outlives the test (Windows cannot remove a folder that a process uses).
- Layouts are `Config.Layouts` (screen `screenLayouts` in `layouts.go`, key `ctrl+y`). `changeConfig` copies the maps and the command list before a change.
- Title bar items (`Config.StatusBar`) are in `titleParts`.
- Project names, groups and last use: `Config.ProjectNames`, `ProjectGroups` and `ProjectUsed` use the path as stored in `Config.Projects` as key. `Config.ProjectName` falls back to the folder name. `sortProjects` (pure) orders the rows: by group, then by `ProjectSort` (`name` is the default). `refreshProjects` builds `prefix` and `suffix` and keeps the cursor on the same project. `markUsed` runs when a project opens (`onProjectOpened`) and at start (`App.MarkUsed`). `App.clock` replaces `time.Now` in tests. Removing a project removes its name, group and use entries. In the projects view `g` (`SetGroup`) hides the Top key.
- Releases: `.goreleaser.yaml` and `.github/workflows/release.yml`. `main.version` is set by `-ldflags`.
