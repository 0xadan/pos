# Estado — T-PC1-08 Frontend base, WebSocket y decisión de interfaz

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (medición [Persona] movida a T-PC1-26) |
| Próximo paso | Ninguno; la medición se completa en T-PC1-26 |
| Plan aprobado | sí (2026-12-01) |
| Commit base | 8849bc9611cc9cb7de494a7c675018d9109a525b |
| Etapa | PC-1 |
| Marcas | [Persona]: medir RAM en la PC del local (RNF-02) y verificar teclas sección 5 en Tauri y kiosco (RNF-16) / [Bloquea]: pendiente 9 |
| Revisores previstos | revisor-alcance, verificador, revisor-caja, revisor-seguridad |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Pendiente 9 resuelto por el Dueño (aprox.): PC todo en uno con pantalla táctil, procesador de entrada, 8 GB de RAM, disco HDD. Las mediciones reales siguen siendo [Persona].
- Huecos 1-3 resueltos por el Dueño: (1) RAM medida con pantalla de prueba de 50 ítems simulados, re-medir en T-PC1-26; (2) Caja PC se empareja una vez con el PIN del Dueño y guarda token de dispositivo; (3) emparejar es acción RN-21: PIN + auditoría. Hueco 15 (versiones) se aprueba en la parada 1.
- CSV de ventas de StarPOS sin versionar: quedan fuera de esta tarea y de su commit.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-01 | Claude Code | F0 | Inicio. Dependencias T-PC1-01..07 tildadas. `git status`: 4 CSV de StarPOS sin versionar (previos a la tarea). No existe `frontend/` ni `docs/decisiones/0001-interfaz-pc.md`. |
| 2026-12-01 | Claude Code | F0 | Dueño informa datos de la PC (pendiente 9). Se sigue a F1. |
| 2026-12-01 | Claude Code | F1 | Análisis hecho (01-analisis.md) e investigación de APIs; huecos 1-3 resueltos. Pasa a F2. |
| 2026-12-01 | Claude Code | F2 | 02-plan.md completo (arquitecto + qa-pruebas). Parada 1. |
| 2026-12-01 | Claude Code | F2 | Dueño aprobó el plan tal cual (TS 6.0.3, e2e-semilla con -tags e2e, resto de recomendaciones). Pasa a F3. |
| 2026-12-01 | Claude Code | F3 | qa-pruebas: pruebas rojas de la parte (a) escritas (40 Go, 33 Vitest, 4 Playwright). Siguiente: dev-backend. |
| 2026-12-01 | Claude Code | F3 | dev-backend (a) en verde: go test -race ./... y -tags e2e, vet, staticcheck. Siguiente: dev-frontend (a). |
| 2026-12-01 | Claude Code | F3 | dev-frontend (a) en verde: Vitest 33, Playwright 4, make test, make lint, make test-e2e, make build. Siguiente: revisión de la parte (a) o parte (b). |
| 2026-12-01 | Claude Code | F3 | dev-frontend (a) en verde: make test, lint, test-e2e (Playwright 4/4), build. Pasa a la parte (b). |
| 2026-12-01 | Claude Code | F3 | qa-pruebas: pruebas rojas de la parte (b) escritas (4 Vitest, 2 specs Playwright con 5 pruebas, medir-ram_test.sh con /proc falso). Siguiente: dev-frontend (b). |
| 2026-12-01 | Claude Code | F3 | qa-pruebas: pruebas rojas de (b) listas. Siguiente: dev-frontend (b). |
| 2026-12-01 | Claude Code | F3 | dev-frontend (b) en verde (Vitest 397, Playwright 9, shell 9; make test/lint/test-e2e/build). Pasa a F4. |
| 2026-12-01 | Claude Code | F4 | Revisión ronda 1 consolidada en 04-revision.md; 0 bloqueantes, 4 importantes. Vuelve a F3 para corregir. |
| 2026-12-01 | Claude Code | F4 | Ronda 2: caja y seguridad APROBADO; datos corregido. Pasa a F5. |
| 2026-12-01 | Claude Code | F5 | Verificación en verde (Go 2070, Vitest 498, Playwright 10, traza 3/3). Pasa a F6. |
| 2026-12-01 | Claude Code | F6 | CHANGELOG y 06-cierre.md listos. Parada 2. |
| 2026-12-01 | Claude Code | F7 | Dueño aprobó el commit de (a)+(b). Tarea sin tildar: falta [Persona] (RNF-02, RNF-16). |
| 2026-12-01 | Claude Code | F7 | Dueño no pudo hacer la parte (c), eligió Tauri 2 provisorio y pidió tildar. Medición movida a T-PC1-26. |
