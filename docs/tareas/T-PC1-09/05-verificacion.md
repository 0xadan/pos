# Verificación — T-PC1-09

Commit base: `ed2b5e78303d128b007140d4074aa1ef182f7ea7` · Verificado sobre: working tree sin commitear (HEAD = base) · Fecha: 2026-12-02

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK. Go sin fallas; Vitest 12 archivos, 628/628; `medir-ram_test.sh` todo ok. Repetido sin caché (`go test -count=1 -json ./...`): 516 pruebas de primer nivel (2287 con subpruebas), 0 fallas, 0 salteadas |
| `go test -count=1 -race` en `contabilidad/...`, `cmd/server`, `migrations` | OK |
| `make lint` | OK. `go vet` (también `-tags e2e`), staticcheck, build sin CGO, gofmt, eslint, svelte-check (487 archivos, 0 errores, 0 avisos) |
| `make test-e2e` | OK. 20/20 (10 de `caja-apertura.spec.ts` y 10 de regresión) |
| `guardarrailes.py --base ed2b5e7…` | OK. 56 archivos, 0 errores, 1 aviso: `backend/cmd/server/inicio.go:167`, línea anterior a la tarea que registra la carpeta de secretos, no un secreto |
| `trazabilidad.py --tarea T-PC1-09` | OK. 2/2 (RF-20: 17 archivos; RF-63: 12 archivos) |

## Definición de terminado

### Requisitos
- [x] Descripción y *Acepta*:
  - Sin turno la caja ofrece `F`: e2e `caja: sin turno ofrece F`, `caja: Esc cancela`; Vitest `teclado/caja.test.ts`. "No se vende sin turno": todavía no hay venta; queda el contrato `ExigirTurnoAbierto` (`TestExigirTurnoAbierto_A1`) y la nota en T-PC1-10 del plan.
  - La apertura queda auditada: `TestAbrirTurno_CreaAbiertoYAudita_A2`, `TestAbrirTurno_RollbackSiFallaAuditoria`, `TestRun_RutasCajaMontadas`.
  - Más usados solo al abrir: `TestMasUsados_SoloAlAbrir_A3`, `TestMasUsados_RecalculaEnLaSiguienteApertura_A3`, `TestRun_TurnoSobreviveReinicio`, e2e `caja: Más usados al abrir`. Las ventas son `SinVentas{}` / adaptador falso; la consulta real es de T-PC1-10 (control `TestVentasRecientes_PendienteT_PC1_10`).
- [x] Gherkin de la etapa: N/A, la apertura no tiene escenarios `@PC-1` ni `CP-XX` propios (`02-plan.md`, plan de pruebas).
- [x] RF con prueba que cita su ID: trazabilidad 2/2. Movimientos y cierres (resto de RF-20) son de T-PC1-18; el panel de RF-63, de T-PC1-12.

### Pruebas
- [x] Dominio de tabla: `contabilidad/dominio/{turno,mas_usados,errores}_test.go`.
- [x] Sistemas externos: N/A. Puerto `VentasRecientes` probado con `adaptadores/falso`.
- [x] `make test` en verde.
- [x] `make lint` en verde.
- [x] `make test-e2e` en verde.
- [x] Sin ARCA producción, MP real ni impresora real: la tarea no toca esos sistemas.

### Reglas
- [x] Centavos: fondo `INTEGER` 0..10000000000 (`0005_caja_turno.sql`, `TestCaja0005_FondoFijoLimites`, `TestValidarFondoFijo_RF20`); `lib/dinero.ts` sin `parseFloat`/`toFixed`/`Math.round` (`dinero.test.ts`); vectores compartidos Go/TS en `testdata/dinero/parseo.json`. Sin redondeos nuevos.
- [x] Idempotencia: no hay operaciones externas. Doble apertura: `TestAbrirTurno_Concurrente`, `TestAbrirTurno_YaAbierto`, índice `caja_turno_un_abierto`, e2e (dos `Enter`, un solo POST).
- [x] Outbox: N/A, la apertura no tiene efectos posteriores.
- [x] Offline: solo SQLite local; e2e `offline: solo mismo origen`.
- [x] RN-21: `TURNO_ABIERTO` en `LOG_AUDITORIA`, en la misma transacción. Sin PIN, aprobado en la Parada 1 (RN-21 no lista la apertura; propuesta 0003 pendiente).
- [x] Secretos: guardarraíles 0 errores; revisor-seguridad APROBADO.
- [x] Solo agregado: `TestCaja0005_SoloAgregado`, `TestCaja0005_MasUsadoSoloAgregado`, `TestEsquema_ReemplazoBloqueadoSinRecursiveTriggers`; migraciones 0001–0004 intactas (`TestCaja0005_MigracionesAnterioresIntactas`).
- [x] Backend en `127.0.0.1`: sin cambios en la escucha; `TestRutasCaja_SinSesion`, `TestRutasCaja_OrigenAjeno`.
- [x] `guardarrailes.py` sin errores.

