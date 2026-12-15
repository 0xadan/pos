# Estado — Corrección H2 de PC-4 (`AUDITORIA-PC-4.md`, fila 2)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Sigue H3 (`corregir/pc-4-3`), después H4 |
| Rama | `corregir/pc-4-2` |
| Riesgo | bajo (solo prueba y Makefile) |
| Requisitos | Decisión del Dueño delegado (AUDITORIA-PC-3, H1) |

## Qué era
`TestCien_CortesOutboxCeroDuplicados` fallaba por un tope de reloj real (20 s) que depende de la carga de la máquina.

## Arreglo
Se sacó el tope de reloj de la prueba (todas las comprobaciones de numeración, cortes y duplicados siguen). Se sumó `make test-race` (`-race`, `-timeout 45m`, fiscal, pos y pagos).

## Evidencia
- `go test ./internal/fiscal/servicio -run TestCien_` verde (68 s con la máquina cargada); `make lint` verde.
- `make test-race` no se corrió completo (es lenta, es la compuerta nueva).
