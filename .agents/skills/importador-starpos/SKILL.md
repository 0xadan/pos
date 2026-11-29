---
name: importador-starpos
description: Importador del catálogo de StarPOS desde CSV — autodetección de separador (coma con comillas o punto y coma) y codificación (Windows-1252 o UTF-8), mapeo de columnas, descarte de códigos con letras que equivalen a un genérico (Ver1356 → 04), renumeración de códigos con letras y de los que chocan con genéricos 01–09 o PLU 100–399, duplicados y resumen (RF-49, CP-12). Usala en T-PC1-06, T-PC1-07 y T-PC1-27.
---

# Importador StarPOS

Fuentes: RF-49, RF-61, RF-62, 1.6, HU-05, CP-12. **T-PC1-06 bloquea por el pendiente 10**: los CSV actuales tienen que estar en `testdata/starpos/`. Sin ellos no se programa contra supuestos.

## Datos conocidos (1.6)
- `ARTICULOS1.csv`: 1.934 artículos (2021–2022, desactualizado). Todo en "General"; 1.768 sin marca.
- 3 códigos con letras (`Ver1356` = genérico de verdulería); 37 códigos internos cortos.
- Formatos: `,` con comillas o `;`; Windows-1252.

## Detección
1. **Codificación:** BOM UTF-8 → UTF-8. Si los bytes son UTF-8 válido y hay algún multibyte → UTF-8. Si no → Windows-1252. Decodificar cp1252 con una tabla propia de 0x80–0x9F (el resto coincide con Latin-1) o `charmap.Windows1252` (dependencia nueva → ADR).
2. **Separador:** contar `,` y `;` **fuera de comillas** en las primeras líneas; gana el más frecuente y consistente.
3. `encoding/csv` con `Comma` detectado, `LazyQuotes = true`, `FieldsPerRecord = -1` (validar después).
Prueba: "Azúcar" llega bien desde los dos formatos (CP-12).

## Mapeo de columnas
Vista previa con las columnas detectadas y el mapeo propuesto (referencia, código de barras, nombre, precio, costo, categoría, marca, proveedor). El Dueño confirma. Precios con `,` o `.` decimal → centavos con parseo entero propio (nada de `ParseFloat`).

## Reglas de códigos (RF-49)
| Caso | Acción | En el resumen |
| :--- | :--- | :--- |
| Código con letras que equivale a un genérico (`Ver…` → `04` Verdulería) | **no se importa**; lo cubre el genérico | "Descartado: Ver1356 → genérico 04" |
| Otro código con letras | se renumera con un código libre | "Renumerado: X → N" |
| Código `01`–`09` (choca con genéricos) | se renumera | ídem |
| Código `100`–`399` (choca con PLU) | se renumera | ídem |
| Duplicado | reporte; no se pisa | "Duplicado: …" |
| Fila inválida | se saltea con motivo | "Error fila N: …" |
La tabla de equivalencias (prefijo → genérico) es configuración revisable, no código fijo. Si aparece un caso que no encaja, **preguntar**.

## Resumen
Totales (leídos, importados, descartados, renumerados, duplicados, errores) + detalle exportable. Importar es idempotente por referencia (reimportar no duplica). Historial con origen `IMPORTACION`.

## Categorización IA (T-PC1-07, RF-62)
Puerto `LLM`: sugerencias de rubro, categoría y marca en lotes; pantalla de revisión; **nada se guarda sin confirmar**. Clave del LLM cifrada, nunca en logs ni en la API. Con el adaptador falso en pruebas.

## Migración opcional desde PostgreSQL (T-PC1-27, pendiente 1)
Solo lectura (`localhost:5432/starpos`), catálogo, clientes con `SALDO_INICIAL` e historial de ventas para Más usados. Requiere un driver PostgreSQL → ADR.
