# Roadmap

Legend: `[ ]` not started, `[x]` done.

## Phase 0: Project setup

- [x] Run `go mod init` and add the dependencies (Bubble Tea v2, Bubbles v2, Lip Gloss v2).
- [x] Create the directory structure (see [CLAUDE.md](CLAUDE.md)).
- [x] Add a `.gitignore`.
- [x] Add a minimal Bubble Tea v2 program that starts and quits.
- [x] Select a license. Decision: no license. The project is private, for personal use.

## Phase 1: Data layer

- [x] Define the `Connection` and `Settings` types.
- [x] Open the SQLite database `.sqlite3` in the folder of the executable.
- [x] Add schema creation and a simple migration mechanism.
- [x] Implement the repository: create, read, list, update, delete.
- [x] Add unit tests with a temporary database.

## Phase 2: Theme

- [x] Add the 17 Tailwind 500 colors to the `theme` package.
- [x] Build the Lip Gloss styles from the selected color.
- [x] Store the selected theme in the settings table.

## Phase 3: Screens

- [x] Root model and screen navigation.
- [x] Main menu.
- [x] Connection list (shared by Connect, Update and Delete).
- [x] Form for New, with validation.
- [x] Form for Update (same form, pre-filled).
- [x] Delete confirmation.
- [x] Settings screen with theme preview.
- [x] Help bar with key bindings.
- [x] Error and status messages.

## Phase 4: SSH connection (MVP end)

- [x] Native SSH client with PTY (`golang.org/x/crypto/ssh`).
- [x] Password and private key authentication.
- [x] `tea.Exec` integration: release the terminal, restore the TUI at the end.
- [x] Window resize handling.
- [x] Host key check with `known_hosts`.
- [x] Update `LastConnectedAt`.
- [ ] Test on Windows, Linux and macOS. The project owner tests SSH connections manually. Automated tests must not open SSH connections.

## Phase 5: Security

- [x] Add a password field to the form (EchoPassword).
- [x] Store passwords in the OS keyring.
- [x] Remove the secret when the user deletes a connection.
- [x] Encrypted file fallback when no keyring exists.
- [x] Set owner-only permissions on the database file.

## Phase 6: Quality and release

- [ ] Tests for the `Update` functions of the screens. No test opens an SSH connection.
- [ ] Continuous integration (build, vet, test).
- [ ] Release builds for Windows, Linux and macOS.
- [ ] Finish the README (screenshots, final key bindings).

## Future ideas

These items are not committed.

- [ ] Search and filter in the connection list.
- [ ] Sort by name, last use or tag.
- [ ] Filter by tag.
- [ ] Jump host (bastion) support.
- [ ] Port forwarding settings for each connection.
- [ ] Import from `~/.ssh/config`.
- [ ] Export and import of connections (without secrets).
- [ ] SFTP file transfer.
- [ ] Run a saved command after connect.
- [ ] Light and dark base mode.
- [ ] Connection health check (ping) in the list.

## Open decisions

- Native SSH client or external `ssh` program. Current plan: native client, because the external program cannot take a password from the command line, and Windows has no `sshpass`.
- Keyring library and the exact fallback design.
- Final key bindings.
