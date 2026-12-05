# Cierre — T-PC1-15 Clientes y cuenta corriente

Commit base `b6f8fdf44129529ed3af1e7837a361575a8eea55` · 2026-12-05 · Etapa PC-1

## Qué se hizo
- **Migración y flags (`backend/migrations/0007_clientes_cc_pagos.sql`, `backend/internal/shared/flags/http.go`):**
  - Tablas `STRICT` `cliente`, `movimiento_cc` y `pago` compatibles con `T-PC1-16..23`, `PC-2` y `PC-3`: `movimiento_cc.turno_id` nullable para `SALDO_INICIAL`/`AJUSTE`, triggers de solo agregado/inmutabilidad (`*_sin_reemplazo`, `*_sin_delete`, `cliente_doc_unico_update`, `cliente_baja_con_saldo`, `movimiento_cc_inmutable`, `pago_inmutable`) resistentes a `PRAGMA recursive_triggers = 0`, y triggers referenciales en `venta.cliente_id` sin modificar `0006_ventas.sql`.
  - Endpoint `GET /api/caja/features` exponiendo `fiado_enabled` bajo sesión y origen.
- **Módulo `contabilidad` (`backend/internal/contabilidad/`):**
  - Dominio (`dominio/clientes.go`, `dominio/errores.go`): validaciones en `dinero.Centavos` (`int64`), búsqueda normalizada sin tildes, evaluación de deuda/límite (`EvaluarEstadoDeuda`, `SuperaLimite`), validación de cobro CC con vuelto (`ValidarCobroCC`) y días calendario en `America/Argentina/Buenos_Aires` (`CalcularDiasDeudaBA`).
  - Servicio y SQLite (`servicio/clientes.go`, `adaptadores/sqlite/clientes.go`): ABM de clientes con `SALDO_INICIAL` atómico en el alta (sin exigir turno), bloqueo de baja con saldo ≠ `$0`, ficha de movimientos, lista de deudores (`min_dias`), cobro CC `EFECTIVO` en turno abierto (`MOVIMIENTO_CC` `PAGO` + `PAGO` `EFECTIVO`), `EfectivoEsperadoTurnoAbierto` (`RN-22`) y lectura `ResumenClienteEn` para `pos`.
  - API HTTP (`adaptadores/http/{clientes.go,turno.go,rutas.go}`): `/api/clientes*` y `GET /api/caja/turno/efectivo-esperado` sin alterar `GET /api/caja/turno` (preservando arqueo ciego `F2`).
- **Módulo `pos` y cableado (`backend/internal/pos/`, `backend/cmd/server/main.go`):**
  - Puerto `Clientes` con adaptador real (`pos/adaptadores/contabilidad`) y doble programable (`pos/adaptadores/falso`), `AsignarCliente` en `EnCurso` (permite `0` ítems con turno abierto, `nil` para quitar y conserva cliente en `F3`/`Q`), hidratación de `venta.cliente` y `POST /api/caja/ticket/cliente`.
- **Frontend (`frontend/src/`):**
  - Vista `#/clientes` (`views/Clientes.svelte`, `stores/ruta.svelte.ts`, `App.svelte`) con pestañas ABM (saldo inicial solo al crear y baja bloqueada con saldo ≠ 0), lista semanal de deudores (`≥ 7 días` opcional, `wa.me` / `"Sin teléfono"`) y ficha de movimientos + cobro en efectivo.
  - En caja (`views/CajaPC.svelte`, `components/{ModalAsignarCliente.svelte,ModalCobroCC.svelte,ModalEspera.svelte}`): atajos `W` y `Alt+W` habilitados en `teclado/{acciones.ts,caja.ts}`, ayuda `H` filtrada si `!fiadoHabilitado`, modales en modo `MODAL` (`ignorar` lector, incluida guardia ADR 0013 para ráfagas con `W`), banner de cliente con aviso amarillo/rojo no bloqueante, cliente HTTP (`lib/clientesApi.ts`, `lib/ticket.ts`, `stores/ticket.svelte.ts`) y normalización telefónica AR / enlaces `wa.me` (`lib/whatsapp.ts`).
- **Documentos:** entrada en `CHANGELOG.md`, ADR `docs/decisiones/0016-clientes-cuenta-corriente.md` y actualización de `docs/decisiones/README.md` (sin cambios en `CLAUDE.md`, `config/atajos.json`, `docs/analisis-funcional.md` ni `docs/PLAN_IMPLEMENTACION.md`).

