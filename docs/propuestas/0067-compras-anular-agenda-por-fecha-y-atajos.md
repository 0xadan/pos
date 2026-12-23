# Propuesta 0067 — Anular o corregir una compra, agenda por fecha y pasos que se conectan en Compras

- Estado: propuesta (pedido del Dueño, 2026-12-22; ya programada, falta aplicar el texto al documento maestro)
- Detectada en: revisión de Compras y sus pestañas (2026-12-22)
- Sección del documento maestro: RF-43, RF-65, RF-66, RF-17, RN-21 y 7.2 (`COMPRA_ANULACION`)

## Motivo

Una compra mal cargada no se podía arreglar. La agenda mostraba un bloque por proveedor, tuviera o no pagos, y no se veía qué vencía primero. Varios pasos obligaban a cargar dos veces lo mismo: el pedido que llega, el pago de un proveedor desde la caja y el precio de una lista. El Dueño pidió hacer todas las mejoras («hace todas», 2026-12-22).

## Texto actual

> **RF-65** Carga manual de compras: proveedor, ítems, cantidades y costo unitario; actualiza costo e historial.

> **RF-43** Agenda de proveedores y pagos pendientes.

## Texto propuesto

> **RF-65** (se agrega) **Una compra mal cargada se puede anular o corregir; solo el Dueño, sin PIN, y queda auditado (`COMPRA_ANULADA`, RN-21). La compra anulada se sigue viendo, pero no suma. El costo vuelve al que tendría sin ella (la última compra sin anular o el último cambio a mano), se descuenta el stock que había sumado y se anula su pago pendiente. No cambian los precios de venta ni un pago ya hecho. «Corregir» la anula y abre otra con los mismos datos.**

> **RF-43** (se agrega) **La agenda se ordena por vencimiento: vencidos, hoy, próximos 7 días y más adelante, con el total de cada grupo. Al registrar un pago a proveedor (`Y`) el Dueño puede elegir a qué pago pendiente corresponde; si el importe es el mismo, queda «Pagado».**

> **RF-66** (se agrega) **La reposición muestra el total estimado por proveedor y avisa si no llega a su pedido mínimo; primero va lo que se está por terminar. Un producto sin proveedor se asigna ahí mismo. «Llegó», en un pedido enviado, abre la compra con lo pedido y el último costo; al guardarla sin faltantes, el pedido queda recibido.**

> **RF-17** (se agrega) **La comparación de listas filtra lo que está más barato que el costo actual, marca los precios de más de 30 días y suma el producto a un pedido.**

En 7.2:

> `COMPRA_ANULACION`: `compra_id` (única), `usuario_id`, `created_at`. De solo agregado.

## Impacto

- No cambia la caja ni las ventas: `Y` registra el egreso igual que antes; marcar el pago de la agenda es un paso posterior.
- Código ya hecho: migración `0065_compra_anulada.sql`; `POST /api/compras/{id}/anular`; `POST /api/reposicion/asignar-proveedor`; `anulada` en `GET /api/compras`.
- Pendiente: pruebas automáticas (el Dueño pidió no hacerlas en esta vuelta).
- Límite conocido: la foto de una boleta cuya compra se anuló sigue figurando como ya cargada; la corrección se hace a mano.

## Alternativas

- Editar la compra guardada: descartada; las tablas de registro son de solo agregado.
- Pedir PIN para anular: descartada por ahora; la sección ya es solo del Dueño y queda auditado.
