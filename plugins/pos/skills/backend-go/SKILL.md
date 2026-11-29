---
name: backend-go
description: Convenciones del backend Go del POS — un binario en backend/cmd/server, net/http estándar con patrones de método, configuración con rutas configurables, log/slog con filtro de secretos, errores de dominio con mensajes en rioplatense, context y timeouts, puerto Reloj, nombres de dominio en español, pruebas de tabla e integración y herramientas go vet y staticcheck. Usala al escribir o revisar código en backend/.
---

# Backend (Go)

Fuentes: `CLAUDE.md` (Stack, Comandos, Convenciones), 10.1, T-PC1-01.

## Esqueleto
- Módulo Go en `backend/` (`go.mod` con la versión estable fijada en T-PC1-01; anotarla en `CLAUDE.md`).
- Un binario: `backend/cmd/server`. Dependencias permitidas: las del stack de `CLAUDE.md`. Cualquier otra → ADR.

## HTTP (`net/http`, sin framework)
```go
mux := http.NewServeMux()
mux.HandleFunc("GET /salud", h.Salud)
mux.HandleFunc("POST /api/ventas/{id}/items", h.AgregarItem)
srv := &http.Server{Addr: "127.0.0.1:" + cfg.Puerto, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
```
- Siempre `127.0.0.1` en la fase PC.
- JSON con `encoding/json`; importes enteros `*_centavos`; fechas RFC 3339 UTC.
- Errores: `{"error": {"codigo": "codigo_inexistente", "mensaje": "Ese código no existe"}}` con status 4xx/5xx. El mensaje es para el cajero; el detalle técnico va al log.

## Configuración
Valores por defecto en `config/` del repo; en producción `/var/lib/pos/config/`. **Todas** las rutas (base, secretos, backups, impresora, config) configurables por flag o variable de entorno; en pruebas, carpetas temporales.

## Logs
`log/slog` (JSON en producción, texto en dev) envuelto con el filtro de secretos (skill `seguridad-secretos`). Nunca `fmt.Println` ni `log.Printf` sueltos.

## Errores
- Sentinelas de dominio (`var ErrCodigoInexistente = errors.New("…")`), envolver con `%w`, `errors.Is/As` en el borde.
- Nada de `panic` para errores esperables.

## Concurrencia y tiempo
- `context.Context` primero en toda función que hace I/O; timeouts explícitos para red.
- Hora por el puerto `Reloj` (falso en pruebas). Guardar UTC; mostrar en America/Argentina/Buenos_Aires (`time.LoadLocation`, con `time/tzdata` embebido para no depender del SO).
- Goroutines con dueño y cierre ordenado (señales de `systemd`).

## Nombres
Dominio en español igual al documento (`Venta`, `ItemVenta`, `IntentoCobro`, `Comprobante`, `CuentaCobro`, `CajaTurno`). Infraestructura puede ir en inglés.

## Pruebas
- De tabla para el dominio (`[]struct{ nombre string; … }`), `t.Run(c.nombre, …)`.
- Integración con SQLite en `t.TempDir()` y adaptadores falsos.
- Sin `time.Sleep` para sincronizar; sin red real; sin `/var/lib/pos`.
- IDs del documento en comentarios.

## Herramientas
`make test` (`go test ./...`), `make lint` (`go vet ./...` + `staticcheck ./...`). `gofmt` obligatorio.
