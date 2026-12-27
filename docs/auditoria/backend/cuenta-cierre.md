# Auditoría del backend: E (cuenta corriente y cobros de cuenta) y F (turno y Cierre Z)

- Base: rama `frontend/desde-cero`, árbol de trabajo tal cual (2026-12-26). Solo lectura.
- Método: lectura de `contabilidad` y sus cruces con `pagos`, `pos` y `fiscal`; pruebas puntuales en una copia temporal.
- Criterio: `CLAUDE.md`, maestro (RF-20, RN-21, RN-22), ADR 0019, 0126, 0130; skills `maquinas-estados` y `hexagonal-puertos`.
- Pruebas corridas: `contabilidad/servicio`, `adaptadores/http` y `adaptadores/sqlite` pasan. `contabilidad/dominio` falla (CC-1).

No encontré nada crítico ni alto en estos dos temas.

## Seguimiento de la auditoría del 2026-12-22

| Anterior | Estado | Evidencia |
| :-- | :-- | :-- |
| C1 (cobro de deuda por transferencia con dos Facturas C) | Corregido | `Alt+W` vincula dentro de su transacción (`contabilidad/servicio/clientes.go`, `vincularCobroRecibido`); `pagos` toma los cobros de cuenta como candidatos (`pagosAMano`, `movimiento_cc_id IS NOT NULL`); `planCC` no factura si ya salió por el cobro recibido (`facturadoPorSuCobro`, `fiscal/servicio/facturacion.go:44`). |
| M3 (devolución repetida) | Corregido | `clave_solicitud` única en `devolucion` (migración 0067). No releí el camino de `pos`: es del tema B. |
| M4 (reintegro a una sola cuenta) | Corregido | `RepartirDevolucion` (`contabilidad/dominio/devolucion_cuentas.go:23`), usado en `servicio/clientes.go:1124`. |
| M14 (conciliación «sin comprobante») | Parece corregido | `fiscal/adaptadores/sqlite/conciliacion.go:26-31` cuenta la factura del cobro vinculado. Lo confirma el tema D. |
| M18 (dos transferencias iguales) | Cambió | Existe `transferencia_a_elegir` (ADR 0084) y la anulación la respeta. |
| B7 (cobros vencidos con token rechazado frenan el Z) | Corregido | `cerrarSinToken` (`pos/servicio/poller_qr.go:468`) y `cerrarSinTokenCC` (`contabilidad/servicio/cobro_integrado.go`). |
| Duda: el reloj retrocede durante un turno | Confirmada | Hallazgo Z-1. |

## Hallazgos

### Z-1: si la hora de la PC retrocede, el Cierre Z deja ventas afuera
- Gravedad: Medio (camino poco frecuente).
- Archivos: `backend/internal/contabilidad/servicio/cierres.go:143` y `:292-293`; `adaptadores/sqlite/movimientos.go:158`, `:165`, `:176`; `adaptadores/sqlite/cierres.go:49-187`.
- Regla que rompe: RN-22 (esperado = lo cobrado en el turno).
- Qué pasa: el resumen filtra por `turno_id` y además por `created_at <= ahora`. Si la hora se corrige hacia atrás (vuelve internet, pila de la placa), lo cobrado con hora «futura» no entra. Ejemplo: fondo $10.000, venta en efectivo $5.000 y la hora atrasa 10 minutos. El Z da esperado $10.000 y sobrante $5.000. El turno se cierra así y esa venta no cuenta en ningún turno. Lo mismo con movimientos y anulaciones.
- Cómo se comprobó: prueba propia con reloj falso (`PreviaZ` y `CerrarZ`: esperado 1.000.000, diferencia 500.000, sin error).
- Qué podría hacerlo falso: hay un aviso `RELOJ_SIN_CONFIRMAR` (`dominio/salud.go:257`), pero avisa y no corrige. No vi otra defensa.
- Arreglo sugerido: en el turno abierto (previa y Z) sumar todo lo del `turno_id`, sin corte por hora. Si se cierra así, guardar como hora de cierre la mayor entre «ahora» y el último registro del turno, para que la reimpresión dé lo mismo.
- Esfuerzo: S.

### CC-1: la suite de Go está en rojo por una prueba que quedó vieja
- Gravedad: Medio (no afecta al local; impide cerrar tareas y el CI queda en rojo si esto llega a `main`).
- Archivos: `backend/internal/contabilidad/dominio/clientes_test.go`, caso «TARJETA manual sin lote ni cupón -> rechaza» (la aserción está en `:851`).
- Regla que rompe: `CLAUDE.md`, `make test` tiene que pasar.
- Qué pasa: desde `e2e971b5` (T-NUE-142, ADR 0132) el lote y el cupón son opcionales salvo con `controlar_lotes`. El código está bien; la prueba sigue esperando el rechazo. El commit no está en `main`.
- Cómo se comprobó: `go test ./internal/contabilidad/dominio/` falla: `ValidarCobroVenta = <nil>; quiero Error(datos_invalidos)`.
- Arreglo sugerido: cambiar el caso a «se acepta» y dejar el rechazo en una prueba de `ExigirLoteYCupon`.
- Esfuerzo: S.

