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

---

# Verificación — T-PC1-03, parte (b) cola y auditoría (cierra la tarea)

Commit base (b): 5fe6a04 (tarea: 8fd825f) · Verificado sobre el working tree sin commit · 2026-11-30 · Veredicto: **LISTO PARA CERRAR**, con el F6 hecho antes del commit.

| Comando | Resultado |
| :--- | :--- |
| `make test` | OK (todos los paquetes). Con `go test -count=1 -v ./...`: 132 pruebas y 489 subpruebas, 0 fallas, 0 salteadas |
| `go test -race -count=1 ./...` | OK |
| `go test -race -count=20 ./internal/shared/outbox` | OK |
| `make lint` | OK (vet, staticcheck, build sin CGO, gofmt) |
| `make test-e2e` | no aplica aún (sin frontend hasta T-PC1-08; la tarea no toca la caja) |
| `make agentes-check` | OK: 136 adaptadores al día |
| `guardarrailes.py --base 5fe6a04` | 20 archivos, 0 errores, 0 avisos |
| `guardarrailes.py --base 8fd825f` | 50 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-03` | 0/0 (la tarea no cita IDs en el plan); las pruebas citan RNF-08, RNF-04, RNF-15, RN-21, RF-46, CU-02 |

## Criterio *Acepta*
- [x] Dato y evento en la misma transacción, entrega al menos una vez y efecto una sola vez tras un corte: `outbox/reinicio_test.go`, `TestReinicio_AlMenosUnaVezEfectoUnaVez` (cierre de base y contexto cancelado, efecto local y externo idempotente). El reinicio se simula dentro de la prueba (cierra y reabre la base); no mata el proceso.
- [x] No existe operación que borre o modifique auditoría: `auditoria.Servicio` solo tiene `Registrar` y `RegistrarSolo` (`TestServicio_SoloAgregado`), y los triggers rechazan DELETE, UPDATE e INSERT OR REPLACE (`TestEsquema_AuditoriaSoloAgregado`, `migrations/reemplazo_test.go`, y a mano). Alcance: no cubre a quien edite el esquema o el archivo de la base por fuera.

Comprobado con el binario: arranca en `127.0.0.1:7070`; un evento `EN_PROCESO` insertado a mano vuelve a `PENDIENTE` al arrancar, con aviso Warn por falta de manejador; apagado "apagando" → "worker del outbox detenido" → "apagado"; `pos.db` 0600; los cuatro intentos de borrar o reemplazar fallan con "es de solo agregado".

## Definición de terminado
Requisitos
- [x] Descripción y *Acepta*: SQLite, PRAGMAs, migraciones y `DISPOSITIVO` (a); outbox, worker y auditoría (b).
- N/A Gherkin: no hay escenarios `@PC-1` ni CP propios (01-analisis.md).
- [x] IDs citados en las pruebas (la tarea no lista ninguno).

Pruebas
- [x] Pruebas de outbox, auditoría, redacción y arranque.
- [x] Sistemas externos: no toca ninguno; `reinicio_test.go` usa un externo falso.
- [x] `make test` y `make lint` en verde. N/A `test-e2e`.
- [x] Sin ARCA, Mercado Pago ni impresora.

Reglas
- N/A dinero: no hay importes.
- [x] Idempotencia y consultar antes de reintentar: contrato del outbox, probado con el externo falso. Todavía no hay manejadores reales.
- [x] Efectos por outbox: mecanismo listo; `Manejar` corre fuera de la transacción.
- [x] Offline: todo local.
- N/A acciones de RN-21 y PIN: el catálogo está vacío; cada tarea suma las suyas.
- [x] Secretos: guardarraíles sin errores; redacción probada. Límites de la heurística a anotar en el ADR.
- [x] Solo agregado, `127.0.0.1`, guardarraíles.

Documentación
- N/A atajos: no hay teclas.
- [ ] `CHANGELOG.md`: falta (b); la entrada de (a) dice que la cola y la auditoría "llegan en la segunda parte" (F6).
- [ ] ADR 0005: todavía dice que la parte (b) está pendiente de implementar (F6).
- [ ] Skill `outbox-idempotente`: corregida en F3; faltan los puntos de la ronda 2 y regenerar (F6).
- [x] Documento maestro, `CLAUDE.md`, migraciones, `go.mod` y plan sin cambios desde 5fe6a04.
- [ ] Registro: faltan el cierre de (b) en `06-cierre.md`, `ESTADO.md` y tildar T-PC1-03 en el plan (F6/F7).

## Criterio *Acepta* — prueba manual para el Dueño
No hay pantallas ni manejadores todavía. Necesita `sqlite3`. Usar una carpeta nueva.

1. En el repo: `cd backend && go test -count=1 -v -run TestReinicio ./internal/shared/outbox; cd ..`. Debería ver 4 casos en `PASS`.
2. `make dev DEV_DATA=$HOME/pos-prueba`, esperar "servidor escuchando" y cortar con Ctrl+C.
3. Simular un corte a mitad:
   `sqlite3 $HOME/pos-prueba/pos.db "insert into outbox(evento,payload_json,estado,intentos,proximo_intento,created_at) values('Prueba','{}','EN_PROCESO',1,'2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')"`
4. Repetir el paso 2. Debería ver "eventos en proceso vueltos a pendiente" y "hay eventos pendientes sin manejador". Al cortar: "apagando", "worker del outbox detenido", "apagado".
5. Crear una fila de auditoría de prueba:
   `sqlite3 $HOME/pos-prueba/pos.db "insert into usuario(nombre,rol,activo,created_at,updated_at) values('x','DUENO',1,'2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z'); insert into log_auditoria(usuario_id,dispositivo_id,accion,entidad,fecha_hora,created_at) values(1,1,'X','x','2026-01-01T00:00:00.000Z','2026-01-01T00:00:00.000Z')"`
6. `sqlite3 $HOME/pos-prueba/pos.db "delete from log_auditoria"` y `sqlite3 $HOME/pos-prueba/pos.db "update log_auditoria set accion='Y'"`. Las dos deberían responder "log_auditoria es de solo agregado".
7. Borrar la carpeta `$HOME/pos-prueba` (es solo de prueba).

## [Persona]
Ninguno.
