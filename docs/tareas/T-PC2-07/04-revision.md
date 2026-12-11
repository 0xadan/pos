# Revisión — T-PC2-07 Aprobación manual y pagos mixtos digitales

Diff revisado: `git diff 7b2c2f9` (rama `tarea/T-PC2-07`). Revisores: alcance, pagos, dinero, datos, seguridad, caja, pruebas (riesgo alto).

## Ronda 1 (2026-12-11)

| # | Nivel | Revisor | Dónde | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | BLOQUEANTE | dinero | `pos/dominio/cobro.go` (~350), `pos/servicio/cobro.go` (~309) | Dos tramos de tarjeta manual en cuentas distintas con recargo: el recargo se asigna (`=`) en vez de acumularse y el total con recargo va solo al primer `PAGO` (RN-04, RN-08). Ej.: $5.000 al 3 % + $5.000 al 5 % → se pierden $150 y los `PAGO` por cuenta quedan mal. | Corregido: recargo por tramo acumulado (dominio, servicio y `frontend/src/lib/cobro.ts`), cada `PAGO` con el suyo, un `AJUSTE` por la suma. `revisor-dinero`: RESUELTO. |
| 2 | IMPORTANTE | pagos | `pos/servicio/cobro_point.go:244-284` | Point pasado a Manual no libera la cuenta hasta `vence_en + 30 s` (~10 min) aunque Mercado Pago responda; el plan decía "igual que QR". | Corregido: `avanzarPoint` cancela y consulta en la primera vuelta. `revisor-pagos`: RESUELTO. |
| 3 | IMPORTANTE | pagos | `cobro_point.go:383-391`, `cobro_parcial.go:498` | Point con pago que no coincide (`Revisar`): "Pasar a Manual" no hace nada y la venta queda `EsperandoPago` sin salida. | Corregido: pasar a Manual acepta `Revisar` y lo conserva; termina en D1 auditado. RESUELTO. |
| 4 | IMPORTANTE | datos | `pagos/adaptadores/sqlite/cobros_recibidos.go` (~273, ~296), `cobro_parcial.go:359-385` | `cobrosSinVinculo` no excluye cobros cuyo `id_externo` ya está en otro `PAGO`; el `UPDATE` choca con el índice único y revierte una venta ya cobrada. | Corregido: `NOT EXISTS` sobre `pago.id_externo` y `SAVEPOINT` por vínculo (`conSavepoint`). `revisor-datos`: RESUELTO. |
| 5 | IMPORTANTE | caja | `views/CajaPC.svelte:1405-1423` | Al reabrir el cobro por el restante hay un hueco (dos `await`) en que la caja queda en modo Escaneo: una lectura del lector se agrega al ticket (RN-15). | Corregido: `reabriendoCobro` + `tipoModalCobro` (`teclado/modos.ts`). `revisor-caja`: RESUELTO. |
| 6 | IMPORTANTE | caja | `views/CajaPC.svelte:1414` | Si tras recargar no se puede abrir el cobro, sale sin avisar. | Corregido: reintento y `avisoReaperturaFallida`. RESUELTO. |
| 7 | IMPORTANTE | pruebas | `cobro_parcial.go` (`resolverPago`, `p.usado`) | Mutación sobrevive: pago repetido en un tramo parcial no tiene prueba exacta (estado, motivo, auditoría, 1 `PAGO`, 1 outbox) (RN-12). | Prueba `TestCobroParcial_PagoYaUsadoEnOtraVenta_RN12_Hallazgo7`. Mutación muerta. |
| 8 | IMPORTANTE | pruebas | `cobro_parcial.go` (`vincularPasadosAMano`) | Mutaciones sobreviven: `processed` cuyo `id_externo` ya está en otra venta, y `Revisar=true`, no tienen prueba. | Pruebas `…CarreraD6Cierre_QR_Hallazgo8` y `TestPasadoManual_D6PagoYaUsado_NoIntentaVincular_Ronda2`. Mutaciones muertas. |
| 9 | IMPORTANTE | pruebas | `cobro_parcial.go` (`ventaParaCobrar`) | Mutación sobrevive: `CobrarTicket` con un tramo `Aprobado` y otro intento abierto debe dar `ErrCobroEnCurso` sin `PAGO` nuevos. | Prueba `TestCobrarTicket_TramoAprobadoYOtroAbierto_ErrCobroEnCurso_Hallazgo9`. Mutación muerta. |
| 10 | MENOR | pruebas | `cobro_qr_test.go` (~676) | Se perdió la cobertura de retomar (`Q`) una venta `Pausada` con D6 (nota 3 del plan). | Ya cubierto en `seguidor_qr_test.go` (Pausada → D6 → `Q` → cobrar). |
| 11 | MENOR | pagos | `cobro_parcial.go:350` | `Imprimir` sale del último tramo; si el primero pidió ticket, no se imprime. | Corregido: imprime si lo pidió cualquier tramo. |
| 12 | MENOR | caja | `ModalCobro.svelte` | Botones Quitar / Sumar medio chicos para táctil y "Ya cobrado / Falta cobrar" en `text-xs` (ADR 0028). | Corregido: `min-h-11 px-4 text-base` y `text-sm`. |
| 13 | MENOR | pagos | `cobro_transferencia.go` (rama `default`) | Con `cubierto > total` la transacción falla en cada vuelta del poller. Casi inalcanzable (la edición está bloqueada). | Anotado; sin cambio. |
| 14 | MENOR | datos | `intentos.go` (`PagoExternoUsado`), `cobros_recibidos.go` (`cobrosSinVinculo`, `pagosPendientes`) | Consultas sin índice que crecen con el historial (HDD). Un índice de expresión exige migración. | Anotado para `revisor-rendimiento` en el cierre de PC-2 (T-PC2-08); sin migración en esta tarea. |
| 15 | MENOR | caja | `pos/dominio/errores.go`, `contabilidad/dominio/errores.go` | Los textos nuevos de bloqueo son largos para leer de un vistazo. | Se dejan los literales aprobados en el plan; anotado en "Para revisar" para que el Dueño los acorte si quiere. |
| 16 | MENOR | caja | `ModalCobro.svelte` | Quitar / Sumar no entran en el recorrido de `Tab` (coherente con el resto del modal). | Anotado; sin cambio. |
| 17 | MENOR | seguridad | `cobro_qr.go:677-706` | "Pasar a Manual" en QR no audita el pase; el cierre audita `COBRO_DIGITAL_MANUAL` (RN-21 cubierto). | Sin cambio. |
| 18 | MENOR | alcance | `03-implementacion.md`, `cobroQR.ts` | Bitácora con rojos ya resueltos; `cobro_parcial.go` sin anotar; `parcial`/`restanteCentavos` opcionales. | Bitácora se corrige en F6; tipado anotado. |