### Z-2: el Cajero puede conocer el efectivo esperado sin que quede auditado (solo por la API)
- Gravedad: Bajo (hay que armar el pedido a mano).
- Archivos: `contabilidad/servicio/cierres.go:304`; `adaptadores/http/rutas.go:112`; `shared/permisos/rutas.go:288` (ruta permitida al Cajero).
- Regla que rompe: RF-20 y RN-21 (`EFECTIVO_ESPERADO_VISTO`).
- Qué pasa: `POST /api/caja/turno/cierre-z` con `esperado_visto_centavos: 0` responde 409 con `cambio_centavos` igual al esperado entero. No cierra ni audita.
- Cómo se comprobó: prueba propia: `CerrarZ(0, 0)` devolvió `cambio=1500000` y 0 filas nuevas de auditoría.
- Atenuante: el paso 1 del Z ya le muestra el esperado al Cajero, ahí con auditoría.
- Arreglo sugerido: devolver solo «cambió», sin el monto, o auditar ese rechazo.
- Esfuerzo: S.

## Revisado y bien

E. Cuenta corriente y cobros de cuenta
- Fiado: cliente activo, `fiado_enabled`, límite con autorización, `CARGO` y `PAGO` en la transacción de la venta; el saldo a favor se consume primero.
- FIFO: orden por fecha e id; solo es facturable lo imputado por un pago digital (o con factura pedida) a un `CARGO` no facturado; el sobrante queda a favor una vez.
- Las sumas de imputaciones de `contabilidad` leen `imputacion_cc_vigente` y `cargo_cc_facturacion`. `fiscal` usa `imputacion_cc` cruda para el anticipo, a propósito y comentado (`facturacion.go:247`).
- `clave_solicitud`: obligatoria en la API; se revisa primero dentro de la transacción; no se puede reusar entre cobro, espera y QR.
- Anulación (ADR 0126): entera, PIN o Dueño verificado, motivo, clave propia, factura y NC primero (incluida la pedida en el outbox), resta en el turno abierto, no borra.
- Deuda inicial (ADR 0120): `AJUSTE` por la diferencia, verifica que la deuda no haya cambiado, clave, PIN, auditoría; la que baja toca solo la deuda inicial.
- QR de deuda (ADR 0128): intento guardado antes de salir a la red, misma clave al repetir, consulta después de cancelar, llamadas fuera de la transacción, transiciones por la máquina de 7.4 (`adaptadores/integrados/adaptador.go:49`), pago tardío a decisión humana, `UNIQUE` del ID externo.
- Transferencia esperada: nunca confirma sola; controla que no esté usada dentro de la transacción; 429 y candado compartidos.

F. Turno y Cierre Z
- Apertura: un solo turno abierto, también por trigger en la base.
- Retiro, ingreso y pago a proveedor: clave obligatoria en la API, proveedor activo, auditoría y outbox en la misma transacción. Sin PIN, como dice RN-21.
- Cierre X: sin esperado ni diferencia (11.1).
- Z en una transacción: bloqueos por ticket abierto, cobro parcial y QR de deuda; `esperado_visto`; lotes; turno cerrado; facturas de cobros pedidas antes de cancelar los tickets en espera; el ticket con plata no se cancela; auditoría e impreso. El turno cerrado no cambia (trigger). Backup después del commit.
- ADR 0114: las dudas de duplicado incluyen esperas de cobro de cuenta, tickets, pagos anotados y fiados facturados; el worker vuelve a controlar.
- Lotes (ADR 0130): registro aparte, no toca el Z; dos renglones si hay un turno sin ese lote está decidido así en el ADR.
- Dinero: centavos enteros en todo lo leído.

## Sospechas sin comprobar

- El cierre considera «cobro abierto» una espera solo entre `desde` y `vence_en` (`pagos/adaptadores/sqlite/cobros_recibidos.go:492`). «Buscar de nuevo» llega hasta 12 h: esa transferencia podría facturarse a Consumidor Final en el Z antes de confirmarla. No vi doble factura posible (`facturadoPorSuCobro`).
- En el cobro de cuenta con tarjeta, `contabilidad` guarda el lote sin recortar espacios (la venta sí recorta y la pantalla también). Por API, «12» y « 12» serían dos lotes con la misma clave de conciliación.

## Observaciones (modularidad y prolijidad; no rompen reglas)

- `simular` repite a mano el cuerpo de `repartirAbono` (`servicio/clientes.go:1229` contra `:881`). Si cambian distinto, el cobro falla con «lo facturable calculado difiere del imputado». Conviene que `simular` use `repartirAbono`.
- `cobrarEnTx` concentra idempotencia, validación, factura, imputación, auditoría, caja e impresión. Se puede partir en pasos sin cambiar la transacción.
- El cruce entre módulos por SQL es grande: `contabilidad` lee `comprobante_fiscal` y `outbox` (`FacturaParaAnular`, `AbonosConRemanente`) y `pagos` lee `movimiento_cc` e imputaciones. Las vistas ayudan; la regla «¿esta plata ya tiene factura?» sigue repartida en varios lugares.
- `contabilidad` junta turno, clientes, mermas, notas y salud. Si crece, clientes es el primer candidato a separarse.
- Lo del Cierre Z que es de otros módulos entra por funciones inyectadas en `main.go`: está bien resuelto.
- ADR 0126, punto 4 (`saldo_ya_facturado`): el propio ADR dice que falta que el Dueño lo confirme y que el maestro no lo nombra.

## Para otros

- Tema D: confirmar M14 y que `planCC` retiene bien cuando la factura del cobro recibido está pedida y todavía no creada.
- Tema B o final: `make test` va a fallar al menos por CC-1.

## No revisado

- Mermas, notas de turno, avisos de salud, «Más usados», resumen diario e impresión de los cierres.
- `pos` (venta y devolución) y el cliente de Mercado Pago, salvo los cruces citados.
- `adaptadores/http` de `contabilidad` línea por línea.
- `make test-race` (lo corre otro).
