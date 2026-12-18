# Estado — T-PC6-18 Carteles de ofertas con los modelos del Dueño

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Persona] |
| Próximo paso | [Persona] primera impresión real en la TM-T20II |
| Plan aprobado | sí (Dueño delegado, 2.ª vuelta, 2026-12-16; abogado del diablo: 11 hallazgos aplicados en «Cambios de la Parada 1»; 6 precisiones de la 2.ª vuelta aplicadas) |
| Números | propuesta 0045 (reservada); ADR 0068 (ya existe, se completa en F6); migración provisoria 0055 (`0055_carteles_contenido_neto`); CP nuevo de 0043 = CP-73 |
| Commit base | 0efa0f42ac69b6e72869ded7ebf68facea5f47ca |
| Etapa | PC-6 |
| Marcas | Propuestas 0043 y 0045 aplicadas al maestro (v3.12). [Persona]: primera impresión real del cartel (con T-PC5-03) |
| Modo | backend, y frontend para la pantalla (nivel 4, autonomia.json) |
| Riesgo | alto (migración e importes en `shared/dinero`) |
| Diseño | aprobado (Dueño, 2026-12-16) — 18 artboards, ../pos-rediseno/bocetos/T-PC6-18/ |
| Revisores | revisor-alcance, revisor-datos, revisor-dinero, revisor-pruebas, revisor-seguridad |

## Preguntas abiertas
- Ninguna (0043 y 0045 aplicadas en main, maestro v3.12). Antes: (1) aplicar al maestro la propuesta 0043 (aprobada el 2026-12-16): RF-16, 7.2 PRODUCTO (`contenido_milesimas`, `unidad_contenido`), sección 9 PC-6 y el CP nuevo; (2) decidir la propuesta 0045 (`COLA_CARTEL` en 7.2: cola propia de carteles, mismo ciclo que las etiquetas). Opción que tomaría: aprobar 0045 y aplicar las dos juntas. Alternativa: rechazar 0045 → se replanifica la cola (sin cola, imprimir o fallar).

## Decisiones tomadas en la tarea
- Mensajes fuera del contrato (F3): PDF sin versión → 400 «Falta la versión del cartel N.»; base64/PNG roto → 400 `imagen_invalida` «El cartel N no es un PNG válido.». (Dueño delegado, a confirmar en la Parada 2)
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
| 2026-12-16 | Claude Code (`claude`, carril `c1`) | F3 | Retomada: main trae 0043 y 0045 aplicadas (v3.12); merge de main; migración provisoria 0055; CP-73 |
| 2026-12-16 | Claude Code (`claude`, carril `c1`) | F3 | Tanda 1 y bibliotecas commiteadas (bb25806); tandas 2 y 3 (`dev-backend`): cola `cola_cartel`, 5 rutas de `/api/carteles` (7 en total), PDF; reintento de oferta vencida da `oferta_no_imprimible` (contrato) |
| 2026-12-16 | Claude Code (`claude`, carril `c1`) | F4 | Ronda 1 lanzada: alcance, datos, dinero, pruebas, seguridad (commit 7e8fcbc + reintento con `oferta_no_imprimible`) |
| 2026-12-16 | Claude Code (`claude`, carril `c1`) | F4 | Ronda 1: sin bloqueantes; 2 importantes corregidos (topes contra desborde en `partes.go`; doble clic a 10 s justos); `04-revision.md` |
| 2026-12-16 | Claude Code (`claude`, carril `c1`) | F5 | make test (105 Go, 3669 Vitest, 71 Python), make lint, make test-e2e entera 463 OK, guardarraíles 0/0, trazabilidad 1/1 |
| 2026-12-16 | Claude Code (`claude`, `documentador`) | F6 | CHANGELOG, ADR 0068, CLAUDE.md, skill escpos, ideas, FRONTEND-PENDIENTE, 06-cierre |
| 2026-12-16 | Claude Code (`claude`, Dueño delegado) | F7 | Parada 2: APROBADO; mensajes extra del PDF aceptados. Cierre `salvo [Frontend]` y `[Persona]`, sin tildar |
| 2026-12-18 | Claude Code (`claude`, carril `c2`) | F3–F7 pantalla | Retomada: ficha con contenido neto y cola de Alt+E; revisores alcance y caja, disenador (7 de 9 corregidos); e2e 25/25 + 20/20; Dueño delegado: APROBADO (tras destildar por la [Persona] pendiente) |
