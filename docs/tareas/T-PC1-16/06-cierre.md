# Cierre — T-PC1-16 Cobro en efectivo y fiado; máquina de estados

Commit base `376e3697b07d81bf966e821b59dd9b82974799c4` · 2026-12-06 · Etapa PC-1

## Qué se hizo
- **Configuración y flags (`backend/internal/shared/flags/`):**
  - Validación estricta de `impresion_modo` (`siempre` | `nunca` | `preguntar`) e `impresion_default` (`no_imprimir` | `imprimir`) en `flags.Cargar`, expuestos junto a `fiado_enabled` en `GET /api/caja/features`.
- **Módulo `contabilidad` (`backend/internal/contabilidad/`):**
  - Validaciones de tramos de cobro (`EFECTIVO`, `FIADO`) en centavos `int64` sin `float` ni redondeo (`RF-40`, `CP-43`) y centinela `ErrAutorizacionRequerida`.
  - `RegistrarCobroVentaEnTx(ctx, tx, pedido)` dentro de la transacción de `pos` más `InsertarPagoVenta` y `ListarPagosDeVenta` en SQLite: re-valida `fiado_enabled`, cliente activo y `SuperaLimite`, inserta `CARGO` positivo (`facturado = 0`) en `movimiento_cc` e inserta una fila `pago` por cada medio (`EFECTIVO` neto de vuelto + `vuelto_centavos` para `RN-22`, y `FIADO` con `autorizado_por` cuando supera límite).
- **Módulo `pos` y cableado (`backend/internal/pos/`, `backend/cmd/server/main.go`):**
  - Reglas puras en `pos/dominio/cobro.go` (`ValidarCobro`, `ResolverImpresion` `RF-47`, transiciones `ConfirmarDirecto` y `CancelarConMotivo` de `7.4`).
  - Puertos `RegistradorCobros` (`pos/adaptadores/contabilidad`), `VerificadorPIN` (`pos/adaptadores/usuarios` sobre `*usuarios.Servicio.RequierePIN`) y `PublicadorOutbox` (`*outbox.Outbox`), con dobles programables en `pos/adaptadores/falso`.
  - `CobrarTicket`: pre-lectura (`EnLectura`), verificación de PIN del Dueño **fuera** de `EnTransaccion` (evita deadlock con `MaxOpenConns = 1`), y única `EnTransaccion` con re-validación de invariantes (`ErrTicketModificado`), `ConfirmarDirecto`, registro de pagos/CC, auditoría `FIADO_SOBRE_LIMITE` (`RN-21`) y evento `VentaConfirmada` en `outbox` (`PENDIENTE`, `Despertar()` tras `commit`).
  - `CancelarTicket` (`F11`): motivo obligatorio `1..500` runas + auditoría `TICKET_CANCELADO` (`autorizado_por = NULL`) si tiene ítems activos; cancelación directa vía `CancelarVacia` sin motivo ni auditoría con `0` ítems activos.
  - Endpoints HTTP `POST /api/caja/ticket/cobrar` (con `PIN *registro.Secreto`) y `POST /api/caja/ticket/cancelar` bajo `ProtegerOrigen` + `sesion.Exigir`.
- **Frontend (`frontend/src/`):**
  - Lógica pura de cobro en centavos `int64` (`lib/cobro.ts`, compartida con Go vía `testdata/dinero/cobro.json`), ampliación de `lib/clientesApi.ts`, `lib/ticket.ts` y `stores/ticket.svelte.ts` (`audio.ok()` / `audio.error()`, bloqueo `enviando`, sin reintentos de `POST` offline).
  - Teclado (`teclado/acciones.ts`, `teclado/caja.ts`): habilitación de `cobrar` (`Espacio`), `cancelar_ticket` (`F11`), `billete_1000` (`F5`), `billete_2000` (`F6`), `billete_10000` (`F7`), `billete_20000` (`F8`), `justo` (`J`) y `confirmar_imprimir` (`P` en `ModoCobro`); actualización de ayuda `H` con medios `2`/`3`/`4` y `P` Escaneo deshabilitados.
  - Componentes `ModalCobro.svelte` (selector `1`/`5`, subpaneles Efectivo y Fiado, pagos mixtos en ambos órdenes, billetes rápidos acumulables, `J`, `Retroceso`, vuelto inmediato, `Enter`/`P` según `impresion_modo`, subpaso PIN `type="password"` aislado y blindado contra lector `CP-37`) y `ModalCancelarTicket.svelte` (`F11`), integrados en `CajaPC.svelte` con banner `aviso-ultima-venta` y limpieza ante pérdida de venta tras reconexión.
- **Documentación:** entrada en `CHANGELOG.md`, ADR `docs/decisiones/0017-cobro-efectivo-fiado.md` y actualización de `docs/decisiones/README.md`. Confirmado que `CLAUDE.md`, `config/atajos.json`, `backend/migrations/`, `docs/analisis-funcional.md` y `docs/PLAN_IMPLEMENTACION.md` no cambian.

