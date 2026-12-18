# Estado — T-DIS-17 Búsqueda de Productos como la de la caja y ayuda en Conciliación y Facturación pendiente

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Suites completas y e2e (las corre el Dueño); `git merge main` y resolver conflictos |
| Plan aprobado | sí (el Dueño aprobó la tarea) |
| Etapa | DIS |
| Modo | frontend, zona `pantalla-gestion` |
| Motor | claude |

## Hecho
- Productos con texto busca con `GET /api/caja/consultor?q=` (el mismo motor de la caja, RF-87: tolerante, sinónimos, más vendidos). Lógica en `lib/productosBusqueda.ts`.
- Línea de ayuda bajo el título en Conciliación y Facturación pendiente (`subtitulo` de `CabeceraGestion`); la advertencia del punto de venta queda en su renglón.

## Diferencias deliberadas
- Se usa la ruta del consultor y no `/api/caja/busqueda`: la segunda exige turno abierto y Gestión funciona sin turno; el motor es el mismo (tipo artículo).
- Se sigue con la búsqueda de la lista con «Dados de baja», con cualquier filtro de «Filtros» y con el código leído por el lector (la de la caja solo trae activos, sin proveedor ni categoría).
- Máximo 50 resultados, sin «Mostrar más»: si hay más, aviso «escribí más letras»; el contador se oculta.
- Fecha de precio, nota de vencimiento y categoría se completan con una consulta a la lista común (una sola); un resultado que solo existe por tolerancia queda con «Precio cambiado» vacío.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | make test-frontend verde; e2e editadas/nueva sin correr |
