# Estado — T-PC5-11 Búsqueda tolerante y sinónimos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tandas 2 y 3 hechas (Productos, Opciones, e2e `sinonimos.spec.ts` 4/4); falta la comparación con disenador contra almacen/ |
| Próximo paso | tomar `pantalla-productos` (T-PC5-04) → tanda 2: vista `sinonimos` en `views/Productos.svelte` + «Más» + e2e `e2e/sinonimos.spec.ts` (testids en `Sinonimos.svelte`: `sinonimo-<término>`, `sinonimo-alternar-<término>`, `sinonimo-tipo-PALABRA/CATEGORIA`, `sinonimo-termino`, `sinonimo-equivalente`, `sinonimo-categoria`, `sinonimo-ambos`, `sinonimo-agregar`, `sinonimo-error`); después `pantalla-configuracion` (T-PC5-06) → tanda 3 (Flags.svelte). Después comparación con disenador contra almacen/ (las medidas de la tanda 1 se tomaron a ojo de los PNG: revisar con el HTML) |
| Commit base | 79da1fffdd64bb65ff66bc7d89aacb2ead08ceea |
| Plan de pantalla | aprobado (Dueño delegado, 2026-12-17, sin cambios; 4 observaciones a aplicar en la e2e: orden con coincidencia exacta, sentido inverso y categoría en caja, reactivar si ya existe, textos locales iguales a los del backend) |
| Plan aprobado | sí (decisión conservadora del carril, sin subagentes; ver `02-plan.md`) |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c2, motor claude); backend: nivel 4, carril c3 |
| Riesgo | medio (migración nueva, orden de resultados de la caja; sin dinero) |
| Diseño | aprobado (Dueño, 2026-12-16) — 15 artboards, ../pos-rediseno/bocetos/T-PC5-11/ |
| Revisores | ninguno (sin subagentes; pruebas propias y lint). Si el Dueño quiere revisión: `/pos:revisar`; después: revisión tardía H3 de PC-5: revisor-datos y -pruebas (sin importantes; menores H18); rendimiento en RENDIMIENTO-PC-5 |

## Qué quedó
- Código y pruebas listos; `make lint` verde; `make test` corrido con la migración numerada 0039 (ver bitácora de `AUTONOMO.md`).
- La migración se renombró a **`0042_sinonimo.sql`** (número reservado con `reservar.py`). El runner no admite huecos: la rama no arranca hasta que lleguen a main 0039 (T-PC5-01), 0040 (CIERRE-PC-4-H4) y 0041 (T-PC5-06). Por eso la tarea está bloqueada con «espera la migración 0041 de T-PC5-06».
- Al integrar: revisar que ningún test cuente migraciones por número; el contenido de la 0042 no depende de las otras.

## Decisiones (Dueño delegado, conservadoras)
- Sin PUT de sinónimos ni auditoría RN-21; `busqueda` es clave opcional de `features.json` (si falta: tolerante y 30 días) para no romper instalaciones ni fixtures.
- Los tests de RF-01 sobre ARTICULOS1.csv se fijaron con `tolerante: false` (con la tolerancia «jamon» trae «jabón», por diseño).
- Los más vendidos se recalculan cuando cambia el turno (al abrir la caja); sin turno (consultor) se usa lo calculado.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Retomada en modo frontend. CI de main corriendo (salida 3). Zonas pantalla-productos (T-PC5-04) y pantalla-configuracion (T-PC5-06) ocupadas: tandas 2 y 3 esperan. Plan de pantalla APROBADO (Dueño delegado) |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F3 | Tanda 0 (backend: «Va una sola palabra.», «Esa categoría está dada de baja.», «Esa categoría ya no existe.»; go test ./internal/catalogo/... verde). Tanda 1 (dev-frontend: sinonimosApi, sinonimosVista, components/sinonimos/Sinonimos.svelte; 42 pruebas nuevas; make test-frontend verde, Vitest 4121). CI de main verde. Zonas ocupadas: se espera pantalla-productos |
