# Propuesta 0156 — Cobro: poder pedir la factura de un fiado sin salir del cobro

- Estado: **decidida el 2026-12-27 por el Dueño delegado** (el Dueño pidió «Decidí vos todas las propuestas»). Programada el 2026-12-27 (Tanda 8.6 de la auditoría).
- Decisión: Opción **A**.
- Detectada en: auditoría del 2026-12-26, N-05 (Tanda 4)
- Sección del documento maestro: ninguna (RN-04 ya permite facturar un fiado con `C`)
- Lámina del lienzo «POS desde cero» que cambia: K-Fiado
- No cambia importes: solo desde dónde se pide la factura

## Motivo

Una venta fiada se puede facturar: es lo que hace la tecla `C` (o «Más › Factura en efectivo») en la caja, antes de abrir el cobro. Dentro del cobro, la casilla «Hacer factura por esta venta» aparece solo en **Efectivo**. En **Fiado** el renglón dice «Sin factura. El fiado se factura cuando lo paga.» y no hay cómo pedirla: hay que cerrar el cobro, apretar `C` y volver a abrirlo.

El programa hace lo que dibuja la lámina K-Fiado. Pero la nota de la lámina K-Negocio dice «Con "Hacer factura por esta venta" en efectivo o fiado es el mismo paso», y desde la auditoría la tecla `C` anda dentro del cobro en efectivo (decisión D9). Las dos láminas no dicen lo mismo, por eso va como propuesta.

## Antes (hoy, como la lámina K-Fiado)

```
  Se anota en la cuenta                         $27.432,50
  [Efectivo] [Transferencia] [QR] [Tarjeta] [Fiado]
  Marta Giménez · Límite $40.000 · debe desde el 02/12
  Debe hoy $18.400 · Esta compra $27.432,50 · Queda $45.832,50
  (i) Sin factura. El fiado se factura cuando lo paga.
                                        [ Anotar en su cuenta ]
```

## Opción A — La misma casilla que en Efectivo (recomendada)

```
  (i) Sin factura. El fiado se factura cuando lo paga.   [ ] Hacer factura por esta venta  C
```

Marcada:

```
  (✓) Con factura: Factura C por $27.432,50.            [✓] Hacer factura por esta venta  C
```

- La tecla `C` la marca y la desmarca, igual que en Efectivo.
- Si hay más de un negocio que puede facturar, se elige en el mismo paso «Negocio que hace la factura» que ya existe.
- Cuando el cliente pague esa deuda, esa parte no se factura de nuevo (ya funciona así: ADR 0097).

## Opción B — Dejarlo como está

En Fiado no se ofrece. Quien quiera facturar un fiado aprieta `C` antes de abrir el cobro. Se corrige solo la nota de la lámina K-Negocio y el comentario del código para que no digan «efectivo o fiado».

## Impacto

- Pantalla: `frontend/src/components/ModalCobro.svelte` (una condición) y `frontend/src/teclado/caja.ts` no cambia (la tecla ya mira si la casilla se ve).
- Pruebas: un caso en `frontend/e2e/facturacion.spec.ts`.
- Lienzo: K-Fiado suma la casilla (opción A) o K-Negocio corrige su nota (opción B).
- Backend, documento maestro y ADR: sin cambios.
