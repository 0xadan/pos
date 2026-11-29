---
trigger: glob
description: Reglas al crear o tocar migraciones SQL
globs: "backend/migrations/**"
---

# Migraciones

- **Nunca editar una migración existente.** Un error se corrige con una migración nueva (`NNNN_descripcion.sql`).
- Nombres de tablas y columnas iguales al modelo 7.2 del documento maestro; importes `INTEGER NOT NULL` en centavos.
- Tablas de registro sin `DELETE` (trigger); `log_auditoria` e `historial_precio` sin `UPDATE`.
- Índices únicos de 7.2 (parciales "entre activos").
- Prueba de integración que aplica todo sobre una base temporal.
- Skill: `sqlite-migraciones`. Revisor: `revisor-datos`.
