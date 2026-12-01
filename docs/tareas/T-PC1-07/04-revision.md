# Revisión — T-PC1-07

## Ronda 1 (2026-12-01)
| Revisor | Veredicto |
| :--- | :--- |
| revisor-alcance | APROBADO |
| revisor-seguridad | APROBADO |
| revisor-datos | CAMBIOS REQUERIDOS |

| Nivel | Hallazgo | Resolución |
| :--- | :--- | :--- |
| IMPORTANTE (seguridad) | Gemini registra con `slog.Default()`, fuera del filtro de secretos | Corregir: inyectar el logger |
| IMPORTANTE (datos) | 200 ítems en aplicar no entran en 64 KiB | Corregir: máximo 100 (= tope de sugerir), con prueba del peor caso. Cambia el contrato del plan (decisión del orquestador; se informa al Dueño en el cierre) |
| IMPORTANTE (datos, seguridad) | Falta ADR 0009 (tabla `secreto` sin `deleted_at`, `DELETE`, AAD) | F6 |
| IMPORTANTE (alcance) | Desvíos visibles sin aprobación (clave antes que PIN; `marca:""` inválida; repetido → 400; `limite` 1–100) | Se aprueban en la parada de cierre |
| MENOR (seguridad) | `endpoint` solo exige `https://` | Queda como riesgo en ADR 0009 |
| MENOR (seguridad) | `main.go`: guardar `len(os.Args) >= 2` en el caso `llm-clave` | Corregir |
| MENOR (alcance) | Falta fila de desvío de `ValidarSugerencias`; comentario "parte (b)" en `servicio.go` | Corregir |
| MENOR (datos) | Documentar que lectura y escritura van en la misma transacción; `EqualFold` vs `NOCASE` | Corregir con comentarios |

## Ronda 2
- revisor-seguridad: APROBADO.
- revisor-datos: APROBADO. Menor (plan decía 1–200): anotado en «Ajustes» de `02-plan.md`.
