# Plan — T-AND3-05

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `migrations/0144_conteo_stock.sql` | `conteo_stock` (se cierra una vez, uno solo abierto) y `conteo_stock_renglon` (solo agregado) |
| `catalogo/dominio/conteo.go` | Tipos, errores y la cuenta de un renglón |
| `catalogo/servicio/conteo.go` | `Conteos`: ver, producto, anotar, aplicar con PIN, descartar |
| `catalogo/adaptadores/sqlite/conteo.go`, `http/conteo.go` | Consultas y rutas |
| `shared/permisos` | Las rutas, para el Dueño y el Cajero |
| `shared/auditoria/resumen.go` | La frase de `CONTEO_STOCK_APLICADO` |

Rutas: `GET /api/celular/conteo`, `GET /api/celular/conteo/productos/{id}`, `POST /api/celular/conteo/renglones`, `POST /api/celular/conteo/{id}/aplicar`, `POST /api/celular/conteo/{id}/descartar`. Sin puertos nuevos.

## Tanda 2 · Celular
| Archivo | Cambio |
| :--- | :--- |
| `celular/lib/conteo.ts` | Cliente, textos y reintento con la misma clave |
| `celular/vistas/ContarStock.svelte` (`#/mas/conteo`) | Lista, cámara, aplicar y descartar |
| `celular/componentes/HojaContar.svelte` | Cuántos hay |
| `Mas`, `AppCelular`, `accesoCelular` | Lo conectan |
| `lib/auditoriaVista.ts` | El rótulo de la acción |

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Sin aplicar no cambia el stock; con PIN queda un ajuste por diferencia, auditado; repetir no ajusta dos veces | CP-116, RF-97, RN-21 | Go, servicio |
| Venta en el medio; ajuste a mano en el medio; sumar; sacar; clave repetida; lo que no controla stock | RF-97, RF-19 | Go, servicio |
| Un solo conteo abierto, cerrado no cambia, renglones de solo agregado | RF-97 | Go, migración |
| El Cajero cuenta y necesita el PIN; el Encargado y la PC no entran | RF-97, RN-21 | Go, HTTP completo |
| Textos, cantidades y reintentos | RF-97 | Vitest |
| Leer, contar, ver la diferencia, retomar, aplicar con PIN, descartar | CP-116 | Playwright |

## Fuera de alcance
Contar desde la PC, conteo por pasillo con nombre, contar sin conexión e historial de conteos.

## Revisores
alcance, datos, seguridad, caja, pruebas y disenador.
