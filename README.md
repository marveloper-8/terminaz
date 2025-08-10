## terminaz

A minimal cross-platform terminal launcher in Go.

- Unix: spawns your `$SHELL` inside a PTY, sets raw mode, and handles resize.
- Windows: launches the default shell (`%COMSPEC%`) attached to the current console and enables ANSI/VT.

### Build

```bash
go build ./cmd/terminaz
```

### Run

```bash
./terminaz
```

On Windows from `cmd.exe` or PowerShell:

```powershell
terminaz.exe
```

Environment variables:

- `TERMINAZ_SHELL` (Windows only): set to `pwsh`, `powershell`, or a custom shell path.


