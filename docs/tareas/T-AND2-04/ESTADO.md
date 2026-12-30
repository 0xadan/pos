# Estado — T-AND2-04 Vender sin sistema

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — backend terminado (tandas 1 a 3); faltan láminas y tandas 4 y 5 |
| Próximo paso | Láminas del celular (`docs/diseno/android/04h-pantallas.html`) y de la PC; después la tanda 4. Detalle en `03-implementacion.md` |
| Plan aprobado | sí (por delegación, 2026-12-30) |
| Commit base | 22e1e1dd5c82bcd44e72dc4353befd8db0acd9a8 |
| Etapa | AND-2 |
| Marcas | [Persona]: QR suelto, Point sin vincular y celular real · [Bloquea]: ninguna |
| Riesgo | alto |
| Diseño | faltan las láminas (después del backend) |
| Revisores previstos | alcance, dinero, pagos, fiscal, datos, seguridad, caja, pruebas, diseñador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Ver `01-analisis.md` (huecos), `02-plan.md` y `docs/tareas/DELEGADO-20261230.md`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-30 | Claude Code | F3 | Backend, ADR 0149, propuesta 0178 (v3.54) y documentación. Sin revisores todavía: van en F4 sobre todo el diff desde el commit base |
| 2026-12-30 | Claude Code | F0–F2 | Análisis y plan en modo B. Las dependencias están cerradas salvo [Persona] |
