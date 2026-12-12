# Estado — Corrección H2 de PC-3 (`AUDITORIA-PC-3.md`, fila 4)

| Campo | Valor |
| :--- | :--- |
| Fase actual | reproducir (pruebas) |
| Próximo paso | qa-pruebas escribe las pruebas; mutaciones a mano |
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

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | autónomo | plan | Rama `corregir/pc-3-4` y plan corto; consulta al Dueño delegado + abogado del diablo. |
| 2026-12-12 | Dueño delegado | plan v1 | CAMBIOS (5), aprobado con ellos sin nueva consulta; abogado del diablo 7 hallazgos, adoptados. |
