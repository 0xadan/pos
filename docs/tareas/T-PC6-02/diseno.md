# Diseño — T-PC6-02 Reposición y pedidos al proveedor

Bocetos en `../pos-rediseno/bocetos/T-PC6-02/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-02/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-02 PANTALLAS="…"`. **Para aprobar** (nada aprobado todavía).

| Artboard | Estado |
| :--- | :--- |
| `ComprasReposicion` | Entrada: secundario «Reposición» en la cabecera de Compras |
| `Reposicion` · `ReposicionFiltro` | Lista sugerida por proveedor y «Sin proveedor» · filtrada por un proveedor |
| `ReposicionVacia` · `ReposicionErrorDias` · `ReposicionNoCarga` · `ReposicionProveedorBaja` | Sin ventas · 400 de días · 500 al cargar · 409 `padre_inactivo` al armar |
| `PedidoBorrador` · `PedidoBorradorCostos` | Borrador de Distribuidora Sur, yerba 24 → 36 · con «Incluir último costo» |
| `PedidoProveedorBaja` · `PedidoProductoBaja` | 409 `padre_inactivo` al guardar o enviar |
| `PedidoEnviar` · `PedidoEnviarCostos` · `PedidoEnviarCopiado` | Vista previa del texto y enviar · con costos · «✓ Copiado» |
| `PedidoEnviarSinTelefono` | Proveedor sin teléfono |
| `PedidoDescartar` | Confirmación de descartar |
| `PedidoEnviado` · `PedidoEnviadoSinTelefono` | Enviado: solo lectura, sin costos |
| `PedidoYaEnviado` · `PedidoNoEditable` | 409 `pedido_ya_enviado` · 409 `pedido_no_editable` (se recarga el pedido) |
| `Pedidos` · `PedidosVacia` | Historial · vacío |

Base: `Compras` y `CompraNueva` (lienzo), `ComprasLeerBoleta` (T-PC5-09), `Resumen` y `ResumenCopiado` (texto + WhatsApp), `Deudores*` («Sin teléfono», vacío, error), `OfertaTerminar` (confirmación). Guía: 2.1, 2.3, 3.1, 3.2, 3.4, 3.5, 3.8, 3.9, 3.10, §7 «Desplegable» y «Subpágina», §9 «Lista con grupos».

## Decisiones
1. Va dentro de Compras (secundario «Reposición», subpágina «Compras › Reposición»): el lienzo ya pone «Proveedores» ahí y el pedido termina en una compra. El `h1` es «Reposición»; la agenda de proveedores es de T-PC6-03.
2. Lista: una tabla con una fila de grupo por proveedor (`bg-suave`, nombre 18/700, cantidad, insignia «Borrador» o «Sin teléfono», botón chico). «Armar pedido» crea el borrador con todo lo sugerido del grupo y lo abre; con borrador abierto dice «Editar pedido». «Sin proveedor» no tiene botón. No se muestra `tickets`.
3. Días: chips 7 · 15 · 30 y «Otro», que abre un campo; el error va al lado del campo para que la tabla no salte.
4. Borrador: filas de 72 con «−» y «+» de 48 y cantidad 22/800; «+» y «−» mueven de a un pack (24 → 36 en un toque). Se guarda solo en cada cambio («✓ Guardado»); no hay botón Guardar. El buscador suma productos que la lista no sugirió.
5. «Enviar pedido» abre el modal con la vista previa; ahí está «Enviar por WhatsApp» (maestro), que envía, abre `url_whatsapp` y muestra el pedido enviado.
6. Sin teléfono: «Sin teléfono» deshabilitado (maestro), «Copiar texto» y «Marcar como enviado» (llama a `enviar`, que devuelve `url_whatsapp: null`).
7. Enviado: tabla sin costos + tarjeta «Texto enviado»; «Abrir WhatsApp» reabre el enlace, no reenvía. Los 409 de pedido enviado recargan esta pantalla con el aviso en ámbar.
8. Historial: chips «Todos · Borradores · Enviados»; `RECIBIDO` y `ANULADO` quedan para T-PC6-03.
9. Combinaciones nuevas: fila de grupo dentro de una tabla; cantidad con «−» y «+».

## Preguntas
1. Sin teléfono, ¿quién marca el pedido como enviado? Sugerencia: el botón «Marcar como enviado» (texto mío). Alternativa: que «Copiar texto» ya lo deje enviado.
2. ¿Guardado solo en el borrador (decisión 4)? Sugerencia: sí.
3. ¿«+» y «−» de a un pack? Sugerencia: sí; el número exacto se escribe.
4. ¿Puede haber dos borradores del mismo proveedor? El contrato no lo impide. Sugerencia: la pantalla ofrece «Editar pedido» y no crea otro.
5. «El producto está dado de baja.» no dice cuál. Sugerencia: dejarlo; al recargar, la fila ya no viene sugerida.
6. Textos míos, ¿van?: «Sin ventas en estos 7 días.», «Todavía no hay pedidos.», «Después de enviarlo no se puede editar.», «¿Descartar el pedido?» / «No se puede deshacer.», «Ventas de los últimos».
7. Productos «Sin proveedor»: ¿hace falta un acceso para asignarles proveedor? Sugerencia: no; se asigna al cargar la compra.
