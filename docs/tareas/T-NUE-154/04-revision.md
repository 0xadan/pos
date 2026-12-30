# Revisión — T-NUE-154

## Ronda 1 (2026-12-30)
| Revisor | Hallazgo | Qué se hizo |
| :--- | :--- | :--- |
| fiscal | **BLOQUEANTE**: «es otra» de un Cajero sin PIN podía soltar la factura de un pago que espera al Dueño. Reproducido | Corregido: pide el PIN del Dueño, controlado también en la transacción |
| fiscal | IMPORTANTE: faltaban pruebas con las esperas de ADR 0084, 0113 y 0114 | Tres pruebas en `transferencia_repetida_factura_test.go` |
| fiscal | IMPORTANTE: faltaba escribir la propuesta 0175, la enmienda del ADR y `arca.md` | Escritos |
| fiscal | MENOR: se auditaba aunque no se cobrara | Corregido: se audita solo si se cobra |
| caja | IMPORTANTE: en el celular, si el ticket cambiaba mientras se preguntaba, no se cobraba y no se avisaba | Corregido, con prueba |
| caja | MENOR: faltaba probar Esc en la espera | Sumado a la e2e |
| caja | MENOR: Esc mantenido cierra también el cobro de abajo | Queda: no cobra nada y es igual con la ventana del PIN |
| pagos | IMPORTANTE: cobrar una deuda con una transferencia que ya pagó una venta no pregunta (por lectura) | Fuera del *Acepta*: tarea T-NUE-155 |
| pagos | IMPORTANTE: el Cajero elige sin PIN | Lo dice la tarea; escrito en la propuesta 0175. Con un pago que espera al Dueño, sí pide PIN |
| pagos | MENOR: sin prueba del tramo de una venta abierta | Prueba `TramoSinCerrar` |
| pagos | MENOR: cuentan tramos y ventas devueltos | Queda: la transferencia existió igual |
| datos, pagos | MENOR: la consulta recorre los pagos de la cuenta (50 a 80 ms con 240.000) | Queda anotado en ADR 0146 |
| seguridad | MENOR: el PIN queda en memoria del celular mientras se contesta | Queda anotado en ADR 0146: no se guarda ni se loguea |
| pruebas y alcance | **BLOQUEANTE** ×2: sin prueba de que el control se repite dentro de la transacción (PC y celular a la vez; PIN del Dueño). El código estaba bien | Dos pruebas en `transferencia_repetida_bordes_test.go` |
| pruebas y alcance | IMPORTANTE ×4: límites del tramo sin cerrar, segunda transferencia del mismo cobro, tope configurado, y que la ruta `/confirmar` lea lo ya visto y el PIN | Pruebas para los cuatro |
| pruebas y alcance | MENOR: `a_mano` falso y el orden, sin prueba | Con prueba |
| pruebas y alcance | MENOR: el filtro de repetidos no tenía prueba | Se sacó: un cobro no admite dos transferencias a la misma cuenta, nunca se usaba |
| pruebas y alcance | MENOR: la e2e usa esperas fijas; deuda y después venta se prueba en `pagos`, no de punta a punta; nombres sin `TNUE154` en `cmd/server` y `pagos` | Queda |

## Ronda 2
- fiscal: APROBADO, el bloqueante quedó resuelto.
- pruebas: no se volvió a llamar al revisor. El orquestador repitió 13 mutaciones, las de las filas de arriba, en una copia temporal: las 13 hacen fallar alguna prueba.
- caja: no se volvió a llamar; su corrección quedó cubierta por una prueba en `venta.svelte.test.ts`.
