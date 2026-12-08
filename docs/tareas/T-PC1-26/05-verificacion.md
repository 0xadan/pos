# Verificación — T-PC1-26

Commit base: `1fc41d92da259142d4e9219846a13bb56261eca4` · Verificado sobre: `working tree` · Fecha: 2026-12-08

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ 55 paq. Go (`cmd/server`+`shared/db` uncached OK), 44/1454 Vitest, 9/9 `medir-ram`, 4/4 `instalacion_test.sh` |
| `make lint` | ✅ `go vet` (±e2e), `staticcheck` (±e2e), `CGO_ENABLED=0 build`, `gofmt`, `eslint`, `svelte-check` (0 err/warn) |
| `make test-e2e` | N/A (no toca `frontend/` ni la caja web) |
| `guardarrailes.py --base 1fc41d9…` | ✅ 29 archivos, 0 errores, 1 aviso (`inicio.go:184` log `"clave de datos generada"` con ruta, sin secreto) |
| `trazabilidad.py --tarea T-PC1-26 --estricto` | ✅ 2/2 (`RF-74`, `CP-33`) + citas `RN-21`, `RNF-04/05/11/15/16`, `RF-26`, `CP-46` |

## Definición de terminado
- [x] **Requisitos / *Acepta*:** `CP-33` y `RF-74` cubiertos (`actualizacion_test.go`, `base_test.go`, `instalacion_test.sh`). Gherkin: N/A (sin escenarios en maestro).
- [x] **Pruebas:** 5 tests Go nuevos/ampliados + 4 bloques bash con stubs/PTY, sin hardware ni servicios reales; `make test` y `make lint` en verde; e2e N/A.
- [x] **Reglas:** Dinero/outbox N/A; `instalar.sh` idempotente; offline con `.tar.gz` local; RN-21 (`ACTUALIZACION_SISTEMA`, `VOLVER_ATRAS`, `BACKUP_CREADO` + PIN); sin secretos en disco/logs (frase en RAM); `127.0.0.1:7070` en `pos.service`; `guardarrailes.py` 0 errores.
- [ ] **Documentación (pendiente F6):** atajos `H` N/A; maestro sin cambios ✅; faltan `CHANGELOG.md`, ADR `0027`, `05-verificacion.md` y cierre (`documentador`).

## Criterio *Acepta* — prueba manual para el Dueño (`CP-33`)
1. Correr `make build && make paquete-release` y en Mint ejecutar `sudo scripts/instalar.sh` y `sudo scripts/primer-arranque.sh` (PIN, `comercio.json`, backup inicial).
2. Registrar una venta en N y ejecutar `sudo scripts/actualizar.sh <paquete-N+1.tar.gz>` con un N+1 cuya migración SQL falle al arrancar.
3. Esperar 60 s: `actualizar.sh` debe abortar con error y restaurar N (`curl http://127.0.0.1:7070/salud` con versión N) conservando la venta. Probar también `sudo scripts/volver-atras.sh` y `sudo scripts/restaurar.sh <archivo.posbkp>` (`RNF-11`).

## [Persona] pendiente (diferido al local físico / T-PC1-28)
- Instalar `.deb` de Tauri y validar en Mint real: `/dev/epson-pos` sin CUPS (`pos-server prueba-impresora`), atajos Cinnamon/`CP-46`, RAM y UPS/NUT (§13.7).

## Veredicto
**LISTO PARA F6** (implementación y pruebas verificadas; falta documentación de cierre en F6).
