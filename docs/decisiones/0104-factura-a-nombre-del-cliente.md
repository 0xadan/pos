# 0104 — Cobro de cuenta: la factura sale a nombre del cliente con documento

- Estado: aceptada (2026-12-23) por delegación del Dueño. Reemplaza, solo para el cobro de cuenta, los puntos 2 (ignorar el receptor bajo el tope) de ADR 0042 y la parte equivalente del punto 14 de ADR 0041; el resto sigue vigente.
- Tarea: T-NUE-84. Requisitos: RN-09, RN-11. Propuesta 0109.

## Contexto
La lámina L-Cobrar-transferencia muestra «Se factura sola: Factura C por $10.000 a nombre de Marta Giménez (DNI 14.552.871)». Debajo del tope de RN-09 el receptor no se guardaba y la factura salía 99/"0".

## Decisión
1. Si el cobro de cuenta factura y no manda `receptor`, y está bajo el tope (o no hay tope), se guarda el documento de la ficha del cliente: 7 u 8 cifras = DNI (96); 11 con dígito verificador = CUIT (80); condición IVA 5. Se valida contra la caché de condiciones; si no sirve, sale a Consumidor Final sin identificar y el cobro no se frena.
2. Un `receptor` mandado bajo el tope ahora se valida (mismos errores) y se guarda. Antes se ignoraba.
3. Desde el tope no cambia nada: hay que mandarlo (`falta_receptor`).
4. No se consulta ARCA al cobrar (ADR 0041 #18). El documento sigue fuera del outbox, los logs y la auditoría.
5. Idempotencia: repetir la clave sin `receptor` un cobro bajo el tope devuelve el primero si el guardado es el de la ficha. Si la ficha cambió entre medio, da `clave_repetida`.
6. `GET /api/clientes/{id}/cobro-previa` devuelve `receptor` (nombre, tipo, número y condición) para mostrar la frase antes de cobrar.

## Consecuencias
- Vale para transferencia, QR, tarjeta, efectivo con «Hacer factura» y la espera de transferencia.
- Las ventas de mostrador no cambian: el receptor de una venta sigue las reglas de ADR 0041.

## Cómo se revierte
Volver `receptorDelCobro` a ignorar bajo el tope. Los comprobantes emitidos no se tocan.
