# Verificación — T-PC1-03, parte (a) base

Commit base 8fd825f · 2026-11-29 · Veredicto: **LISTO PARA CERRAR** (a), hecho el F6. La tarea completa no: falta (b).

| Comando | Resultado |
| :--- | :--- |
| `make test` | OK: 83 pruebas y 414 subpruebas, 0 fallas, 0 salteadas |
| `go test -race ./...` | OK |
| `make lint` | OK (vet, staticcheck, build sin CGO, gofmt) |
| `make test-e2e` | N/A (sin frontend) |
| `guardarrailes.py --base 8fd825f` | OK: 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-03` | 0/0 (la tarea no cita IDs); las pruebas citan RNF/RF/RN/sección |

Comprobado con el binario: `pos.db` 0600, WAL, tablas y "Caja PC"; DELETE, UPDATE e INSERT OR REPLACE de auditoría rechazados; no arranca con 0644 ni con checksum alterado.

## Definición de terminado
- [x] Alcance de (a), pruebas, offline, solo agregado, 127.0.0.1, secretos, documento maestro sin cambios.
- [ ] Criterio *Acepta*: se cumple en (b).
- N/A: dinero, idempotencia externa, atajos, PIN.
- Documentación: F6.

## Prueba manual (parte a)
1. `make dev DEV_DATA=$HOME/pos-prueba` → "servidor escuchando"; Ctrl+C.
2. `ls -l $HOME/pos-prueba` → `pos.db` con `-rw-------`.
3. `sqlite3 $HOME/pos-prueba/pos.db "select nombre, tipo from dispositivo"` → `Caja PC|CAJA`.

## [Persona]
Ninguno.

## Avisos
No arranca tampoco si `-wal`/`-shm` tienen permisos abiertos o la base no es un archivo común. Subieron `golang.org/x/{tools,mod,sync}`. revisor-pagos revisa en (b).
