# Estado — Corrección H2 de PC-3 (`AUDITORIA-PC-3.md`, fila 4)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Mergeada a `main`. Sigue: paso 6 del cierre de PC-3 (e2e entero, `CIERRE-PC-3.md`, Dueño delegado, tag `etapa-pc-3`) |
| Rama | `corregir/pc-3-4` |
| Commit base | `37c9d10` |
| Riesgo | alto (máquina de estados del cobro recibido, RN-23), **solo pruebas**, sin cambio de comportamiento |
| Requisitos | RN-23, RF-80, RF-81, 7.4 (cobro recibido), RN-09 (borde del tope), ADR 0047, ADR 0048 |
| Tarea de origen | T-PC3-11 (facturación automática de cobros recibidos) |

## Qué era
RN-23 y la máquina de estados del cobro recibido (7.4, dueña: `pagos`) están escritas dos veces y unidas solo por texto:
- `pagos/dominio/cobro_recibido.go` (`EstadoCobroRecibido`, `TipoCobroRecibido`, tabla de transiciones) y `pagos/dominio/facturacion_cobro.go` (`ElegibleRN23`, `LimiteDiasFacturacionCobro`).
- `fiscal/dominio/cobro_recibido.go:71-92` (`EvaluarCobroRecibido`) repite los literales `"Recibido"`, `"ARevisar"`, `"TRANSFERENCIA_CVU"`, `"ENVIO_MP"` y el plazo `LimiteDiasCobroRecibido`.
- `fiscal/servicio/facturacion_cobro.go:135` (`pasarCobro`) hace `UPDATE cobro_recibido SET estado = ?` con `'AFacturar'` desde `IN ('Recibido', 'ARevisar')`.

Un cambio de nombre o una divergencia de la regla no la detecta ninguna prueba (el trigger `cobro_recibido_transicion` de la migración 0016 solo frena transiciones inválidas).

## Plan (triage del Dueño delegado: solo pruebas; el puerto `TransicionCobroRecibido` va a `docs/ideas.md`)
1. **Vector común** `testdata/fiscal/rn23_elegibilidad.json`: casos con entradas neutrales (`tipo`, `vinculado`, `cuenta_activa`, `desde` relativo, `fecha_pago` relativa a `ahora`, `monto`, `tope`) y `elegible` esperado (bool), más el motivo de `pagos` (`motivo`) y la acción de `fiscal` (`accion`: `facturar` | `a_revisar` | `omitir`) por caso. Bordes:
   - tipo: `TRANSFERENCIA_CVU`, `ENVIO_MP` (elegibles), `OTRO_INGRESO` (no).
   - vinculado (con `pago_id`): no.
   - cuenta apagada: no (`pagos` → `cuenta_apagada`; `fiscal` → omitir por pausa).
   - `fecha_pago` = `desde` (elegible), `desde` − 1 s (no).
   - tope: reutiliza los bordes de `testdata/fiscal/rn09_tope.json` (monto = tope − 1 elegible; = tope y + 1 no; tope 0 elegible).
   - plazo: exactamente 5 días (elegible), 5 días + 1 s (no).
   Lo leen dos pruebas de tabla: `pagos/dominio` contra `ElegibleRN23` (con `fiscaldominio.ExigeIdentificacion`? no: con una regla local igual a la de `rn09_tope.json`, para no importar `fiscal` desde `pagos`) y `fiscal/dominio` contra `EvaluarCobroRecibido` (no manual, rubro habilitado, sin comprobante, estado `Recibido`). Las dos tienen que dar el mismo `elegible` en cada caso.
