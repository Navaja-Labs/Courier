# Courier

**Portable offline-first synchronization for removable drives.**

Courier is a Go-based synchronization bus and local offline portal designed to move work and resources between connected and isolated computers.

## Stage 1 status

The initial infrastructure provides:

- Portable root detection relative to the executable.
- A self-contained `.courier/` data directory.
- SQLite through `modernc.org/sqlite` (pure Go, no CGO).
- Initial queue, artifact, and snapshot schema.
- Cross-compilation targets for Linux amd64 and Windows amd64.

## Requirements

- Go 1.23 or newer.
- Linux x86_64 for the current release build host.

## Build

```bash
go mod tidy
bash scripts/build-release.sh
```

The binaries are written to `dist/`.

Run the test suite with `go test ./...`.

## Initialize a USB workspace

Place the appropriate binary in the USB root, then run:

Linux:
```bash
./courier-linux-amd64 init
```

Windows:
```powershell
.\courier-windows-amd64.exe init
```

Courier creates its data only below the executable directory in `.courier/`. Use `--root PATH` to select another directory explicitly.

## Commands

- `courier init [--root PATH]`
- `courier status`
- `courier version`

## License

GNU General Public License v3.0 only. See [LICENSE](LICENSE).
