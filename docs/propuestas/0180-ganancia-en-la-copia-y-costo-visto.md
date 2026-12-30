# Propuesta 0180 — La ganancia habitual en la copia del celular y la marca de un costo visto (RF-24, 7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.56)
- Detectada en: T-AND2-02 (análisis, hueco 1; ADR 0150)
- Sección del documento maestro: 3 (RF-24) y 7.2 (`LISTA_PROVEEDOR_CARGA`)

## Motivo

HU-10 pide que la calculadora de pack muestre el precio sugerido sin conexión, con la copia guardada. Para eso el celular necesita la ganancia de cada categoría, y RF-24 dice qué se guarda sin nombrarla.

«Guardar este costo» (RF-42) queda como cotización en las tablas de las listas de proveedores. Hace falta una marca para que un costo visto no se muestre como si fuera la última lista de ese proveedor (RF-17).

## Texto actual

RF-24:
> los costos, solo si quien la usa puede verlos.

`LISTA_PROVEEDOR_CARGA` (7.2), después de `precios_con_iva`: nada.

## Texto propuesto

RF-24:
> los costos, solo si quien la usa puede verlos, y la ganancia habitual de cada categoría, solo al Dueño (para el precio sugerido de RF-42).

`LISTA_PROVEEDOR_CARGA` (7.2), después de `precios_con_iva`:
> `boolean costo_visto "guardado con la calculadora de pack (RF-42); no es una lista (migración 0140)"`

## Impacto
- Requisitos / CP: ninguna regla cambia. Respalda RF-42, HU-10, CP-18 y CP-113.
- Tareas del plan: T-AND2-02. Ninguna tarea nueva.
- Código: migración `backend/migrations/0140_costo_visto.sql` y la copia del catálogo del celular.

## Alternativas
- Mostrar el precio sugerido solo con conexión: descartada, contradice HU-10.
- Una tabla aparte para los costos vistos: descartada, la comparación de RF-17 tendría que leer dos lugares.
