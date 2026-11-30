# Decisiones técnicas (ADR)

Cada decisión técnica que cambia algo del stack, del esquema, de un formato o de una regla de `CLAUDE.md` se registra acá como `NNNN-titulo.md`, con la plantilla `.agents/plantillas/adr.md`.

- Numeración: correlativa, sin saltos. Un ADR aceptado no se edita para cambiar la decisión: se escribe otro que lo reemplaza.
- Si la decisión cambia algo de `CLAUDE.md`, se actualiza `CLAUDE.md` y se corre `python3 scripts/agentes/generar.py`.

| Nº | Título | Estado | Tarea |
| :--- | :--- | :--- | :--- |
| 0001 | Interfaz de la PC (Tauri 2 o navegador en kiosco) | reservado, sin archivo todavía | T-PC1-08 |
| 0002 | Detección de transferencias (nombre fijado por el plan) | reservado, sin archivo todavía | T-PC2-01 |
| 0003 | Estructura del backend, variables `POS_*` y módulo `pos/backend` | aceptada (2026-11-29) | T-PC1-01 |
| 0004 | Dinero, cantidades y redondeos (`shared/dinero`) | aceptada (2026-11-29); punto de redondeo de efectivo reemplazado por la propuesta 0002 | T-PC1-02 |
| 0005 | Base SQLite, migraciones, outbox y auditoría | aceptada (2026-11-29) en su parte base; outbox y auditoría pendientes de la parte (b) | T-PC1-03 |
