# Estado — T-PC5-03 Carteles A4/PDF

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Persona] (primera impresión real en la TM-T20II) |
| Próximo paso | Ninguno; el Dueño imprime un cartel en la TM-T20II y mira el orden de los modelos y el formato de importes (06-cierre.md) |
| Plan aprobado | backend: sí (Dueño delegado, 2026-12-15); pantalla: sí (Dueño delegado, 2.ª vuelta, 2026-12-17; punto «Lista de las elegidas» en PARAR → propuesta 0052) |
| Commit base | 7924eadaa4e2bfceac8fb6d39bca8a4002e78836 (backend); pantalla: 6eedd0a15f4d181767bfc2bf2781993fc1b991e3 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | frontend (nivel 4, carril c2); backend cerrado en modo backend |
| Riesgo | medio (pantalla + Partes con precio por producto; 0052 salió por B) |
| Diseño | aprobado (Dueño, 2026-12-16) — 15 artboards, ../pos-rediseno/bocetos/T-PC5-03/; todos los formatos, ADR 0068 |
| Revisores | alcance, caja, dinero y pruebas (F4 del backend y la pantalla), diseñador (comparación), verificador; Dueño delegado en Paradas 1 y 2 y en el cierre |

## Preguntas abiertas
- Ninguna (la propuesta 0052 se resolvió: ver «Decisiones tomadas en la tarea»).

## Decisiones tomadas en la tarea
- (Dueño, 2026-12-17) Propuesta 0052 → **alternativa B**: se saca el botón «Lista de ofertas» de la barra de selección; queda solo el de la cabecera (todas las vigentes). Sin migración ni cambio al maestro; el riesgo vuelve a medio. Las elegidas se siguen imprimiendo como carteles en lote. La tarea ya puede cerrar sin esperar más respuestas.
- Huecos con la opción conservadora (a confirmar por el Dueño delegado en F2): PDF propio con la biblioteca estándar (sin dependencias nuevas, con ADR), una oferta por página A4 vertical, sin foto ni logo, encabezado con el nombre de `config/comercio.json`, se genera aunque la oferta no esté vigente, sin PIN ni auditoría.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F0 | Inicio. `backend/internal/ofertas` vacío y sin tabla `oferta`: la hace T-PC5-01 (carril c2, en curso). |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F1 | 01-analisis.md: RF-16 sin CP ni escenario propio; endpoint PDF con escritor propio; necesita la oferta de T-PC5-01 → bloqueo motivo B. |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F2 | T-PC5-01 ya en main: merge main en la rama y arranca el plan. |
| 2026-12-15 | Dueño delegado | F2 | 1.ª vuelta CAMBIOS (sacar «Antes» tachado: no lo pide RF-16; idea a docs/ideas.md); 2.ª vuelta APROBADO. ADR 0061 reservado. |
| 2026-12-15 | Claude Code (carril c2, autónomo) | F3–F5 | Pruebas primero, implementación, revisión (1 importante corregido), verificación: make test y make lint verdes. |
| 2026-12-15 | Dueño delegado | F7 | Cierre APROBADO; cerrada salvo [Frontend]. |
| 2026-12-17 | Claude Code (motor claude, carril c2, autónomo) | F0 | Retomada en modo frontend desde main 6eedd0a; zona pantalla-carteles tomada. La vista Ofertas no existe todavía: la hace T-PC5-01 (c3, en F2) |
| 2026-12-17 | Claude Code (motor claude, arquitecto) | F2 | 02-plan-pantalla.md: 3 tandas (piezas propias; backend: retiro de cartel.pdf + precio por producto en Partes; integración en Ofertas tras T-PC5-01). Letra Liberation 2.1.5 OFL |
| 2026-12-17 | Dueño delegado | F2 | 1.ª vuelta CAMBIOS (fiambrería con precio por kilo, Serif Italic, prueba RN-15 y Esc/Alt+V, lista de elegidas en PARAR → propuesta 0052); 2.ª vuelta APROBADO |
| 2026-12-17 | Claude Code (motor claude, carril c2, autónomo) | F3 | Retomada tras corte: Tanda 2 terminada (retiro de cartel.pdf, precio normal e importe por producto en Partes y en Version); go test de ofertas, compras_ia y permisos en verde |
| 2026-12-17 | Claude Code (motor claude, carril c2) | F3 | e2e carteles-raster.spec.ts 4/4 en Chromium con la CSP del backend: la letra en data URL anda, no se toca la CSP. Tres dev-frontend en paralelo: moldes 80 horizontal/tira, moldes A4/fiambre/lista, modal + modelos + estado |
| 2026-12-17 | Claude Code (motor claude, carril c2) | F3 | Tanda 1 completa: moldes, modal, lote, lista, modelos y estado; make test-frontend verde (Vitest 4201, eslint, svelte-check 0). Diferencias con el lienzo en 03-pantalla.md. Zona pantalla-ofertas ocupada (T-PC5-01) y T-PC5-01 sin integrar: queda esperando |
| 2026-12-17 | Claude Code (motor claude, carril c2, autónomo) | F3–F5 | Retomada tras corte: tanda 3 hecha, el diseñador comparó (1 bloqueante + 7 importantes) y todo quedó corregido; fiambre de a 4 dibujado; make test, make lint, make test-frontend y e2e de carteles, ofertas y gestión en verde. Pasa a Dueño delegado (cierre) |
