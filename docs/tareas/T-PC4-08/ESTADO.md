# Estado — T-PC4-08 Notas para el turno siguiente

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada (pantalla; cierre aprobado por el Dueño delegado, 2026-12-17) |
| Próximo paso | Nada. |
| Plan aprobado | sí (Dueño delegado, motivo A, 2026-12-15) |
| Cierre aprobado | sí (API: Dueño delegado, 2026-12-15; pantalla: Dueño delegado, 2026-12-17) |
| Commit base | 3eea72a |
| Etapa | PC-4 |
| Modo | backend (API) · frontend nivel 4, delegado (pantalla) |
| Riesgo | normal |
| Revisores | API: alcance, datos · Pantalla: alcance, caja, comparación de diseño (1 ronda) |
| Diseño | aprobado (Dueño, 2026-12-15; me delegó las preguntas abiertas) — 16 artboards en ../pos-rediseno/bocetos/T-PC4-08/ |

## Decisiones (Dueño delegado)
- (2026-12-17) Plan de pantalla APROBADO. Decisiones del plan: banda solo con notas creadas antes de la apertura; recarga con turno abierto; Enter = «Dejar nota». Precisiones F3: (a) la N de «Ver las N» y «N notas» es la cuenta de la banda (anteriores a la apertura), el menú usa el total de pendientes; (b) una ráfaga del lector en «Nueva nota» no guarda la nota (e2e paso 8); (c) saltos de línea pegados pasan a espacios; (d) diferencias de `CajaAvisoTrasNotas` y `CajaNotasConCliente` (sin salud ni vencidos) se listan al cierre.
Cualquier operador deja y marca notas sin PIN; sin auditoría extra (la fila guarda usuario y hora); se pueden dejar con el turno cerrado; sin edición ni desmarcado. Ver `01-analisis.md`.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c2) | F0-F7 | Implementado con lint y make test verdes; integración frenada por el hueco 0036 |
| 2026-12-15 | Claude Code (carril c1) | F4-F7 | Merge de main (0036), make test y lint verdes, revisión alcance y datos (solo menores), CHANGELOG ordenado, cierre APROBADO por el Dueño delegado; integrada |
| 2026-12-17 | Claude Code (motor claude, carril c1, modo frontend) | F0–F2 | Rama `tarea/T-PC4-08` desde main `3d5dfe6f`. Zona `caja` tomada. Arquitecto escribe el plan de pantalla. |
| 2026-12-17 | carril c1 | F2–F3 | Plan de pantalla aprobado por el Dueño delegado. Pruebas Vitest tanda 1 escritas (rojas: 15 + 2 archivos sin módulo). |
| 2026-12-17 | carril c1 | F3 | Tanda 1 hecha (043a0b13, make test-frontend 3994 verde). e2e y capturas rojas (d4e6cb0e). Tanda 2 (banda, botón, menú, modales) en implementación. |
| 2026-12-17 | carril c1 | F4–F7 | Revisión (alcance, caja) sin importantes de código; comparación 13/16 iguales, 3 corregidas. make test, lint verdes; e2e entera 516/516 (lista del menú en caja-diseno-estados actualizada). Cierre APROBADO por el Dueño delegado. |
