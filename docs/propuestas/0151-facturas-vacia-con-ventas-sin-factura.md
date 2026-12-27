# Propuesta 0151 — Facturas: no decir «Todas las facturas salieron» si hay ventas esperando su factura

- Estado: **decidida el 2026-12-27 por el Dueño delegado** (el Dueño pidió «Decidí vos todas las propuestas»). Programada el 2026-12-27 (Tanda 8.6 de la auditoría).
- Decisión: Opción **A**.
- Detectada en: auditoría del 2026-12-26, F-007 (Tanda 3)
- Sección del documento maestro: ninguna (es solo un texto de pantalla)
- Lámina del lienzo «POS desde cero» que cambia: I-Facturas, estado «Todo en orden y ventas sin factura»
- No toca precios ni plata

## Motivo

En Gestión › Facturas, cuando no hay comprobantes trabados, el panel de arriba dice «Todas las facturas salieron.». Pero abajo puede haber ventas que todavía esperan su factura: por ejemplo, una de $5.000 cobrada con una cuenta de un negocio sin punto de venta. El título dice que está todo bien y el renglón de abajo dice que no.

No es un descuido del programa: es lo que dibuja la lámina aprobada. Por eso va como propuesta.

## Antes (hoy, como la lámina)

```
┌ Comprobantes sin terminar ───────────────────────────────┐
│              ✓  Todas las facturas salieron.             │
│                 Última revisión: hoy 20:05.              │
└──────────────────────────────────────────────────────────┘
┌ Ventas sin factura · 2 ──────────────────────────────────┐
│ 1.277 · hoy 15:12   $8.400   ! El negocio no tiene punto │
│                                de venta cargado          │
│ 1.240 · 21/12       $22.150  Se descartó el 21/12        │
└──────────────────────────────────────────────────────────┘
```

## Opción A — El título cuenta lo que espera (recomendada)

Si abajo hay ventas que todavía esperan su factura (falta el punto de venta, falta elegir el cobro, faltan los datos del cliente, falló o está en espera), el panel de arriba cambia el título y el ícono:

```
┌ Comprobantes sin terminar ───────────────────────────────┐
│        !  Hay 1 venta que todavía espera su factura.     │
│           Está abajo, en «Ventas sin factura».           │
│           Última revisión: hoy 20:05.                    │
└──────────────────────────────────────────────────────────┘
```

- Las **descartadas** no cuentan: el Dueño ya decidió no hacerlas. Si abajo hay solo descartadas, sigue diciendo «Todas las facturas salieron.».
- Con más de una: «Hay 3 ventas que todavía esperan su factura.».
- Nada más cambia: ni la lista de abajo, ni las pestañas, ni los botones.

## Opción B — Dejarlo como está

El título habla solo de los comprobantes ya creados (los de la pestaña «Pendientes») y la lista de abajo avisa por su cuenta.

## Impacto

- Pantalla: `frontend/src/views/FacturacionPendiente.svelte` (un texto y un ícono) y una función pura con su prueba.
- Pruebas: `frontend/e2e/gestion-diseno-d.spec.ts` suma el caso; el caso «vacía» sigue igual.
- Lienzo: una variante nueva del estado «Todo en orden y ventas sin factura».
- Backend, documento maestro y ADR: sin cambios.
