# Propuesta 0116 — «Facturar» un cobro recibido pide PIN y avisa siempre que pueda estar anotado

- Estado: aprobada por el Dueño (2026-12-24); pendiente de aplicar al maestro
- Detectada en: T-NUE-101
- Sección del documento maestro: RF-81, RN-21, RN-23.3
- Decisión técnica: ADR 0111

## Motivo
Facturar a mano no pedía PIN, lo podía hacer el Cajero y solo avisaba por transferencias de monto exacto.

## Cambio en RF-81
**Texto actual:** «Desde la pantalla se puede facturar a mano, marcar "No es venta" o hacer una Nota de Crédito (RF-38).»

**Texto nuevo:** «Desde la pantalla se puede facturar a mano (solo el Dueño, con PIN), marcar "No es venta" o hacer una Nota de Crédito (RF-38).»

## Cambio en RN-21 (tabla)
**Texto actual:** «| Marcar un cobro "No es venta" o facturarlo a mano | No | Sí |»

**Texto nuevo:**
«| Marcar un cobro "No es venta" | No | Sí |
| Facturar a mano un cobro recibido (`COBRO_FACTURADO_MANUAL`; solo el Dueño) | Sí | Sí |»

## Cambio en RN-23.3
**Texto actual:** «"Facturar" a mano un cobro que puede ser un pago ya anotado pide una confirmación.»

**Texto nuevo:** «"Facturar" a mano un cobro pide el PIN del Dueño. Si en los 7 días anteriores al cobro, o después, hay un pago de una venta o de un cobro de cuenta anotado a mano (transferencia, QR o tarjeta, de cualquier cuenta) que no quedó unido a ningún cobro, por el mismo monto, o por un monto cercano el mismo día, además muestra cuáles son y pide una confirmación. Cercano es una diferencia de hasta el 10 % del cobro o $ 500, lo que sea mayor (configurable).»

## Impacto
- Requisitos / CP: RF-81, RN-21, RN-23.
- Código: hecho (backend); falta la pantalla.

## Alternativas
- Avisar solo por monto igual: deja pasar un cobro anotado con otro importe.
