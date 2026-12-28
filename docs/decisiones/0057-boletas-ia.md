# 0057 — Lectura de boletas con IA y alerta de costo

- Estado: aceptada (2026-12-15); backend en T-PC5-09, pantalla programada (T-PC5-09, 2026-12-17; ver `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`)
- Tarea: T-PC5-09
- Requisitos: RF-41, RF-72, RN-24 (CU-03, HU-12, HU-20, CP-17, CP-54, CP-60)

## Contexto
El Dueño sube la foto de una boleta de proveedor; la IA la lee y el sistema propone una compra para que él revise. El LLM es una fuente de datos hostil (RN-24): nunca decide un costo ni un precio.

## Decisión
1. **Dos pasos.** `POST /api/compras/boleta/leer` (foto JPEG/PNG ≤ 10 MiB + proveedor) solo devuelve una revisión; no cambia costos ni precios. `POST /api/compras/boleta/confirmar` registra una compra `BOLETA_IA` por el mismo camino que la manual (costos, historial, `COSTO_CAMBIADO` en `LOG_AUDITORIA`). La lectura sola deja cero filas de auditoría.
2. **Texto literal y parseo en Go.** El modelo devuelve strings (`precio_texto`, `cantidad_texto`, `pack_texto`); `shared/dinero` los convierte (`ParsearImporteAR`, `ParsearCantidadAR`; «1.150» = 115000, ambiguo = error → `sin_costo`). Un número en vez de texto se descarta. El modelo suma `cantidad` al JSON de CU-03 (propuesta 0038).
3. **Cruce y dudosas.** Código exacto solo cuenta si el nombre concuerda (`codigo_sin_nombre` si no); luego nombre normalizado; ambiguo nunca se elige solo. Dudosa por confianza < `boleta_confianza_minima` (80), sin cruce, sin costo/cantidad, pack inválido, producto repetido, variación grande en cualquier sentido o factor ≥ 10. `tildable:false` no se puede tildar.
4. **Alerta RF-72** derivada, sin tabla: suba estrictamente mayor al umbral (`alerta_costo_pb`), en enteros; precio sugerido = `PrecioDesdeCosto` con el margen objetivo de la categoría (desborde = `null`); margen bajo solo informa. Va en la respuesta de `POST /api/compras`, en la revisión de boleta y en `POST /api/compras/revisar-costos`.
5. **Solo costos.** La boleta no cambia precios ni encola etiquetas; el precio se cambia por la ruta existente (MANUAL).
6. **Idempotencia.** `boleta_token` de un solo uso (índice único parcial en `compra.archivo_path`, migración 0044): otra clave con el mismo token = `409 boleta_ya_cargada`. Una imagen idéntica ya confirmada (`sha256`) devuelve `ya_cargada` y pide `aceptar_boleta_repetida`.
7. **Archivos.** Pendiente en `<POS_DIR_DATOS>/boletas/pendientes/<token>.<ext>` (0600, carpetas 0700 creadas al guardar la primera); tras la compra se mueve a `boletas/` (idempotente; si falla, 201 con `aviso_foto`). Purga a las 24 h solo de pendientes sin compra; confirmación tardía = `410`. **Fuera del backup.**
8. **Tope y registro (RN-24).** `boleta_lecturas_por_dia` (30) por día local; cada pedido se registra antes de llamar al LLM en `lectura_boleta` y su resultado en `lectura_boleta_resultado` (solo agregado, migración 0044).
9. **Red.** Gemini recibe la foto solo con la acción explícita «Leer boleta», una por vez, sin reintento, `store:false`, clave solo en `x-goog-api-key`; ni la foto ni el texto leído van al log. Solo Dueño; sin PIN.

## Consecuencias
- `CLAUDE.md` («Red»): Gemini recibe también la foto de la boleta; `POS_LLM=falso` en desarrollo y pruebas.
- Tablas `LECTURA_BOLETA*` y el campo `cantidad` quedan fuera del maestro: propuesta 0038, sin tocarlo.
- Sin dependencias nuevas. La lectura real contra Gemini no se prueba (solo `httptest`).
