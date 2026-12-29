---
name: backend-go
description: Convenciones del backend Go del POS — un binario en backend/cmd/server, net/http estándar con patrones de método, configuración con rutas configurables, log/slog con filtro de secretos, errores de dominio con mensajes en rioplatense, context y timeouts, puerto Reloj, nombres de dominio en español, pruebas de tabla e integración y herramientas go vet y staticcheck. Usala al escribir o revisar código en backend/.
---

# Backend (Go)

Fuentes: `CLAUDE.md` (Stack, Comandos, Convenciones), `.claude/rules/dependencias.md`, 10.1, T-PC1-01.

## Esqueleto
- Módulo Go en `backend/` (`go.mod`, Go 1.27.5; no se cambia sin un ADR, ADR 0117).
- Un binario: `backend/cmd/server`. Dependencias permitidas: las de `.claude/rules/dependencias.md`. Cualquier otra → ADR.

## HTTP (`net/http`, sin framework)
```go
ln, err := servidor.Escuchar(cfg.Direccion)       // POS_DIRECCION, por defecto 127.0.0.1:7070
mux := servidor.NuevoMux(version, registradores...) // trae GET /salud; cada módulo expone Rutas(...) (p. ej. "POST /api/caja/ticket/escanear")
h := servidor.ProtegerOrigen(ln.Addr().String(), mux, logger) // en main.go van antes la sesión y los permisos
srv := servidor.Nuevo(h, logger)                  // con timeouts
```
- Siempre `127.0.0.1` en la fase PC. La entrada de celulares es un segundo listener (`POS_DIRECCION_REMOTA`, `127.0.0.1:7071`) con su propio mux y `servidor.ProtegerOrigenDe`, detrás de `tailscale serve`; nunca pasa por `AvisarVisor` (ADR 0142). Una ruta nueva para el celular va en `permisos.Celular`, o en `rutas-sin-celular.txt`; la prueba obliga a una de las dos.
- JSON con `encoding/json`; importes enteros `*_centavos`; fechas RFC 3339 UTC.
- Errores: `{"error": {"codigo": "codigo_inexistente", "mensaje": "Ese código no existe"}}` con status 4xx/5xx. El mensaje es para el cajero; el detalle técnico va al log.

## Configuración
Valores por defecto en `config/` del repo; en producción `/var/lib/pos/config/`. **Todas** las rutas (base, secretos, backups, impresora, config) configurables solo por variables `POS_*` (sin flags; las rutas tienen que ser absolutas); en pruebas, carpetas temporales.

## Logs
`log/slog` (JSON en producción, texto en dev) envuelto con el filtro de secretos (skill `seguridad-secretos`). Nunca `fmt.Println` ni `log.Printf` sueltos.

## Errores
- Sentinelas de dominio (`var ErrCodigoInexistente = errors.New("…")`), envolver con `%w`, `errors.Is/As` en el borde.
- Nada de `panic` para errores esperables.

## Concurrencia y tiempo
- `context.Context` primero en toda función que hace I/O; timeouts explícitos para red.
- Hora por el puerto `Reloj` (falso en pruebas). Guardar UTC; mostrar en America/Argentina/Buenos_Aires (`reloj.ZonaAR()`, única fuente de la zona; ya trae `time/tzdata` embebido).
- Goroutines con dueño y cierre ordenado (señales de `systemd`).

## Nombres
Dominio en español igual al documento (`Venta`, `ItemVenta`, `IntentoCobro`, `Comprobante`, `CuentaCobro`, `CajaTurno`). Infraestructura puede ir en inglés.

## Pruebas
- De tabla para el dominio (`[]struct{ nombre string; … }`), `t.Run(c.nombre, …)`.
- Integración con SQLite en `t.TempDir()` y adaptadores falsos.
- Sin `time.Sleep` para sincronizar; sin red real; sin `/var/lib/pos`.
- IDs del documento en comentarios.

## Herramientas
`make test` (Go con temporales en memoria, Vitest, pruebas de instalación y del kit) y `make lint` (`go vet`, `go tool staticcheck`, compilación sin CGO, `gofmt`, eslint y svelte-check). Para una tanda, solo el paquete: `go test ./internal/<modulo>/...`.
