# Estado — T-PC5-10 Asistente IA: consultas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación (plan aprobado) |
| Próximo paso | Tandas 1 a 7 del plan (migración 0045, dominio, herramientas, servicio, Gemini, HTTP, docs). Si 0042–0044 no están en main al integrar: bloquear con «espera la migración 0045 de T-PC5-10»... (la 0045 es mía; esperan las 0042–0044 de otras tareas) |
| Plan aprobado | sí (Dueño delegado, vuelta 2, 2026-12-15) |
| Commit base | 5b02f987b1aa8db152252e1ce189b668ea657e07 |
| Etapa | PC-5 |
| Marcas | ninguna (pantalla diferida: [Frontend]) |
| Modo | backend (nivel 4) |
| Riesgo | alto (migración, clave de IA, proveedor externo) — abogado del diablo hecho |
| Diseño | no aplica (modo backend) |
| Revisores previstos | revisor-alcance, verificador, revisor-datos, revisor-seguridad, revisor-pruebas, revisor-dinero |
| Reservas | migración 0045, ADR 0058 (asistente) y 0059 (function calling) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea (Dueño delegado)
- Cupo diario en ia.json (30), 6 pasos y 90 s fijos; Interactions stateless store:false; solo Dueño verificado; sin llave enviar_costos (costos van, RN-24 no los veda); doble flag; texto y resultados recortados guardados; respuesta síncrona sin WebSocket; pasos en la respuesta. Ajustes 1–9 en 02-plan.md.
- ADR 0058: anotar que el filtro de 7+ dígitos rechaza también un EAN-13 pegado; el total por medio sale, el efectivo esperado y el fondo nunca.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3) | F0–F2 | Análisis, plan, abogado del diablo y aprobación del delegado en 2 vueltas |
