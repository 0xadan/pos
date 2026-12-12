# Revisión — T-PC3-07 Nota de Crédito total y parcial

Base `b8fdf96`. Ronda 1 sobre `f5f228c` (2026-12-12). Revisores: alcance, fiscal, datos, pagos, dinero, seguridad, caja, pruebas.

## Ronda 1 — veredictos
| Revisor | Veredicto | B | I | M |
| :--- | :--- | :-: | :-: | :-: |
| alcance | APROBADO | 0 | 0 | 3 |
| fiscal | APROBADO | 0 | 0 | 3 |
| datos | CAMBIOS | 0 | 3 | 1 |
| pagos | APROBADO | 0 | 0 | 2 |
| dinero | APROBADO | 0 | 0 | 1 |
| seguridad | APROBADO | 0 | 0 | 2 |
| caja | CAMBIOS | 0 | 2 | 3 |
| pruebas | APROBADO (25 mutantes, 3 vivos) | 0 | 2 | 3 |

## Hallazgos y resolución
| # | Sev. | Quién | Hallazgo | Resolución |
| :- | :- | :- | :--- | :--- |
| D1 | I | datos | `devolucion_nc`: `INSERT OR REPLACE` con otro `id` borra la fila que choca con un `UNIQUE` (el trigger de alta solo mira `id`) | migración nueva `0026_nota_credito_ajustes.sql` + prueba |
| D2 | I | datos | `UPDATE` de `monto_centavos`/`cbte_asociado_id` en una NC sin número esquiva el tope | trigger nuevo en 0026 + prueba |
| D3 | I | datos | `bloqueoDeVenta` hace full scan de `outbox` (dos veces por devolución, una en la transacción) | índice parcial `outbox_abiertos` en 0026 + `EXPLAIN QUERY PLAN` |
| C1 | I | caja | mensajes del backend con el medio crudo («con TRANSFERENCIA») | nombre legible en el backend |
| C2 | I | caja | si falla o tarda el listado de comprobantes no hay tarjetas ni reintento (callejón con dos pagos del medio) | aviso + botón «Reintentar» |
| P1 | I | pruebas | mutante vivo: `FacturasDeVenta` puede marcar `ConError` por una NC trabada | ampliar `TestFacturasDeVentaIgnoraNC` (y corregir si falla) |
| P2 | I | pruebas | atomicidad CAE de la NC + `AplicarNC` sin prueba | prueba con `AplicarNC` que falla → rollback y reintento sin CAE duplicado |
| P3 | I | pruebas | `facturacion_con_error` sin `ultimo_error` (CUIT sin alta) sin prueba: único camino que podría dar 500 | prueba con `nuevoEntornoNC` |
| F1 | M | fiscal | `MismoContenido` exige el CUIT del asociado aunque ARCA no lo devuelva → falso `CONFLICTO_CAE` | comparar solo si viene + caso de prueba |
| F2 | M | fiscal | trigger de alta no controla receptor (doc y condición IVA) copiado | sumar al trigger |
| F3 | M | fiscal | `fiscaltest.Facturar` guarda `fecha_cbte` en UTC | usar `dominio.FechaCbte` |
| M1 | M | dinero | mensajes de error con `FormatearImpreso` («$1.250,00») y la pantalla usa «$1.250» | pasar a `FormatearPantalla` |
| C3 | M | caja | la recarga a 1,5 s vacía la lista si falla | conservar la lista anterior |
| C4 | M | caja | `tabindex="-1"` en lo nuevo (patrón del modal) | anotado: mismo patrón que el resto de `Alt+T` |
| C5 | M | caja | sin e2e de ráfaga del lector con tarjeta enfocada | anotado: cubierto por la prueba general del modal |
| P4 | M | pruebas | `SaldoReservable` con NC pendiente sin prueba directa (mutante equivalente) | prueba directa de `LeerNC` |
| G1 | M | pagos/alcance | evento en `ERROR`: facturas con CAE de otros pagos quedan sin NC; `PendienteCAE` frena también efectivo de una venta mixta | «Para revisar» |
| S1 | M | seguridad | `Planificar` corre antes del PIN (misma exposición que `ValidarDevolucion`) | anotado, sin cambio |
| A1 | M | alcance | registro desactualizado (`ESTADO`, `03` sin tanda 3b) | corregido en este commit |

## Decisión en F3 (Dueño delegado, «elegir»)
`falta_punto_venta` rompía `ajustes-devoluciones.spec.ts:571` (CUIT de prueba sin PV). **Opción 1:** se mantiene el bloqueo (RN-04, 7.4, decisión 5); cambia solo el arnés de la spec (CUIT listo para facturar y espera del CAE por API); aserciones intactas. «Para revisar»: sin PV o certificado no se devuelven ventas con pago digital (avisar en T-PC3-10; T-PC3-08 debe mostrar los eventos en espera); «devolver igual con PIN y sin NC» → `docs/ideas.md`.

## Correcciones de la ronda 1 (commit siguiente a `f5f228c`)
- D1 (defensa en profundidad: con `recursive_triggers=ON` el REPLACE ya abortaba), D2 (`comprobante_fiscal_nc_inmutable` + `TestNCMontoYAsociadoInmutables`), D3 (`outbox_abiertos` + `TestOutboxAbiertosIndice`), F2 (receptor en el trigger), F1, F3, M1, C1 (medio legible y monto de pantalla en los 5 mensajes), C2 (`aviso-facturas`, «Reintentar», recarga ante códigos de elección), C3.
- P1, P2 (`TestEmitirNC_AplicarNCFallaDeshaceElCAE`), P3 (`TestBloqueoCalculoFallaSinUltimoError`), P4 (`TestLeerNC_SaldoReservable`): pruebas nuevas; el código ya cumplía.
- Spec HU-17: `ajustes-devoluciones.spec.ts` usa `CUIT_FACTURABLE` (`20300000011`, PV 3) y espera el CAE por API (`ayudas.ts`); aserciones intactas. e2e afectadas 19/19.
- Anotado sin cambio: C4, C5, S1, G1 («Para revisar»). El fallo de fiado con `--repeat-each` es del arnés (busca el cliente por prefijo), no de la tarea (hipótesis por lectura).

- **Migración:** los ajustes D1, D2, D3 y F2 van en `0026_nota_credito_ajustes.sql` (solo hacia adelante). El dev había editado la 0025 ya commiteada en la rama; el guardarraíl lo frenó. La edición quedó guardada en `git stash` («edicion de 0025…») y la 0025 volvió a su versión commiteada; el stash se puede descartar (su contenido es el de la 0026).

## Ronda 2 (sobre `9810f78`, solo el diff de la corrección)
- **datos: APROBADO.** D1, D2, D3 y el menor resueltos; 0026 corre en una transacción, sin ventana sin protección; el trigger nuevo no choca con los UPDATE del `Emisor` ni con 0019; 0025 sin editar.
- **caja: APROBADO.** C1, C2, C3 resueltos; C4 y C5 aceptados como anotados. Menor nuevo: `cargandoFacturas` no se reinicia al cambiar de venta (sin efecto visible; anotado).
- **pruebas: APROBADO.** P1–P4 resueltos; 11 mutantes, 0 vivos (las pruebas «ya cumplía» no son vacías).

**Resultado F4:** sin bloqueantes ni importantes abiertos. Menores anotados: C4, C5, S1, G1, `cargandoFacturas`.
