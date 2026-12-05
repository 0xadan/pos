# Cierre — T-PC1-14 Tickets en espera

Commit base `7058593c72704add4fc1e7a57bfcad4b4e1145b4` · 2026-12-05 · Etapa PC-1

## Qué se hizo
- **Backend (`backend/internal/pos/`):**
  - Dominio (`dominio/errores.go`, `dominio/ticket.go`): `TieneItemsActivos`, `Pausar`, `Retomar`, `CancelarVacia` sobre `EstadoVenta.Aplicar` (`7.4`) y `ErrTicketVacio` (`"No hay ítems en el ticket para enviar a espera."`).
  - Servicio y SQLite (`servicio/espera.go`, `servicio/servicio.go`, `adaptadores/sqlite/repositorio.go`): `PausarTicketEnCurso`, `ListarTicketsEnEspera` (carga batch de ítems activos sin filtrar por `turno_id` ni `usuario_id`, lista para `T-PC1-18` y `T-PC4-02`) y `RetomarTicketEnEspera` en transacción SQLite usando `0006_ventas.sql` sin migraciones nuevas ni `DELETE`. Si el ticket `EnCurso` tiene ítems, se auto-pausa; si quedó vacío tras `Supr`, pasa a `Cancelada` con `motivo_cancelacion = NULL`.
  - API HTTP (`adaptadores/http/espera.go`, `adaptadores/http/rutas.go`): `GET /api/caja/espera`, `POST /api/caja/ticket/espera` y `POST /api/caja/espera/{id}/retomar` bajo `ProtegerOrigen` y `sesion.Exigir`, exigiendo turno abierto, con importes enteros `*_centavos`/`*_milesimas` y fechas UTC `...Z`.
- **Frontend (`frontend/src/`):**
  - Cliente y stores (`lib/espera.ts`, `lib/ticket.ts`, `stores/espera.svelte.ts`, `stores/ticket.svelte.ts`): cliente HTTP sin reintentos en `POST`, formateo horario en `America/Argentina/Buenos_Aires`, resumen de ítems sin `float`, bloqueo de doble envío y descarte de lecturas en vuelo con `establecerVenta`.
  - Teclado y caja (`teclado/acciones.ts`, `teclado/caja.ts`, `components/ModalEspera.svelte`, `views/CajaPC.svelte`): `F3` (`enviar_espera`) y `Q` (`ver_espera`) habilitadas en `ACCIONES_IMPLEMENTADAS` y ayuda `H`, indicador `"En espera: N (Q)"`, modal navegable con `↑`/`↓`, `Enter`/clic y `Esc`/`Alt+V`, limpieza de entrada/multiplicador, espera segura de `colaLecturas` y rechazo de ráfagas del lector en modal `Q` (`audio.error()` + `"Cerrá esta ventana antes de escanear."`, incluida protección ADR 0013 para códigos con `Q` inicial).
- **Documentos:** entrada en `CHANGELOG.md` (sin cambios en `CLAUDE.md`, `config/atajos.json`, `docs/analisis-funcional.md` ni `docs/PLAN_IMPLEMENTACION.md`; sin ADR ni propuestas nuevas).

## Qué quedó fuera
- Cobro (`Espacio`), cancelación con `F11` (y motivo) y evento `VentaConfirmada` en outbox (`T-PC1-16`).
- Asignar cliente al ticket (`W`) y cuenta corriente (`T-PC1-15`).
- Impresión (`P`) y cajón (`G`) (`T-PC1-17`).
- Aviso de tickets en espera al ejecutar Cierre Z (`CP-45` → `T-PC1-18`).
- Recargos/descuentos (`E`/`D`), devoluciones y auditoría/PIN de `RN-21` (`T-PC1-19`).
- Cambio de operador (`U`) manteniendo acceso a `Q` (`@PC-4` `HU-03`, `CP-20` → `T-PC4-02`).
- Cancelar o borrar directamente un ticket desde `Q` (`7.4` solo admite `Pausada --> EnCurso`).
- Compartir tickets pausados entre dispositivos distintos.

