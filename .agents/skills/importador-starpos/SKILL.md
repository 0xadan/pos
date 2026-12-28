---
name: importador-starpos
description: Importador del catálogo de StarPOS desde CSV — autodetección de separador (coma con comillas o punto y coma) y codificación (Windows-1252 o UTF-8), mapeo de columnas, descarte de códigos con letras que equivalen a un genérico (Ver1356 → 04), renumeración de códigos con letras y de los que chocan con genéricos 01–09 o PLU 100–399, duplicados y resumen (RF-49, CP-12). Usala al tocar el importador o la categorización con IA.
---

# Importador StarPOS

Fuentes: RF-49, RF-61, RF-62, 1.6, HU-05, CP-12. Decisiones en ADR 0008; los CSV reales están en `testdata/starpos/`.

## Datos conocidos (1.6)
- `ARTICULOS1.csv`: 1.934 artículos (2021–2022, desactualizado). Todo en "General"; 1.768 sin marca.
- 3 códigos con letras (`Ver1356` = genérico de verdulería); 37 códigos internos cortos.
- Formatos: `,` con comillas o `;`; Windows-1252.

## Detección
1. **Codificación:** BOM UTF-8 → UTF-8 (con bytes inválidos, error). Si los bytes son UTF-8 válido (también ASCII puro) → UTF-8. Si no → Windows-1252, con la tabla propia `tablaWin1252`.
2. **Separador:** manda la cabecera (`,` o `;` **fuera de comillas**); si trae los dos, gana el más consistente en las primeras 10 líneas.
3. `encoding/csv` con `Comma` detectado, `LazyQuotes = true`, `FieldsPerRecord = -1` (validar después).
Prueba: "Azúcar" llega bien desde los dos formatos (CP-12).

## Mapeo de columnas
Vista previa con las columnas detectadas y el mapeo propuesto (referencia, código de barras, nombre, precio, costo, categoría, marca, proveedor). El Dueño confirma. Precios con `,` o `.` decimal → centavos con parseo entero propio (nada de `ParseFloat`).

## Reglas de códigos (RF-49)
| Caso | Acción | En el resumen |
| :--- | :--- | :--- |
| Código con letras que equivale a un genérico (`Ver…` → `04` Verdulería) | **no se importa**; lo cubre el genérico | "No se trae: lo cubre el genérico Verdulería (04)" |
| Otro código con letras | se renumera con un código libre | "Código nuevo: N" |
| Código `01`–`09` (choca con genéricos) | se renumera, salvo los exactos `01`, `02` y `000000002` cuando equivalen al genérico (no se importan) | ídem |
| Código `100`–`399` (choca con PLU) | se renumera | ídem |
| Duplicado | reporte; no se pisa | "Duplicado: …" |
| Fila inválida | se saltea con motivo | "Error fila N: …" |
Las equivalencias (prefijos y exactos → genérico) y la primera referencia nueva (`referencia_inicial`, 50000) están en `config/importador_starpos.json`. Si aparece un caso que no encaja, **preguntar**.

## Resumen
Totales (leídos, importados, descartados, renumerados, duplicados, errores) + detalle exportable. Importar es idempotente por referencia, por código de barras y por `importacion_mapeo` (reimportar no duplica); un producto que ya existe no se toca salvo con `actualizar_existentes`. Historial con origen `IMPORTACION`.

## Categorización IA (T-PC1-07, RF-62)
Puerto `LLM`: sugerencias de rubro, categoría y marca en lotes; pantalla de revisión; **nada se guarda sin confirmar**. Clave del LLM cifrada, nunca en logs ni en la API. Con el adaptador falso en pruebas.

