# Propuesta 0175 — Una transferencia no paga dos ventas (RN-03, RN-21, RN-23)

- Estado: aprobada por Claude por delegación del Dueño (2026-12-30, `docs/tareas/DELEGADO-20261230.md`); aplicada al maestro (v3.51)
- Detectada en: T-AND1-02 (P4) y T-NUE-154
- Sección del documento maestro: RN-03, RN-21, RN-23, sección de casos de prueba

## Motivo

Una transferencia cargada a mano no guarda el ID de Mercado Pago. El `UNIQUE` de RN-12 no la protege: con una sola
transferencia se podían cobrar dos ventas del mismo monto y cuenta, y salían dos facturas. Se comprobó con tres pruebas.

## Texto actual

> RN-03, «Transferencia»: «Los pagos ya asociados a otra venta se descartan (RN-12)». No dice qué pasa con uno cargado a mano.
>
> RN-21: sin fila para esta decisión.
>
> RN-23.3: «Marcarlo «No es venta» en ese caso pide el PIN del Dueño.»

## Texto propuesto

> RN-03, al final de «Transferencia»:
>
> **Una transferencia no paga dos ventas:** al confirmar una transferencia, si en la misma cuenta hay otro cobro por transferencia del mismo monto exacto, cargado a mano y sin unir a un pago de Mercado Pago, de una venta o de un cobro de cuenta corriente sin anular, anotado desde `transferencia_ventana.ticket_max_horas` (12) antes de esa transferencia, la caja no cobra y pregunta si es la misma. Al cargar a mano una transferencia pregunta igual, contando también los cobros confirmados con Mercado Pago y las partes ya cobradas de una venta sin cerrar. Elige quien está operando: «Es la misma: volver» no cobra nada y «Es otra: cobrar» sigue. Si mientras tanto apareció otro cobro igual, pregunta de nuevo. Vale en la PC y en el celular. Cobrar una deuda (`Alt+W`) todavía no pregunta.
>
> RN-21, dos filas:
>
> | Cobrar con otra transferencia igual ya cobrada, diciendo que es otra (`COBRO_OTRA_TRANSFERENCIA`; detalle: venta y cobros que se mostraron) (RN-03) | No (cargarla a mano sigue su fila) | Sí |
>
> | Usar en una venta una transferencia que puede ser de otro pago que espera elección (RN-23) (`COBRO_OTRA_TRANSFERENCIA`, con `esperaba_elegir`) | Sí | Sí |
>
> RN-23.3, a continuación de «…pide el PIN del Dueño.»:
>
> Usarlo para cobrar otra venta con la transferencia en espera, también.
>
> Casos de prueba:
>
> | **CP-129** | Una transferencia no paga dos ventas (RN-03) | Dos ventas del mismo monto y cuenta, y una sola transferencia | La segunda pregunta si es la misma y no queda pagada hasta que alguien elige. «Es la misma» no cobra; «Es otra» cobra y queda en la auditoría. | Negativo |
> | **CP-130** | La transferencia que espera al Dueño (RN-23) | Cobro ya facturado, una venta a mano que espera elección, y un Cajero que lo confirma en otra venta | Pide el PIN del Dueño. Sin el PIN no se cobra ni sale otra factura. | Negativo |

## Impacto

- Sin migración, estados ni dependencias nuevas. Dos rutas suman `transferencias_vistas` y un error `transferencia_repetida`.
- Decisión técnica: ADR 0146.
- **Queda afuera:** cobrar una deuda con una transferencia que ya pagó una venta no pregunta. Se vio leyendo el código, sin
  probarlo. Es la tarea T-NUE-155.

## Alternativas

- Pedir siempre el PIN del Dueño para decir que es otra: frena la caja cada vez que dos clientes pagan lo mismo. Se pide solo
  cuando la elección ya era del Dueño (RN-23).
- Bloquear sin dejar elegir: dos clientes pueden transferir lo mismo.
