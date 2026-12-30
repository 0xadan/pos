# Propuesta 0177 — Autor y clave de solicitud de ofertas y pedidos armados en el celular (7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.53)
- Detectada en: T-AND1-04 (plan, decisión 1 y datos; ADR 0147)
- Sección del documento maestro: 7.2 Modelo de Datos (`erDiagram`), entidades `OFERTA` y `PEDIDO_PROVEEDOR`

## Motivo

La tarea agrega a `oferta` y a `pedido_proveedor` columnas que el maestro no lista:
- el autor de una oferta (`armada_por_usuario_id`), para que un Encargado vea y toque solo lo que armó (RN-30);
- una clave de solicitud y su huella, para que un alta repetida tras un corte no cree dos borradores (la misma idea que `SOLICITUD_CELULAR.clave_solicitud`, pero en la propia fila).

No se usa `SOLICITUD_CELULAR` porque exige `producto_id` y `tipo IN ('PRECIO','ALTA')` y es de solo agregado. El autor de un pedido ya está en `usuario_id`; no hace falta columna nueva para eso.

Las columnas son nullables y no cambian ninguna regla de RF ni de RN. Solo describen el modelo de datos, como lo que ya se hizo con `usuario.vista_simple`.

## Texto actual

En `OFERTA` (7.2), la última línea:
> `int grupo_precio_id "NULL salvo PRECIO o CANTIDAD de todo un grupo (RF-93)"`

En `PEDIDO_PROVEEDOR` (7.2), la última línea:
> `date llega "fecha en que llega: la indicada o el próximo día de visita"`

## Texto propuesto

En `OFERTA` (7.2), después de la línea de `grupo_precio_id`:
> `int armada_por_usuario_id FK "autor de la oferta; NULL en las anteriores a la migración 0137 (ADR 0147)"`
> `string clave_solicitud UK "NULL salvo ofertas armadas en el celular; evita repetir un alta tras un corte (ADR 0147)"`
> `string huella_solicitud "SHA-256 de los datos del alta; se compara con clave_solicitud (ADR 0147)"`

En `PEDIDO_PROVEEDOR` (7.2), después de la línea de `llega`:
> `string clave_solicitud UK "NULL salvo pedidos armados en el celular; evita repetir un alta tras un corte (ADR 0147)"`
> `string huella_solicitud "SHA-256 de los datos del alta; se compara con clave_solicitud (ADR 0147)"`

## Impacto
- Requisitos / CP: ninguno cambia. Respalda RN-30 y RF-99 (ver ADR 0147) y CP-124 a CP-128.
- Tareas del plan: T-AND1-04. Ninguna tarea nueva.
- Código ya hecho: migración `backend/migrations/0137_encargado_vista_simple.sql` (las cinco columnas y los dos índices únicos parciales), `ofertas/servicio/borrador_celular.go`, `catalogo/servicio/borrador_pedido_celular.go`.
- Versión del maestro: al aplicar, la versión pasa a 3.53 y el encabezado cita esta propuesta.

## Alternativas
- Dejar las columnas fuera de 7.2 y documentarlas solo en el ADR 0147: descartada, porque 7.2 es la fuente del modelo de datos y ya lista las demás columnas de registro.
- Usar `SOLICITUD_CELULAR` para la clave: descartada (ver Motivo y ADR 0147, opción D).
