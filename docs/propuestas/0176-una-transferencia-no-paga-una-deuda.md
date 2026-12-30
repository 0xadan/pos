# Propuesta 0176 — Una transferencia no paga una venta y una deuda (RN-03, RN-21, RN-23)

- Estado: aprobada por Claude por delegación del Dueño (2026-12-30, `docs/tareas/DELEGADO-20261230.md`); aplicada al maestro (v3.52)
- Detectada en: T-NUE-154; hecha en T-NUE-155
- Sección del documento maestro: RN-03, RN-21, RN-23, sección de casos de prueba

## Motivo

La propuesta 0175 dejó afuera el cobro de una deuda. Se comprobó con una prueba: una venta de $3.000 cargada a mano y una deuda de
$3.000 en la misma cuenta quedaban pagadas las dos con una sola transferencia, sin ningún aviso.

## Texto actual

> RN-03: «Vale en la PC y en el celular. Cobrar una deuda (`Alt+W`) todavía no pregunta.»
>
> RN-21: «(`COBRO_OTRA_TRANSFERENCIA`; detalle: venta y cobros que se mostraron)» y «Usar en una venta una transferencia que puede ser de otro pago que espera elección»
>
> RN-23.3: «Usarlo para cobrar otra venta con la transferencia en espera, también.»

## Texto propuesto

> RN-03: «Vale en la PC y en el celular, y también al cobrar una deuda (`Alt+W`), a mano o esperando la transferencia.»
>
> RN-21: «(`COBRO_OTRA_TRANSFERENCIA`; detalle: venta o pago de la deuda, y cobros que se mostraron)» y «Usar en una venta o en el cobro de una deuda una transferencia que puede ser de otro pago que espera elección»
>
> RN-23.3: «Usarlo para cobrar otra venta o una deuda con la transferencia en espera, también.»
>
> Casos de prueba:
>
> | **CP-131** | Una transferencia no paga una venta y una deuda (RN-03, RF-21) | Una venta y una deuda del mismo monto y cuenta, y una sola transferencia | Al cobrar la deuda pregunta si es la misma, a mano o en la espera. «Es la misma» no anota nada; «Es otra» cobra y queda en la auditoría. | Negativo |
>
> | **CP-132** | La que espera al Dueño, usada en una deuda (RN-23) | Una transferencia candidata de un pago que espera elección, y un cobro de deuda que la espera | Pide el PIN del Dueño. Sin el PIN no se cobra la deuda. | Negativo |

## Impacto

- Sin migración, estados ni dependencias nuevas. Dos rutas de clientes suman `transferencias_vistas` y el error `transferencia_repetida`;
  la de confirmar la espera suma `pin`.
- Decisión técnica: ADR 0146, ampliado.

## Alternativas

- Dejarlo como estaba y revisar después en Cobros recibidos: el cliente ya se fue y la deuda figura pagada.
