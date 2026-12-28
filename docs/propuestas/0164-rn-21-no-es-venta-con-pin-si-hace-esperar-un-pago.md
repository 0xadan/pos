# Propuesta 0164 — RN-21: «No es venta» sobre un candidato de un pago que espera elección pide el PIN del Dueño

- Estado: aprobada por el Dueño (2026-12-27) y aplicada al documento maestro (v3.42), con la frase de RN-23.3
- Detectada en: auditoría del 2026-12-26, N-37 (revisión de pagos); tarea de cierre T-NUE-153. La conducta la decidió el Dueño el 2026-12-27 (ADR 0084, enmienda del mismo día)
- Sección del documento maestro: 6, RN-21 (tabla de acciones), fila «Marcar un cobro "No es venta"»

## Motivo

La propuesta 0158 agregó a RN-21 la fila de «Elegir a qué cobro corresponde un pago» (solo el Dueño, con PIN). Pero dejó sin cambio la fila de «No es venta», que sigue diciendo sin PIN.

Ese cobro, si es candidato de un pago anotado a mano que espera elección, decide lo mismo que elegir: si ese pago se factura. Sin PIN, un Cajero podía marcar «No es venta» y soltar al pago que esperaba, sin que el Dueño eligiera. El código ya pide el PIN en ese caso (`MarcarNoEsVenta` con `haceEsperar`); el maestro no lo dice.

## Texto actual (RN-21, tabla)

> | Marcar un cobro "No es venta" | No | Sí |

## Texto propuesto (RN-21, tabla): reemplaza la fila anterior

```
| Marcar un cobro recibido «No es venta» (`COBRO_NO_ES_VENTA`). Si el cobro es candidato de un pago anotado a mano que espera elección, solo el Dueño, con su PIN | Solo si el cobro es candidato de un pago que espera elección | Sí |
```

## Texto propuesto (RN-23.3, una frase; opcional, para que la regla quede en un solo lugar)

> … Un cobro que es candidato de un pago que espera elección no se une solo a otro pago, de ninguna cuenta: el pago nuevo queda esperando. Marcarlo «No es venta» en ese caso pide el PIN del Dueño.

## Impacto

- Requisitos / CP: RN-21 y RN-23.3. Ningún CP cambia. RF-81 nombra «marcar No es venta» sin decir el PIN; no hace falta tocarlo, la fila de RN-21 es la que manda (revisar al aplicar).
- Tareas del plan: ninguna.
- Código ya hecho: sí. `pagos/servicio/facturacion_cobros.go` (`MarcarNoEsVenta`, acción `COBRO_NO_ES_VENTA`) con pruebas; el aviso de N-42 en `pagos/adaptadores/sqlite/cobros_recibidos.go` (`sinLosQueOtroEspera`), con prueba `TestCobroCandidatoDeOtraCuentaNoSeUneSolo_N42`; la pantalla en `frontend/src/components/cobros/NoEsVentaConPin.svelte`.
- La auditoría registra `autorizado_por` cuando hay PIN del Dueño.

## Alternativas

- Dejar la fila como está y aclarar solo en el ADR 0084. Se descarta: el maestro es la fuente de los permisos de RN-21 y ahí queda la contradicción.
- Pedir el PIN siempre que se marque «No es venta». Se descarta: frenaría el uso diario de un cobro que no hace esperar a nadie, sin ningún motivo de plata.
