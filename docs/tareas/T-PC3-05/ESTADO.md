# Estado — T-PC3-05 Validaciones al abrir el cobro

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tanda 2 (integración) |
| Próximo paso | Tanda 2a VERDE (migración 0021 + apertura en pos/servicio). Sigue 2b: fiscal/servicio (receptor al comprobante, TestFacturacion_*), refresco de condiciones (arca_condicion_iva), API aptitud-cobro + PrecargaInvalida, PUT rubros con PIN, Repartidor propaga tope_centavos, cablear ConTopeReceptor en main.go, mover lectura cuit_rubro de adaptadores/fiscal a fiscal/servicio |
| Plan aprobado | sí (Dueño delegado, 3.ª consulta; abogado: menores incorporados) |
| Commit base | 8afc8a706e6cb0323f583d104187e53075a63f5a |
| Etapa | PC-3 |
| Marcas | ninguna (T-PC2-08 [Persona] cerrada salvo Persona; no aporta resultado a esta tarea) |
| Revisores previstos | alcance, verificador, fiscal, datos, pagos, caja, dinero, pruebas, seguridad (Riesgo: alto) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Inicio |
| 2026-12-11 | Claude Code (autónomo) | F1-F2 | 01-analisis.md y 02-plan.md escritos; consultados Dueño delegado (fable) y abogado del diablo |
