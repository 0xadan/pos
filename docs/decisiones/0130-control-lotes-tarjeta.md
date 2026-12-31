# 0130 — Control de los lotes de tarjeta después del Cierre Z

- Estado: aceptada (2026-12-25, Dueño: propuesta 0132, parte de lotes)
- Tarea: T-NUE-133
- Migración: `0124_control_lote.sql`
- Requisitos: RF-75, RN-21, RN-22, 7.2, HU-12, CP-93
- Amplía: el 0024 (`conciliacion_lote` sigue igual: solo se escribe al cerrar)

## Contexto
La liquidación de una terminal a mano llega días después del Cierre Z, y un cierre hecho no se modifica. Un lote sin anotar o con diferencia quedaba perdido en ese cierre.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Dejar corregir `conciliacion_lote` | Sin tablas nuevas | Cambia un cierre ya hecho y su reimpresión |
| B. Registro aparte (`control_lote` y los cierres que abarca) | Solo agregado; el Z no se toca | Dos tablas más |

## Decisión
Opción B.
1. **Un renglón por lote.** Se juntan los cierres de la misma cuenta y el mismo número de lote cuando sus turnos son seguidos. Se calcula al leer; con un turno en el medio sin ese lote, son dos renglones.
2. **Falta controlar** si nadie anotó el total o si lo anotado no da igual a la suma. Sin ningún control vale lo anotado en los Z, sumado. Con control vale solo el último, y solo si abarca todos los cierres: si entra otro, el lote vuelve a la lista con la suma nueva.
3. **El pedido lleva los cierres que vio el Dueño** (`conciliaciones`), no el número de lote. Si ya no son todos, 409 `lote_cambio` y no se escribe nada. Por eso no hay `clave_solicitud`: repetir el mismo control responde 200 con lo guardado.
4. **Cerrar con diferencia** pide una nota de hasta 200 caracteres. Un lote resuelto se puede volver a controlar.
5. **Solo el Dueño, sin PIN** (RN-21): las dos rutas están vedadas al Cajero. Cada control queda como `LOTE_CONTROLADO`.
6. **Aviso `LOTES_SIN_CONTROLAR`** en Hoy, uno solo con la cantidad, cuando pasaron más de `lotes_dias` (3, en `salud.json`) desde el cierre más viejo sin controlar. Un cierre nuevo no reinicia la cuenta de un lote que había quedado con diferencia. No sale en el Cierre Z ni le llega al Cajero. Una copia vieja de `salud.json` sin esa clave usa 3.
7. **Cantidad de pagos del lote** en la impresión del Z: ahora cuenta también los cobros de cuenta y descuenta los anulados, igual que el importe.
8. **Cobros anulados en otro turno** (T-NUE-140; ADR 0126, punto 6). El Cierre Z no concilia un lote que quedó en cero o menos por una anulación, y no se toca. El control sí lo cuenta: suma el neto de ese turno, junta en un renglón el turno del cobro con el que lo anuló (aunque no sean seguidos) y lo muestra aparte, «Anulado o devuelto en otro turno» (`anulado_otro_turno_centavos`); desde la propuesta 0169 incluye lo devuelto en la tarjeta de una venta. Si el lote ya estaba controlado, vuelve a la lista: un control vale solo mientras la suma sea la que se controló. Un lote con todo anulado no aparece. El neto cuenta recién con ese turno cerrado.

## Consecuencias
- El sistema distingue por cuenta y lote, no por terminal. Dos terminales a mano en la misma cuenta pueden repetir el número de lote y mezclarse: **cada terminal va como una cuenta de cobro propia**. La unicidad de lote y cupón (RN-12) no cambia.
- Si una terminal vuelve a usar el mismo número en turnos seguidos, los dos lotes salen juntos; el detalle por cierre queda a la vista.
- El control no mueve plata, caja, facturas ni efectivo esperado. Funciona sin internet.

## Cómo se revierte
Revertir el commit y sacar `lotes_dias` de `salud.json`. Las tablas quedan sin uso.
