# gitlane

A terminal Git client inspired by GitKraken. It shows the commit graph, branches, diffs and the working tree in one TUI. It is written in Go with [Bubble Tea v2](https://charm.land/bubbletea).

> **Status:** Phases 0 to 6 are done. See [the roadmap](../../.claude/apps/gitlane-roadmap.md).
>
> gitlane is part of [handler-one](../../README.md). Start it with `handler-one gitlane` or the standalone executable `gitlane`.

## Goals

- Show a readable commit graph with branches and tags.
- Stage, unstage, commit, push, pull and fetch from the keyboard.
- Create, rename, delete, merge and rebase branches.
- Show diffs side by side or inline.
- Work on Windows, Linux and macOS.
- Start fast on large repositories.

## Non-goals

- No replacement for the Git command line. Advanced commands stay in the shell.
- No cloud features (pull requests, issues, hosting integration) in version 1.
- No mouse-only features. Every action has a keyboard shortcut. The mouse is optional and off by default.

## Screens

[docs/screens.md](docs/screens.md) has text captures of the history view, the changes view, the rebase editor, the conflict view, blame, the reflog and the command palette.

```
╭─ Branches & tags ──╮╭─ Commits (9) ────────────────────────────────────╮╭─ Commit ─────────────────────────╮
│* main              ││44c68d6 ●     [main] Change the greeti… 2026-12-14││44c68d60dfa6f47be64c6d50bcfbba9aa…│
│  feature/login     ││4fad46e ●─╮   [v0.1.0] Merge branch 'f… 2026-12-14││Test User <test@example.com>      │
│  fix/typo          ││9c67c0b │ ●   [feature/login] Return a… 2026-12-14││2026-12-14 10:57:52               │
│  v0.1.0            ││d8d4a1b │ ●   Add login form            2026-12-14││parents: 4fad46e                  │
│                    ││d2c312d ●─┼─╮ Merge branch 'fix/typo'   2026-12-14││                                  │
```

## Requirements

- Git 2.30 or later in `PATH`
- A terminal with true color and Unicode support (use `--ascii` for a plain commit graph)
- Go (latest stable version), only to build from source

## Install

Build `handler-one` as described in the [main README](../../README.md). Then start gitlane:

```
handler-one gitlane [flags] [path-to-repository]
```

Do not use `go run` on this project.

| Flag | Meaning |
|------|---------|
| `--ascii` | Draw the commit graph with ASCII characters |
| `--config <file>` | Read this configuration file (JSON, YAML or TOML). See Configuration for the default |
| `--example-config` | Print an example configuration file |
| `--list-keys` | Print the binding names that the configuration accepts |
| `--export-theme <file>` | Write all colors in use (preset and own colors) to a theme file and exit |
| `--import-theme <file>` | Read a theme file, save its colors in the configuration file and exit |
| `--version` | Print the version |

## Use

The history view is the start view. Press `w` to switch to the changes view. Press `?` for the full list of keys. Press `ctrl+p` to open the command palette: type a part of a command name and press `enter`. The palette lists every action with its key and the custom commands (see Custom commands).

Actions that destroy work ask for confirmation. A failed Git command opens a dialog with the command and its error output.

### Navigation

| Key | Action |
|-----|--------|
| `tab`, `shift+tab` | Change pane |
| `j`, `k`, arrows | Move |
| `pgup`, `pgdn`, `g`, `G` | Page, first, last |
| `h`, `l` | Scroll the diff sideways |
| `enter` | In the branch list: jump to the commit. In the changes view: open a conflict file |
| `r` | Reload |
| `w` | History view or changes view |
| `\|` | Side-by-side diff on or off (history view) |
| `ctrl+p` | Command palette |
| `ctrl+y` | Layouts: save and load named layouts |
| `?`, `q` | Help, quit |

### Branches, tags and commits (history view)

| Key | Where | Action |
|-----|-------|--------|
| `o` | Branch list, commit list | Checkout a branch, a tag or a commit (detached HEAD) |
| `b` | Branch list, commit list | New branch at this point. HEAD moves to it |
| `R` | Branch list | Rename a local branch |
| `D` | Branch list | Delete a local branch, a remote branch or a tag (with confirmation) |
| `m` | Branch list | Merge into the current branch |
| `u` | Branch list | Use the remote branch as upstream of the current branch |
| `t` | Commit list | Create a tag |
| `y`, `v` | Commit list | Cherry-pick, revert |
| `B` | Branch list, commit list | Rebase the current branch onto this branch or commit |
| `I` | Commit list | Interactive rebase of the commits after the selected commit |
| `e` | Commit list | Reset the current branch to this commit: soft, mixed or hard |
| `W` | Commit list | Reword the selected commit: change only its message |
| `*` | Branch list | Pin or unpin the selected branch or tag. Pinned refs stay at the top, with a star |
| `=` | Branch list, commit list | Compare. The first press marks a base. The second press on another branch or commit opens the compare view |
| `V` | History view | Graph filter: hide or show branches, remotes and tags |
| `J` | History view | Jump to HEAD, the upstream, the previous branch, or a name or hash that you type |
| `C` | Commit list | Amend the last commit: new message and the staged changes |

### Remotes (both views)

| Key | Action |
|-----|--------|
| `f` | Fetch all remotes (with prune) |
| `F` | Pull. The mode comes from the settings: `ff-only` (default), `merge` or `rebase` |
| `P` | Push. A branch without upstream asks for the remote and sets the upstream |
| `ctrl+f` | Force push with `--force-with-lease`. It shows the command and asks for confirmation |

Git must not ask for a password. Use an SSH agent or a credential helper.

### Merge, cherry-pick, revert and rebase with conflicts

1. The operation stops and a dialog lists the conflicts. The title bar shows the operation in progress.
2. Press `w`. Conflict files have the mark `U`. Press `enter` on a file to open the conflict view.
3. In the conflict view, press `o` (ours, upper box), `t` (theirs, lower box) or `b` (both) for each conflict. Press `m` to edit the result by hand: the editor opens with the chosen side (or both sides). Press `ctrl+s` to keep the text or `esc` to cancel. Press `enter` to write the file and stage it.
4. Press `X` to continue. Press `K` to skip the current commit (rebase, cherry-pick, revert). Press `x` to abort.

During a rebase, "ours" is the branch that you rebase onto. "Theirs" is your own commit.

### Interactive rebase

Select the commit before the first commit to change. Press `I`. The editor lists the commits from the oldest to the newest.

| Key | Action |
|-----|--------|
| `p`, `s`, `f`, `e`, `d` | Pick, squash, fixup, edit (stop to amend), drop |
| `shift+↑`, `shift+↓` (or `K`, `J`) | Move the commit up or down |
| `enter`, `ctrl+s` | Start the rebase (with confirmation) |
| `esc` | Cancel |

The editor refuses a range with merge commits. The first commit cannot be squash or fixup. After an `edit` stop, change the commit, then press `X`.

### Graph filter, jump, pinned branches and compare

**Filter (`V`).** A dialog opens. Press `l`, `r` or `t` to hide or show local branches, remote branches or tags. Press `h` to hide or show the selected branch or tag (select it in the branch pane first). Press `s` to show only the selected branch or tag. Press `a` to show everything. HEAD stays in the graph, so the current branch cannot be hidden. Hidden refs are gray in the branch pane. The panes show "filtered" while a filter is active. The filter lasts for the session and resets when you open another project.

**Jump (`J`).** Press `h` (HEAD), `u` (upstream of the current branch), `p` (previous branch) or `n` (type a branch, tag or hash). The commit list loads more pages until it finds the commit. Any key cancels the search. `enter` on a branch in the branch pane works the same way. A commit that the filter hides is not found.

**Pinned branches (`*`).** Pinned refs move to the top of the branch pane. The program saves them in the configuration file (`pinned`), separately for each project.

**Compare (`=`).** Select a branch (branch pane) or a commit (commit list) and press `=`. The title bar shows the base. Select a second branch or commit and press `=` again. `esc` cancels. The compare view shows:

- The first row: the whole diff from the first side (A) to the second side (B), with a short summary. It is `git diff A B`.
- Rows with `+`: commits that only B has (`A..B`).
- Rows with `-`: commits that only A has (`B..A`).

Each list shows up to 500 commits. Press `tab` to scroll the diff. Press `enter` on a commit to show it in the history view.

### Reword, amend and undo

- `W` rewords the selected commit. The dialog shows the full message. `ctrl+s` saves. The file changes stay the same. For the last commit, git amends the message only and ignores the staged files. For an older commit, the program runs an interactive rebase with `reword` and `--autostash`. The commits after it get new hashes. The program refuses the first commit, a commit that is not on the current branch and a range with merge commits.
- `C` amends the last commit. It works in the history view and in the changes view. The dialog shows how many staged files join the commit. To change only the message, use `W`.
- `Z` undoes the last operation. It reads the reflog of HEAD, shows what it will do and the exact command, and asks for confirmation. It works in both views.

| Last operation | What `Z` does |
|----------------|---------------|
| checkout | `git checkout <previous branch or commit>` |
| commit, amend | `git reset --soft <previous position>`. The changes stay staged |
| rebase (all steps) | `git reset --keep <position before the rebase>` |
| merge, pull, reset, cherry-pick, revert | `git reset --keep <previous position>`. Local changes stay. Git refuses if it would overwrite them |

`Z` does not undo the first commit. It is refused while a merge, cherry-pick, revert or rebase is in progress. `Z` undoes one step. Press `Z` again for the step before. For older states use the reflog view (`L`).

### Reflog, search, file history, blame, submodules

| Key | Action |
|-----|--------|
| `L` | Reflog of HEAD. `enter`: create a branch at the entry (safe recovery). `e`: reset to it. `o`: checkout |
| `/` | Search commits. Text searches the message. `author:text` searches the author. `content:text` searches added or removed text (slow in big repositories) |
| `H` | History of the selected file (Files pane). It follows renames |
| `ctrl+b` | Blame of the selected file at the selected commit (Files pane) |
| `M` | Submodule status |

In a result list, press `enter` to show the commit in the history view, `tab` to scroll the diff and `esc` to close.

### Changes view

| Key | Action |
|-----|--------|
| `space` | Stage or unstage the file. In the diff pane: the current hunk |
| `n`, `N` | Next and previous hunk |
| `S` | Stage or unstage the current hunk |
| `ctrl+l` | Line mode: choose single lines to stage or unstage (see below) |
| `i` | Ignore white space in diffs (on and off). Hunk and line staging need it off |
| `A`, `U` | Stage all, unstage all |
| `d` | Discard the file (with confirmation). In the stash list: drop the stash |
| `c`, `C` | Commit, amend the last commit |
| `z` | Stash all changes, including untracked files |
| `a`, `p` | In the stash list: apply, pop |

In the commit dialog: `ctrl+s` saves, `ctrl+t` switches amend on or off, `esc` cancels. The changes view always shows the unified diff, because hunk staging needs it.

**Line staging.** Focus the diff pane and press `ctrl+l`. Move with the arrow keys. Press `space` to select or clear a line. Press `S` to select or clear all lines of the hunk. Press `n` or `N` to jump to another hunk. Press `enter` to stage the selected lines (or unstage them, in the staged list). Without a selection, `enter` uses the current line. `esc` or `ctrl+l` leaves the line mode.

**Diff colors.** Diffs show syntax colors for common languages and mark the changed words inside a changed line. The colors come from a small built-in lexer, not from a full parser. Turn both off with `view.syntax` and `view.word_diff`.

### Mouse

Set `"mouse": true` in the configuration. Click a row to select it. Turn the wheel to scroll the pane under the pointer. The terminal cannot select text while the mouse is on (most terminals allow `shift` + drag).

## Command line and command mode

Press `:` in the history or changes view. The command line opens at the bottom, and the matches open above it. Type a command name (`new_branch`), words of its description (`branch`) or its key (`b`). Choose with the arrow keys or `tab`, run with `enter`, leave with `esc`.

With command mode (Settings, or `command_only` in the file) the action keys of these two views are off. Only the movement keys, `tab`, `enter`, `esc`, `ctrl+c` and `:` work. Dialogs and full-screen views keep their keys. Type `:settings` to turn it off again.

## Settings and projects

Press `,` to open the settings view. Move with the arrows. Press `enter` (or `→`) to change a value, `←` to change it back. Every change applies at once and is saved to the configuration file.

| Group | Settings |
|-------|----------|
| Behavior | Key map preset (`default`, `vim`), command mode, mouse, pull mode (`ff-only`, `merge`, `rebase`), status refresh interval, side-by-side diff at start |
| View | ASCII graph, graph on or off, author column on or off, date format, tab width in diffs |
| Title bar | Show ahead / behind, stash count and operation in progress |
| Layout | Commit list height, branch pane width, width below which the branch pane hides |
| Colors | Theme preset, then every color of the interface, separate for light and dark terminals |

For a color row, `tab` (or `←` and `→`) chooses the light or the dark value. `enter` opens the color picker. It shows the whole Tailwind CSS palette (22 hues, shades 50 to 950, plus black and white). Move with the arrows and press `enter` to use a color. Press `#` to type a hex color (`#rrggbb`) or a number from 0 to 255. `x` resets a color to its default. The picker starts on the current color when it is a Tailwind color.

Press `ctrl+o` to open the projects view. A project is the folder of a Git repository.

| Key | Action |
|-----|--------|
| `a` | Add a project. The program checks that the folder is in a Git repository and stores the root of the repository |
| `enter` | Open the project. The whole interface (branches, commits, changes, stashes, title) loads from that repository |
| `n` | Set the name of the project. The list shows the folder name until you set one. An empty name goes back to the folder name |
| `g` | Set the group of the project. An empty name removes the group. In this view `g` does not jump to the top: use `home` |
| `,` | Open the settings. `esc` goes back to the projects view |
| `x` | Remove the project from the list (the folder stays on the disk). The name, the group and the last use are removed too |

The view lists the groups by name (case does not matter) and shows the group before the path, for example `[work] api  C:\\work\\api`. Projects without a group come last. A project that you opened shows `used <date>` (the date format of the settings). Each row shows the name, then the path. The setting "Project order" chooses the order inside a group: `name` (alphabetically, case does not matter, default), `added` (order of addition) or `recent` (last use first, never used last). The program stores the time when you open a project in the view and when you start the program in a folder that is a project.
If you start gitlane without a path in a folder that is not a repository, it shows only the projects view. It opens no project by itself. `enter` opens a project, `a` adds one, `,` opens the settings and `q` quits. You cannot close this view. A path argument that is not a repository is an error. Single key bindings are not in the settings view: set them in the file (see below).

### Theme presets and theme files

The setting "Theme preset" chooses `default`, `nord`, `dracula`, `gruvbox`, `solarized`, `tokyonight`, `catppuccin`, `rosepine`, `everforest`, `kanagawa`, `onedark`, `blossom-pink`, `pollen-gold` or `spring-sky`. Each preset has colors for light and for dark terminals. Your own colors stay on top of the preset: press `x` on a color row to go back to the preset color.

`handler-one gitlane --export-theme my.json` writes every color in use to a file. `handler-one gitlane --import-theme my.json` reads such a file and saves its colors in the configuration file. The import sets the preset to `default`, so the file alone decides the colors. The file has the form `{"colors": {"branch": "#87d787", "tag": {"light": "#005f87", "dark": "#5fafd7"}}}`. It can hold only some colors.

### Key map presets

The setting "Key map preset" chooses `default` or `vim`. The `vim` preset adds `ctrl+f` (page down) and `ctrl+b` (page up), as Vim does. It moves blame to `ctrl+g` and force push to `ctrl+x`. The keys `h j k l`, `g` and `G` work in both presets. Keys in the `keys` section of the file come after the preset and win.

### Layouts

Press `ctrl+y` to open the layouts view. A layout is the set of the `layout` section: list height, branch pane width, hide width, ASCII graph, side-by-side diff and refresh interval.

| Key | Action |
|-----|--------|
| `a` | Save the current layout under a name (an existing name is replaced) |
| `enter` | Load the layout. It applies at once and is saved as the current layout |
| `x` | Remove the layout (with confirmation) |

### Title bar items

The title bar shows the branch, `↑ahead ↓behind`, `stash N` and the operation in progress (`MERGE IN PROGRESS`). Turn each of the last three off in the settings view (`status_bar`).

### Custom commands

Add shell commands to the `commands` list of the configuration file. They appear in the command palette (`ctrl+p`) with the key text `run`.

```json
"commands": [
  { "name": "Open in editor", "command": "code \"%GITLANE_ROOT%\"" },
  { "name": "Show commit", "command": "git show --stat $GITLANE_HASH" }
]
```

The program runs the command with `cmd /C` on Windows and with `sh -c` on other systems, in the root folder of the repository. The environment has `GITLANE_ROOT`, `GITLANE_HASH` (selected commit in the history view), `GITLANE_BRANCH` and `GITLANE_FILE` (selected file). Use these variables in the command. The program does not insert text into the command line, so a branch name cannot inject code. (Use `%NAME%` on Windows and `$NAME` elsewhere.)

Before the first run of a command in a session, the program shows the full command and asks for confirmation. `esc` cancels a running command (limit: 10 minutes). The output (last 15 lines) shows in a dialog. After the command, the program reloads the history and the status. A command is not sandboxed: it has your rights. Add only commands that you trust.

## Configuration

The configuration file is `config/gitlane/config.yaml`, `config.json` or `config.toml` next to the executable. Keep only one. The settings view rewrites the file in the same format, without comments. A new file is YAML. A missing file is not an error. Unknown fields, wrong values and duplicate keys are errors, and the program does not start.

`theme` and `mouse` can also come from the common file (see the [main README](../../README.md)). gitlane writes them into its own file only when you set them for gitlane. The example shows the fields in JSON:

```json
{
  "keys": { "quit": ["q", "ctrl+c"], "stage_all": ["A"] },
  "colors": { "branch": { "light": "#008700", "dark": "#87d787" }, "added": "#5fd75f" },
  "layout": {
    "top_height_percent": 55,
    "refs_width": 0,
    "hide_refs_below": 90,
    "ascii_graph": false,
    "side_by_side": false,
    "poll_ms": 2000
  },
  "view": { "show_graph": true, "show_author": true, "date_format": "2006-01-02", "tab_width": 4, "syntax": true, "word_diff": true, "ignore_whitespace": false },
  "mouse": false,
  "command_only": false,
  "git": { "pull_mode": "ff-only" },
  "theme": "default",
  "keymap": "default",
  "status_bar": { "ahead_behind": true, "stash": true, "operation": true },
  "layouts": { "tall": { "top_height_percent": 70, "refs_width": 0, "hide_refs_below": 90, "ascii_graph": false, "side_by_side": false, "poll_ms": 2000 } },
  "commands": [{ "name": "Show commit", "command": "git show --stat $GITLANE_HASH" }],
  "projects": ["C:\\work\\api", "C:\\work\\web"],
  "project_sort": "name",
  "project_names": { "C:\\work\\api": "Payments API" },
  "project_groups": { "C:\\work\\api": "work" },
  "project_used": { "C:\\work\\api": 1760000000 }
}
```

- `keys`: a binding name and the list of keys. Run `handler-one gitlane --list-keys` for the names. A key is a letter (`G`), `ctrl+f`, `alt+x`, `shift+tab`, `space`, `enter`, `esc`, `tab`, an arrow name or `pgup`. The help view and the palette show the new keys.
- `colors`: a name and a color. A color is `#rrggbb`, a number from 0 to 255, or an object with `light` and `dark`. Names: `title`, `selected` (background), `status`, `muted`, `error`, `border`, `border_focus`, `hash`, `author`, `date`, `added`, `removed`, `hunk`, `head`, `branch`, `remote`, `tag`, `syntax_keyword`, `syntax_string`, `syntax_comment`, `syntax_number`, `lane_1` to `lane_8`.
- `view.date_format`: one of `2006-01-02`, `02/01/2006`, `01/02/2006`, `02 Jan 06` (Go date layouts). `view.tab_width`: 1 to 8. `view.syntax`, `view.word_diff`: syntax colors and changed-word marks in diffs. `view.ignore_whitespace`: start with white space ignored.
- `git.pull_mode`: `ff-only` (default: never creates a commit and fails if the branches diverged), `merge` or `rebase`. With `rebase`, the program asks first if you have local commits. If the pull stops with conflicts, use the conflict view as for any rebase or merge.
- `theme`: a color preset (`default`, `nord`, `dracula`, `gruvbox`, `solarized`, `tokyonight`, `catppuccin`, `rosepine`, `everforest`, `kanagawa`, `onedark`, `blossom-pink`, `pollen-gold`, `spring-sky`). `colors` changes single colors of the preset.
- `command_only`: turn off the action keys (see Command line and command mode).
- `keymap`: a key preset (`default`, `vim`). `keys` changes single bindings of the preset.
- `status_bar`: `ahead_behind`, `stash`, `operation` turn the items of the title bar on or off.
- `layouts`: named layouts (same fields as `layout`). The program writes them in the layouts view.
- `commands`: custom commands, each with `name` (unique) and `command`.
- `pinned`: the pinned refs of each project. The key is the root folder of the repository. The values are full ref names, for example `refs/heads/main`. The program writes this list when you press `*`.
- `projects`: the folders of the projects view. The program writes this list when you add or remove a project.
- `project_sort`: `name`, `added` or `recent`. `project_names`: the name of each project folder (without an entry, the folder name). `project_groups`: the group name of each project folder. `project_used`: the time of the last use (Unix seconds). The program writes these three maps.
- `layout.top_height_percent`: height of the commit list (25 to 80). `refs_width`: width of the branch pane (0 = automatic, else 12 to 60). `hide_refs_below`: hide the branch pane in narrower terminals. `poll_ms`: how often the changes view reads the status (0 = off).

## Large repositories

Each page of the commit list needs a full walk of the history because the list uses `--topo-order`. On a repository with 50 000 commits, one page takes about 0.45 s. A commit-graph file reduces this to about 0.17 s. Run this once in such a repository:

```
git commit-graph write --reachable
```

## Develop

Run these in the repository root:

```
make build   # build bin/handler-one
make check   # build, vet, gofmt check and tests
make bench   # benchmarks
```

The tests start many `git` processes. A full run can take several minutes on a machine with an aggressive antivirus.

```
command.go        cobra command
internal/git/     Git commands and output parsers
internal/graph/   Commit graph layout algorithm
internal/ui/      Bubble Tea models, views and styles
internal/config/  Settings and key bindings
```

## Documents

- [the roadmap](../../.claude/apps/gitlane-roadmap.md): phases and tasks. It was written for the standalone project.
- [docs/screens.md](docs/screens.md): text captures of the views.

## Licence

MIT. See [LICENSE](LICENSE).
