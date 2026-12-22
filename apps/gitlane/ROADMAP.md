# ROADMAP

Status marks: `[ ]` open, `[x]` done.

Each phase gives a usable result. Do not start a phase before the previous phase is stable.

## Phase 0: Foundation

Result: an empty TUI that opens a repository.

- [x] Initialize the Go module and the directory layout.
- [x] Add `charm.land/bubbletea/v2`, `bubbles/v2` and `lipgloss/v2`.
- [x] Create the root model with alternate screen and resize handling.
- [x] Detect the repository from the argument or the current directory.
- [x] Add the `internal/git` interface and the `os/exec` runner (context, timeout, `LC_ALL=C`).
- [x] Add a test helper that creates a temporary repository.
- [x] Add a build script and a CI workflow (`build`, `vet`, `test`).
- [x] Add a basic theme (dark and light).

## Phase 1: Read-only viewer (MVP)

Result: browse history without changing the repository.

- [x] Load commits in pages (`git log` with a custom format and `-z`).
- [x] Show the commit list with hash, subject, author and date.
- [x] Show the branch and tag list (local and remote).
- [x] Show the commit details pane (message, files changed).
- [x] Show the diff of a selected commit and file (viewport, scroll).
- [x] Add pane focus change, help bar and quit.
- [x] Add error and loading states.

## Phase 2: Commit graph

Result: a readable graph like GitKraken.

- [x] Write the graph layout algorithm in `internal/graph` (lanes, merges, forks).
- [x] Add unit tests with known histories (linear, merge, octopus, many branches).
- [x] Draw the graph with Unicode box characters and a color for each lane.
- [x] Show branch and tag labels on commits.
- [x] Add an ASCII fallback for limited terminals.
- [x] Measure speed on a large repository (100 000 commits). Result: the layout of 100 000 synthetic commits takes about 35 ms (`TestLargeHistory`). The commit list loads in pages, so `git log` time does not depend on history size.

## Phase 3: Working tree and commit

Result: stage and commit from the TUI.

- [x] Show status (`git status --porcelain=v2 -z`) as staged and unstaged lists.
- [x] Refresh the status after file changes on disk (polling every 2 seconds, no extra dependency).
- [x] Stage and unstage files.
- [x] Stage and unstage single hunks.
- [x] Discard changes (with confirmation).
- [x] Add a commit message editor and the commit action.
- [x] Add amend.
- [x] Add stash: create, apply, pop, drop.

## Phase 4: Branches and remotes

Result: daily branch workflow.

- [x] Checkout a branch or a commit.
- [x] Create, rename and delete a branch (with confirmation).
- [x] Fetch, pull and push, with progress output. Pull uses `--ff-only`: it never creates a merge commit. Authentication must work without a prompt (SSH agent or credential helper).
- [x] Set the upstream branch.
- [x] Merge a branch. Show conflicts.
- [x] Cherry-pick and revert a commit.
- [x] Create and delete tags.
- [x] Use `--force-with-lease` for forced push, with confirmation.

## Phase 5: Advanced operations

Result: features for experienced users.

- [x] Rebase onto a branch or a commit (`B`). Conflicts use the conflict view. Continue (`X`), skip (`K`) and abort (`x`) work for rebase, merge, cherry-pick and revert.
- [x] Interactive rebase (reorder, squash, fixup, edit, drop) with a visual editor (`I`). Git reads the todo list through `GIT_SEQUENCE_EDITOR`. Reword is not in the editor: use `edit`, then amend. Ranges with merge commits are refused.
- [x] Conflict resolution view: choose ours, theirs or both for each conflict. The file is written and staged.
- [x] Reset (soft, mixed, hard) with confirmation (`e`). Hard reset shows the command and asks again.
- [x] Reflog view and recovery (`L`). The default recovery creates a branch. Reset and checkout are also possible.
- [x] File history (`H`, follows renames) and blame (`ctrl+b`).
- [x] Search commits by message, author and content (`/`).
- [x] Side-by-side diff (`|`) in the history view. The changes view keeps the unified diff, because hunk staging needs it.
- [x] Submodule status (`M`).

## Phase 6: Quality and release

Result: a stable first release.

