# Revisión — T-PC2-07 Aprobación manual y pagos mixtos digitales

Diff revisado: `git diff 7b2c2f9` (rama `tarea/T-PC2-07`). Revisores: alcance, pagos, dinero, datos, seguridad, caja, pruebas (riesgo alto).

## Ronda 1 (2026-12-11)

| # | Nivel | Revisor | Dónde | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | BLOQUEANTE | dinero | `pos/dominio/cobro.go` (~350), `pos/servicio/cobro.go` (~309) | Dos tramos de tarjeta manual en cuentas distintas con recargo: el recargo se asigna (`=`) en vez de acumularse y el total con recargo va solo al primer `PAGO` (RN-04, RN-08). Ej.: $5.000 al 3 % + $5.000 al 5 % → se pierden $150 y los `PAGO` por cuenta quedan mal. | Pendiente: recargo por tramo, cada `PAGO` con el suyo, `AJUSTE` por la suma; prueba con dos tarjetas. |
| 2 | IMPORTANTE | pagos | `pos/servicio/cobro_point.go:244-284` | Point pasado a Manual no libera la cuenta hasta `vence_en + 30 s` (~10 min) aunque Mercado Pago responda; el plan decía "igual que QR". | Pendiente: cancelar y consultar en la primera vuelta del poller si `pasado_manual` y hay orden. |
| 3 | IMPORTANTE | pagos | `cobro_point.go:383-391`, `cobro_parcial.go:498` | Point con pago que no coincide (`Revisar`): "Pasar a Manual" no hace nada y la venta queda `EsperandoPago` sin salida. | Pendiente: marcar `pasado_manual` conservando `Revisar`; prueba. |
| 4 | IMPORTANTE | datos | `pagos/adaptadores/sqlite/cobros_recibidos.go` (~273, ~296), `cobro_parcial.go:359-385` | `cobrosSinVinculo` no excluye cobros cuyo `id_externo` ya está en otro `PAGO`; el `UPDATE` choca con el índice único y revierte una venta ya cobrada. | Pendiente: `NOT EXISTS` sobre `pago.id_externo` y que un vínculo fallido no aborte la confirmación. |
| 5 | IMPORTANTE | caja | `views/CajaPC.svelte:1405-1423` | Al reabrir el cobro por el restante hay un hueco (dos `await`) en que la caja queda en modo Escaneo: una lectura del lector se agrega al ticket (RN-15). | Pendiente: marcar el modal abierto antes de los `await`. |
| 6 | IMPORTANTE | caja | `views/CajaPC.svelte:1414` | Si tras recargar no se puede abrir el cobro, sale sin avisar. | Pendiente: aviso claro y un reintento de carga. |
| 7 | IMPORTANTE | pruebas | `cobro_parcial.go` (`resolverPago`, `p.usado`) | Mutación sobrevive: pago repetido en un tramo parcial no tiene prueba exacta (estado, motivo, auditoría, 1 `PAGO`, 1 outbox) (RN-12). | Pendiente: prueba. |
| 8 | IMPORTANTE | pruebas | `cobro_parcial.go` (`vincularPasadosAMano`) | Mutaciones sobreviven: `processed` cuyo `id_externo` ya está en otra venta, y `Revisar=true`, no tienen prueba. | Pendiente: 2 casos en `TestPasadoManual_CarreraD6Cierre`. |
| 9 | IMPORTANTE | pruebas | `cobro_parcial.go` (`ventaParaCobrar`) | Mutación sobrevive: `CobrarTicket` con un tramo `Aprobado` y otro intento abierto debe dar `ErrCobroEnCurso` sin `PAGO` nuevos. | Pendiente: prueba. |
| 10 | MENOR | pruebas | `cobro_qr_test.go` (~676) | Se perdió la cobertura de retomar (`Q`) una venta `Pausada` con D6 (nota 3 del plan). | Pendiente: caso Pausada → D6 → `Q` → cobrar. |
| 11 | MENOR | pagos | `cobro_parcial.go:350` | `Imprimir` sale del último tramo; si el primero pidió ticket, no se imprime. | Pendiente: imprimir si lo pidió cualquier tramo. |
| 12 | MENOR | caja | `ModalCobro.svelte` | Botones Quitar / Sumar medio chicos para táctil y "Ya cobrado / Falta cobrar" en `text-xs` (ADR 0028). | Pendiente: `min-h-11`, `text-sm`. |
| 13 | MENOR | pagos | `cobro_transferencia.go` (rama `default`) | Con `cubierto > total` la transacción falla en cada vuelta del poller. Casi inalcanzable (la edición está bloqueada). | Anotado; sin cambio. |
| 14 | MENOR | datos | `intentos.go` (`PagoExternoUsado`), `cobros_recibidos.go` (`cobrosSinVinculo`, `pagosPendientes`) | Consultas sin índice que crecen con el historial (HDD). Un índice de expresión exige migración. | Anotado para `revisor-rendimiento` en el cierre de PC-2 (T-PC2-08); sin migración en esta tarea. |
| 15 | MENOR | caja | `pos/dominio/errores.go`, `contabilidad/dominio/errores.go` | Los textos nuevos de bloqueo son largos para leer de un vistazo. | Se dejan los literales aprobados en el plan; anotado en "Para revisar" para que el Dueño los acorte si quiere. |
| 16 | MENOR | caja | `ModalCobro.svelte` | Quitar / Sumar no entran en el recorrido de `Tab` (coherente con el resto del modal). | Anotado; sin cambio. |
| 17 | MENOR | seguridad | `cobro_qr.go:677-706` | "Pasar a Manual" en QR no audita el pase; el cierre audita `COBRO_DIGITAL_MANUAL` (RN-21 cubierto). | Sin cambio. |
| 18 | MENOR | alcance | `03-implementacion.md`, `cobroQR.ts` | Bitácora con rojos ya resueltos; `cobro_parcial.go` sin anotar; `parcial`/`restanteCentavos` opcionales. | Bitácora se corrige en F6; tipado anotado. |

Sin hallazgos: alcance (sin BLOQUEANTE/IMPORTANTE; maestro y migraciones intactos; nada de PC-3/PC-4) y seguridad (auditoría en la misma transacción, sin logs ni datos de más, tokens falsos, sin red nueva).

Mutación a mano (`revisor-pruebas`): 20 mutaciones, 16 muertas, 4 sobreviven (hallazgos 7, 8, 9 y fila 13) y 1 equivalente (venta `Cancelada`: el vínculo nunca encuentra `PAGO` y cae igual en D1).
