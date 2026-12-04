# Revisión: T-PC1-13

## Ronda 1
Alcance y dinero: CAMBIOS REQUERIDOS (sin bloqueantes). Caja y datos: pendientes.

### Hallazgos ronda 1 (resumen)
- Datos BLOQUEANTE: `articulo` "779" supera 10 ms (RNF-01). Datos IMPORTANTE: prueba del prefiltro LIKE; B consultaba `codigo_barra`.
- Alcance/dinero IMPORTANTE: pack sin precio propio sin total.
- Alcance/caja IMPORTANTE: campo de `V` sin seleccionar; falta e2e determinista de `v`+lectura; `↓`+`Enter` sobre filas viejas.
- Menores: selección tras lectura, error sonoro con `Esc`, reintento, código de pack junto a precio de unidad, EXPLAIN, vendibles.
Todos corregidos en ronda 1 (ver 03-implementacion.md).

## Ronda 2
- Caja: APROBADO (MENOR corregido: `Enter` tras error sin resultados ahora suena).
- Dinero: APROBADO (MENOR anotado: `textoPack` puede lanzar con importes absurdos; imposible con datos válidos).
- Alcance: CAMBIOS REQUERIDOS solo por RNF-01 (decisión del Dueño). Menores: código muerto `BuscarCodigosPorPrefijo`; informar el cambio de "primer código" (hueco 8).
- Datos: CAMBIOS REQUERIDOS. Queda un solo BLOQUEANTE: RNF-01 en `articulo` "779"/"7" (~13 ms). Menor: código muerto.

## Después de la ronda 2 (orquestador)
- Se borró `BuscarCodigosPorPrefijo`, su tipo y sus dos pruebas (`busqueda_test.go` de sqlite). `go test`, `make test`, `make lint` y `make test-e2e` (66/66) en verde.
- Medición en una copia en el scratchpad (sin cambios en el repo): ni `CROSS JOIN` ni un índice `codigo_barra (codigo, producto_id)` bajan "779"/"7" de ~13 ms. Esas dos salidas quedan descartadas.
- Parada D: el Dueño decide sobre RNF-01.

## Resolución (2026-12-04)
El Dueño aceptó la excepción de RNF-01 (opción A). Revisión cerrada sin bloqueantes pendientes.
