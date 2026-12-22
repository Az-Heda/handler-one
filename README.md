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