- [x] Configuration file (colors, key bindings, layout) in JSON. Errors stop the start.
- [x] Mouse support (optional, off by default): click and wheel.
- [x] Command palette (`ctrl+p`).
- [x] Integration tests with temporary repositories (`internal/ui/integration_test.go`, plus the git tests).
- [x] Performance review and fixes. See the notes below.
- [x] Release builds for Windows, Linux and macOS (GoReleaser configuration and release workflow). The configuration is not validated with `goreleaser check` (the tool is not installed here). All six targets cross-compile.
- [x] User documentation in README. Screenshots are text captures in `docs/screens.md`. Image files need a real terminal.
- [x] Choose the final project name and licence: `gitlane`, MIT (holder: "gitlane contributors"). Name availability is not verified. The owner can still change both.

### Settings and projects (added after Phase 6)

- [x] Settings view (`,`): behavior, view, layout and all colors. Changes apply at once and are saved to the configuration file.
- [x] Color picker with the full Tailwind palette (22 hues x 11 shades, black, white) and hex input.
- [x] Projects view (`ctrl+o`): add a folder, remove it, open it. Opening resets and reloads every view from the new repository.

### Performance notes

Measured on 50 000 commits (Windows, antivirus active, a `git` process starts in about 0.11 s):

| Operation | Time |
|-----------|------|
| One page of the commit list (`--topo-order`) | 0.45 s at any offset |
| Same page with a commit-graph file | 0.17 s |
| `git status` | 0.22 s |
| `for-each-ref` | 0.12 s |
| Render of the history view | 5 ms |
| Style of a 5000-line diff, unified / side by side | 20 ms / 150 ms |

Fix: pages after the first one have 1000 commits, so a long scroll needs fewer Git calls. The README recommends a commit-graph file for big repositories. The program does not write one by itself.

## Phase 7: Productivity and customization

Result: faster daily work and more control over the interface. Work in the order of the groups. Each group is one commit.

### 7.1 Daily Git operations

- [x] Pull with rebase. Add a setting for the pull mode: `ff-only`, `merge` or `rebase`. Keep `ff-only` as the default.
- [x] Amend from the history view (`C`), with a new message and the staged changes. `W` changes only the message.
- [x] Reword any commit without the rebase editor (`W`). The first commit, commits off the current branch and ranges with merge commits are refused.
- [x] Undo the last operation with the reflog (`Z`). Show the command and ask for confirmation.

### 7.2 Graph navigation

- [x] Branch filter (`V`): show or hide local branches, remotes, tags and single refs, or show only one ref. HEAD always stays. The filter is not saved.
- [x] Compare view (`=`): compare two branches or two commits (commits only on one side, and the whole diff).
- [x] Jump to a ref (`J`): HEAD, upstream, previous branch, a name or a hash. It loads pages until it finds the commit.
- [x] Pinned branches (`*`): pinned refs stay at the top of the branch pane. They are saved per project (`pinned` in the configuration file).

### 7.3 Diff and staging

- [x] Word-level diff: highlight the changed words inside a changed line.
- [x] Syntax highlighting in diffs, based on the file extension.
- [x] Toggle to ignore whitespace (`-w`).
- [x] Line staging: stage and unstage single lines (extends hunk staging).
- [x] Inline merge tool: edit the result of a conflict by hand in the conflict view.

### 7.4 Customization

- [x] Custom commands in the palette. The configuration file defines the name and the shell command.
- [x] Theme presets with import and export of a theme file.
- [x] Key map presets (default and Vim).
- [x] Custom layouts: save and load named layouts.
- [x] Status bar items: ahead/behind, stash count and the operation in progress. The user can turn each item on or off.

### 7.5 Projects

- [x] Project groups.
- [x] Recent list: sort projects by last use.
- [x] Project names (`n`), with the folder name as default. The default order is by name.
- [x] Start outside a repository: show only the projects view and open nothing by itself.

### Notes

- Custom commands run a shell command from the configuration file. Show the full command before the first run and ask for confirmation.
- Line staging needs a patch builder. Reuse the hunk patch code and keep the line endings unchanged.
- Syntax highlighting is a new dependency decision. Check the standard library and the Charm packages first. State the reason if a new package is needed.

## Ideas (not scheduled)

- Pull request and issue view (GitHub, GitLab, Azure DevOps).
- Worktree management.
- Signed commit status.

## Open decisions

| Topic | Options | Status |
|-------|---------|--------|
| Git access | `git` executable, or `go-git` | `git` executable chosen (full feature set, same behavior as the user's Git). Review if speed is not enough. |
| Project name | `gitlane` | Chosen (availability not verified) |
| Licence | MIT, Apache-2.0 | MIT chosen |
| Minimum Git version | 2.30 | Proposed |