## Evidencia de pruebas
- `make test`: Go `go test ./...` (`37` paquetes con pruebas `ok`, 0 fallas; también verificado con `go test -count=1 ./internal/pos/...` y `./cmd/server`) · Vitest v5.1.2 (`27` archivos, `980` pruebas `passed`, 0 fallas) · `scripts/interfaz/medir-ram_test.sh` (`9/9 ok`).
- `make lint`: `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `gofmt -l .`, `eslint .` (`0` errores/avisos) y `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` (`0 errors and 0 warnings`).
- `make test-e2e`: `go test -tags e2e -run E2ESemilla ./cmd/server` `ok` · Playwright `70 passed (2.7m)` (incluye los 4 escenarios de `frontend/e2e/caja-espera.spec.ts`).
- `trazabilidad.py --tarea T-PC1-14 --estricto`: `Cubiertos: 3/3` (`RF-02`, `CP-30`, `HU-03`; también cubre `RF-05`, `RF-20`, `RF-27`, `RF-31`, `RF-68`, `RN-15`, `RN-21`, `CP-37`, `CP-46`, `RNF-01`, `RNF-03`, `RNF-04`, `RNF-08`, `RNF-09`, `RNF-12`, `RNF-14`, `RNF-15`, `RNF-16`, `7.4`).
- `guardarrailes.py --base 7058593c72704add4fc1e7a57bfcad4b4e1145b4 --estricto`: `0 errores · 0 avisos`.
- Revisión (`04-revision.md`): aprobada en ronda 1 por `revisor-alcance`, `revisor-datos`, `revisor-dinero` (1 menor opcional) y `revisor-caja`.

## Entrada de CHANGELOG
```markdown
- T-PC1-14: ya podés dejar tickets en espera con `F3` y retomarlos después con `Q`.
```

## Mensaje de commit propuesto
```text
T-PC1-14: tickets en espera con F3 y Q persistidos en SQLite
```

## Pasos manuales para el Dueño
Prueba manual del criterio *Acepta* en desarrollo (`make dev`, abrir `http://127.0.0.1:5173/`, emparejar si hace falta y abrir la caja con `F`):
1. Cargar 4 ítems (por ejemplo: 2 Coca-Cola, 1 pack de cerveza, `02` + `Enter` con `$1.500` de pan y `101` + `Enter` con `250` g de jamón) y presionar `F3`: el ticket vuelve a `$0` y `0` unidades, se limpia cualquier código o multiplicador pendiente, el foco queda en `Código` y aparece `En espera: 1 (Q)`.
2. Cargar otro producto y volver a presionar `F3`: aparece `En espera: 2 (Q)` y el ticket en curso queda vacío.
3. Cortar y volver a levantar el servidor (`Ctrl+C` y `make dev`, simulando un corte de luz de `CP-30`), recargar la página y presionar `Q`: el indicador de modo muestra `MODAL` y aparecen los 2 tickets ordenados del más reciente al más antiguo con hora de Buenos Aires, unidades, total y vista previa al mover con `↑`/`↓`.
4. Con `Q` abierto, pasar un código con el lector de códigos de barras: suena error, avisa `"Cerrá esta ventana antes de escanear."` y el ticket no cambia.
5. Elegir el ticket de 4 ítems con `↑`/`↓` y presionar `Enter` (o clic): cierra el modal, vuelve a `ESCANEO`, el indicador baja a `En espera: 1 (Q)` y recupera los 4 ítems, el destacado, unidades y total intactos.
6. *(Opcional)* Cargar un producto nuevo en el ticket en curso, abrir `Q` y retomar el otro ticket pausado: el ticket activo pasa automáticamente a espera y se retoma el elegido.

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
