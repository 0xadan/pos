# Estado — T-PC6-18 Carteles de ofertas con los modelos del Dueño

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan aprobado; bloqueada antes de F3 (motivo G: falta aplicar la propuesta 0043 al maestro y decidir la 0045) |
| Próximo paso | Cuando el Dueño aplique 0043 (y 0045) al maestro y haga `cola.py desbloquear T-PC6-18`: F3 tanda 1 según `02-plan.md` («Tandas (F3)»), con las «Precisiones de la 2.ª vuelta». Reservar migración con `reservar.py numero migracion T-PC6-18` al arrancar F3. Si el Dueño rechaza la 0045, replanificar la cola (volver a Parada 1) |
| Plan aprobado | sí (Dueño delegado, 2.ª vuelta, 2026-12-16; abogado del diablo: 11 hallazgos aplicados en «Cambios de la Parada 1»; 6 precisiones de la 2.ª vuelta aplicadas) |
| Números | propuesta 0045 (reservada); ADR 0068 (ya existe, se completa en F6); migración provisoria a reservar en F3 (`NNNN_carteles_contenido_neto`) |
| Commit base | 0efa0f42ac69b6e72869ded7ebf68facea5f47ca |
| Etapa | PC-6 |
| Marcas | [Bloquea]: propuesta 0043 aprobada sin aplicar al maestro; propuesta 0045 (`COLA_CARTEL` en 7.2) pendiente del Dueño. [Persona]: primera impresión real del cartel (con T-PC5-03) |
| Modo | backend (nivel 4, autonomia.json) |
| Riesgo | alto (migración e importes en `shared/dinero`) |
| Diseño | no aplica (modo backend; la pantalla es T-PC5-03) |
| Revisores previstos | revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas, revisor-seguridad |

## Preguntas abiertas
- **Para el Dueño:** (1) aplicar al maestro la propuesta 0043 (aprobada el 2026-12-16): RF-16, 7.2 PRODUCTO (`contenido_milesimas`, `unidad_contenido`), sección 9 PC-6 y el CP nuevo; (2) decidir la propuesta 0045 (`COLA_CARTEL` en 7.2: cola propia de carteles, mismo ciclo que las etiquetas). Opción que tomaría: aprobar 0045 y aplicar las dos juntas. Alternativa: rechazar 0045 → se replanifica la cola (sin cola, imprimir o fallar).

## Decisiones tomadas en la tarea
- Las 12 decisiones de `02-plan.md` («Decisiones») aprobadas por el Dueño delegado tal como se propusieron (cola propia, rutas vedadas al Cajero sin PIN, límites de imagen, tamaños A4 a 300 dpi, lote 20 y 10 copias, lista armada por la pantalla, contenido neto G|ML solo productos por unidad, COMBO/CRUZADA sin precio por kg, «antes» con el precio vigente, % < 1 no se muestra, `cartel.pdf` se retira con T-PC5-03). (Dueño delegado)
- Cambios por el abogado del diablo: `version` de las partes que ata la imagen a la oferta, solo ACTIVA no vencida, `dos_por_uno` estricto, un `Enviar` por copia, duplicados por huella, redondeos en `shared/dinero`, tope de lista vigente 200, pruebas bit a bit del PDF, alfa sobre blanco, `MaxBytesReader` por ruta, 20 pendientes. (Dueño delegado)
- Baja del precio normal después de imprimir: fuera de alcance, va a `docs/ideas.md` en F6.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (`claude`, carril `c3`) | F0 | Inicio en `tarea/T-PC6-18` desde `0efa0f4` (modo backend, nivel 4). Propuesta 0043 sin aplicar al maestro: se hacen F1–F2 y se bloquea antes de F3 |
| 2026-12-16 | Claude Code (`claude`, `analista-requisitos`) | F1 | `01-analisis.md`: 11 huecos con opción conservadora |
| 2026-12-16 | Claude Code (`claude`, `arquitecto`) | F2 | `02-plan.md` con contrato completo, 3 tandas, riesgo alto |
| 2026-12-16 | Claude Code (`claude`, delegado + abogado del diablo) | F2 | Parada 1: delegado APROBADO con 4 precisiones; abogado 11 hallazgos → «Cambios de la Parada 1»; propuesta 0045 escrita; 2.ª vuelta APROBADO con 6 precisiones aplicadas al plan |
| 2026-12-16 | Claude Code (`claude`, carril `c3`) | F2 | Bloqueada (motivo G) hasta que el Dueño aplique 0043 y decida 0045 |
