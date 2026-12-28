# 0127 — Comisión que informa Mercado Pago: se anota por pago y se compara con la cargada

- Estado: aceptada (2026-12-25, Dueño: propuesta 0132, parte de comisiones)
- Tarea: T-NUE-132
- Migración: `0121_comision_informada.sql`
- Requisitos: RF-22, RF-75, RN-21, RN-26, 7.2, HU-12, CP-92
- Amplía: el 0055 (los pagos de QR y Point ya se anotan, pero en Rentabilidad siguen como «estimada»)

## Contexto
`GET /v1/payments/search` trae la comisión (`fee_details`) también de los pagos de QR y Point de la caja, pero el poller los saltea porque ya tienen venta. Si Mercado Pago cambia lo que cobra, nadie se entera.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Completar `pago.comision_real_centavos` después | Sin tabla nueva | `pago` es inmutable y el dato llega más tarde que la venta |
| B. Tabla `comision_informada`, una fila por pago visto | Solo agregado; no toca ventas ni pagos | Una tabla más |

## Decisión
Opción B.
1. **Cuándo se anota:** al leer los cobros de una cuenta, antes de saltear los de la caja y en la misma transacción que el avance de la consulta; y en la búsqueda de transferencias de la caja y del cobro de cuenta. Sin consultas nuevas. Se guarda la primera vez que se ve el pago (`id_externo` único). En la búsqueda de la caja un error queda en el registro y no frena el cobro.
2. **Qué no se anota:** sin `fee_details`, con algo devuelto, no acreditado, de otra cuenta, con una comisión negativa o mayor al pago, o cuando no se sabe el medio.
3. **Medio:** el de la orden de la caja si el pago es de una (Point = Tarjeta). Si no: transferencia o envío = Transferencia, y para el resto lo que dice Mercado Pago (QR o Point). `cuotas` sale de `installments`, solo en Tarjeta.
4. **`intento_cobro_id`, fuera de 7.2.** El `PAGO` de QR y Point guarda el id de la orden (`PAY…`), no el número del pago. Sin esta columna no se puede saber que una venta o una parte ya anotada se devolvió después. Una transferencia no tiene orden: su venta se busca por el `PAGO`, y su parte de un cobro mixto por el id que guarda el intento. Esos pagos se descartan al comparar, no al guardar.
5. **Comparación:** se calcula al leer, por cuenta, medio y cuotas: Σ comisión / Σ monto al punto básico (`dinero.TasaPromedioPB`), contra `TarifaVigente`. Tarjeta en cuotas sin fila propia se compara con la de 1 pago, como en el 0055. Se avisa con el promedio ya redondeado, que es el que se ve y se carga.
6. **Configuración:** `comision_aviso_dias` (30), `comision_aviso_pagos` (10) y `comision_aviso_pb` (10) en `rentabilidad.json`. Una copia vieja sin esas claves usa estos valores.
7. **«Usar desde hoy»** es el alta de comisión de siempre (PIN y auditoría), con el promedio y sin fecha: no hay ruta nueva.
8. **Aviso `COMISION_DISTINTA`**, uno por cuenta, medio y cuotas, por la vía de los avisos que no van en el Cierre Z. Una cuenta dada de baja no avisa. Es solo para el Dueño (RF-75): `GET /api/salud/avisos` no se lo manda al Cajero.

## Consecuencias
- Empieza a contar desde esta versión: lo guardado antes en `pago` y `cobro_recibido` no se copia.
- QR y Point solo se ven en las cuentas con «Ver los cobros»; las demás anotan solo lo que trae la búsqueda de transferencias.
- Una devolución hecha desde la app de Mercado Pago sobre un pago de la caja ya anotado no se detecta. No cambia la tasa que se cobró por ese pago.
- **Pendiente [Persona]:** con los primeros pagos reales, comparar uno de cada medio con el detalle de Mercado Pago (que `fee_details` sea todo el descuento, con IVA).

## Cómo se revierte
Revertir el commit. La tabla queda sin uso.
