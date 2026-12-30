# Plan — T-AND2-03

## Modelo (migración 0142)
- `usuario.puede_comprar` (0 por defecto; solo un Cajero).
- `faltante_anotado.nivel`: `ACABADO` (por defecto) o `POCO`; no cambia después.
- `pedido_proveedor_item.motivo`: `SE_ACABO`, `QUEDA_POCO`, `SE_VENDE` o NULL.
- `pedido_encargo`: uno por pedido. Quién compra, tope, efectivo, porcentaje (puntos básicos), quién lo mandó, clave y huella.
- `pedido_encargo_respuesta`: una fila por respuesta. Vale la última por hora anotada.
- `pedido_encargo_cierre`: una por pedido, con lo gastado que mostró el celular.
- `pedido_encargo_foto`: hojas de la boleta; el archivo va aparte.
Las cuatro tablas son de solo agregado.

## Contrato
| Ruta | Quién | Qué |
| :--- | :--- | :--- |
| `GET /api/pedidos/encargo/opciones` | Dueño (PC y celular) | `{compradores:[{id,nombre,rol}], ultimo:{comprador_id,tope_centavos,efectivo_centavos,consultar_desde_pb,incluye_costos}}` |
| `POST /api/pedidos/{id}/encargar` | Dueño (PC y celular) | `{comprador_id,tope_centavos,efectivo_centavos,consultar_desde_pb,incluye_costos,clave_solicitud}` |
| `GET /api/pedidos/{id}/encargo` | Dueño (PC y celular) | Encargo, renglones respondidos, rendición y fotos |
| `GET /api/pedidos/{id}/encargo/fotos/{foto}` | Dueño (PC) | La imagen |
| `GET /api/celular/copia/compras` | Quien compra | Sus pedidos sin terminar, con los renglones |
| `POST /api/celular/compras/{id}/fotos` | Quien compra | La foto cruda; la misma foto (sha256) no se guarda dos veces |
| `POST /api/celular/anotaciones` | Quien compra | Tipos nuevos `COMPRA_RESPUESTA` y `COMPRA_TERMINADA` |
| `POST /api/productos/{id}/faltante` | Cualquiera | Suma `{nivel}`; sin cuerpo, `ACABADO` |

Resultados: `LLEVADO`, `MENOS`, `NO_HABIA`, `CARO`, `REEMPLAZO`.
Total de un renglón: precio del bulto por cantidad, redondeado solo en `shared/dinero`; `testdata` compartido con el celular.

## Tandas
1. **Backend.** Dominio (`catalogo/dominio/encargo.go`), migración, servicio, rutas y permisos.
2. **Celular de quien compra.** Bajar la compra, lista, renglón, terminar, fotos, sin conexión.
3. **Celular del Dueño.** Lista sugerida con motivo, «Mandar la compra», «Queda poco».
4. **PC.** Permiso, mandar, «Queda poco», ver la compra terminada y leer la boleta desde sus fotos.

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Aumento y «consultar», justo en el límite y truncado | HU-10 | Go y Vitest, vectores comunes |
| Responder dos veces con la misma clave; cambiar la respuesta; «Estaba caro» no suma | CP-106, HU-10 | Go |
| Solo lo suyo; sin permiso, 403; Encargado, 403; sin costos no baja el costo; nunca precio de venta | CP-107 | Go HTTP |
| Rendición $250.000,00 − $241.850,00 = $8.150,00; `movimiento_caja` sin filas nuevas | CP-108 | Go y Playwright |
| Encargar: borrador, comprador válido, clave repetida, auditoría | RF-78, RN-21 | Go |
| «Queda poco» pasa a «Se acabó» y al revés; motivo por renglón; ventana desde la última compra | RF-18 | Go |
| Solo agregado en las tablas nuevas | 7.2 | Go |
| Sin conexión: responder, volver, una sola vez | CP-106 | Vitest y Playwright |

## Documentos
ADR 0152, propuesta 0182 (7.2 y el estado del pedido encargado), láminas nuevas de PC y celular, `docs/sistema/`, CHANGELOG.

## Revisores
alcance, datos, dinero, seguridad, caja, pruebas y disenador. Riesgo alto: migración y plata.
