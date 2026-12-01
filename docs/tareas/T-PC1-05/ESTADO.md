# Estado — T-PC1-05 Catálogo y proveedores

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | ninguno (siguiente tarea del plan: T-PC1-06) |
| Plan aprobado | sí (2026-11-30, con las resoluciones 1–14 de 02-plan.md) |
| Commit base | 8fb6c91 (parte a), a2c2984 (parte b) |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, verificador, revisor-datos, revisor-dinero, revisor-seguridad (a confirmar en F2) |

## Preguntas abiertas
- Dueño: tope máximo de importes y de unidades por pack, antes de T-PC1-06 (06-cierre.md, pendiente 1 de la parte b).
- Dueño: ¿se agrega una tarea para la pantalla de Proveedores? Hoy no está en el plan.

## Decisiones tomadas en la tarea
- Dueño 2026-11-30: rubros Almacén, Fiambrería, Panadería y Verdulería; una categoría homónima en cada uno más "General" en Almacén.
- Dueño: genéricos 01–06 con margen estimado 30% (3000 pb) provisorio. Rubros: 01 Fiambrería; 02, 03 Panadería; 04 Verdulería; 05, 06 Almacén.
- Dueño: `referencia` opcional.
- Dueño (parte b): el cambio de precio de pack queda solo en la auditoría, sin historial. `0002` no cambia por esto.
- Dueño (parte b): quitar o mover un código con precio de pack se audita.
- Dueño (parte b): no se carga ni se mueve un código hacia un producto dado de baja; quitarle códigos sí se puede.
- Orquestador (parte b, por defecto): proveedor dado de baja responde 409 `padre_inactivo` con mensaje propio «El proveedor está dado de baja.»; CUIT valida dígito verificador (no prefijos) y puede repetirse; sin GET de códigos por ahora (T-PC1-10/20).
- Delegado por el Dueño en el cierre: cambiar las unidades de un pack con precio se audita; cambiar el pack en un producto dado de baja se permite.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-11-30 | Claude Code | F0 | Inicio. T-PC1-01 a 04 tildadas; árbol limpio. |
| 2026-11-30 | Claude Code | F1 | 01-analisis.md (resumen del analista). Parada por 3 preguntas. |
| 2026-11-30 | Claude Code | F2 | Preguntas respondidas; arranca el plan. |
| 2026-11-30 | Claude Code | F2 | 02-plan.md completo. Parada 1. |
| 2026-11-30 | Claude Code | F3 | Plan aprobado por el Dueño. Empieza parte a. |
| 2026-11-30 | dev-backend | F3 | Parte a implementada (retomada después del corte por límite de uso). `make test` y `make lint` en verde. Bitácora en 03-implementacion.md. |
| 2026-11-30 | Claude Code | F4 | Parte a implementada (make test y lint en verde). Arranca la revisión. |
| 2026-11-30 | Claude Code | F4 | Alcance: 1 IMPORTANTE (falta_dueno no mira pin_hash). Dinero: 1 IMPORTANTE (CambiarPrecios pisa el costo). Faltan datos y seguridad. |
| 2026-11-30 | dev-backend | F3 | Correcciones de la revisión de la parte a, ronda 1 (hallazgos 1, 2 y 4–8), con la prueba en rojo primero. `make test` y `make lint` en verde. |
| 2026-11-30 | Claude Code | F5 | Revisión cerrada en 2 rondas. |
| 2026-11-30 | Claude Code | F7 | Parte a verificada y documentada. Parada 2. |
| 2026-11-30 | Claude Code | F7 | Dueño aprobó. Commit de la parte a, sin tildar. |
| 2026-11-30 | Claude Code | F3 | Retomada parte b (retomar). Árbol limpio y `make test` en verde. Pregunta: precio de pack en el historial. |
| 2026-11-30 | dev-backend | F3 | Parte b implementada (códigos con pack, proveedores, `proveedor_id`, resolución 3, sin `Repositorio.base`). `make test` y `make lint` en verde. Bitácora en 03-implementacion.md. |
| 2026-11-30 | dev-backend | F3 | Correcciones de la revisión de la parte b (1–5). `make test` y `make lint` en verde. |
| 2026-11-30 | Claude Code | F5 | Revisión de la parte b: una ronda, sin bloqueantes. Hallazgos MENORES corregidos o pendientes (04-revision.md). |
| 2026-11-30 | documentador | F6 | Cierre de la parte b: ADR 0007 y su fila en el índice (criterios de destino y auditoría del pack), CHANGELOG revisado, 06-cierre.md con la sección de la parte b. |
| 2026-11-30 | Claude Code | F7 | Parte b verificada y documentada. Parada 3 (cierre). Sin tildar ni commitear. |
| 2026-11-30 | Claude Code | F7 | Dueño aprobó. Auditoría de unidades (prueba en rojo primero), tarea tildada y commit de la parte b. |
