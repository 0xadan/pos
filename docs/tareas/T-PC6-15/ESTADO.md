# Estado — T-PC6-15 Cobro de cuenta corriente sin pagos dobles

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación |
| Próximo paso | pruebas rojas, migración 0046, servicio y HTTP; después F4 |
| Plan aprobado | sí (Dueño delegado, 2026-12-15) |
| Commit base | 605c659 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4) |
| Riesgo | alto (cobros, migración) |
| Diseño | sin diseño (cobro: lo aprueba solo el Dueño) |
| Revisores previstos | alcance, datos, pagos, dinero, pruebas, fiscal, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- F1 y F2 los hizo la sesión principal (modo B); los revisores, el delegado y el abogado del diablo van como subagentes.
- Clave opcional hasta que la pantalla la mande; después, obligatoria (Dueño delegado).
- Abogado del diablo, 1 cambio aplicado: la clave es por cobro sin resolver, no por apertura del modal. También: la clave se busca antes de «fiado habilitado».

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (motor claude), carril c4 | F0–F2 | Inicio, análisis y plan |
