# Estado — T-PC1-02 Dinero y cantidades

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | ninguno (siguiente: T-PC1-03). Propuesta 0001 pendiente de decisión del Dueño |
| Plan aprobado | sí (2026-11-29) |
| Commit base | 11eb7abc5bef715090781ac73124c4c845e0b227 |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-dinero, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Centavos `,00`: en pantalla se ocultan ($3.000); en impresos siempre ($3.000,00). (Dueño)
- Negativos: `-$30`, guion ASCII, en pantalla y ticket. (Dueño)
- Efectivo menor que el múltiplo: el Dueño no eligió opción; contestó que los precios van en saltos de $50 y más adelante de $100 por la inflación. Confirmado al aprobar el plan: no se redondea si el importe es menor que el múltiplo.
- Prorrateo: las partes se truncan hacia cero y el sobrante va al ítem de mayor importe (excepción a mitad lejos de cero solo en este paso). (Dueño)
- Huecos 4 a 11 de 01-analisis.md: se toma el criterio recomendado.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-11-29 | Claude Code | F0 | Inicio. Árbol limpio, T-PC1-01 tildada, sin bloqueos. |
| 2026-11-29 | Claude Code | F7 | Cierre aprobado por el Dueño; tarea tildada y commit. |
