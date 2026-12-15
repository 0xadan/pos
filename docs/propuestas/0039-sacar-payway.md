# Propuesta 0039 — Sacar Payway del alcance

- Estado: aprobada y aplicada (2026-12-15, Dueño; maestro v3.11)
- Detectada en: auditoría general del 2026-12-15
- Sección del documento maestro: 1 (resumen y OBJ-02), RF-53, RNF-08, RN-12, RN-26 (comisión estimada), 7.1, 7.2, 7.4, 9 y pendiente 5

## Motivo
Payway dependía de credenciales que no hay. Las tarjetas ya se cobran con Mercado Pago Point o en modo Manual, que sirve para cualquier terminal, incluida una de Payway.

## Texto actual (RF-53)
> Puerto `TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`) con adaptadores: **Manual** (PC-1), **MP Point** por API de Orders (PC-2) y **Payway** (PC-6, sujeto a credenciales). | Must | PC-1/PC-2/PC-6

## Texto propuesto (RF-53)
> Puerto `TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`) con adaptadores: **Manual** (PC-1; sirve para cualquier terminal) y **MP Point** por API de Orders (PC-2). | Must | PC-1/PC-2

## Otros cambios
- Resumen, OBJ-02, RF-06, RNF-08, RN-12, comisión estimada, diagrama 7.1, título del intento de cobro en 7.4 y árbol de carpetas: quitar «Payway».
- Integraciones externas: quitar la línea «Payway».
- Modelo 7.2: quitar `PAYWAY` de los dos comentarios de tipo y medio.
- Sección 9, PC-6: quitar «53 (Payway)».
- Pendiente 5: «Resuelto (2026-12-15): Payway queda fuera del alcance».
- El historial de decisiones (27/11/2026) no se toca; se agrega una fila con esta decisión.

## Impacto
- CP-22 sigue igual: lo cubre Mercado Pago Point.
- Plan: T-PC6-07 sale de PC-6.
- Código: no hay adaptador ni migración que tocar.

## Alternativas
- Dejarlo «sujeto a credenciales». Se descartó: mantiene PC-6 abierta por algo que no se va a hacer.