Sin hallazgos: alcance (sin BLOQUEANTE/IMPORTANTE; maestro y migraciones intactos; nada de PC-3/PC-4) y seguridad (auditoría en la misma transacción, sin logs ni datos de más, tokens falsos, sin red nueva).

Mutación a mano (`revisor-pruebas`): 20 mutaciones, 16 muertas, 4 sobreviven (hallazgos 7, 8, 9 y fila 13) y 1 equivalente (venta `Cancelada`: el vínculo nunca encuentra `PAGO` y cae igual en D1).

## Ronda 2 (2026-12-11) — solo los revisores que habían marcado algo
- `revisor-dinero`, `revisor-pagos`, `revisor-datos`, `revisor-caja`: todo **RESUELTO**, sin BLOQUEANTE ni IMPORTANTE nuevos.
- `revisor-pruebas`: 7 de 9 mutaciones muertas; sobrevivían 2 guardas tapadas por el índice único `pago_id_externo` (IMPORTANTE). Se agregaron `TestVincularTransferenciaManual_CobroConIdExternoYaEnOtroPago_NoEsCandidato_Ronda2` y `TestPasadoManual_D6PagoYaUsado_NoIntentaVincular_Ronda2`; `qa-pruebas` repitió las dos mutaciones en una copia temporal y ahora mueren.
- Menores corregidos: si falla el `ROLLBACK TO` del savepoint se aborta la transacción (`errSavepointRoto`); trigger de prueba acotado.
- Menores anotados sin cambio: descripción del `AJUSTE` con las cuotas del primer tramo cuando hay dos tarjetas; un vínculo fallido solo deja un aviso en el log (sin auditoría); `cancelarYConsultarPoint` sin tope de reintentos (acotado por el 429); rótulos `text-xs` restantes en `ModalCobro`; guardas defensivas `p.usado` de otras ramas sin prueba propia.

**Estado: sin BLOQUEANTE ni IMPORTANTE abiertos.**