2. **Prueba de contrato** de estados y tipos (paquete de prueba que importa los dos dominios, sin cambiar dependencias de producción): por cada `pagos/dominio.EstadoCobroRecibido` y `TipoCobroRecibido`, `EvaluarCobroRecibido` decide lo que dice la tabla 7.4 (factura solo desde `Recibido`; a mano desde `Recibido` o `ARevisar`; `AFacturar` y `NoEsVenta` se omiten; solo los dos tipos de RN-23 se facturan solos). `LimiteDiasCobroRecibido == LimiteDiasFacturacionCobro`. La tabla de `pagos` permite `Recibido → AFacturar` y `ARevisar → AFacturar` (lo que asume `pasarCobro`).
3. **Integración** (`fiscal/servicio`, SQLite temporal): después de facturar un cobro, `estado` en la base es `string(pagosdominio.CobroRecibidoAFacturar)`; con un cobro en `AFacturar` o `NoEsVenta` `pasarCobro` falla (no lo toca).
4. **Rojo:** las pruebas nacen en verde (no hay error de comportamiento: la duplicación es el riesgo). Se muestra el rojo con mutaciones a mano en una copia: renombrar un literal en `fiscal` (p. ej. `"ENVIO_MP"` → `"ENVIO"`), cambiar el plazo a 6 en un solo lado, `>` por `>=` en el plazo de un lado, `'AFacturar'` → `'Facturado'` en `pasarCobro`; cada una tiene que matar al menos una prueba.
5. `docs/ideas.md`: el puerto opcional `TransicionCobroRecibido`. CHANGELOG (interno, sin cambio visible). Fila 4 de `AUDITORIA-PC-3.md` → corregido.

Sin código de producción, sin migraciones, sin API ni pantalla.

### Vuelta 1 (Dueño delegado: CAMBIOS, «con estos cinco cambios queda aprobado sin nueva consulta»; abogado del diablo: 7 hallazgos, todos adoptados)
- **D1/A3 (RN-09 sin copia nueva):** el vector se corre en el paquete de contrato con `fiscaldominio.ExigeIdentificacion` real como `ReglaTope` de `ElegibleRN23`. Nada de regla local.
- **D2:** integración en `fiscal/servicio`: sembrar el cobro en cada uno de los estados de `pagos` (`string(constante)`) y exigir que pasar a `AFacturar` funcione si y solo si `EstadoCobroRecibido.Aplicar(EvCobroAFacturar)` no da error.
- **D3/A7:** integración: cobro `Recibido` con monto = tope (y otro de más de 5 días) termina en `string(pagosdominio.CobroRecibidoARevisar)` sin comprobante; el mismo evento sobre un cobro ya `ARevisar` no lo cambia; facturar a mano desde `ARevisar` funciona; el mismo evento entregado dos veces deja un solo comprobante (si ya hay prueba equivalente, se cita y no se duplica).
- **D4/A5:** por caso del vector: `ElegibleRN23 == elegible` y `(EvaluarCobroRecibido == CobroFacturar) == elegible`; `motivo`/`accion` solo en casos de **una sola causa**; los de varias causas comparan solo `elegible = false`. `ahora` es un instante UTC fijo en el JSON, desplazamientos en segundos enteros, sin `time.Now()`. Cada prueba cita `// RN-23`.
- **A1 (compuerta real):** `publicarFacturacionNuevos` llama `ElegibleRN23` con tope 0 y publica también los `vencido`; la compuerta del tope y el plazo es `fiscal`. Se suma la propiedad de inclusión sobre el vector: todo caso que `fiscal` factura, `pagos` lo publica (con tope 0 y aceptando `vencido`, como el llamador real). Se documenta en el vector.
- **A2:** `tope` siempre numérico en el vector (el arnés falla si falta); en `fiscal` se pasa como puntero. El `nil` de cada lado queda en sus pruebas propias (ya existen).
- **A4 (exhaustividad):** la lista de estados y tipos se saca del `CHECK` de la migración 0016 en una base temporal (o del `const` con `go/parser`), y se exige que coincida con `Valido()` y con las claves/destinos de la tabla de transiciones; recién ahí se recorren contra `EvaluarCobroRecibido`.
- **A6 (fuera del vector, prueba por lado si falta):** `desde` nulo (pagos = fecha cero → elegible; fiscal omite), estado (pagos no lo mira), `Manual`/`RubroHabilitado`/`TieneComprobante` (solo fiscal).
- **D5/A7 mutaciones** (en copia temporal, evidencia en este registro): fiscal `"ENVIO_MP"`→`"ENVIO"`; plazo 6 en un solo lado; `>`→`>=` en fiscal y en `ElegibleRN23`; `'AFacturar'`→`'Facturado'` y sacar `'ARevisar'` del `IN` en `pasarCobro`; renombrar `TipoCobroEnvioMP` y `CobroRecibidoARevisar` en pagos; quitar `c.TieneComprobante`; cambiar `ahora.estado == "Recibido"` y el `"ARevisar"` de `Aplicar` en `fiscal/servicio`.
- **Nota (delegado):** en `docs/ideas.md`, junto al puerto `TransicionCobroRecibido`: `pagos/dominio` no exporta la lista de estados/tipos.

