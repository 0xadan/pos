# Propuesta 0158 — RN-21: elegir a qué cobro corresponde un pago es solo del Dueño

- Estado: **decidida el 2026-12-27 por el Dueño delegado** (el Dueño pidió «Decidí vos todas las propuestas»). Programada el 2026-12-27 (Tanda 8.6 de la auditoría).
- Decisión: **Aprobada**: el texto de RN-21 y de RN-23.3 se aplica al documento maestro tal como está escrito acá.
- Detectada en: auditoría del 2026-12-26, B-024 y F-018 (Tanda 5). Decidido por el Dueño el 2026-12-26
- Sección del documento maestro: 6, RN-21 (tabla de acciones) y RN-23.3 (una frase)
- Decisión técnica: enmienda del 2026-12-27 al ADR 0084
- Lámina del lienzo «POS desde cero»: la tarjeta «¿cuál es su cobro?» de Facturas pendientes suma el campo del PIN (Dueño sin verificar) y el renglón «Elegir cuál es lo hace el Dueño.» (Cajero)
- No mueve plata. Decide si un pago anotado a mano se factura

## Motivo

Cuando un pago anotado a mano puede ser un cobro que ya se facturó, Facturas pendientes pide elegir cuál es o «Ninguna de estas». Esa elección decide si sale otra factura. Hasta ahora la podía hacer un Cajero sin PIN. «Facturar» a mano un cobro, que es la misma clase de decisión, ya era solo del Dueño.

## Texto actual (RN-21, tabla)

No hay fila para esta acción.

## Texto propuesto (RN-21, tabla): fila nueva después de «Facturar a mano un cobro recibido»

```
| Elegir a qué cobro recibido corresponde un pago anotado a mano, o «Ninguna de estas» (`TRANSFERENCIA_ELEGIDA`; solo el Dueño) | Sí | Sí |
```

## Texto actual (RN-23.3, una frase)

> … la factura de la venta (o del cobro de cuenta) **espera** y Facturas pendientes pide elegir a cuál corresponde, o «Ninguna de estas».

## Texto propuesto (RN-23.3)

> … la factura de la venta (o del cobro de cuenta) **espera** y Facturas pendientes pide elegir a cuál corresponde, o «Ninguna de estas». **Elige solo el Dueño, con su PIN; un Cajero ve la tarjeta y no puede elegir.**

## Lo que queda abierto (N-37)

Un Cajero puede marcar «No es venta» en un cobro recibido, sin PIN. Si ese cobro era el que hacía esperar a un pago, el pago queda como «Ninguna de estas» y se factura. No sale ninguna factura doble y queda auditado, pero es una forma de decidir sin el Dueño. Opciones: (a) que «No es venta» pida el PIN del Dueño solo cuando el cobro hace esperar a un pago (recomendada); (b) dejarlo así. Hasta que se decida, el texto de arriba vale para la tarjeta «¿cuál es su cobro?».

## Impacto

- Backend: hecho (`pagos/servicio/transferencia_a_elegir.go`, `shared/permisos/rutas.go`), con pruebas.
- Pantalla: hecho (`frontend/src/components/pendientes/ElegirTransferencia.svelte`), con pruebas.
- Sin migraciones ni estados nuevos.
- Si el local opera siempre como Dueño verificado, no cambia nada de lo que se ve.
