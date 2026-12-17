# Revisión — T-PC4-08 parte (b) pantalla (commits 043a0b13, 5825060e)

Revisores: alcance, caja, comparación de diseño (disenador, fable; detalle en `04b-comparacion.md`). Ronda 1. Sin BLOQUEANTES.

| # | Sev. | Revisor | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| b1 | IMPORTANTE | alcance | Faltan `CHANGELOG.md` y la baja de la entrada en `FRONTEND-PENDIENTE.md` | corregido (F6, antes del cierre) |
| b2 | MENOR | alcance | Desvíos visibles sin registrar (pendientes al montar sin turno, «No hay notas hechas.», error al marcar dentro del modal, nota tapada en «+N aviso») | corregido: `03-implementacion.md` y lista para el Dueño |
| b3 | CORREGIR | diseño | Botones de la banda a 1920: 44 px contra 2,75em (~49); tilde «✓» de la insignia de hechas chico y pegado; «Dejar nota» oscuro en `NotaNuevaError` | corregido (ronda 1) |
| b4 | MENOR | caja | Valores arbitrarios (`h-[3.25em]`, `rounded-[12px]`…) | aceptado: los usan los avisos de caja existentes |
| b5 | MENOR | caja | «hoy/ayer» no se actualiza con la banda o el modal abiertos | aceptado: se recalcula al recargar |
| b6 | MENOR | caja | `turno.cargar()` rechazado no recargaría pendientes | no aplica: `cargar` atrapa el error |
| b7 | MENOR | caja | 409 `nota_ya_hecha` / 404 `no_existe` sacan la nota en silencio | aceptado: plan aprobado (otra pantalla ya la marcó) |
| b8 | PARA EL DUEÑO | diseño/alcance | Sin aviso de salud (T-PC4-04) ni «vencidos» (T-PC4-07) en `CajaAvisoTrasNotas`/`CajaNotasConCliente`; botones de 44 px a 1366 (mínimo táctil) contra ~38; letra 1–2 % más ancha (Inter vs. «Adwaita Sans» del render); textos sin dibujo: «No hay notas hechas.» y «No se pudo marcar la nota.» dentro del modal | listado para el Dueño |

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
