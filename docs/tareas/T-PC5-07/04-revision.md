# Revisión — T-PC5-07 (pantalla)

Revisores: alcance, datos, caja, pruebas, disenador

| Revisor | Hallazgo | Estado |
| :--- | :--- | :--- |
| alcance | IMPORTANTE: faltaba e2e de pesable con etiqueta de balanza | Corregido (`mermas.spec.ts`) |
| alcance | IMPORTANTE: faltaba la línea «Programada» en FRONTEND-PENDIENTE y el CHANGELOG | Corregido |
| caja | IMPORTANTE: carrera entre dos lecturas seguidas en `elegirPorCodigo` | Corregido (contador de lectura) |
| caja | MENOR: sombra suelta en el desplegable, igual a otros dos componentes | Se deja |
| pruebas | IMPORTANTE: sobrevivió la mutación `pesable ||` en `textoCantidad` | Corregido (2000 y 1000 g) |
| pruebas | IMPORTANTE: sin e2e de pesable | Corregido |
| datos | Sin hallazgos (JOIN por clave primaria, fechas UTC) | — |
| disenador | IMPORTANTE ×3: teclado aplastado, botón apagado, alto de fila | Corregidos; menores en `ESTADO.md` |

Rondas: 1. Sin bloqueantes ni importantes abiertos.
