# Implementación — T-PC2-06 MP Point

## Tanda 1 — Dominio y adaptadores
- Estado: **verde** (`go test ./...`, `go vet`, `staticcheck` OK)
- Rojo → verde: `pagos/dominio` (`terminal_test.go`, `intento_test.go`), `contabilidad/dominio` (`clientes_test.go`), `shared/flags` (`edicion_test.go`, `features_qr_test.go`), `pagos/adaptadores/mercadopago` (`point_test.go`, `cliente_test.go`), `pagos/adaptadores/falso` (`point_test.go`, `mercadopago_test.go`).
- Desvíos: ninguno.

## Tanda 2 — Integración backend
- Estado: **verde** (`go test ./...`, `go vet ./...`, `go tool staticcheck ./...` OK)
- Rojo → verde:
  - `pagos`: `GuardarTerminalMP` en `sqlite/token.go`, conservación de `terminal_id` en `ModificarCuenta`, `ConPoint`, `ListarTerminalesMP`, `GuardarTerminalMP`, `CuentaPoint`, `CrearIntentoPoint`, `CobrarPoint`/`ConsultarPoint`/`CancelarPoint` con token leído fuera de tx, y endpoints HTTP `GET /mp/terminales` + `PUT /mp/terminal`.
  - `pos`: `AgregarRecargoCobro` (`dominio/ajustes.go`), `ActualizarTotalesEnCobro` (`sqlite/repositorio.go`), adaptador `pos/adaptadores/pagos/qr.go`, `IniciarCobroPoint` + `avanzarPoint` + `cancelarPointFlow` + `pasarPointAManual` (`servicio/cobro_point.go`, `cobro_qr.go`, `seguidor_qr.go`), `POST /api/caja/ticket/cobro-point`, y `AccionCobroPointManual` (`COBRO_POINT_MANUAL`).
  - `cmd/server/main.go`: cableado de `ConPoint(pointDe(cfg.MP))` y `Point` en `ConfigQR` según flag `"mp_point"` en `terminales`.
- Ajustes mínimos en pruebas de Tanda 2 (para resolver errores evidentes):
  - `backend/internal/pagos/servicio/mercadopago_test.go` (sin tocar) / `backend/internal/pagos/adaptadores/http/mercadopago_test.go`: agregado `ListarTerminales` al doble `mpCortable` (que solo sobrescribía `VerificarToken` mientras `falso.CuentasMP.ListarTerminales` llamaba estáticamente a `CuentasMP.VerificarToken`) y `gofmt`.
  - `backend/internal/pos/servicio/cobro_point_test.go`: quitado import sin uso `pos/backend/internal/shared/dinero`.
  - `backend/internal/pos/adaptadores/http/cobro_point_test.go`: corregido `Cobro.Numero` esperado de `2` a `3` tras el rechazo `409 terminal_ocupada` (intento #1 `Rechazado`) y la cancelación del intento #2.
- Desvíos del plan:
  - `CobroQR` suma `cuotas`, `recargo_pb`, `recargo_centavos`, `requiere_accion` y `cancelacion_pendiente` con `omitempty` (mantiene intacto el JSON golden de QR/Transferencia y expone el estado de Point a la pantalla).

## Tanda 3 — Pantalla
- Estado: **verde** (`pnpm test`: 50 archivos / 1621 pruebas, `pnpm lint`, `pnpm check`, Playwright `e2e/cuentas-mp.spec.ts` + `e2e/cobro-point.spec.ts`: 12/12 OK)
- Rojo → verde:
  - `frontend/src/lib/cobroQR.ts`: `MedioCobro` con `'POINT'`, `PedidoPoint`, `iniciarCobroPoint`, `pointIntegrado`, `usaPointIntegrado`, mapeo de `cuotas`/`recargoPb`/`recargoCentavos`/`requiereAccion`/`cancelacionPendiente` y `botonesDe` con `manual` ante `sinConexion || requiereAccion`.
  - `frontend/src/lib/cuentasMP.ts`: `TerminalMP`, `listarTerminalesMP` (`GET /mp/terminales`) y `guardarTerminalMP` (`PUT /mp/terminal`).
  - `frontend/src/stores/cobroQR.test.ts`: ampliación de pruebas unitarias para `POINT` y campos nuevos por WS `cobro_qr` y `leido()` (sin cambios en `stores/cobroQR.svelte.ts`, que ya reenviaba `CobroQR` completo).
  - `frontend/src/components/configuracion/ConexionMP.svelte`, `CuentasCobro.svelte` y `Flags.svelte`: selector de `Terminal Point` con PIN, vista de `terminalId` en lista de cuentas y casilla `"Mercado Pago Point"` en `flag-terminales`.
  - `frontend/src/components/EsperaPoint.svelte`, `ModalCobro.svelte` y `views/CajaPC.svelte`: vista integrada de tarjeta Point en `Espacio` → `4` (cuotas, recargo en centavos, "Cobrar con Point" y "Confirmar a mano"), espera `EsperaPoint` con `Verificar ahora`, `Cancelar cobro (Esc)`, `Pasar a Manual` (`RN-14`), `Reintentar en terminal`, recuperación tras F5 y lector bloqueado (`CP-37`).
- Ajustes mínimos en pruebas de Tanda 3 (errores evidentes en fixtures/selectores):
  - `frontend/src/lib/cobroQR.test.ts` (`COBRO`) y `frontend/src/stores/cobroQR.test.ts` (`cobroQR.respuesta`): completados los 5 campos por defecto de `CobroQR` (`cuotas: 0`, `recargoPb: 0`, `recargoCentavos: 0`, `requiereAccion: false`, `cancelacionPendiente: false`) en los fixtures previos de T-PC2-03/04/05.
  - `frontend/e2e/cobro-point.spec.ts`: precisado el botón `Cobrar con Point (Enter)` (el regex `/^Cobrar con Point/` chocaba en strict mode con `Cobrar con Point e imprimir (P)` cuando `impresion_modo` es `preguntar`) y corregido `venta.estado` de `'CONFIRMADA'` a `'Confirmada'` (valor de `dominio.VentaConfirmada`).
- Desvíos del plan: ninguno.
