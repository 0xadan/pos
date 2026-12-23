# Propuesta 0076 — Difundir ofertas, motivo de la venta cruzada y «Armar oferta con estos»

- Estado: propuesta (2026-12-23; el backend ya está programado en `backend/pend-ofertas`; el Dueño delegó la decisión)
- Detectada en: `docs/tareas/BACKEND-PENDIENTE.md` (lienzo 00f4 y 64be)
- Secciones del documento maestro: RF-57, RF-83, RF-84, RN-24 y 7.2
- Decisiones técnicas: ADR 0089

## Motivo

La pantalla dibuja funciones que el maestro no describe. «Proponer con IA» es además un uso nuevo de la IA, con datos que salen a Gemini, y tiene que quedar escrito en RN-24.

## Cambios

### RF-57

Texto actual:

```text
| **RF-57** | Publicar una Oferta en WhatsApp: generar imagen (plantillas 1080×1350) y texto; en la PC, copiar imagen y texto y abrir WhatsApp Web (PC-5); en el celular, *Compartir* (AND-3). | Should | PC-5/AND-3 | OBJ-06 |
```

Texto propuesto:

```text
| **RF-57** | Publicar una Oferta en WhatsApp: generar imagen (plantillas 1080×1350) y texto; en la PC, copiar imagen y texto y abrir WhatsApp Web (PC-5); en el celular, *Compartir* (AND-3). Una sola pieza puede reunir de 1 a 6 ofertas vigentes y hasta 6 fotos más del catálogo, con los mismos textos y precios que la de una sola. El Dueño puede guardar el diseño (plantilla, colores, formato, texto y fotos) con un nombre y darlo de baja. «Proponer con IA» propone solo el texto del mensaje (RN-24); el Dueño lo revisa y nada se publica solo. | Should | PC-5/AND-3 | OBJ-06 |
```

### RF-83

Texto actual:

```text
| **RF-83** | **Asistente IA con borradores.** Puede preparar etiquetas en la cola (`Alt+E`), ofertas en borrador, carteles o imágenes de una oferta, una compra "a revisar" desde la foto de una boleta y la lista de reposición. Nada se aplica sin la confirmación del Dueño en la pantalla correspondiente. | Should | PC-6 / AND-1 | OBJ-05 |
```

Texto propuesto:

```text
| **RF-83** | **Asistente IA con borradores.** Puede preparar etiquetas en la cola (`Alt+E`), ofertas en borrador, carteles o imágenes de una oferta, una compra "a revisar" desde la foto de una boleta y la lista de reposición. Nada se aplica sin la confirmación del Dueño en la pantalla correspondiente. «Armar oferta con estos» deja, sin consultar a la IA, una oferta en borrador con hasta 5 productos de la respuesta (una oferta de precio si es uno, un combo si son más), con la mitad del descuento seguro (un cuarto con costo estimado) redondeado según RF-40. | Should | PC-6 / AND-1 | OBJ-05 |
```

### RF-84

Texto actual:

```text
| **RF-84** | **Aviso de venta cruzada en caja.** Cuando el ticket tiene los disparadores de una oferta de venta cruzada vigente y todavía no tiene el complemento, la caja muestra una tarjeta no bloqueante («Llevando 100 g de cheddar: $300 menos») con un botón para agregar el complemento (si es pesable, abre el recuadro de pesable con la cantidad sugerida). Como máximo se muestra un aviso a la vez, no suena y no aparece con el modal de cobro abierto. Se registra si el aviso se mostró y si se aceptó. | Should | PC-5 | OBJ-04 |
```

Texto propuesto:

```text
| **RF-84** | **Aviso de venta cruzada en caja.** Cuando el ticket tiene los disparadores de una oferta de venta cruzada vigente y todavía no tiene el complemento, la caja muestra una tarjeta no bloqueante («Llevando 100 g de cheddar: $300 menos») con un botón para agregar el complemento (si es pesable, abre el recuadro de pesable con la cantidad sugerida). Como máximo se muestra un aviso a la vez, no suena y no aparece con el modal de cobro abierto. Se registra si el aviso se mostró y si se aceptó. La tarjeta dice además por qué sale («Oferta porque lleva 2 Coca-Cola 2,25 L»). | Should | PC-5 | OBJ-04 |
```

