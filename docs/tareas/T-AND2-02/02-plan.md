# Plan — T-AND2-02

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `backend/migrations/0140_costo_visto.sql` | `lista_proveedor_carga.costo_visto` (0/1, por defecto 0) |
| `catalogo/servicio/costos_vistos.go` | `GuardarCostoVisto`: una carga de un solo producto, con fecha de hoy y precio final |
| `catalogo/servicio/listas.go` | El guardado común sale a una función que usan los dos caminos |
| `catalogo/adaptadores/sqlite/listas.go` | Guarda y lee la marca; «Listas cargadas» no cuenta los costos vistos |
| `catalogo/adaptadores/http/borradores_celular.go`, `listas.go` | `POST /api/celular/costos-vistos`; `costo_visto` en las dos comparaciones |
| `catalogo/adaptadores/http/copia.go` | `margen_pb` por categoría y `redondeo_centavos`, solo al Dueño |
| `shared/permisos` | Ruta nueva, solo Dueño |

## Tanda 2 · Celular y PC
| Archivo | Cambio |
| :--- | :--- |
| `frontend/src/lib/dinero.ts` | `precioDesdeCosto`, espejo del de Go (`testdata/dinero/precio_desde_costo.json`) |
| `celular/lib/mayorista.ts` | La cuenta y los textos, sin pantalla |
| `celular/lib/costosVistos.ts` | Guardar con clave única |
| `celular/componentes/HojaMayorista.svelte` | La hoja y «¿Dónde lo viste?» |
| `celular/vistas/Escaner.svelte`, `AppCelular.svelte` | Modo Mayorista; `#/escanear/mayorista`; Escanear desde Compras abre en Mayorista |
| `celular/lib/copia.ts`, `fichaCelular.ts` | Ganancia y redondeo guardados; unidades de cada código |
| `ListaCostos.svelte`, `ListasCorredores.svelte` | «Visto el…» en vez de «Lista del…» |

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Pack x 12 a $26.400,00 → $2.200,00 en la comparación; el costo, el historial y la auditoría no cambian | CP-113, RN-17 | Go, HTTP completo |
| Misma clave: una sola fila, también al otro día; otros datos: rechazo | RF-42 | Go |
| Cajero y Encargado no pueden guardar; la ganancia llega solo al Dueño | RN-30, CP-105 | Go |
| Un costo visto no aparece en «Listas cargadas» | RF-17 | Go |
| $24.000,00 x 12 contra $1.850,00 → $2.000,00, +8,1 % y precio sugerido | HU-10 | Vitest |
| Precio desde el costo: mismos vectores que Go | RNF-12 | Go y Vitest |
| Sin conexión: lee, calcula y no deja guardar | CP-18 | Playwright |

## Decisiones
Las del Dueño, en `DELEGADO-20261230.md`. Técnicas: el costo visto usa las tablas de listas (RF-17 lo compara sin código nuevo) y se distingue con una columna; no hace falta ADR nuevo aparte del 0150.

## Revisores
alcance, dinero, datos, seguridad, caja, pruebas y disenador.
