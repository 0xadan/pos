# Estado — T-PC5-03 Carteles A4/PDF

| Campo | Valor |
| :--- | :--- |
| Fase actual | F1 — bloqueada (motivo B: espera T-PC5-01) |
| Próximo paso | Cuando T-PC5-01 esté integrada en main (tabla `oferta`, dominio y API): `git merge main` en esta rama, `cola.py desbloquear T-PC5-03` y seguir con F2 (plan con «Contrato de la API» `GET /api/ofertas/{id}/cartel.pdf` sobre el esquema real de T-PC5-01 y ADR del escritor PDF propio con la biblioteca estándar) |
| Plan aprobado | no |
| Commit base | 7924eadaa4e2bfceac8fb6d39bca8a4002e78836 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c3) |
| Riesgo | (se anota al terminar F2; se espera bajo: no toca cobros ni fiscal) |
| Diseño | no aplica (modo backend; pantalla diferida) |
| Revisores previstos | revisor-alcance, revisor-dinero, verificador |

## Preguntas abiertas
- Motivo B: el cartel necesita la oferta de T-PC5-01 (sin código ni migración todavía). Opciones: (a) esperar a T-PC5-01 (la que tomo); (b) escritor PDF suelto sin oferta (descartada).

## Decisiones tomadas en la tarea
- Huecos con la opción conservadora (a confirmar por el Dueño delegado en F2): PDF propio con la biblioteca estándar (sin dependencias nuevas, con ADR), una oferta por página A4 vertical, sin foto ni logo, encabezado con el nombre de `config/comercio.json`, se genera aunque la oferta no esté vigente, sin PIN ni auditoría.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F0 | Inicio. `backend/internal/ofertas` vacío y sin tabla `oferta`: la hace T-PC5-01 (carril c2, en curso). |
| 2026-12-15 | Claude Code (carril c3, autónomo) | F1 | 01-analisis.md: RF-16 sin CP ni escenario propio; endpoint PDF con escritor propio; necesita la oferta de T-PC5-01 → bloqueo motivo B. |
