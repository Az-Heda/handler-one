# sshman

A terminal application to save SSH connections and open them from a menu.
It is written in Go and uses [Bubble Tea](https://charm.land) v2.
It is part of [handler-one](../../README.md) and was the standalone program `bubble-ssh`.

> The application works, but the SSH connection code has no automated test against a server. See [the roadmap](../../.claude/apps/sshman-roadmap.md).

## Features

- Save SSH connections: host, port, user, password or key, and notes about the machine.
- Open a connection and use the remote shell in the same terminal.
- Create, update and delete connections.
- Choose one of the themes that all handler-one applications share.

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

Build `handler-one` as described in the [main README](../../README.md). Then run:

```
handler-one sshman
```

The standalone executable `sshman` does the same.

## Usage

| Key | Action |
|-----|--------|
| `↑` / `↓` | Move in a list or menu. |
| `Enter` | Select. |
| `Tab` / `Shift+Tab` | Move between form fields. |
| `Esc` | Go back. |
| `Ctrl+C` | Quit. |

## Themes

The themes are listed in the [main README](../../README.md). Change the theme in **Settings**. It applies at once and is saved in `config/sshman/config.yaml` (or `.json`, `.toml`). Without an own theme, sshman uses the common file.

## Data and security

- The application stores the connections in a SQLite database, `config/sshman/.sqlite3` next to the executable. To back up or move your data, copy this file. Version 1.0.0 used `config/ssh/`: sshman renames that folder at its first start.
- Passwords are not stored in the database. The application stores them in the operating system keyring, under the service name `bubble-ssh`.
- If no keyring is available, the application stores passwords in an encrypted file named `.secrets`, in the same folder as the database. The file uses AES-256-GCM. A master password protects it. The application asks for the master password when it starts. The application cannot recover a lost master password.
- When you update a connection, an empty password field keeps the saved password.
- The application sets the database file permissions to owner-only (`0600`) where the operating system supports it.
- To move your data to another computer, copy `.sqlite3`. Passwords in the operating system keyring do not move with the file. Enter them again on the new computer. If you use the encrypted file, copy `.secrets` also.
- The application checks the host key against the file `~/.ssh/known_hosts`. It shows the fingerprint and asks you before it trusts a new host. Answer `yes` to accept. If the key of a known host changes, the application refuses the connection. To accept the new key, remove the old line from the file.
- If no password is saved, the application asks for it when the connection starts. If a private key has a passphrase, the application asks for the passphrase. The application does not save the passphrase.
- When the remote shell ends, the application returns to the menu.
- Key authentication is the safer choice. Use it when the server supports it.

## Development

Run `make check` in the repository root.

Automated tests must not open SSH connections. The project owner tests the SSH connection manually.