### RN-24 (se agrega un punto antes del último)

Texto actual:

```text
  - Sin internet o sin clave, avisa y la caja sigue igual.
```

Texto propuesto:

```text
  - «Proponer con IA» (RF-57) es una acción explícita del Dueño: manda solo títulos y nombres de productos, precios de venta, descuento y vigencia de las ofertas elegidas, nunca costos, márgenes ni datos de clientes; sin reintento. Exige las llaves del asistente, cuenta en el mismo tope diario de pedidos y queda registrado (`ASISTENTE_TEXTO_PEDIDO`) antes de llamar al proveedor. Un texto con un precio, un número o una promoción que no esté en lo enviado se descarta. Nunca se publica solo.
  - Sin internet o sin clave, avisa y la caja sigue igual.
```

### 7.2, nota de Registros

Texto actual:

```text
> **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `DEVOLUCION_NC`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, `COBRO_RECIBIDO`, `TRANSFERENCIA_A_ELEGIR`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `IMPUTACION_CC`, `HISTORIAL_PRECIO`, `MOVIMIENTO_STOCK`, `OUTBOX`, `LOG_AUDITORIA`, `NOTA_TURNO`, `OFERTA_AVISO`, `COMISION_COBRO`, `FOTO_QUITAR_FONDO_USO`, `ASISTENTE_CONVERSACION`, `ASISTENTE_MENSAJE`, `ASISTENTE_PASO`, `ASISTENTE_ADJUNTO`, `BACKUP`, `LECTURA_BOLETA`, `LECTURA_BOLETA_RESULTADO`, `LECTURA_BOLETA_REVISION`, `LECTURA_LISTA`, `LECTURA_LISTA_RESULTADO`, `LISTA_PROVEEDOR_CARGA`, `PAGO_PENDIENTE_PROVEEDOR` y los `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**. Un pedido en `BORRADOR` se puede editar o descartar.
```

Texto propuesto:

```text
> **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `DEVOLUCION_NC`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, `COBRO_RECIBIDO`, `TRANSFERENCIA_A_ELEGIR`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `IMPUTACION_CC`, `HISTORIAL_PRECIO`, `MOVIMIENTO_STOCK`, `OUTBOX`, `LOG_AUDITORIA`, `NOTA_TURNO`, `OFERTA_AVISO`, `COMISION_COBRO`, `FOTO_QUITAR_FONDO_USO`, `ASISTENTE_CONVERSACION`, `ASISTENTE_MENSAJE`, `ASISTENTE_PASO`, `ASISTENTE_ADJUNTO`, `ASISTENTE_TEXTO_PEDIDO`, `BACKUP`, `LECTURA_BOLETA`, `LECTURA_BOLETA_RESULTADO`, `LECTURA_BOLETA_REVISION`, `LECTURA_LISTA`, `LECTURA_LISTA_RESULTADO`, `LISTA_PROVEEDOR_CARGA`, `PAGO_PENDIENTE_PROVEEDOR` y los `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**. Un pedido en `BORRADOR` se puede editar o descartar.
```

### 7.2, notas de convenciones (se agrega una línea después)

Texto actual:

```text
> `BACKUP_SUBIDA` es la cola técnica de la subida a Drive, de solo agregado en su cierre: no se borra la fila. `DRIVE_CONEXION` es configuración de fila única; los tokens viven cifrados en `SECRETO`.
```

Texto propuesto:

```text
> `BACKUP_SUBIDA` es la cola técnica de la subida a Drive, de solo agregado en su cierre: no se borra la fila. `DRIVE_CONEXION` es configuración de fila única; los tokens viven cifrados en `SECRETO`.
> `DISENO_PUBLICACION` (diseños guardados de la pieza de WhatsApp, RF-57) es configuración: nombre único entre los activos, hasta 30, se da de baja y no se borra.
```

## Qué no cambia

- RN-21: ninguna de estas acciones pide PIN ni se audita. Guardar un diseño sigue el criterio de los modelos de cartel (ADR 0078): solo del Dueño.
- El maestro no lista las rutas de la API; quedan en ADR 0089 y en `BACKEND-PENDIENTE.md`.
- El diagrama 7.2 no dibuja las dos tablas nuevas: alcanza con las notas. Si se quiere dibujarlas, las columnas están en las migraciones `0069` y `0070`.
