# Revisión — T-PC4-08 (2026-12-15, carril c1, ronda 1)

Revisores: `revisor-alcance` y `revisor-datos` (con `main` adentro, después de integrar T-PC4-07).

| Revisor | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| alcance | — | Sin bloqueantes ni importantes; trazabilidad 3/3 (RF-91, CP-72, HU-06). | — |
| alcance | MENOR | `CHANGELOG.md`: la entrada de T-PC4-02 quedó mezclada con la de T-PC4-07 por un merge anterior en `main`. | Corregido: cada tarea con sus viñetas. |
| datos | — | Sin bloqueantes ni importantes: STRICT, triggers de solo agregado, UPDATE condicionado en la conexión de escritura, lecturas por el pool. | — |
| datos | MENOR | Índice parcial por `id` y trigger `sin_reemplazo` redundantes con la PK. | Se dejan: el trigger frena `INSERT OR REPLACE` (el `BEFORE DELETE` no corre con REPLACE). |
| datos | MENOR | Falta `CHECK (hecha_en >= creada_en)`. | No se agrega: si el reloj de la PC retrocede, impediría marcar la nota. |
| datos | MENOR | Sin prueba de dos marcas concurrentes. | No se agrega: hay una sola conexión de escritura y el trigger rechaza la segunda marca; la secuencial está cubierta. |

Abiertos: ninguno bloqueante ni importante.
