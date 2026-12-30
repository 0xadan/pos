# Plan — T-AND2-05

## Contrato
`POST /api/celular/anotaciones` (con operador; Encargado incluido; no renueva los 15 minutos del Dueño). Hasta 50 por pedido.
```
{"anotaciones":[{"clave","tipo","hora","usuario_id"?,"producto_id"?,"proveedor_id"?,"unidades_por_pack"?,"precio_pack_centavos"?,"texto"?}]}
→ 200 {"resultados":[{"clave","estado":"APLICADA|REPETIDA|RECHAZADA|FALLO","motivo"?}]}
```
Tipos: `FALTANTE`, `ETIQUETA`, `COSTO_VISTO`, `NOTA`. `FALLO` es un error de la PC: el celular la deja para después.

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `backend/migrations/0141_anotacion_celular.sql` | Registro de claves aplicadas, de solo agregado |
| `catalogo/dominio/anotacion.go` | Tipos, estados y validación |
| `catalogo/servicio/anotaciones.go` | `SubirAnotaciones`: una transacción por anotación, con su clave |
| `catalogo/servicio/{faltantes,etiquetas,listas,costos_vistos}.go` | Se separa la parte de adentro de la transacción |
| `contabilidad/servicio/notas_turno.go` | `CrearNotaTx`; entra a `catalogo` por una función desde `cmd/server` |
| `catalogo/adaptadores/{sqlite,http}/anotaciones.go` | Registro y ruta |
| `shared/permisos` | Ruta nueva |

## Tanda 2 · Celular
| Archivo | Cambio |
| :--- | :--- |
| `celular/lib/anotaciones.ts`, `anotacionesIDB.ts` | Tipos, textos y base propia |
| `celular/stores/anotaciones.svelte.ts` | Anotar, subir, reintentar y descartar |
| `celular/stores/celular.svelte.ts` | Subir al volver la conexión y al entrar |
| `lib/textoCopia.ts`, `componentes/Franja.svelte` | «· 3 por subir» y «1 cambio no se pudo subir» |
| `vistas/Datos.svelte` | Lo que espera y lo que no subió |
| `Ficha`, `FichaSimple`, `Escaner`, `HojaMayorista`, `PantallaInicio` | Anotar sin conexión |

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Misma clave dos veces, en el mismo lote y en otro: un solo efecto por tipo | CP-114 | Go |
| Misma clave con otros datos: rechazada | RN-29 | Go |
| Etiqueta de un producto dado de baja: rechazada con motivo; las demás del lote entran | CP-115 | Go y HTTP |
| Si falla el efecto, la clave no queda registrada | RN-29 | Go |
| Costo visto de un Cajero o nota de un Encargado: rechazados | RN-24, RN-30 | Go |
| Autor, hora adelantada y faltante anterior a una compra | RN-29 | Go |
| Guardar antes de mandar, corte a mitad, repetir con la misma clave, lotes de 50 | CP-114 | Vitest |
| Rechazada: motivo, reintentar, descartar | CP-115 | Vitest |
| Sin conexión → anotar → volver → una sola vez en la PC; producto dado de baja | CP-114, CP-115 | Playwright |

## Documentos
ADR 0151, propuesta 0181 (tabla nueva en 7.2), láminas 04l, `docs/sistema/`, CHANGELOG.

## Revisores
alcance, datos, seguridad, caja, pruebas y disenador.
