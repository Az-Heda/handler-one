# CLAUDE.md

Guidance for Claude Code in this repository.

## Project

`bubble-ssh` is a terminal application written in Go. It stores SSH connection data and opens SSH sessions from a menu.
The user interface uses Bubble Tea v2.

Status: phases 0 to 5 done. Phase 6 (quality and release) is next. The SSH connection code is not tested against a real server: the project owner tests it manually (see the last item of phase 4 in ROADMAP.md).

## Language and style rules

- Write responses, documents and code comments in controlled technical language (see the user's global rules).
- Use English for code, identifiers, comments and documentation, unless the user asks for another language.
- Technical accuracy has priority over short text.

## Tech stack

| Area | Choice | Note |
|------|--------|------|
| Language | Go (latest stable) | Check `go.mod` for the exact version. |
| TUI framework | `charm.land/bubbletea/v2` | Use v2 APIs only. |
| UI components | `charm.land/bubbles/v2` | Text input, list, help, key bindings. |
| Styling | `charm.land/lipgloss/v2` | Same major version as Bubble Tea. |
| Database | SQLite through `modernc.org/sqlite` | Pure Go. No CGO. Works on Windows. |
| SSH client | `golang.org/x/crypto/ssh` | Native client with PTY. See "Connect flow". |
| Secret storage | OS keyring (`github.com/zalando/go-keyring`) | See "Security". |

Important: Bubble Tea v2 differs from v1. Before you write UI code, read the v2 documentation and the upgrade guide of the library. Do not copy v1 examples. Known differences to verify:

- The import path is `charm.land/...`, not `github.com/charmbracelet/...`.
- `View()` returns `tea.View`, not `string`.
- Key input arrives as `tea.KeyPressMsg`.

If a v2 API is not clear, read the module source in the Go module cache. Do not guess.

## Planned structure

```
bubble-ssh/
├── cmd/bubble-ssh/main.go     # Entry point. Starts the Bubble Tea program.
├── internal/
│   ├── model/                 # Domain types (Connection, Settings).
│   ├── store/                 # SQLite repository. No UI code here.
│   ├── secret/                # Password storage (keyring).
│   ├── sshclient/             # SSH session logic (tea.ExecCommand).
│   ├── theme/                 # Tailwind palette and Lip Gloss styles.
│   └── ui/
│       ├── app.go             # Root model. Routes between screens.
│       ├── nav/               # Screen interface and navigation messages.
│       ├── scroll/            # Visible window of long lists.
│       ├── uitest/            # Helpers for screen tests.
│       ├── menu/              # Main menu.
│       ├── picker/            # Connection list (Connect, Update, Delete).
│       ├── form/              # New and Update form (shared).
│       ├── confirm/           # Delete confirmation.
│       └── settings/          # Settings screen.
├── CLAUDE.md
├── README.md
└── ROADMAP.md
```

This structure is a plan. Change it when a good reason exists, and update this file.

## Architecture rules

- Keep one root model in `ui/app.go`. It holds the current screen and passes messages to it.
- Each screen is a sub-model with `Init`, `Update` and `View`.
- A screen sends a navigation message to go to another screen. A screen does not call another screen directly.
- Screens implement `nav.Screen` and do not use the store. A screen sends an action message (for example `nav.SaveConnectionMsg`). The root model runs the store work in a command.
- Repository errors (`ErrNotFound`, `ErrDuplicateName`) are in `model`, so `ui` does not import `store`.
- The `store` package does not import `ui`. The `ui` package uses `store` through an interface.
- Run all database and network work in `tea.Cmd` functions. Never block `Update`.
- The "New" and "Update" screens use the same `form` model. "Update" gives it a pre-filled `Connection`.
- All colors come from the `theme` package. Do not write color values in `ui`.

## Data model

`Connection` fields:

| Field | Type | Note |
|-------|------|------|
| `ID` | integer | Primary key. |
| `Name` | text | Required. Unique. Display name. |
| `Host` | text | Required. IP or host name. |
| `Port` | integer | Default 22. |
| `User` | text | Required. |
| `AuthMethod` | text | `password` or `key`. |
| `KeyPath` | text | Path to private key. Used with `key`. Empty: use the ssh-agent and the default keys in `~/.ssh` (like the `ssh` command). |
| `Description` | text | Free text about the machine. |
| `OS` | text | Example: Ubuntu 24.04. |
| `Tags` | text | Comma-separated list. |
| `Notes` | text | Free text. |
| `CreatedAt`, `UpdatedAt`, `LastConnectedAt` | timestamp | |

The password is not a column in this table. See "Security".

`Settings`: `theme` (name of a Tailwind color, default `indigo`). Store settings in the same database, in a key-value table.

## Menu

Items: `Connect`, `New`, `Delete`, `Update`, `Settings`, and `Quit`.

| Item | Behavior |
|------|----------|
| Connect | Show list. User selects an item. Start the SSH session. Show the shell. Return to the menu when the session ends. |
| New | Show empty form. Validate. Save to the database. |
| Delete | Show list. User selects an item. Ask for confirmation. Delete the record and its secret. |
| Update | Show list. User selects an item. Show the form pre-filled. Save changes. |
| Settings | Show settings. Apply the theme at once. Save it. |

## Connect flow

1. Read the `Connection` from the database.
2. Read the password from the keyring (if `AuthMethod` is `password`). A missing password is not an error: the session asks the user in the terminal. An encrypted key also asks for its passphrase.
3. Create a type that implements `tea.ExecCommand`.
4. Call `tea.Exec`. Bubble Tea releases the terminal to the SSH session and restores the TUI when `Run` returns.
5. In `Run`: dial the host, request a PTY, put the local terminal in raw mode, connect stdin and stdout, handle window resize, wait for the session to end.
6. Update `LastConnectedAt`.

Host key checking is required. Use `known_hosts` from `golang.org/x/crypto/ssh/knownhosts`. Ask the user before it adds an unknown host. Never set `InsecureIgnoreHostKey` as the default.

On Windows, the code turns on the virtual terminal modes of the console (`console_windows.go`) and uses `golang.org/x/term` for raw mode. Resize handling polls the terminal size, because Windows has no resize signal. The code uses a cancellable input reader, so the session input copy does not take the next key press after the session ends. The project owner verifies the behavior on each OS.

## Security

- Never write passwords in plain text in the SQLite file. Never write them to logs.
- Default: store passwords in the OS keyring. The key is the connection `ID`.
- If no keyring is available, use an encrypted file with a user-supplied master password. Do not use a hard-coded key. The file is `.secrets` in the folder of the executable. It uses Argon2id and AES-256-GCM (see `internal/secret`). `main.go` asks for the master password in the terminal before the TUI starts. The password field of the form is optional. An empty value keeps the saved password.
- The `secret` package picks the backend (`secret.Open`). The keyring check writes and removes a probe entry. Tests use `keyring.MockInit`, not the real keyring.
- The root model saves and removes passwords through the `ui.Secrets` interface. A secret error does not undo the database change. The root model shows a status message.
- Set file permissions of the database to the owner only (`0600`) where the OS supports it.
- Do not show passwords on screen. Use `EchoPassword` mode in the input.
- Keep secrets out of error messages.

## Theme

The theme setting is the name of a Tailwind CSS color. The app uses the 500 shade as the accent color.
Use these hex values (Tailwind v3 palette):

| Name | Hex | Name | Hex |
|------|-----|------|-----|
| cyan | `#06b6d4` | sky | `#0ea5e9` |
| blue | `#3b82f6` | indigo | `#6366f1` |
| violet | `#8b5cf6` | red | `#ef4444` | 
| purple | `#a855f7` | orange | `#f97316` |
| fuchsia | `#d946ef` | amber | `#f59e0b` |
| pink | `#ec4899` | yellow | `#eab308` |
| rose | `#f43f5e` | lime | `#84cc16` |
| emerald | `#10b981` | green | `#22c55e` |
| teal | `#14b8a6` | | |

Rules:

- Display names as `rose-500`, `emerald-500`, and so on.
- The theme sets the accent: selected item, borders, titles, focus.
- Lip Gloss downgrades colors on terminals with limited color support. Do not add custom handling for this.

## Storage location

The database is one SQLite file named `.sqlite3`. It is in the same folder as the executable.

- Get the folder with `os.Executable()`. Resolve symbolic links with `filepath.EvalSymlinks`.
- Create the file when it does not exist.
- With `go run`, the executable is in a temporary folder. For development, build the program with `go build` and run the binary.
- Do not commit `.sqlite3` to Git. Add it to `.gitignore`.
- The folder of the executable must be writable. Show a clear error when it is not.

## Commands

Run these after the Go module exists:

```
go build ./...            # Build
go run ./cmd/bubble-ssh   # Run
go test ./...             # Test
go vet ./...              # Static checks
gofmt -l .                # List unformatted files
```

## Coding conventions

- Follow standard Go style. Run `gofmt` before each commit.
- Return errors. Wrap them with `fmt.Errorf("context: %w", err)`.
- Do not use `panic` for expected errors.
- **Tests MUST NOT open SSH connections.** This includes real hosts, `localhost` and test SSH servers. The project owner tests the SSH connection manually. Do not run the application to test a connection.
- Keep the SSH code behind an interface in `sshclient`. Tests of other packages use a fake that does not use the network.
- Test the `store` package with an in-memory or temporary SQLite database.
- Test `Update` functions of the screens with messages. Do not test `View` output as exact strings, except in a small number of golden tests.
- Keep functions short. Keep one responsibility for each package.
- Add a dependency only when it is necessary. Tell the user when you add one.

## Rules for Claude

- Do not invent API names for Bubble Tea v2, Bubbles v2 or Lip Gloss v2. Check the source or documentation.
- Do not write or run tests that open an SSH connection. The user tests this part manually.
- Do not commit or push unless the user asks.
- Update this file when you change the structure, the stack or a rule.
- When a requirement is not clear, ask the user.