## Qué quedó fuera
- Impresión física ESC/POS sobre `/dev/epson-pos`, `FakeImpresora` + golden files, pulso de cajón `ESC p` y tecla `P` de reimpresión en Escaneo → `T-PC1-17`.
- Arqueo ciego `F2`, cierres `X`/`Z`, retiros `R`, ingresos `Alt+I` y pago a proveedores `Y` → `T-PC1-18`.
- Descuentos/recargos `E`/`D` (`RN-08`), devoluciones `DevueltaParcial`/`Anulada`, señas, envases y `G` abrir cajón sin venta → `T-PC1-19`.
- Aumento masivo con redondeo hacia arriba y etiquetas → `T-PC1-20`.
- Consulta de ventas (`Alt+T`) e informes (`Alt+Z`) → `T-PC1-22`.
- Medios `2` Transferencia, `3` QR y `4` Tarjeta en modo Manual, `CUENTA_COBRO` y `CUIT_MONOTRIBUTO` → `T-PC1-23`.
- Pantalla de Configuración en vivo para flags (`impresion_modo`, `fiado_enabled`, redondeo) → `T-PC1-24`.
- `EsperandoPago`, `INTENTO_COBRO`, `COMPROBANTE_FISCAL`, tecla `C` y ARCA → etapas `PC-2` y `PC-3`.
- Usuario Cajero y bloqueo por 5 intentos fallidos de PIN → `T-PC4-02`.

## Evidencia resumida (`05-verificacion.md`)
- `make test`: Go `37` paquetes `ok`, `0` fallas (`go test -count=1`: `679` tests + `2531` subtests = `3210` casos); Vitest v5.1.2 `30` archivos / `1053` tests `passed`, `0` fallas; `scripts/interfaz/medir-ram_test.sh` `9/9 ok`.
- `make lint`: `go vet` y `staticcheck` (incl. `-tags e2e`), `CGO_ENABLED=0 go build ./...`, `gofmt -l .` vacío, `eslint .` y `svelte-check --fail-on-warnings` (`0 errors and 0 warnings`).
- `make test-e2e`: `go test -tags e2e -run E2ESemilla ./cmd/server` `ok` y Playwright `81 passed (3.1m)` (incluye los 6 flujos de `frontend/e2e/caja-cobro.spec.ts` y la deuda `CP-37` sobre el cobro real en `frontend/e2e/caja-modos.spec.ts`).
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16 --estricto`: `Cubiertos: 12/12`.
- `python3 scripts/agentes/guardarrailes.py --base 376e3697b07d81bf966e821b59dd9b82974799c4 --estricto`: `0 errores · 0 avisos` (verificado nuevamente tras F6).
- Revisión (`04-revision.md`): aprobada en ronda 2 por `6/6` revisores (`revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-pagos`, `revisor-seguridad`, `revisor-caja`), `0` hallazgos pendientes.

## Entrada de CHANGELOG
```markdown
- T-PC1-16: ya podés cobrar tickets en efectivo (`1`), fiado (`5`) o combinando ambos (pago mixto), y cancelar un ticket en curso con `F11`. Todo funciona sin internet y sin redondear ningún cobro.
```

## Mensaje de commit propuesto
```text
T-PC1-16: cobra en efectivo y fiado y cancela tickets con F11
```

## Pasos manuales para el Dueño
Prueba manual del criterio *Acepta* en desarrollo (`make dev` y `make dev-pin` si aún no fijaste PIN en `.dev-data`, abrir `http://127.0.0.1:5173/`, emparejar la pantalla y abrir turno con `F` ingresando `20000` + `Enter`):
1. Verificá en la ayuda `H` que `Espacio`, `F11`, `F5`–`F8`, `J` y `P` (al cobrar) figuran habilitadas, mientras `P` (Escaneo) y los medios `2`/`3`/`4` siguen pendientes.
2. **CP-04 (offline sin imprimir):** cargá `$4.950`, apretá `Espacio` → `1` → `5000` → `Enter`. Debe mostrar vuelto `$50`, sonar aprobado, cerrar de inmediato dejando el ticket vacío y mostrar arriba el aviso con el vuelto sin imprimir nada.
3. **CP-31 + HU-18 (billetes rápidos, `J`, `Retroceso`):** cargá `$1.700`, `Espacio` → `1` → `F5` dos veces (`$2.000`, vuelto `$300`), probá `Retroceso` (borra todo el entregado) y `J` (justo); luego con `$7.300` apretá `F7` (`$10.000`, vuelto `$2.700`) + `Enter`.
4. **CP-37 (lector en cobro):** con `Espacio` abierto (selector, efectivo o subpaso de PIN), pasá un código con el lector → suena error, avisa `"Terminá el cobro antes de escanear"` y no cambia el total ni los campos.
5. **CP-29 + mixto:** con un cliente con saldo `$15.000` y límite `$20.000`, asignalo con `W`, cargá `$3.000`, `Espacio` → `5` → `Enter` (el saldo sube a `$18.000`; con `Alt+W` `$10.000` baja a `$8.000`). Probá también un pago mixto `1` Efectivo + `5` Fiado.
6. **CP-34 (fiado sobre límite y PIN):** con saldo `$18.000` y límite `$20.000`, cargá `$5.000`, `W` + `Espacio` → `5` → `Enter`: pide PIN del Dueño; un PIN erróneo rechaza con sonido de error sin confirmar, y el PIN válido confirma y sube el saldo a `$23.000`.
7. **CP-43 (sin redondeo):** con `redondeo_precio_multiplo_centavos = 5000` en `config/features.json`, cobrá `$1.130` → se cobra exacto `$1.130` sin redondeo.
8. **HU-17 (`F11`):** con ítems activos pide motivo obligatorio y cancela; con `0` ítems (por ejemplo, solo cliente asignado con `W`) cancela directo sin pedir motivo.

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