### Documentación
- [x] Atajos y ayuda `H`: N/A todavía (`config/atajos.json` y `H` son de T-PC1-11). La pantalla muestra la tecla en cada botón.
- [ ] `CHANGELOG.md`: sin entrada (F6).
- [ ] ADR 0011: no existe todavía (F6). El plan y `0005_caja_turno.sql` ya lo citan. Tiene que cubrir `WITHOUT ROWID`, `created_at`, el `RAISE` "ya hay un turno ABIERTO" y `Base.EnLectura` (`04-revision.md`, ronda 2).
- [ ] Propuesta 0003 (RN-21 y RF-63): no existe todavía (F6).
- [x] Documento maestro sin cambios (`git diff ed2b5e7 -- docs/analisis-funcional.md` vacío). `CLAUDE.md` y dependencias sin cambios.
- [x] Registro `docs/tareas/T-PC1-09/`: 01 a 05.

## Criterio *Acepta* — prueba manual para el Dueño
Desde la raíz del repo, con una carpeta de datos nueva (hasta T-PC1-18 no hay cierre, así que un turno abierto no se puede volver a abrir en la misma carpeta).

1. `make frontend-deps` (si falta).
2. `make dev-pin DEV_DATA=$HOME/pos-prueba-t09` y cargar un PIN.
3. `make dev DEV_DATA=$HOME/pos-prueba-t09`, abrir `http://127.0.0.1:5173/` y emparejar con el PIN.
4. Debería ver el título "Caja", "Sin turno abierto" y "Abrir turno (F)". El modal no se abre solo.
5. Tocar `F`: modal con "Fondo fijo" vacío y con el cursor puesto. `Esc` y `Alt+V` cierran; el botón en pantalla abre igual.
6. `F`, escribir `20.000`, `Enter`: "Ingresá un importe válido" y no se abre nada. Se escribe sin punto de miles.
7. Borrar, escribir `20000` (la vista previa dice `$20.000`) y `Enter`. No pide PIN. Debería ver el resumen: Fondo fijo `$20.000`, fecha y hora de Argentina, Abrió "Dueño" y la pantalla emparejada.
8. Recargar y tocar `F`: sigue el resumen y no se abre el modal.
9. Auditoría, en otra terminal:
   `sqlite3 -readonly $HOME/pos-prueba-t09/pos.db "SELECT accion, entidad, entidad_id, usuario_id, dispositivo_id, detalle_json, fecha_hora FROM log_auditoria WHERE accion='TURNO_ABIERTO'"`
   Debería ver una sola fila, entidad `caja_turno`, detalle `{"fondo_fijo_centavos":2000000,"mas_usados":6}` y la hora en UTC.
10. Más usados: abrir `http://127.0.0.1:5173/api/caja/turno/mas-usados`. Con la base nueva, los genéricos `01` a `06` en orden. Cortar con `Ctrl+C`, repetir el `make dev` del paso 3 y recargar: mismo `turno_id` y misma lista. Todavía no hay panel en pantalla (T-PC1-12).
11. "Solo se recalcula al abrir" no se puede forzar a mano sin ventas ni cierre; se ve con `cd backend && go test -count=1 -v -run TestMasUsados ./internal/contabilidad/servicio`.
12. Al terminar, la carpeta `$HOME/pos-prueba-t09` se puede borrar.

## [Persona] pendiente
- El plan no marca pasos `[Persona]` para esta tarea.
- Observación de revisor-caja: probar en la PC del local (Tauri/WebKitGTK) que el campo no pierda el foco al tocar; la prueba automática corre en Chromium.

## Para mostrar en la Parada 2
- Textos no previstos: "No se pudo saber si la caja está abierta." con "Reintentar (Enter)", y el formato de fecha y hora de la apertura (`dd/mm/aaaa hh:mm`).

## Al commitear
No incluir `backend/server` ni `testdata/starpos/VENTAS_*.csv` (ajenos a la tarea). Sí incluir `testdata/dinero/parseo.json`.

## Veredicto
**NO LISTO**: el código y las pruebas están en verde y no hay nada que devolver a F3. Falta, para cerrar (F6 y Parada 2):
1. Entrada en `CHANGELOG.md`.
2. ADR 0011.
3. Propuesta 0003 en `docs/propuestas/` (sin editar el documento maestro).
4. Mostrar al Dueño los textos de la Parada 2 y que pruebe el criterio manual.

> Orquestador (2026-12-02): corregido el paso 5 (`F` no cierra el modal). CHANGELOG, ADR 0011 y propuesta 0003 quedaron escritos en F6, después de esta verificación (solo documentación).
