# Estado — T-PC4-07 Antigüedad del fiado y saldo vencido

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tanda 1 (clientes) |
| Próximo paso | Tanda 1: pruebas rojas (qa-pruebas) y luego dev-frontend |
| Plan aprobado | sí (Dueño delegado, vuelta 2; abogado del diablo: 10 cambios aplicados) |
| Commit base | 7066a0f7894a6bab3c3e80e8751ea6567143eb0e |
| Etapa | PC-4 |
| Marcas | [Frontend] pendiente (modo backend) |
| Modo | frontend (nivel 4) |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-15): 11 artboards en ../pos-rediseno/bocetos/T-PC4-07/; referencia para programar y comparar: ../pos-rediseno/almacen/project/ (estilo Almacén, mismo nombre) |
| Revisores previstos | revisor-alcance, revisor-caja, revisor-pruebas, disenador (trabajo C, comparación), verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Texto wa.me del recordatorio con vencido aprobado (Dueño delegado): «Hola Juan Pérez, te recordamos tu saldo actual en cuenta corriente: $6.000. Tu cuenta tiene $3.000 vencidos.»

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code (carril c2) | F0 | Inicio; T-PC4-02 y T-PC4-03 sin tildar (no son dependencia declarada de esta tarea) |
| 2026-12-14 | Claude Code (carril c2) | F1-F2 | Análisis, plan y aprobación delegada hecha. Bloqueo: el runner exige migraciones contiguas y la 0035 (T-PC4-02) no está en main |
| 2026-12-15 | Claude Code (carril c1) | F3-F7 | Pruebas, backend, revisión (1 ronda), docs, make test/lint verdes; integrada |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F2 | Retomada en modo frontend; zona pantalla-clientes tomada; caja (T-PC4-02) y pantalla-configuracion (T-PC4-03) ocupadas: tandas 2 y 3 esperan |
| 2026-12-17 | Claude Code (carril c3) | F2 | Plan de pantalla aprobado (Dueño delegado, CAMBIOS → 3 puntos aplicados, aprobado sin otra vuelta; texto wa.me aprobado). Abogado del diablo: 8 puntos aplicados (plan v2) |
