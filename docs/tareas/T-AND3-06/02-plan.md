# Plan — T-AND3-06

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `migrations/0145_recepcion_pedido.sql` | `pedido_recepcion`, `pedido_recepcion_item`, `pedido_recepcion_foto`; solo agregado |
| `catalogo/dominio/recepcion.go` | Tipos, errores, validación y qué falta recibir |
| `catalogo/servicio/recepcion.go` | Listar enviados, ver, guardar, fotos |
| `catalogo/adaptadores/sqlite/recepcion.go`, `http/recepcion.go` | Consultas y rutas |
| `shared/permisos` | Las rutas, solo del Dueño |

| Ruta | Qué hace |
| :--- | :--- |
| `GET /api/celular/pedidos/enviados` | Los que se pueden recibir |
| `GET /api/celular/pedidos/{id}/recepcion` | Renglones que faltan, con lo ya anotado |
| `POST /api/celular/pedidos/{id}/recepcion` | Guarda; `clave_solicitud`, 201 o 200 si se repite |
| `POST /api/celular/pedidos/{id}/recepcion/fotos` | Foto del remito, cruda |
| `GET /api/pedidos/{id}/recepcion`, `…/recepcion/fotos/{foto}` | Para la PC |

## Tanda 2 · Celular
`celular/lib/recepcion.ts`, `vistas/RecibirPedido.svelte` (`#/pedidos/<id>/recibir`), `componentes/HojaRecibir.svelte`, «Enviados» en `ListaPedidos` y `Pedidos`.

## Tanda 3 · PC
`lib/recepcion.ts`; `compraDesdeRecepcion`; `llegoPedido`; `PedidoEnviado` (columna «Llegó», aviso, fotos del remito); estado en `PedidosLista`.

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Pedido de 2 packs, llegó 1: queda 1 y falta 1; repetir la clave no duplica; otra con esa clave se rechaza | CP-117, RF-98 | Go, servicio |
| Corregir; segunda entrega; compra en el medio; encargada, borrador y cerrado se rechazan | RF-98 | Go, servicio |
| No cambia stock, costos ni el estado del pedido | RF-98 | Go, servicio |
| Solo agregado | RF-98 | Go, migración |
| Dueño sí; Cajero y Encargado no; la PC ve lo recibido | RF-98 | Go, HTTP completo |
| Cantidades, textos y «Llegó todo» | RF-98 | Vitest |
| «Llegó» carga lo recibido | CP-117 | Vitest |
| Tildar, corregir, foto, terminar y abrir la compra en la PC | CP-117 | Playwright |

## Fuera de alcance
Cargar la compra desde el celular, recibir sin conexión, sumar productos no pedidos y leer el remito con IA.

## Revisores
alcance, datos (con seguridad y pruebas) y caja.
