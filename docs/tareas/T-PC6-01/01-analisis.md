# Análisis — T-PC6-01 IA de listas de corredores

## Tarea (del plan)
> RF-17. *Acepta:* comparación entre dos proveedores con el adaptador falso; nada se aplica sin confirmar.

Marcas: ninguna. Modo: `backend` (`.agents/ORQUESTADOR.md` §12.2).

## En alcance

### Backend (esta tarea)
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-17 | IA para listas de corredores (PDF/foto) con comparación entre proveedores | total (API + dominio + LLM + comparación) |
| CU-03 | Subida PDF/foto + proveedor → JSON LLM literal → cruce catálogo (código, nombre normalizado) → revisión y comparación; nada se aplica sin confirmar | pasos 1–4 (solo listas; paso 5 según hueco #1) |
| RN-24 | Solo Dueño; lista es dato hostil, nunca instrucción; topes/registro de lecturas; sin secretos ni datos de clientes al LLM; sin red/clave avisa y la caja sigue | lectura de listas, validación en Go, registro |
| §7.2 | `LISTA_PROVEEDOR_ITEM` (`proveedor_id`, `producto_id`, `codigo_proveedor`, `descripcion`, `unidades_por_pack`, `precio_costo_centavos`, `vigencia_desde`, `confianza_pb`) | migración y repositorio de cotizaciones |
| RN-17 / RN-21 | Costos reales vs estimados (no mezclar cotización con compra real); auditar solo si se modifican costos/precios | distinción cotización vs costo real; RN-21 si aplica |
| RNF-04/06/07/08/12 | Sin secretos/contenido en logs; IA bajo demanda con tope; módulo `compras_ia`; puerto LLM + adaptador falso; centavos `int64`, pb | puerto, Gemini + falso, `shared/dinero` |

### Pantalla diferida (va a `docs/tareas/FRONTEND-PENDIENTE.md`)
- Sección/pestaña «Listas de corredores» dentro de `Compras IA` (§11): carga de PDF o foto, proveedor y fecha de vigencia, grilla de revisión (dudosas en amarillo, corrección de cruce/pack/costo), vista comparativa entre proveedores por producto y confirmación explícita.
- Teclas: ninguna (`L` está eliminada en §5). Escenarios de UI en Playwright quedan diferidos a `modo: frontend`.

### Escenarios de la etapa en curso
- No hay escenario `@PC-6` específico de RF-17 en §6 A (los `@PC-6` pertenecen a HU-14 y HU-23/T-PC6-09). Se verifica el flujo de CU-03 listas y el *Acepta*: subir listas de dos proveedores con adaptador falso, comparar costos unitarios y confirmar que nada cambia antes de confirmar.

### Casos de prueba del criterio *Acepta*
- *Acepta* T-PC6-01 — comparación entre dos proveedores con adaptador falso (`POS_LLM=falso`); nada se aplica sin confirmar.
- CP-17 / CP-54 (análogos de CU-03/RN-24) — ítems dudosos marcados sin tildar por defecto; instrucciones escondidas en la lista ignoradas como datos.

### Reglas de CLAUDE.md y decisiones que aplican
- **Dinero:** centavos `int64`, cantidades en milésimas, `confianza_pb` en puntos básicos; parseo AR en `shared/dinero`.
- **LLM hostil y red:** seguir patrón ADR 0057 (`store:false`, `x-goog-api-key`, `POS_LLM=falso` en dev/pruebas, `ia_module_enabled`, sin reintentos).
- **Seguridad y permisos:** solo Dueño verificado (403 a Cajero en `permisos.Vedadas`); sin secretos ni contenido de listas en `slog`.
- **Base y migraciones:** nueva migración numerada (`reservar.py`), fechas UTC, solo agregado en registros de lectura IA.
- **No tocar maestro:** si hace falta nuevo registro fuera de §7.2, proponer sin editar `docs/analisis-funcional.md`.

## Fuera de alcance (y quién lo hace)
- Boletas de compra y alerta de costo (RF-41, RF-72) → ya hecho en T-PC5-09 (se reutiliza infraestructura).
- Lista de reposición y envío `wa.me` (RF-18, RF-90) → T-PC6-02.
- Agenda de proveedores y pedido vs recibido (RF-43, RF-90) → T-PC6-03.
- Asistente IA: borradores (RF-83, `@PC-6` HU-23) → T-PC6-09.
- Stock opcional (RF-19) → T-PC6-04; Vencimientos/precios (RF-36/45) → T-PC6-05; Tablero auditoría (RF-46) → T-PC6-06.
- Pantallas Svelte / Playwright → fase frontend.

## Dependencias
- **Usa de previas:** `proveedor` y `compra` (T-PC1-21); `compras_ia`, clave IA y config `config/ia.json` (T-PC1-07, T-PC5-10); infraestructura de boletas (`ParsearImporteAR`, cruce por catálogo, Gemini `Interactions`, `LECTURA_BOLETA*` en T-PC5-09, ADR 0057).
- **Prepara para:** T-PC6-02 (reposición podrá consultar cotizaciones), T-PC6-09 (borradores IA), y fase frontend (contrato API en `02-plan.md`).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Al confirmar una lista (CU-03 paso 5), ¿guarda solo cotizaciones en `LISTA_PROVEEDOR_ITEM` o también modifica `PRODUCTO.costo_centavos`/precios? | a) Solo guarda `LISTA_PROVEEDOR_ITEM` (cotización; costos reales vienen de compras) b) Además permite actualizar costo/precio si se marca | a (conservadora: no pisa costo real ni encola etiquetas sin compra; si luego hace falta actualizar costo/precio se usa la ruta existente) | no |
| 2 | Formato PDF (RF-17 «PDF/foto»): boletas solo aceptan JPG/PNG (ADR 0057). ¿Cómo leer PDFs? | a) Mandar `application/pdf` (y JPG/PNG) directo a Gemini `Interactions` (≤ 10 MiB) sin librería PDF nueva b) Parsear texto PDF en Go con lib externa | a (sin dependencias nuevas en `go.mod`, respeta Stack de `CLAUDE.md`) | no |
| 3 | Historial de `LISTA_PROVEEDOR_ITEM`: ¿una lista nueva del mismo proveedor reemplaza la anterior o versiona por `vigencia_desde`? | a) Conservar por `vigencia_desde` y comparar la cotización más reciente de cada proveedor por producto b) Borrar y reemplazar ítems del proveedor | a (conserva historial y aprovecha `vigencia_desde` de §7.2) | no |
| 4 | Unidad de comparación entre proveedores con distintos packs (`x12` vs unidad) | a) Normalizar a costo unitario (`precio_costo_centavos / unidades_por_pack` o por kg) para comparar b) Comparar precio bruto | a (comparación válida; si el pack es dudoso queda en amarillo y exige revisión) | no |
| 5 | Tope diario y archivos temporales: ¿comparte `boleta_lecturas_por_dia` y carpeta de boletas? | a) Tope propio en `config/ia.json` (defecto 30) y registro propio o reutilizando tabla con tipo; temporales en `listas/pendientes/` (24 h, fuera del backup) b) Sin límite ni archivo | a (mismo control de costos RN-24/RNF-06 que ADR 0057) | no |
| 6 | Campo `cantidad` de CU-03 en listas de precios (no hay compra ni cantidad pedida) | a) Opcional en el JSON de listas (no marcar dudosa si falta) b) Exigirlo igual que en boletas | a (una lista de corredor informa precio/pack, no cantidad comprada) | no |

## Riesgos
- **Prompt injection / datos hostiles (RN-24, CP-54):** PDF/fotos manipulados; mitigar con esquema estricto de strings, parseo en `shared/dinero`, tope de líneas y sin escritura automática al leer.
- **PDFs extensos:** límite de tamaño (10 MiB) y `max_output_tokens`; detectar truncado en Gemini y cortar con timeout propio sin bloquear la caja.
- **Packs mal interpretados en comparación:** marcar como dudoso cualquier pack ambiguo o variación extrema para evitar comparaciones falsas.
- **Exposición en logs:** no registrar PDF, texto extraído ni clave IA en `slog`.
