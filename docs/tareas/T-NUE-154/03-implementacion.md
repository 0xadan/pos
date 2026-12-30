# Implementación — T-NUE-154

- Backend: `pagos` busca los cobros parecidos y dice si un pago externo espera elección; `pos` pregunta, pide el PIN si
  corresponde y audita. El control principal está en `pos/servicio/transferencia_repetida.go`.
- PC: ventana sobre el cobro o la espera; `cobroCaja` pregunta primero y pide el PIN después.
- Celular: `DialogoRepetida.svelte` y la hoja del PIN que ya existía.

## Cambios respecto del plan
- `…/cobro-transferencia/confirmar` suma `pin`, por el bloqueante de la revisión fiscal.
- Dos pruebas viejas cobraban dos transferencias iguales. `cobro_transferencia_test.go` ahora declara «es otra», y la segunda
  venta de `factura_de_nuevo_pago_test.go` usa otro importe. Lo que comprobaban no cambió.
