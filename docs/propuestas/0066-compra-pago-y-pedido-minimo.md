# Propuesta 0066 — La compra dice cómo se paga, pedido mínimo del proveedor y «Aplicar precios»

- Estado: propuesta (pedido del Dueño, 2026-12-20; ya programada, falta aplicar el texto al documento maestro)
- Detectada en: revisión de la sección Compras (2026-12-20)
- Sección del documento maestro: RF-65, RF-43, RF-66, RF-72 y 7.2 (`COMPRA`, `PAGO_PENDIENTE_PROVEEDOR`, `PROVEEDOR`)

## Motivo

Al revisar Compras con el Dueño aparecieron cuatro cosas que la pantalla mostraba y que no hacían nada, o que se hacían dos veces:

1. Cargar una compra no decía nada de su pago. Si quedaba a pagar, había que ir a la Agenda y anotarlo de nuevo a mano. La columna «Pago» de la lista siempre mostraba «—».
2. «Aplicar N precios» (después de guardar una compra con costos que subieron) avisaba «Todavía no está disponible».
3. En la ficha del proveedor, «Lo que le comprás» y «Pedido mínimo» tampoco funcionaban.
4. En Reposición faltaba la columna «Quedan».

El Dueño pidió hacerlas todas («hacé todas», 2026-12-20). Los puntos 2 a 4 ya estaban dibujados en el lienzo y anotados en `docs/tareas/BACKEND-PENDIENTE.md`. El punto 1 agrega un dato nuevo a la compra, y por eso va esta propuesta.

## Texto actual

> **RF-65** Carga manual de compras: proveedor, ítems, cantidades y costo unitario; actualiza costo e historial.

> **RF-43** Agenda de proveedores y pagos pendientes.

## Texto propuesto

> **RF-65** Carga manual de compras: proveedor, ítems, cantidades y costo unitario; actualiza costo e historial. **Al cargarla se indica cómo se paga: «Ya la pagué» (por defecto) o «Queda a pagar», con la fecha en que vence. Con «Queda a pagar» se anota, en la misma operación, un pago pendiente en la agenda (RF-43) por el total de la compra. La lista de compras muestra el estado: «Pagada», «Se debe · vence dd/mm» o «Vencida el dd/mm».**

> **RF-43** Agenda de proveedores y pagos pendientes. **Un pago puede nacer de una compra (RF-65): queda ligado a ella, uno por compra, y al marcarlo «Pagado» la compra pasa a «Pagada».**

> **RF-66** (se agrega) **El proveedor puede tener un pedido mínimo en pesos (opcional). Su ficha muestra lo que se le compra: cada cuántos días, la última compra, el último costo y cuánto queda.**

> **RF-72** (se agrega) **Los precios sugeridos tras una compra se pueden aplicar todos juntos («Aplicar N precios»), por el mismo camino que cualquier cambio de precio (historial, etiquetas y grupos de precio, RF-93).**

En 7.2:

> `COMPRA.pago_estado`: vacío (compras anteriores), `PAGADA` o `PENDIENTE`. Se fija al crear la compra y no cambia.
> `PAGO_PENDIENTE_PROVEEDOR.compra_id`: la compra que lo originó (opcional, única).
> `PROVEEDOR.pedido_minimo_centavos`: opcional.

## Impacto

- Requisitos / CP: RF-65, RF-43, RF-66, RF-72. No cambia ninguna regla de dinero: el pago pendiente es por el total de la compra, en centavos. No toca la caja: «Ya la pagué» no registra ningún egreso (eso sigue siendo `Y`, pago a proveedor).
- Tareas del plan: ninguna abierta; se hizo fuera de plan, por pedido directo del Dueño.
- Código ya hecho: migración `0062_compra_pago_pedido_minimo.sql`; `POST /api/compras` y la confirmación de boleta aceptan `pago`; `GET /api/compras` lo devuelve; `POST /api/compras/{id}/aplicar-precios`; `GET /api/proveedores/{id}/productos`; `PUT /api/proveedores/{id}/pedido-minimo`; la reposición devuelve `stock_milesimas` y `stock_aviso_milesimas`. En pantalla: «Pago» al pie de Cargar compra y de la revisión de la boleta.

## Alternativas

- Anotar siempre el pago en la agenda al cargar una compra: descartada, porque la mayoría de las compras del local se pagan en el momento y llenaría la agenda de pagos ya hechos.
- Preguntar siempre, sin valor por defecto: descartada por ahora, suma un toque en cada compra. Si el Dueño prefiere que sea obligatorio elegir, es un cambio chico.
- Que «Ya la pagué» registre también el egreso de caja: descartada; mezcla la compra con la caja y duplicaría el pago a proveedor (`Y`).
