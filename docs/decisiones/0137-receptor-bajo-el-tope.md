# 0137 — El cliente identificado en una venta chica también va en la factura

- Estado: aceptada (decisión del Dueño, 2026-12-26; auditoría 2026-12-26, B-001, F-001 y U-123, opción a)
- Tarea: AUD-B-001
- Cambia: ADR 0041, puntos 10 y 14

## Contexto

Al abrir el cobro, el documento del cliente se guardaba solo si algún comprobante llegaba al tope de RN-09 (o con el tope apagado). Debajo del tope el backend lo recibía, no lo validaba, no lo guardaba y no avisaba (ADR 0041, punto 14). La pantalla ofrece «Identificar cliente» en cualquier venta y muestra «Cliente: CUIT …»: el cajero creía que la factura salía a nombre y salía a Consumidor Final. Con el tope en $10.000.000 pasaba en casi toda venta. Arreglarlo después pedía una Nota de Crédito y una factura nueva, con PIN.

## Decisión

1. **Si llega un receptor, se valida y se guarda siempre**, llegue o no al tope. Las reglas de formato son las mismas (ADR 0041, puntos 11 y 12): un documento mal escrito corta la apertura con `datos_invalidos` y no se crea nada.
2. **Uno solo por venta.** Vale para todos sus comprobantes: cada pago digital y la `C`. En un cobro mixto, el del primer tramo queda fijado al aprobarse; el tramo siguiente sin documento lo usa, con el mismo sigue y con otro se rechaza (`receptor_fijado`), como ya pasaba sobre el tope (punto 15).
3. **No se pide más que antes.** Debajo del tope el documento sigue siendo opcional: la pantalla lo manda solo si el cajero tocó «Identificar cliente». El documento de la ficha del cliente se sigue precargando pero no viaja solo.
4. **Reabrir el cobro conserva el documento guardado.** Si un QR vence, se cancela o se pasa a mano, la venta vuelve a `EnCurso` con su receptor: la pantalla lo muestra como «Cliente identificado: …» y no lo vuelve a mandar, así que el backend no lo saca. Uno nuevo lo pisa mientras ningún tramo esté aprobado. Antes, sin documento nuevo y debajo del tope, se borraba.
5. **Sin comprobante no hay receptor.** Efectivo o fiado sin `C` no factura: el documento se ignora (punto 10, sin cambios en esa parte). Vale también para el último tramo de un cobro mixto: si lo que se abre es efectivo sin `C`, el documento que llegue con ese pedido se ignora aunque un tramo digital anterior sí facture. La pantalla no ofrece «Identificar cliente» en ese paso; para que la factura del tramo digital salga a nombre, el documento se carga al cobrar ese tramo.
6. El worker fiscal no cambia: ya copiaba el receptor guardado a cada comprobante (`receptorVenta`). Abrir el cobro sigue sin consultar ARCA.

## Consecuencias

- Una venta chica con CUIT o DNI sale a nombre del cliente, sin Nota de Crédito ni PIN.
- En un cobro mixto no se puede facturar cada parte a una persona distinta.
- La prueba con ARCA en homologación (T-PC3-10, paso 6) ahora sí prueba las condiciones 1, 4 y 6 y el CUIL con una venta de cualquier monto.

## Cómo se revierte

Revertir el commit. No hay migración: las columnas ya existían (migración 0021).