## Qué quedó fuera
- Cobro con medio `5` Fiado, creación de `CARGO` y PIN/auditoría `RN-21` por superar el límite (`CP-34`, tramo `5` de `HU-07`) → `T-PC1-16`.
- Impresión ESC/POS de ticket con cliente/saldo o recibo de CC y pulso al cajón → `T-PC1-17`.
- Movimientos de caja (`R`, `Alt+I`, `Y`), arqueo ciego `F2`, Cierre `X`/`Z` → `T-PC1-18`.
- Devolución de venta fiada con `AJUSTE` → `T-PC1-19`.
- Cobros digitales/tarjeta Manual de CC (`T-PC1-23`), Mercado Pago integrado (`PC-2`), facturación FIFO `CP-47` (`T-PC3-04`) y envío digital de comprobantes (`T-PC3-06`).
- Migración de clientes/saldos desde StarPOS (`T-PC1-27`) y restricción de edición de límites por rol Cajero (`T-PC4-02`).

## Evidencia de pruebas
- `make test`: Go `go test ./...` (`37` paquetes con pruebas `ok`, 0 fallas; `15` `[no test files]`) · Vitest v5.1.2 (`29` archivos, `996` pruebas `passed`, 0 fallas) · `scripts/interfaz/medir-ram_test.sh` (`9/9 ok`).
- `make lint`: `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `eslint .` (`0` errores/avisos) y `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` (`0 errors and 0 warnings`).
- `make test-e2e`: `go test -tags e2e -run E2ESemilla ./cmd/server` `ok` · Playwright `74 passed (2.9m)` (incluye los 4 escenarios de `frontend/e2e/caja-clientes.spec.ts`).
- `trazabilidad.py --tarea T-PC1-15 --estricto`: `Cubiertos: 3/3` (`RF-21`, `RF-44`, `RF-71`; también cubre `CP-29`, `CP-37`, `CP-46`, `RN-15`, `RN-22`, `@PC-1 HU-07`).
- `guardarrailes.py --base b6f8fdf44129529ed3af1e7837a361575a8eea55 --estricto`: `0 errores · 0 avisos`.
- Revisión (`04-revision.md`): aprobada en ronda 2 por 6/6 revisores (`revisor-alcance`, `revisor-datos`, `revisor-dinero`, `revisor-pagos`, `revisor-seguridad`, `revisor-caja`), 0 bloqueantes, 0 importantes, 0 menores pendientes.

## Entrada de CHANGELOG
```markdown
- T-PC1-15: ya podés llevar clientes y cuentas corrientes (fiado), asignar un cliente al ticket con `W`, cobrar deudas en efectivo con `Alt+W` y mandar el saldo por WhatsApp (`wa.me`).
```

## Mensaje de commit propuesto
```text
T-PC1-15: clientes, cuenta corriente y cobros con W y Alt+W
```

## Pasos manuales para el Dueño
Prueba manual del criterio *Acepta* en desarrollo (`make dev`, abrir `http://127.0.0.1:5173/`, emparejar si hace falta y abrir la caja con `F` ingresando `$20.000`):
1. Entrar a `"Clientes"` (`#/clientes`), crear `"Juan Pérez"` con teléfono móvil argentino (por ejemplo `11 5555-1234`), límite `$20.000` y saldo inicial `$15.000` (y opcionalmente otro deudor sin teléfono): queda creado con saldo `$15.000`, movimiento `SALDO_INICIAL` en hora de Buenos Aires y baja bloqueada mientras tenga saldo ≠ `$0`.
2. Volver a `#/` y presionar `W` (incluso con el ticket vacío), elegir `"Juan Pérez"` con `↑`/`↓` + `Enter` y probar pasar un código con el lector mientras `W` está abierto: en `MODAL` el lector se ignora con tono de error y `"Cerrá esta ventana antes de escanear."`; al asignar vuelve a `ESCANEO` y muestra el aviso destacado amarillo con su deuda de `$15.000` sin bloquear `Código`.
3. Presionar `Alt+W`, elegir `"Juan Pérez"`, cargar `$10.000` a cobrar y `$20.000` en «Efectivo recibido» y confirmar: muestra vuelto `$10.000`, el saldo baja a `$5.000` (también en el banner del ticket), ofrece el enlace `wa.me` con el pago de `$10.000` y saldo `$5.000`, y `GET /api/caja/turno/efectivo-esperado` devuelve `esperado_efectivo_centavos = 3000000` (`$30.000`), sin mostrarlo en la barra principal.
4. Ir a `#/clientes` → **Lista de deudores**: muestra los clientes con deuda ordenados de mayor a menor saldo, los días desde el último movimiento, el filtro opcional `≥ 7 días`, enlace `wa.me` (`https://wa.me/549...`) para quienes tienen teléfono y botón deshabilitado `"Sin teléfono"` para los que no tienen.

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
