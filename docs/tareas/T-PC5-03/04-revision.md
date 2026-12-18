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

## Ronda 2 — pantalla (frontend)
Revisores: alcance, caja (ambos solo lectura) + comparación del diseñador (`comparacion.md`, 1 BLOQUEANTE y 7 IMPORTANTE, todos corregidos).
| Revisor | Hallazgo | Nivel | Estado |
| :--- | :--- | :--- | :--- |
| diseñador | Letra con serifa por la CSP (`<style>` en línea) | BLOQUEANTE | corregido (`FontFace`; e2e comprueba `document.fonts` y la consola) |
| diseñador | Góndola 2 columnas, Cargando, Imprimir apagado, tamaño del pie, orden de botones, barra sin ícono, fila elegida | IMPORTANTE | corregidos |
| diseñador | Por hoja 1·2·4 en Fiambrería, segmentado, contador, medidas | MENOR | corregidos |
| alcance | Fiambrería ofrecía «4» sin molde de a 4 | IMPORTANTE | corregido: `MoldeFiambre` dibuja de a 4 (prueba en `moldes.test.ts`) |
| alcance | Textos y props nuevos no anotados | MENOR | anotados en 03-pantalla.md |
| caja | Comentario de `ModalCartel` decía que la lectura «no hace nada»; el código ya suena error | IMPORTANTE | comentario corregido (RN-15 con e2e existente: «el lector no llega a la caja con el modal abierto») |
| caja | Aviso visible al ignorar la lectura / «Queda en cola» en el mensaje | MENOR | sin cambio (texto aprobado en el diseño) |

Nota (Dueño delegado): la Tanda 2 de backend (precio e importe por producto en `Partes`) no volvió a pasar por revisor-dinero ni revisor-pruebas; el delegado leyó el diff (`dinero.ImporteLinea`, `int64`) y no encontró error.

Ronda 2 bis (antes de integrar): seguridad (sin hallazgos), dinero (sin hallazgos; 3 MENOR de formato, sin cambio), pruebas (6 mutaciones: 4 muertas, 1 sin compilar, 1 sobrevivió → IMPORTANTE `instalarLetrasPagina` sin prueba: corregido con 2 pruebas en `cartelesLetras.test.ts`; al repetir la mutación mueren).

Revisores: alcance, dinero, pruebas, caja, seguridad
Sin bloqueantes ni importantes abiertos.
