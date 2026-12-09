# Implementación: T-PC2-03

## Tandas 1 y 2: en verde (2026-12-08; primero en rojo, `make test` y `make lint` ok)
- T1: `pagos/dominio/{intento,ordenes,errores}.go`, `dinero.FormatearPunto`/`ParsearPuntoExacto`. `ClaveCancelacion` (UUIDv5 URL de `idempotency_key`+"cancel") no se cambia una vez en uso.
- T2: `migrations/0015_intento_cobro.sql`; `pagos/{servicio/intentos,adaptadores/{sqlite/intentos,mercadopago/ordenes,falso/ordenes}}.go`; `pos/{servicio/{cobro_qr,seguidor_qr},adaptadores/{pagos/qr,http/cobro_qr}}.go`; `shared/flags/duracion.go`; cambios en pagos, pos, contabilidad, flags, configuración y `cmd/server` (apagado servidor → seguidor → worker → base).
- Contrato: `PagoID` = `mp:PAY…`; auditoría `PAGO_QR_SIN_VENTA`; D4 "El pago fue devuelto"; orden con `expiration_time` PT600S; flags `mp_*` AplicaInstante, mínimo PT30S; ticket bloqueado `cobro_en_curso`; bloqueada = 409 `instore_order_locked_error` (o 423).
- Falso por token: `TEST-qr-vence-` nunca paga; `TEST-qr-caido-` órdenes sin conexión; otro `TEST-` paga a los 10 s; sin `TEST-` rechazado.
- Sin confirmar en MP: ya cancelada = 409 `order_already_canceled`; clave usada = 409 `idempotency_key_already_used`.

Desvíos y notas:
- Pago tardío con ticket sin cobrar: ver D6. La cuenta queda sin QR integrado mientras tanto.
- D1 vincula solo con el QR manual de la misma venta, cuenta y monto. D5 además impide reconectar la cuenta con otro usuario MP con cobro abierto.
- Iniciar hace un envío; los 3 reintentos los hace el seguidor. Operaciones QR de a una (un botón puede tardar ~10 s).
- "Pasar a Manual" también si el pago no coincide o ya estaba usado (Timeout). `ClaveUsada` en Timeout se cancela pasado el vencimiento.
- `GET /api/caja/ticket` devuelve la venta EsperandoPago. Contadores y mensajes en memoria (al reiniciar, Manual vuelve a pedir 3 fallos).

## API y WS (para la pantalla)
- `POST /api/caja/ticket/cobro-qr` `{cuenta_cobro_id, monto_centavos, imprimir?}`; `POST …/verificar|cancelar|manual`; responden `{cobro}`.
- `GET …/cobro-qr` → `{cobro|null, pagos_sin_cobrar:[{venta_id,numero_ticket,cuenta_cobro_id,monto_centavos,mensaje}]}` (solo ventas sin cerrar del dispositivo).
- `CobroQR`: `venta_id, numero, estado, cuenta_cobro_id, monto_centavos, vence_en, sin_conexion, mensaje`.
- Errores 409: `cobro_en_curso`, `sin_cobro_qr`, `mp_responde`, `mp_orden_bloqueada`, `no_disponible`.
- WS `{tipo, datos}`: `cobro_qr` (CobroQR), `cobro_qr_sin_venta` (`venta_id, monto_centavos, mensaje`), `cobro_qr_pagado` (D6, mismos campos que `pagos_sin_cobrar`, una vez por intento).
- D6: `venta_id` puede ser un ticket pausado; el aviso se quita con `cobro_qr` Aprobado/Cancelado de esa venta o al releer el GET. QR a mano en esa cuenta y monto vincula (D1).

## Tanda 3: pruebas primero (2026-12-09)
- `lib/{cobroQR,configuracionQR}.test.ts`, `teclado/cobroQR.test.ts`, `flags/features_qr_test.go`, `e2e/cobro-qr.spec.ts` (7). El contrato de pantalla está en sus cabeceras.
- `configuracion.spec.ts` usa `transferencia_ventana` como flag PC-2 deshabilitado. `boton-cobrar` por ADR 0028; `3` solo no crea la orden.

## Tanda 3: implementada (2026-12-09)
- `lib/cobroQR.ts` (lógica), `stores/cobroQR.svelte.ts`, `components/EsperaQR.svelte`; cambios en `CajaPC`, `ModalCobro`, `Flags`, `teclado/caja.ts`, `conexion.svelte.ts`, `flags/http.go`, `CHANGELOG`.
- Ayuda `H`: sin cambios (no hay teclas nuevas).
Desvíos:
- Con varias cuentas QR se preselecciona la primera integrada.
- `cobro-qr.spec.ts` CP36: el número de intento se compara con el anterior (la venta se reusa entre pruebas).
- `cmd/server/{clientes,cobro,configuracion}_test.go`: el JSON esperado de features suma `mp_integracion_enabled`.
- La venta cobrada por QR muestra el aviso sin "Con/Sin impresión" (el estado del cobro no lo trae).
- `cobro-qr.spec.ts`: el nombre de sus cuentas ya no lleva `TEST-` (rompía el control de fugas de `cuentas-mp.spec.ts`).
- Cierre: `make test`, `make lint` y `make test-e2e` (145) en verde. `TestActualizarGuardia_RollbackMigracionFallida_CP33` falló una vez y pasó al repetir.

