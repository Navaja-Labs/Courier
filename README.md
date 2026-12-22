# Navaja Courier

**Portable, offline-first synchronization and authorized remote-workspace tooling.**

Courier is a Go-based synchronization bus for moving work between connected and isolated computers. Its planned remote desktop feature is opt-in, visible to the person using the remote computer, and requires explicit approval.

## Estado / Status

**Etapa 1:** infraestructura portable, SQLite y compilación cruzada.  
**Etapa 2 (inicio):** primera interfaz web local integrada. Esta interfaz es todavía una maqueta funcional de navegación; la transmisión de pantalla, el emparejamiento y el control remoto aún no están implementados.

- Detección de la raíz USB y directorio autocontenido `.courier/`.
- SQLite puro en Go mediante `modernc.org/sqlite`, sin CGO.
- Esquema inicial para cola, artefactos y snapshots.
- Interfaz oscura estilo centro de control, con panel principal para el escritorio remoto.
- Servidor de interfaz limitado a `127.0.0.1`; no expone el panel a la red.

## Requisitos / Requirements

- Go 1.23 o posterior.
- Linux x86_64 como sistema de compilación actual.

## Compilar / Build

```bash
go mod tidy
go test ./...
bash scripts/build-release.sh
```

Los binarios se generan en `dist/`:
- `dist/navaja-courier` — Linux amd64.
- `dist/navaja-courier.exe` — Windows amd64.

## Probar el panel / Run the dashboard

En CachyOS o Linux:

```bash
./dist/navaja-courier dashboard
```

Abre `http://127.0.0.1:8765` en el navegador. Detén el servidor con `Ctrl+C`.

En Windows:

```powershell
.\dist\navaja-courier.exe dashboard
```

El panel escucha exclusivamente en loopback. No intentes exponerlo a Internet: todavía no incorpora autenticación de pares, cifrado de transporte ni retransmisión remota.

## Inicializar la USB / Initialize the USB

Copia el binario correspondiente a la raíz de la memoria USB y ejecútalo desde allí.

Linux:
```bash
./navaja-courier init
```

Windows:
```powershell
.\navaja-courier.exe init
```

Courier crea sus datos únicamente dentro de `.courier/` bajo la carpeta del ejecutable. También se puede indicar una ruta explícita con `--root PATH`.

## Próximas etapas / Next stages

1. Emparejamiento explícito entre Courier Client y Courier Host.
2. Compartición de pantalla iniciada y aprobada localmente en el equipo Host.
3. Transporte cifrado y autenticado, con conexión remota segura a través de redes distintas.
4. Transferencia de archivos y sincronización con confirmación del usuario.
5. Modo USB offline.

El Host no se ocultará, no se instalará de forma silenciosa y no permitirá acceso remoto sin consentimiento visible del usuario del equipo.

## Licencia / License

GNU GPL-3.0-only. See [LICENSE](LICENSE).
