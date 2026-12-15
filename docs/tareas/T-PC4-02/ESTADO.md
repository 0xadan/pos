# Estado — T-PC4-02 Usuarios Cajero, roles y cambio de operador

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tanda 1 hecha (dominio shared + migración 0035) |
| Próximo paso | F3 tanda 2: rutas /api/operador y /api/usuarios*, shared/permisos (vedadas+filtro de costos), main.go; con pruebas primero (qa-pruebas) y luego dev-backend. Después tanda 3 (módulos). Reservado: migración 0035, ADR 0052, zona cobro tomada |
| Plan aprobado | sí (Dueño, 2026-12-14) |
| Commit base | b929cb730fb86216e77d3b288cce22d06139bead |
| Etapa | PC-4 |
| Marcas | ninguna |
| Modo | backend (autonomía nivel 2: el plan lo aprueba el Dueño) |
| Riesgo | (se anota al terminar F2) |
| Revisores previstos | revisor-alcance, verificador, revisor-seguridad, revisor-datos |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño) Plan aprobado con los supuestos 1 a 15 tal como están. La sección «Plan de pruebas» de 02-plan.md estaba vacía: qa-pruebas la completa al empezar F3, antes de implementar.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code (carril c1, modo autónomo) | F0 | Inicio. Rama `tarea/T-PC4-02` desde main `b929cb7`. Sin dependencias pendientes ni marcas. |
| 2026-12-14 | carril c1 | F3 | Tanda 1 hecha: pruebas + implementación en verde (go test ./...). 3 pruebas viejas ajustadas (servicio_test x2, esquema_test). Plan de pruebas completo en 02-plan.md. |