## Pruebas (solo pruebas; nacen en verde, el rojo se muestra con mutaciones)
- Nuevas: `testdata/fiscal/rn23_elegibilidad.json` (`ahora` fijo `2026-12-12T15:00:00Z`, 19 casos, 4 de varias causas con solo `elegible=false`); `backend/internal/fiscal/servicio/rn23_contrato_test.go` (paquete `servicio_test`; importa `pagos/dominio` solo desde pruebas) y `export_cobro_test.go` (expone `pasarCobro` a las pruebas).
- `TestContratoRN23_VectorPagosYFiscal` (vector contra `ElegibleRN23` con `fiscaldominio.ExigeIdentificacion` real y contra `EvaluarCobroRecibido`, más la inclusión A1), `_MismoPlazo`, `_PagosFueraDelVector`, `_FiscalFueraDelVector` (A6), `_ExhaustividadEstadosYTipos` (A4: `CHECK` de `cobro_recibido` en la base migrada = constantes = `Valido()` = destinos de `Aplicar`), `_PasarCobroSigueLaTablaDePagos` (D2), `_EstadosFinalesConConstantesDePagos` (D3).
- Citadas sin duplicar: `TestMontoDesdeTopeARevisar_CP50`, `TestMasDe5DiasARevisar`, `TestManual`, `TestAutomaticoUnaFactura_CP48`, `TestEventoViejoNoFacturaUnCobroRevisado`, `TestTopeIlegibleFallaCerrado`, `TestElegibleRN23`, `TestEvaluarCobroRecibido_ConComprobanteSeOmite`.

### Mutaciones (worktree temporal, ya quitado): 13/13 muertas
| Mutación | La mata |
| :--- | :--- |
| fiscal `"ENVIO_MP"`→`"ENVIO"` | `VectorPagosYFiscal`, `ExhaustividadEstadosYTipos` |
| plazo 6 solo en fiscal | `VectorPagosYFiscal`, `MismoPlazo`, `EstadosFinales…` |
| plazo 6 solo en pagos | `VectorPagosYFiscal`, `MismoPlazo` |
| `>`→`>=` en fiscal | `VectorPagosYFiscal` (5 días exactos) |
| `>`→`>=` en `ElegibleRN23` | `VectorPagosYFiscal` (5 días exactos) |
| `pasarCobro` `'AFacturar'`→`'Facturado'` | `EstadosFinales…` |
| sin `'ARevisar'` en el `IN` de `pasarCobro` | `PasarCobroSigueLaTablaDePagos/ARevisar`, `EstadosFinales…` |
| valor de `TipoCobroEnvioMP` renombrado | `VectorPagosYFiscal`, `ExhaustividadEstadosYTipos` |
| valor de `CobroRecibidoARevisar` renombrado | `ExhaustividadEstadosYTipos`, `PasarCobro…`, `EstadosFinales…` |
| sin `c.TieneComprobante` | `FiscalFueraDelVector` |
| `ahora.estado == "Recibido"` roto (`fiscal/servicio`) | `EstadosFinales…` |
| `"ARevisar"` del manejador roto | `EstadosFinales…` |
| estado `!= "Recibido"` → `!= "ARevisar"` (extra) | `VectorPagosYFiscal` |

