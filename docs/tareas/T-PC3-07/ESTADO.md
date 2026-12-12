# Estado — T-PC3-07 Nota de Crédito total y parcial

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (F7, cierre aprobado por el Dueño delegado; mergeada a main) |
| Próximo paso | ninguno; próxima tarea del plan: T-PC3-08 (Estados del comprobante y contingencia) |
| Plan aprobado | sí (Dueño delegado, 3.ª consulta, 2026-12-12; abogado del diablo: 2 vueltas) |
| Commit base | b8fdf96 |
| Etapa | PC-3 |
| Marcas | ninguna (T-PC2-08 anterior está `cerrada salvo [Persona]`; no se necesita su resultado) |
| Riesgo | alto (fiscal, estados, outbox) |
| Revisores previstos | revisor-alcance, revisor-fiscal, revisor-pruebas, verificador (el resto según diff) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
Huecos de `01-analisis.md`, elegidos por el **(Dueño delegado)** el 2026-12-12 (consulta «elegir», motivo A):
1. Disparo: `RegistrarDevolucion` deja el evento de NC en el outbox en la misma transacción; botón en `Alt+T` que invoca esa misma devolución. Sin NC suelta sin devolución; nunca ARCA dentro de la transacción.
2. Parcial: el monto sale de la devolución por ítems; a ARCA sin detalle. Tope = monto del comprobante − NC previas con CAE o en vuelo, reservado en la misma transacción.
3. Reparto: la NC va contra el comprobante del pago del medio devuelto, por el monto de ese tramo; efectivo y fiado contra la `C` si existe. El operador elige solo si hay más de un comprobante candidato para ese medio; en la total, una NC por comprobante por su saldo (CU-02).
4. Sin comprobante no hay NC. La devolución sigue aceptando tramos digitales con `PAGO` negativo y sin reembolso por Mercado Pago (reembolso por API → `docs/ideas.md`).
5. Bloquear la devolución si algún comprobante de la venta está `PendienteCAE` (7.4) y también `RechazadaARCA` hasta T-PC3-08 (va más allá del maestro → «Para revisar»). Sin estados nuevos.
6. ARCA caído: la devolución se confirma igual; la NC va por outbox. La factura pasa a `ConNCParcial`/`AnuladaConNC` recién con el CAE de la NC; una NC `PendienteCAE` bloquea otra devolución de esa venta.
7. PIN: el de la devolución cubre la NC. No se crea `NC_EMITIDA`; ids de comprobante y monto van en el detalle de `DEVOLUCION_REGISTRADA`, sin documento del cliente.
8. Receptor y condición IVA copiados del comprobante original; `CbtesAsoc` obligatorio, mismo CUIT y PV.
9. Fecha de emisión (hora Argentina) y serie tipo 13 propia por CUIT + PV con el flujo de ADR 0039.
10. La NC no se imprime sola: se reimprime o entrega desde `Alt+T`, sin cajón, con el layout de Factura C de 11.1, título «NOTA DE CRÉDITO C» y la línea del comprobante asociado (golden nuevo). Dejar propuesta en `docs/propuestas/` para sumar la NC a 11.1 (no bloquea).
11. NC del cobro de cuenta `Alt+W`: fuera de alcance. Una venta fiada devuelta cuyo cargo se facturó por `Alt+W` queda sin NC → «Para revisar».
12. Acumulado: por comprobante, monto, NC con CAE y saldo en `Alt+T`. Solo las NC con CAE descuentan; nada de tope ni proyección (T-PC3-09).
13. NC rechazada: queda `RechazadaARCA`, la devolución no se revierte, libera la reserva de saldo, no reintenta sola (corrección en T-PC3-08).
Parada 1 (Dueño delegado, 2026-12-12):
14. Fiado (E2/V1): opción (a) — el `AJUSTE` de toda devolución de fiado se imputa al `CARGO` de su propia venta (`facturable = 0`), en la misma transacción; con cargo pagado entero no se imputa.
15. `sin_nota_credito` (E4/V2): solo si el medio tiene más pagos que facturas y por el monto no facturado; validado en el backend.
16. Evento de facturación en `ERROR` (E1): no bloquea; la devolución sale sin NC con aviso y `facturacion_con_error` en la auditoría. Falta de PV o error persistente: bloquea con mensaje propio.
17. Se reusa `ComprobanteEmisionPedida`; tabla `devolucion_nc` fuera de 7.2 con ADR 0044 + propuesta 0032 (no bloquea).
18. `falta_punto_venta` (F3): se mantiene el bloqueo; cambió solo el arnés de `ajustes-devoluciones.spec.ts` (CUIT facturable y espera del CAE).
Límites generales: `UNIQUE` por (devolución, comprobante); no editar la migración 0019; HU-17 (`@PC-1`) en verde; CP-11 con NC total y parcial contra el WSFE falso; no editar el maestro.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 00:16 | Claude Code / orquestador (modo autónomo) | F0 | Inicio. Rama `tarea/T-PC3-07` desde `main` (b8fdf96). Pendiente heredado: T-PC3-04 dejó anotado que T-PC3-07 debe emitir NC o bloquear la devolución de una venta facturada. |
| 2026-12-12 00:22 | orquestador | F1 | `01-analisis.md` (13 huecos, 4 bloqueaban el plan). Dueño delegado eligió los 13: APROBADO con elecciones. |
| 2026-12-12 00:42 | orquestador | F2 | Plan del arquitecto. Parada 1: 1.ª consulta CAMBIOS (delegado 7 puntos, abogado 3 fallas) → enmiendas E1–E7; 2.ª consulta CAMBIOS (delegado 3, abogado 3) → V1–V5; 3.ª consulta APROBADO con 6 notas para F3. Commit `0a16ba5` + este. |
| 2026-12-12 00:50 | orquestador | F3 | Tanda 1 (dominio backend) y pantalla (Vitest + componentes) en verde; ver `03-implementacion.md`. Sigue tanda 2 (qa-pruebas rojo → dev-backend), después spec e2e `nota-credito.spec.ts`. |
| 2026-12-12 01:31 | orquestador | F3 | Tanda 2 (integración backend) en verde; `make test` ok (80 paquetes Go + Vitest). Sigue: qa-pruebas escribe `frontend/e2e/nota-credito.spec.ts` (CP-11 total, parcial con elección, bloqueo) y HU-17 sin esperar al outbox; después F4. |
| 2026-12-12 01:45 | orquestador | F4 | Ronda 1: 0 bloqueantes, 8 importantes (datos 3, caja 2, pruebas 3), menores. Dueño delegado (elegir): opción 1 para `falta_punto_venta` (decisión 18: se mantiene el bloqueo; cambia el arnés de la spec). |
| 2026-12-12 01:58 | orquestador | F4 | Correcciones de la ronda 1 (commit `9810f78`; ajustes de migración en `0026_nota_credito_ajustes.sql`). Ronda 2: datos, caja y pruebas APROBADO (11 mutantes, 0 vivos). Nota: hay un `git stash` con la edición descartada de la 0025 (su contenido es la 0026); se puede borrar. |
| 2026-12-12 02:04 | documentador | F6 | Adelantada: CHANGELOG, ADR 0044, propuesta 0032, `docs/ideas.md`, `CLAUDE.md` (viñeta «Nota de Crédito»), skills, `AUTONOMO.md` («Para revisar», «Para el Dueño»), `06-cierre.md` (faltan los números de F5). Sin commit todavía. |
| 2026-12-12 02:33 | verificador + qa | F5 | `make test` 80 Go + 1858 Vitest, `make lint` ok; e2e entera falló 2 veces por el arnés de `nota-credito.spec.ts:179` (faltaba `cuit_factura` con más de un CUIT apto); corregido; corrida 3: 205/205. LISTO. |
| 2026-12-12 02:40 | orquestador | F7 | Parada 2: Dueño delegado APROBADO (comprobó el log e2e 205/205, `go test` de migraciones/dominio/CP-11, 0025 sin editar, maestro intacto). Tarea tildada, commit y merge `--no-ff` a `main`. Queda un `git stash` («edicion de 0025…») que se puede borrar: su contenido es la 0026. |
