# Courier

**Navaja Courier — portable, offline-first synchronization for removable drives.**

Courier is a Go-based synchronization bus and local offline portal designed to move work and resources between connected and isolated computers.

## Estado / Status: Etapa 1 — infraestructura

- Detección de la raíz USB relativa al ejecutable / USB root detection relative to the executable.
- Directorio autocontenido `.courier/` / Self-contained `.courier/` data directory.
- SQLite puro en Go mediante `modernc.org/sqlite`, sin CGO / Pure-Go SQLite through `modernc.org/sqlite`, no CGO.
- Esquema inicial para cola, artefactos y snapshots / Initial queue, artifact, and snapshot schema.
- Compilación cruzada Linux amd64 y Windows amd64 / Linux amd64 and Windows amd64 cross-builds.

## Requisitos / Requirements

- Go 1.23 o posterior / Go 1.23 or newer.
- Linux x86_64 como sistema de compilación actual / Linux x86_64 as the current build host.

## Compilar / Build

```bash
go mod tidy
bash scripts/build-release.sh
go test ./...
```

Los binarios se generan en `dist/`:
- `dist/navaja-courier` — Linux amd64.
- `dist/navaja-courier.exe` — Windows amd64.

Binaries are generated in `dist/` with the names listed above.

## Inicializar la USB / Initialize the USB

Copia el binario correspondiente a la raíz de la memoria USB y ejecútalo desde allí.

Copy the matching binary to the USB root and run it from that location.

Linux:
```bash
./navaja-courier init
```

Windows:
```powershell
.\navaja-courier.exe init
```

Courier crea sus datos únicamente dentro de `.courier/` bajo la carpeta del ejecutable. También se puede indicar una ruta explícita con `--root PATH`.

Courier writes application data only to `.courier/` beneath the executable directory. An explicit root can be selected with `--root PATH`.

## Comandos / Commands

- `courier init [--root PATH]`
- `courier status`
- `courier version`
- `courier help`

## Licencia / License

GNU GPL-3.0-only. See [LICENSE](LICENSE).