## Documentación
- CHANGELOG «Corregido» (H2); `docs/ideas.md` (puerto opcional + lista de estados no exportada); fila 4 de `AUDITORIA-PC-3.md` → corregido.

## Revisión (ronda 1)
- `revisor-alcance` (con mirada de pagos y fiscal sobre RN-23 y 7.4): 0 bloqueantes, 0 importantes. Solo los 3 archivos de prueba; guardarraíles 0/0; `modulos_test.go` ignora los `_test.go`. Los 19 casos coinciden con RN-23. Menores: `enLista` redundante en `ExhaustividadEstadosYTipos` → quitado; regex de `listaDelCheck` frágil pero falla fuerte → aceptado; RN-23.3 (ventana RN-03) y `rubro_no_habilitado` fuera del vector → aceptado (fuera del plan; rubro cubierto en `FiscalFueraDelVector`).
- `revisor-pruebas`: 0 bloqueantes; 2 importantes «probables sobrevivientes» (no pudo confirmar sus mutaciones). Comprobadas a mano en worktree temporal:
  - **M2** (sacar `pago_id IS NULL` de `pasarCobro`): **sobrevivía** → caso nuevo `PasarCobroSigueLaTablaDePagos/vinculado_{Recibido,ARevisar}` (RN-23.3); ahora muere.
  - **M3** (`SuperaTope` con regla `nil` → false): ya muere con `TestElegibleRN23_ReglaInyectada` y `TestFacturarAMano_ReglaRN09Inyectada` (H3). Sin cambio.
  - Menores aceptados: sin `ENVIO_MP` en otros bordes (el tipo tiene caso sí y caso no); `EstadosFinales…` secuencial con un solo fixture (un fallo temprano tapa los siguientes, sin efecto entre pruebas).
- No hace falta ronda 2: los cambios son solo de prueba y las dos mutaciones quedaron confirmadas.

## Verificación
- `make test` exit 0 (Go sin FAIL, Vitest 67 archivos / 1992) y `make lint` exit 0 antes de los ajustes de la revisión.
- Después de los ajustes (solo `rn23_contrato_test.go`): `go test ./internal/fiscal/... ./internal/pagos/...` sin FAIL, `make lint` exit 0, guardarraíles 0/0.
- e2e: no aplica (no toca la caja ni la interfaz); la suite entera corre en el cierre de PC-3 (paso 6).

## Cierre
- Veredicto del Dueño delegado (cierre): **APROBADO**. Comprobó por su cuenta `go test -run ContratoRN23` en `fiscal/servicio`, `go test ./internal/fiscal/... ./internal/pagos/...` y `make lint`. Tomó del registro `make test` y las mutaciones.
- Mensaje de commit: `T-PC3-11: corrige H2 de PC-3 con contrato RN-23 entre pagos y fiscal (solo pruebas)`.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | autónomo | plan | Rama `corregir/pc-3-4` y plan corto; consulta al Dueño delegado + abogado del diablo. |
| 2026-12-12 | Dueño delegado | plan v1 | CAMBIOS (5), aprobado con ellos sin nueva consulta; abogado del diablo 7 hallazgos, adoptados. |
| 2026-12-12 | qa-pruebas | reproducir | 7 pruebas nuevas + vector; 13/13 mutaciones muertas; sin divergencia real. |
| 2026-12-12 | revisores | revisar | alcance 0/0; pruebas: M2 sobrevivía → caso vinculado agregado; M3 ya muere. |
| 2026-12-12 | Dueño delegado | cierre | APROBADO. Commit y merge `--no-ff` a `main`. |