## Revisión ronda 1, backend (reemplaza lo anterior donde difiera)
Contrato nuevo para la pantalla:
- `CobroQR` suma `imprimir` (reenviarlo en "Generar otro QR", M1) y `revisar_pago` (hay pago que no sirve: mostrar `mensaje`, no "MP no responde", aunque `sin_conexion` sea true).
- `mensaje` queda guardado. En estados finales: "El cobro venció." / "El cobro se canceló." / "El pago fue devuelto" / el rechazo de MP.
- GET suma `ultimo_fallido: CobroQR|null` (ticket en curso cuyo último intento no cobró; para "No se cobró: motivo" al reconectar, comparar `venta_id` y `numero`).
- GET suma `pagos_sin_venta: [{intento_id, venta_id, numero_ticket, cuenta_cobro_id, monto_centavos, mensaje}]`: persistido, de cualquier venta, hasta "Entendido". Incluye "pago sin venta" y "no pudimos confirmar... revisá en Mercado Pago".
- `POST …/entendido {intento_id}` → `{pagos_sin_venta}`; repetible. WS `cobro_qr_sin_venta` lleva el mismo objeto.
- `POST …/verificar|cancelar` con pago que no coincide: 409 `pago_no_coincide` con el motivo. `pagos_sin_cobrar` con otro monto trae ese motivo, no "no le cobres de otra forma".

Cambios: `Rechazado` solo en el envío de Iniciar (después, o tras reinicio, `Timeout`); 409 no reconocido = sin respuesta; orden pendiente pasado `vence_en` se cancela (envío tardío: en la misma vuelta; el resto, 30 s después).
Desvíos: 0015 suma `visto_en` (para ADR 0030, con `imprimir`); auditorías `PAGO_QR_NO_COINCIDE` y `COBRO_QR_SIN_CONFIRMAR`. Una base de desarrollo que ya aplicó la 0015 vieja hay que borrarla.
- M3 queda para T-PC2-04: con lock por intento, el seguidor podría tomar un intento recién creado antes del envío de Iniciar.

## Revisión ronda 1, pantalla (2026-12-09)
Pruebas primero (rojo): `lib/cobroQR.test.ts` (12 en rojo) y `e2e/cobro-qr.spec.ts` (CP36 sin `imprimir`).
Cambios: `lib/cobroQR.ts`, `stores/cobroQR.svelte.ts`, `components/EsperaQR.svelte`, `views/CajaPC.svelte`.
- H1: `ver()` lee `pagos_sin_venta` y `ultimo_fallido`; el estado toma lo guardado en el backend (se quitó el filtro por `ventaId`). «Entendido» hace `POST …/entendido {intento_id}` y reemplaza la lista con la respuesta; si falla, el aviso queda y suena error. Los avisos se identifican por `intentoId` (WS y GET).
- H2: `mensajeEspera()` muestra `mensaje` y solo cae en «Mercado Pago no responde.» si no hay `revisar_pago`; el error de la acción no se repite si es igual al mensaje.
- H6: `avisosNuevos()` anota lo ya sonado (en el store, sobrevive al cambio de pantalla) y suena error una vez por aviso nuevo. Con un modal abierto, el bloque de avisos pasa a `fixed top z-40` (sobre los modales z-20, bajo el aviso del lector z-50); sin modal sigue en el flujo.
- H7: si el intento queda `Cancelado` y no lo pidió el cajero (Cancelar o Pasar a Manual; clave `venta-numero`, se limpia si la acción falla): sonido de error y aviso `aviso-qr-no-cobrado` «No se cobró: motivo», con Cerrar. Tras reconectar, `alLeer` compara `ultimo_fallido` con el cobro en pantalla (`venta_id` y `numero`) y lo toma como estado final: cae en el mismo camino (Cancelado, o vista de Vencido/Rechazado con sonido).
- M1: «Generar otro QR» reenvía `imprimir` del cobro anterior. M4: `textoVentaCobrada()`.
- E2E nuevos: avisos (sonido, clic en «Entendido» con el modal abierto, persistencia), noCobrado por WS y por reconexión, noCoincide (mocks del backend), CP36 con imprimir, cancelar sin aviso. CU-01 citado en los dos archivos.
Desvíos:
- Un cobro que otra pantalla cancela mientras esta mira otra vista no avisa hasta releer; los avisos de pago sí suenan al volver a la caja.
- `cobro_qr_pagado` por WS ahora reemplaza al anterior de la misma venta (antes lo ignoraba).
- La venta cobrada por QR sigue sin «Con/Sin impresión» (aunque `CobroQR` ya trae `imprimir`; no se pidió).
- `TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio` (Go) falló una vez en `make test` y pasó 16 veces seguidas y en la repetición: intermitente, sin relación con este cambio.
