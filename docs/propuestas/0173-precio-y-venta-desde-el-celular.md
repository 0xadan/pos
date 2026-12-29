# Propuesta 0173 — Cambiar precios y cancelar ventas del celular

- Estado: aprobada por el Dueño (2026-12-29); aplicada al maestro (v3.49)
- Detectada en: plan de T-AND1-02 (`docs/tareas/T-AND1-02/02-plan.md`)
- Sección del documento maestro: RF-23, RN-21, 7.2 (`SOLICITUD_CELULAR`)

## Motivo

RF-23 permite cambiar precios desde el celular, pero no dice qué pasa cuando lo hace un cajero, que no ve el costo. Además, una venta a medio hacer en un celular traba el Cierre Z y la PC no la puede cancelar. Y si se corta la conexión, un cambio de precio o un alta se podrían repetir.

## Texto actual

> RF-23: «el cambio de precio pide conexión con el local y avisa si el precio cambió mientras tanto.»

RN-21 y 7.2 no nombran estos casos.

## Texto propuesto

> RF-23, después de esa oración: «El cajero también puede cambiar el precio desde el celular, sin ver el costo: si queda por debajo, no se guarda y se le dice que lo consulte con el Dueño. El precio de un grupo lo cambia solo el Dueño (RF-93).»

> RN-21, tabla:
>
> | Precio rechazado por quedar debajo del costo, desde un celular (`PRECIO_BAJO_RECHAZADO`) | No | Sí |
> | Cancelar desde la PC la venta abierta en un celular (con motivo; si había un cobro en curso, primero se consulta a Mercado Pago) | No | Sí |

> 7.2: tabla `SOLICITUD_CELULAR`, solo de agregado, con `clave_solicitud` única.

## Impacto

- Requisitos / CP: sin números nuevos. Pruebas en `docs/tareas/T-AND1-02/02b-pruebas.md`.
- Tareas del plan: T-AND1-02.
- Código ya hecho: migración 0134. En la PC el cajero sigue sin cambiar precios.

## Alternativas

- Guardar el precio bajo y avisar al Dueño: se vendería a pérdida hasta que alguien lo mire.
- Que la venta se termine solo en el celular: si se perdió, no se puede cerrar el día.

## Para tener en cuenta

Probando precios, un cajero puede acercarse al costo. Cada intento rechazado queda en auditoría.
