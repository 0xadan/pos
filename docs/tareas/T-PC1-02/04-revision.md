# Revisión — T-PC1-02 Dinero y cantidades

## Ronda 1

| # | Revisor | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | revisor-dinero | BLOQUEANTE | `Prorratear`: al redondear cada parte (mitad lejos de cero), el resto puede invertir el signo de la parte del ítem mayor (`-3` entre seis de `1` → `[2,-1,-1,-1,-1,-1]`). RN-08 | Propuesta: truncar las partes y dar el resto al mayor. Corregido (decisión del Dueño) y verificado en ronda 2 |
| 2 | revisor-dinero | IMPORTANTE | Faltan ADR 0004 y CHANGELOG | Corresponden a F6 |
| 3 | revisor-dinero | MENOR | `MultiplicarDividir` pública con `int64` sueltos | Queda como en el plan aprobado; justificar en ADR 0004 |
| 4 | revisor-alcance | MENOR | Vectores `±MaxInt64`/`MinInt64` no se leen exactos en TS | Anotar en ADR 0004 que TS los excluye |
| 5 | revisor-alcance | MENOR | RF-40 no recoge la excepción "menor que el múltiplo" | F6: propuesta en `docs/propuestas/` |

Veredictos: revisor-alcance APROBADO; revisor-dinero CAMBIOS REQUERIDOS.

## Ronda 2
revisor-dinero: APROBADO.

| # | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| 6 | MENOR | Al truncar, el ítem mayor puede recibir hasta n−1 centavos de resto | Anotar en ADR 0004 |

## Corrección 0002
- revisor-alcance: APROBADO. MENORES: dejar escrita en el plan (T-PC1-20) la regla "solo precios calculados, aumento en `$` no se redondea"; marcar como reemplazados los textos viejos del registro; textos inconsistentes en AGENTS.md, docs/agentes/GUIA.md, docs/agentes/OBSERVACIONES.md, copias generadas del rol y la skill.
- revisor-dinero: código sin hallazgos; IMPORTANTES de documentación (ADR 0004, CHANGELOG, plan T-PC1-02/T-PC1-16). MENORES: ESTADO.md y fila 12 de la bitácora.
- Resolución: todo es documentación; se corrige en F6 antes de la verificación final.
