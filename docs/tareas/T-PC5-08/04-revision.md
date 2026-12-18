# Revisión — T-PC5-08

## Pantalla (modo frontend, 2026-12-17)

Revisores: alcance, dinero, pruebas, caja, disenador, fiscal

| # | Revisor | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| P1 | alcance | IMPORTANTE | Faltaba la entrada visible en `CHANGELOG.md`, la marca del plan y `FRONTEND-PENDIENTE.md` | Corregido en el cierre |
| P2 | caja | IMPORTANTE | El pedido de Alt+T podía quedar colgado (turno sin cargar, otro modal, caja que no monta) y abrir el modal más tarde sin que nadie lo pidiera | Corregido: el pedido vence a los 10 s (`VIGENCIA_MS`), con prueba |
| P3 | caja | MENOR | `seleccionarVenta` no actúa con una operación en vuelo; improbable al abrir | Aceptado |
| P4 | dinero | MENOR | `textoNC` supone el monto positivo del backend; `num()` da 0 si falta un campo | Aceptado: el contrato manda absolutos y el test fija el caso |
| P5 | pruebas | — | 7 mutaciones (destino, barra, estado de devolución, `tomar`, plegado, mes por defecto): las 7 mueren | — |
| P6 | pruebas | MENOR | `ventaInicial` y los efectos de `CajaPC` solo los cubre la e2e (`conciliacion-caja.spec.ts`, valor exacto «Venta 0NNN») | Aceptado |
| P7 | disenador | IMPORTANTE | 24 pares comparados: 6 correcciones | Corregido (e8f0d783); lo de las piezas compartidas quedó para el Dueño en `ESTADO.md` |
| P8 | verificación | IMPORTANTE | `gestion-marco.spec.ts` no conocía el ítem «Conciliación» de la barra | Corregido en `ayudas.ts` |

Revisores: alcance, dinero, pruebas, caja, disenador, fiscal
| P9 | fiscal | — | Lecturas nuevas (nota_credito_estado, venta_numero): solo SELECT, estados intactos, sin hallazgos | — |
