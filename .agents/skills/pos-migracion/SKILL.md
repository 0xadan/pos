---
name: pos-migracion
description: "Crea una migración SQL nueva y segura (numerada, solo hacia adelante, con tablas y columnas del modelo 7.2, índices únicos y protección de tablas de solo agregado) con su prueba de integración. Se invoca a pedido: /pos-migracion (Antigravity)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/migracion.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <qué cambia en el esquema, ej. 'tablas de turno de caja'>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Migración: <argumento>

1. Leé `.agents/skills/sqlite-migraciones/SKILL.md` y el modelo 7.2 del documento maestro.
2. Listá `backend/migrations/` y tomá el próximo número de tu árbol (`NNNN_descripcion.sql`, 4 dígitos). En un carril es provisorio: `carril.sh integrar` pone el definitivo y corrige las citas `NNNN_descripcion` y «migración NNNN». **Nunca edites una migración existente**: si una está mal, se corrige con otra nueva.
3. Escribí la migración:
   - Nombres de tablas y columnas iguales a 7.2; importes `INTEGER NOT NULL` en centavos.
   - Maestros con `created_at`, `updated_at`, `deleted_at`; registros con `created_at`.
   - Índices únicos (parciales para "entre activos").
   - Trigger que impide `DELETE` en tablas de solo agregado y `UPDATE` en `log_auditoria`/`historial_precio`.
4. Prueba de integración: aplica todas las migraciones sobre una base temporal, verifica el esquema y que el runner rechaza una migración aplicada modificada (checksum).
5. Si la migración agrega algo que 7.2 no tiene → ADR (`decision`) y avisá al Dueño.
6. Revisión con `revisor-datos`.
