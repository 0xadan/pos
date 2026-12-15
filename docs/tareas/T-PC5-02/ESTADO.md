# Estado — T-PC5-02 Diseñador de imagen

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan en curso |
| Próximo paso | Arquitecto escribe 02-plan.md (contrato de la API sobre 0039_ofertas) y Parada 1 con el Dueño delegado |
| Plan aprobado | no |
| Commit base | 7924eadaa4e2bfceac8fb6d39bca8a4002e78836 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c1) |
| Riesgo | (se anota al terminar F2) |
| Diseño | no aplica (modo backend; pantalla diferida) |
| Revisores previstos | revisor-alcance, revisor-datos, verificador |

## Preguntas abiertas
- Motivo B: la parte de backend (datos para dibujar, texto propuesto, registrar `publicada_en`) lee y escribe la oferta de T-PC5-01, que todavía no tiene código ni migración reservada. Opciones: (a) esperar a T-PC5-01 y seguir (la que tomo); (b) inventar un esquema propio (descartada: chocaría con su migración).

## Decisiones tomadas en la tarea
- Huecos del análisis con la opción conservadora (a confirmar por el Dueño delegado en F2): texto por plantilla sin IA (la IA es T-PC6-09); `imagen_path` NULL (la imagen se dibuja en el frontend y no se sube); se registra la publicación con un POST explícito, sin PIN; logo de `config/comercio.json` o sin logo.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F0 | Inicio. `backend/internal/ofertas` vacío y sin tabla `oferta`: la hace T-PC5-01 (carril c2, en curso). |
| 2026-12-15 | analista-requisitos | F1 | 01-analisis.md: backend chico (GET datos de publicación, POST publicada); necesita la tabla `oferta` de T-PC5-01 → bloqueo motivo B. |
| 2026-12-15 | Claude Code (carril c1, autónomo) | F1→F2 | T-PC5-01 integrada en main: `git merge main` sin conflictos y `cola.py desbloquear`. Ojo: el trigger `oferta_estados` aborta cualquier UPDATE sobre una oferta FINALIZADA (afecta registrar `publicada_en`). |
