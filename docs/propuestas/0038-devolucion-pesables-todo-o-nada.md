# Propuesta 0038 — Devolución de pesables: todo o nada

- Estado: propuesta
- Detectada en: T-DIS-04 (F4, decisión 9 del Dueño del 2026-12-14: «devolución de pesables todo o nada»)
- Sección del documento maestro: RF-33 (y CP-41, sin cambio)

## Motivo
RF-33 dice que las devoluciones son «ítem o venta, total o parcial». La pantalla nueva de devolución (T-DIS-04) no permite devolver una parte de un pesable: la cantidad va de 0 a la cantidad vendida en un solo paso, sin cantidades intermedias en gramos. Es una decisión del Dueño que el maestro no recoge y que, leída literal, RF-33 contradice.

## Texto actual
> **RF-33** | Devoluciones y anulaciones (ítem o venta, total o parcial) con motivo obligatorio. …

## Texto propuesto
> **RF-33** | Devoluciones y anulaciones (ítem o venta, total o parcial) con motivo obligatorio. Un pesable se devuelve completo: no admite devolución parcial por peso. Las demás líneas admiten devolución parcial por unidades. …

## Impacto
- Requisitos / CP: RF-33; CP-41 (devolución parcial en efectivo, de un ítem no pesable) sigue valiendo.
- Tareas del plan: T-DIS-04 (ya implementado: `lib/devolucionCantidades.ts`, la − / + de pesables queda bloqueada en todo o nada).
- Código ya hecho: pantalla de devolución (`ModalDevolucion`) y su prueba de Vitest; el backend ya valida la devolución por línea con su cantidad vendida.
- Alternativas que se descartaron: permitir devolver una parte del peso (no lo pidió el Dueño y complica el precio por kilo y el redondeo de la línea).

## Alternativas
- Dejar RF-33 como está y documentar el «todo o nada» solo en la pantalla. Se descarta: el maestro quedaría contradicho.
