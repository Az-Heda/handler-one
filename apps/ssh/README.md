# bubble-ssh

A terminal application to save SSH connections and open them from a menu.
It is written in Go and uses [Bubble Tea](https://charm.land) v2.

> Status: planning. The application is not implemented yet. This document describes the target behavior. See [ROADMAP.md](ROADMAP.md).

## Features

- Save SSH connections: host, port, user, password or key, and notes about the machine.
- Open a connection and use the remote shell in the same terminal.
- Create, update and delete connections.
- Choose the color theme from the Tailwind CSS 500 colors.

## Main menu

| Item | Action |
|------|--------|
| Connect | Select a saved connection. The application opens the SSH session. |
| New | Enter the data of a new connection. |
| Delete | Select a connection and delete it after confirmation. |
| Update | Select a connection and change its data. The form shows the current values. |
| Settings | Change the application settings, such as the theme. |

## Saved information

| Field | Description |
|-------|-------------|
| Name | Display name of the connection. |
| Host | IP address or host name. |
| Port | Port number. Default: 22. |
| User | Login user name. |
| Authentication | Password or private key. |
| Key path | Path to the private key file (key authentication). Leave it empty to use the ssh-agent and the default keys in `~/.ssh` (`id_ed25519`, `id_ecdsa`, `id_rsa`), like the `ssh` command. |
| Description | What the machine does. |
| OS | Operating system of the machine. |
| Tags | Words to group connections. |
| Notes | Free text. |

## Installation

Requirements: Go (latest stable version).

```
git clone <repository-url>
cd bubble-ssh
go build -o bubble-ssh ./cmd/bubble-ssh
```

Run the program:

```
./bubble-ssh
```

On Windows, run `bubble-ssh.exe`.

## Usage

| Key | Action |
|-----|--------|
| `↑` / `↓` | Move in a list or menu. |
| `Enter` | Select. |
| `Tab` / `Shift+Tab` | Move between form fields. |
| `Esc` | Go back. |
| `Ctrl+C` | Quit. |

These keys are planned. They can change during development.

## Themes

The accent color is one of the Tailwind CSS 500 colors:

`red-500`, `orange-500`, `amber-500`, `yellow-500`, `lime-500`, `green-500`, `emerald-500`, `teal-500`, `cyan-500`, `sky-500`, `blue-500`, `indigo-500`, `violet-500`, `purple-500`, `fuchsia-500`, `pink-500`, `rose-500`.

Change the theme in **Settings**. The change is applied at once.

## Data and security

- The application stores data in a SQLite database in a file named `.sqlite3`. The file is in the same folder as the executable. To back up or move your data, copy this file.
- Passwords are not stored in the database. The application stores them in the operating system keyring.
- If no keyring is available, the application stores passwords in an encrypted file named `.secrets`, in the same folder as the executable. The file uses AES-256-GCM. A master password protects it. The application asks for the master password when it starts. The application cannot recover a lost master password.
- When you update a connection, an empty password field keeps the saved password.
- The application sets the database file permissions to owner-only (`0600`) where the operating system supports it.
- To move your data to another computer, copy `.sqlite3`. Passwords in the operating system keyring do not move with the file. Enter them again on the new computer. If you use the encrypted file, copy `.secrets` also.
- The application checks the host key against the file `~/.ssh/known_hosts`. It shows the fingerprint and asks you before it trusts a new host. Answer `yes` to accept. If the key of a known host changes, the application refuses the connection. To accept the new key, remove the old line from the file.
- If no password is saved, the application asks for it when the connection starts. If a private key has a passphrase, the application asks for the passphrase. The application does not save the passphrase.
- When the remote shell ends, the application returns to the menu.
- Key authentication is the safer choice. Use it when the server supports it.

## Development

```
go build ./...
go test ./...
go vet ./...
```

Automated tests must not open SSH connections. The project owner tests the SSH connection manually.

See [CLAUDE.md](CLAUDE.md) for the architecture and the project rules.

## License

No license. This project is private and for personal use.
