# T-PC5-03 — Revisión (F4)

Revisores: revisor-alcance, revisor-dinero, revisor-pruebas (5 mutaciones a mano). Una ronda.

## Ronda 1
| Revisor | Hallazgo | Nivel | Estado |
| :--- | :--- | :--- | :--- |
| alcance | Sin bloqueantes ni importantes; ESTADO/plan desactualizados | MENOR | corregido (plan «aprobado», ESTADO al cierre) |
| dinero | Sin bloqueantes ni importantes. `FormatearPorcentaje` con pb negativo da «-2,-50 %» (defecto previo, movido de servicio; el cartel solo usa 0–9999 pb) | MENOR | abierto, no afecta al cartel; anotado |
| dinero | Destacado de PRECIO/COMBO sobre pesable sin unidad (la línea del producto da «100 g de X») | MENOR | abierto, sin cambio (no es error de dinero) |
| pruebas | Mutación sobreviviente: borde `r <= 0xFF` de WinAnsi sin caso | IMPORTANTE | corregido: casos `ÿ→0xFF`, `U+0100→?`, `¡→0xA1`, NBSP→`?`, `~`/DEL en `winansi_test.go` |
| pruebas | Zona fija del servicio sin caso cerca de medianoche UTC | MENOR | corregido: caso «borrador cerca de medianoche UTC» en `servicio/cartel_test.go`; mutación a UTC ahora falla |
| pruebas | `Decodificar` por mapa invertido puede ocultar errores en ida y vuelta | MENOR | sin cambio: `Codificar` se compara contra bytes escritos a mano |

Mutaciones: offset del xref, vigencia en UTC (dominio), pesable `>=1000`, escape de `\` → murieron; borde 0xFF → sobrevivía, ya cubierto. Zona del servicio a UTC → muere tras la corrección.

Sin bloqueantes ni importantes abiertos.

## Merge con main (T-PC5-02)
Conflictos aditivos en rutas HTTP, `Vedadas` y el struct `Servicio` (se conservaron los dos lados). T-PC5-02 trajo un `decimal(n)` de milésimas en `dominio/publicacion.go`; el `decimal(v, 3)` del cartel era equivalente y se borró para usar el de main. `make test` (Go 99 ok, Vitest 3669) y `make lint` verdes con main adentro.
