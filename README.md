# Navaja Courier

**Portable, offline-first synchronization and authorized remote-workspace tooling.**

Courier is a Go-based synchronization bus for moving work between connected and isolated computers. Its planned remote desktop feature is opt-in, visible to the person using the remote computer, and requires explicit approval.

## Estado / Status

**Etapa 1:** infraestructura portable, SQLite y compilación cruzada.  
**Etapa 2:** interfaz web local y prueba de acceso dentro de una red local (LAN).

- Detección de la raíz USB y directorio autocontenido `.courier/`.
- SQLite puro en Go mediante `modernc.org/sqlite`, sin CGO.
- Interfaz oscura estilo centro de control.
- Modo local por defecto: solo `127.0.0.1`.
- Modo LAN opcional: permite abrir la vista previa desde otro dispositivo conectado al mismo router, incluso sin Internet.
- Endpoint de diagnóstico `/api/health`.

**Prueba con segundo dispositivo: PARALIZADA POR FALTA DE DISPOSITIVO DISPONIBLE.** La prueba con PS4 queda pausada hasta que se pueda disponer de un segundo dispositivo en condiciones de prueba. La PS4 actual está en hibernación y completamente desconectada, por lo que no puede participar en pruebas LAN ni USB en este momento. No se realizarán cambios en ella mientras permanezca aislada.

**Importante:** la vista LAN solo comprueba que otro dispositivo puede alcanzar el panel. Todavía NO transmite la pantalla de la otra PC, no empareja dispositivos y no permite control remoto.

## Requisitos

- Go 1.23 o posterior.

## Compilar

```bash
go mod tidy
go test ./...
bash scripts/build-release.sh
```

## Probar localmente

```bash
./dist/navaja-courier dashboard
```

Abre `http://127.0.0.1:8765`.

## Probar sin Internet en la misma red local

Los dos dispositivos deben estar conectados al mismo router o punto de acceso. El router puede no tener Internet; solo debe mantener activa la red local.

En el equipo que ejecuta Courier:

```bash
./dist/navaja-courier dashboard --lan --addr 0.0.0.0:8765
```

Busca la IP local de ese equipo (por ejemplo, con `ip -4 addr` en Linux). Desde el navegador del segundo dispositivo abre:

```
http://IP-LOCAL-DEL-EQUIPO:8765
```

También puedes comprobar el estado con:

```
http://IP-LOCAL-DEL-EQUIPO:8765/api/health
```

En Windows, ejecuta el comando equivalente:

```powershell
.\navaja-courier.exe dashboard --lan --addr 0.0.0.0:8765
```

El modo LAN está desactivado por defecto y solo sirve una vista previa de lectura. Úsalo únicamente en una red privada y de confianza; detenlo con Ctrl+C cuando termines. No lo expongas a Internet.

## Prueba con PS4

La PS4 no puede ejecutar el binario Windows `.exe` como si fuera una PC Windows. Si su navegador puede abrir páginas de la red local y está conectada al mismo router que el equipo Courier, puede servir como segundo dispositivo para comprobar si alcanza el panel. Esto no prueba captura de pantalla ni compatibilidad de Courier Host con PS4.

Si la PS4 está totalmente desconectada de cualquier red local, no podrá conectarse: sin Internet sí es posible, pero ambos dispositivos necesitan compartir una LAN (por router, punto de acceso o conexión directa compatible).

## Seguridad y próximas etapas

1. Emparejamiento explícito entre Courier Client y Courier Host.
2. Compartición de pantalla iniciada y aprobada localmente en el equipo Host.
3. Transporte cifrado y autenticado para redes distintas.
4. Transferencia de archivos y sincronización con confirmación del usuario.
5. Modo USB offline.

El Host no se ocultará, no se instalará de forma silenciosa y no permitirá acceso remoto sin consentimiento visible del usuario del equipo.

## Licencia

GNU GPL-3.0-only. See [LICENSE](LICENSE).
