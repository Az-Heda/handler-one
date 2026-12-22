# handler-one

One executable for several terminal applications: `handler-one <application>`.

## Layout

| Path | Content |
|------|---------|
| `main.go` | Entry point. |
| `cmd/` | Root command. |
| `apps/` | One folder for each application. |
| `shared/` | Code that two or more applications use. |

## Build

```
go build -o bin/handler-one .
```

## Applications

| Command | Description | Code |
|---------|-------------|------|
| `handler-one gitlane [options] [path]` | Terminal Git client. | `apps/gitlane/` |

The documents in `apps/gitlane/` come from the standalone project. Their build commands and paths are not updated.

To set the version that `gitlane -version` prints, build with
`-ldflags "-X handler-one/apps/gitlane.version=v1.2.3"`.
