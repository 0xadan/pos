# Plan — T-PC3-11 Facturación automática de cobros recibidos

Estado: ****APROBADO** (v3, Dueño delegado, vuelta 3)** (2026-12-12; incorpora la Parada 1, vueltas 1 y 2)

## Resumen (lo que ve el Dueño)
Cada cuenta de Mercado Pago tiene «Facturar automáticamente» (apagado de fábrica) con rubro y botón Pausar/Reanudar (PIN). Con la opción activa, cada transferencia recibida desde ese momento sale como Factura C a Consumidor Final por su monto y con el CUIT de la cuenta. En la pantalla de cobros recibidos se puede facturar a mano, marcar «No es venta» o hacer una Nota de Crédito (PIN). Un cobro nunca tiene dos facturas vigentes, ni con la venta de caja. Se prueba con CP-48, CP-49 y CP-50 (adaptadores falsos, sin ARCA real).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0031_facturacion_cobros_recibidos.sql` | nuevo | columnas de cuenta + índice de una factura vigente por cobro + tope de NC |
| `backend/migrations/cobros_facturacion_test.go` | nuevo | esquema, índice, triggers, migración sobre datos existentes |
| `pagos/dominio/cobro_recibido.go` | modif. | `ElegibleRN23(cobro, cuenta, tope, ahora)` puro (tipo, `facturar_desde`, tope `>=`, 5 días); sin tocar la tabla de transiciones |
| `pagos/dominio/facturacion_cobro.go` | nuevo | `ConfigFacturacionCuenta` (activo, desde, rubro), `MotivoARevisar`, errores |
| `pagos/servicio/facturacion_cobros.go` | nuevo | activar/pausar/reanudar (PIN+auditoría), «No es venta», volver a revisar, pedir factura a mano |
| `pagos/servicio/cobros_recibidos.go` | modif. | al insertar un cobro nuevo en el poller: si cumple, publicar el evento en la misma tx |
| `pagos/adaptadores/sqlite/cobros_recibidos.go` | modif. | columnas nuevas, lectura con comprobante asociado, transiciones por estado esperado |
| `pagos/adaptadores/http/cobros_recibidos.go`, `rutas.go` | modif. | endpoints nuevos (abajo) |
| `fiscal/dominio/politica.go` | modif. | `DecidirCobroRecibido(c) ComprobanteAPedir` (C, 99/0/5, CUIT de la cuenta) |
| `fiscal/servicio/facturacion.go` | modif. | tercer caso del manejador: evento `CobroRecibidoFacturacionPedida`; `planCobroRecibido`; `yaTieneComprobante` por `cobro_recibido_id`; `insertar` con `cobro_recibido_id` |
| `fiscal/servicio/nota_credito_cobro.go` | nuevo | NC total/parcial de un cobro recibido (CbtesAsoc, mismo CUIT/PV/receptor, Σ NC ≤ monto) |
| `fiscal/adaptadores/sqlite/…` | modif. | lectura/inserción de lo anterior |
| `fiscal/adaptadores/http/rutas.go` | modif. | `POST /api/fiscal/cobros-recibidos/{id}/nota-credito` |
| `cmd/server/…` (cableado) | modif. | inyectar el publicador del outbox y la política en `pagos/servicio` |
| `frontend/src/views/CobrosRecibidos.svelte` + `lib/api` | modif. | botones Facturar, «No es venta», Volver a revisar, NC; estado fiscal; selector de rubro y Pausar/Reanudar por cuenta |
| `frontend/src/views/Configuracion.svelte` (cuentas) | modif. | switch «Facturar automáticamente» y rubro |
| `frontend/e2e/cobros-recibidos-facturacion.spec.ts` | nuevo | flujos de pantalla |
| `docs/decisiones/0047-…`, `0048-…`, `CHANGELOG.md` | nuevo/modif. | ver Decisiones |

## Diseño
- Módulos: `pagos` (cuenta, cobro, estados, PIN) publica el evento; `fiscal` emite. `pagos` no importa `fiscal`: el evento viaja por el puerto `PublicadorOutbox` ya existente. Sin puertos externos nuevos (ARCA ya tiene real/falso).
- Datos, migración `0031` (hacia adelante): `cuenta_cobro.facturar_automatico INTEGER NOT NULL DEFAULT 0`, `facturar_desde TEXT NULL` (UTC), `rubro_id INTEGER NULL REFERENCES rubro`; CHECK: activo exige `facturar_desde` y `rubro_id`. Índice único parcial `comprobante_fiscal(cobro_recibido_id) WHERE tipo_cbte = 11 AND estado <> 'Descartado'`. NC: reserva de saldo como ADR 0044 (trigger/inserción con tope Σ NC ≤ monto). Triggers de `cuenta_cobro` e inmutabilidad se actualizan en la misma migración. `cobro_recibido` no cambia.
- Estados 7.4 (sin estados nuevos): `Recibido→AFacturar`, `Recibido/ARevisar→ARevisar/AFacturar`, `→NoEsVenta`, `NoEsVenta→ARevisar`, todas ya en dominio y trigger 0016. **Hueco 4: `AFacturar` es final**; rechazo, descarte o NC los dice el comprobante (ADR 0039/0045).
- **Transición a `AFacturar` en la misma tx que crea el comprobante** (dentro de `Resultado.Aplicar` del worker), no al encolar: así una pausa o una vinculación previa no deja un `AFacturar` sin factura. Pausa (hueco 11): el evento pendiente se cierra sin emitir (`CierreOmitidoPausa`) y el cobro queda `Recibido`, sin facturar; reanudar no lo recoge (RN-23.2).
- Outbox: evento `CobroRecibidoFacturacionPedida {cobro_recibido_id, manual, tope_centavos}`; publicado (a) por el poller al guardar un cobro nuevo elegible, (b) por «Facturar a mano» (`manual=true`, ignora pausa y `facturar_desde`, no ignora vínculo ni tope). Manejador idempotente: `yaTieneComprobante` por `cobro_recibido_id` (cualquier estado, incluye `Descartado`, que no se refactura) + índice único. Tope (hueco 7) congelado en el evento al publicar, leído de la política vigente; el worker solo verifica `monto >= tope` (0 = sin tope) y 5 días (`fecha_pago` + 5 corridos, hueco 8, en el worker también) y, si falla, pasa a `ARevisar` en la misma tx. Fecha del comprobante = emisión (hueco 2). CUIT sin punto de venta/certificado: `SeguirEn` existente y la pantalla lo etiqueta (hueco 14).
- Emisión: sin cambios en `EmisionPedida`: número guardado antes de `FECAESolicitar`, `FECompConsultar` antes de reintentar, cola por CUIT+PV (ADR 0039). Nada nuevo llama a ARCA dentro de una tx.
- Rubro (hueco 6): activar exige `rubro_id`; si el CUIT tiene filas en `CUIT_RUBRO` sin ese rubro habilitado, se bloquea con mensaje; sin filas factura todo (RF-54). Reanudar fija `facturar_desde = ahora` (hueco 12); comparación con `fecha_pago` (hueco 5).
- Vínculo/carrera: ver Riesgos. Facturar a mano o automático excluyen `pago_id` no nulo (ADR 0035); un cobro ya facturado que se vincula a una venta mantiene `CobroRecibidoFacturado` (ya existe, `facturacion.go:178`).
- API (PIN solo donde RN-21 lo pide; el resto, sesión de dispositivo):
  - `PUT /api/cuentas-cobro/{id}/facturacion` `{activo, rubro_id, pin}`: activar/pausar/reanudar. PIN + auditoría `FACTURACION_COBROS_CAMBIADA` (acción nueva en RN-21: propuesta al Dueño si no está en el maestro).
  - `POST /api/cobros-recibidos/{id}/facturar` sin PIN, audita `COBRO_FACTURADO_MANUAL`.
  - `POST /api/cobros-recibidos/{id}/no-es-venta` y `/volver-a-revisar` sin PIN, audita `COBRO_NO_ES_VENTA`.
  - `POST /api/fiscal/cobros-recibidos/{id}/nota-credito` `{monto_centavos?, pin}`: PIN + auditoría `NOTA_CREDITO_COBRO` (hueco 10: también para vinculados; bloqueada con factura en trámite/rechazada o NC pendiente).
  - `GET /api/cobros-recibidos` suma `comprobante` (estado, número) y `motivo_a_revisar`. Importes `*_centavos`. WS: reutiliza el aviso de cobros.
- Frontend: sin atajo nuevo (ADR 0028, como 0033); botones grandes por fila, confirmación con modal de PIN reutilizado; textos rioplatenses cortos.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestElegibleRN23` (CVU/MP sí, otro ingreso no, tope `>=`, 0 sin tope, 5 días, antes de `facturar_desde`) | tabla dominio | RN-23.1/.2/.4, CP-50 | `pagos/dominio/facturacion_cobro_test.go` |
| `TestTransicionesFacturacionCobro` (AFacturar sin salida, NoEsVenta→ARevisar) | tabla | 7.4, RN-23 | `pagos/dominio/cobro_recibido_test.go` |
| `TestDecidirCobroRecibido` (C 11, 99/0/5, CUIT cuenta, monto exacto) | tabla | RF-81, RN-16, RN-23.5 | `fiscal/dominio/politica_cobro_test.go` |
| `TestMigracion0031` (CHECK activo exige desde y rubro, índice único vigente, descartado permite otro, NC ≤ monto) | integración SQLite | RN-23.3, ADR 0044 | `migrations/cobros_facturacion_test.go` |
| `TestAutomaticoUnaFactura` (3 consultas del poller + reinicio del worker = 1 comprobante) | integración | CP-48, RN-23.3 | `fiscal/servicio/facturacion_cobro_test.go` |
| `TestCuentaPausadaNoFactura`, `TestOtroIngresoNoFactura`, `TestMontoDesdeTopeARevisar`, `TestMasDe5DiasARevisar`, `TestReanudarNoRetroactivo` | integración | CP-50, RN-23.2/.4 | ídem |
| `TestPausaCierraEventoEncolado` (cobro queda Recibido, sin comprobante) | integración | hueco 11 | ídem |
| `TestVentaConCobroFacturadoNoRefactura` (vincula, 0 comprobantes nuevos) | integración | CP-49, RN-23.3 | `fiscal/servicio/facturacion_cobro_test.go` |
| `TestCarreraPollerVsCaja` (vinculación y worker en dos goroutines, 200 vueltas; siempre ≤1 factura y estado coherente) | integración | CP-48/49 | ídem |
| `TestFacturarAManoVinculadoRechazado`, `TestNoEsVentaSinPINAudita` | integración | RN-21, ADR 0035 | `pagos/servicio/facturacion_cobros_test.go` |
| `TestActivarPausarPIN` (sin PIN 403, auditoría, rubro del CUIT deshabilitado bloquea) | integración | RF-81, RN-21 | ídem |
| `TestNCCobroRecibido` (total, parcial, tope Σ NC, CbtesAsoc, PIN, bloqueos) | integración | RF-81/RF-38, ADR 0044 | `fiscal/servicio/nota_credito_cobro_test.go` |
| `TestHTTPCobrosFacturacion` (contratos, códigos, sin secretos) | integración HTTP | RF-81, RN-21 | `pagos/adaptadores/http/…_test.go` |
| `CobrosRecibidos.test.ts` (estado de botones por estado/vínculo/pausa) | Vitest | RF-81 | `frontend/src/views/` |
| `cobros-recibidos-facturacion.spec.ts` (activar con PIN, llega cobro falso y sale factura, pausar, a mano, No es venta, NC) | Playwright | CP-48, CP-50, RF-81 | `frontend/e2e/` |
Orden por tanda: dominio → migración/integración → HTTP → pantalla; las pruebas primero y rojas (sin escenarios Gherkin @PC-3: hueco 1, se anota en el cierre).

## Verificación
- `make test`, `make lint`, `make test-e2e SPEC="e2e/cobros-recibidos-facturacion.spec.ts"` y la suite que toca la caja (e2e completo antes de cerrar).
- Manual (Dueño): activar una cuenta de prueba (`POS_MP=falso`), simular un ingreso, ver la factura PendienteCAE→Autorizada con `POS_ARCA=falso`, pausar y ver que no sale.
- [Persona]: ninguna; la prueba en homologación es T-PC3-10.

## Decisiones
- ADR 0047 «Facturación de cobros recibidos»: evento propio (excepción a los dos eventos de ADR 0040), `AFacturar` final, transición en la tx del comprobante, pausa, `facturar_desde`, tope congelado, fecha de emisión.
- ADR 0048 «NC de un cobro recibido»: reglas de ADR 0044 aplicadas a `cobro_recibido_id`, vinculados incluidos.
- CLAUDE.md: línea en «Eventos de facturación» (ADR 0040) con el tercer evento.
- Propuesta al maestro (no se edita): acciones de RN-21 `FACTURACION_COBROS_CAMBIADA` y `NOTA_CREDITO_COBRO` si no figuran; escenarios Gherkin @PC-3 de cobros recibidos. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-fiscal, revisor-pagos, revisor-datos, revisor-dinero, revisor-seguridad, revisor-pruebas (mutación a mano del índice único y de la verificación `pago_id`), verificador. Abogado del diablo en la Parada 1 (riesgo alto).

## Fuera de alcance
Conciliación mensual y exportación (T-PC5-08, RF-89), homologación completa (T-PC3-10), Cajero/PIN condicionado (PC-4), conciliación avanzada de `ARevisar` (PC-5), atajos de teclado, consulta de ARCA al clasificar, NC automática al devolver una venta con cobro vinculado (límite de ADR 0044).

## Riesgos
- Carrera poller/worker vs caja que vincula: la `pago_id` y el estado se verifican dentro de `Aplicar` (conexión de escritura única, serializa) y el índice único cubre el resto; prueba de carrera repetida.
- Envío entre cuentas propias (ENVIO_MP) se factura de más: límite aceptado en propuesta 0017; botón «No es venta» y NC lo corrigen.
- Cobro ya facturado y vinculado a venta que se devuelve: sin NC automática; se hace desde la pantalla.
- Migración toca `cuenta_cobro` (tabla con triggers): probar con datos existentes y que no rompa 0014/0016.
- Hueco 11: si el Dueño quiere que la pausa deje salir lo ya encolado, cambia solo el cierre del evento.

## Cambios de la Parada 1 (vuelta 1: Dueño delegado + abogado del diablo)
1. **Manual antes que automático (RN-23.3, 3.ª oración):** `EmparejarTransferenciaManual` corre antes de evaluar la elegibilidad y de publicar el evento, en la misma tx del poller. Prueba nueva: venta con Transferencia Manual ya facturada + llega el cobro a cuenta con automática activa → vinculado/`ARevisar`, 0 comprobantes nuevos.
2. **RN-23.6:** prueba de que la Factura C de un cobro recibido (sin `venta_id`) suma al tope anual del CUIT (RN-02) y su NC resta.
3. **Facturar a mano sin rubro (hueco 13):** exige el rubro de la cuenta; sin `rubro_id` o con el rubro deshabilitado en `CUIT_RUBRO` se bloquea con mensaje. Prueba.
4. **Descartado:** el índice único parcial lo tolera, pero el manejador y «Facturar a mano» lo rechazan (no se refactura, ADR 0045). Prueba del rechazo. `TestMigracion0031` solo prueba el índice; el rechazo se prueba en el servicio. Un `AFacturar` cuyo comprobante quedó `Descartado` se muestra como «Factura descartada: revisar a mano» (sin estado nuevo) y es lo que lista la conciliación de T-PC5-08.
5. **RN-21:** las tres acciones ya figuran en el maestro; se quita la propuesta. Los códigos de auditoría se mapean a esas filas en el ADR 0047. «Volver a revisar» audita sin PIN.
6. **Verificación manual** opcional (la cubre la spec e2e).
7. **Hueco 11 (Dueño delegado):** pausa = no sale nada, ni lo ya encolado; el cobro queda `Recibido` y facturable a mano. Va al ADR 0047 y al CHANGELOG.
8. **Hallazgo AD-1 (evento viejo):** el evento con `manual=false` solo actúa si el cobro está en `Recibido`, sin `pago_id`, con `fecha_pago >= facturar_desde` vigente y cuenta activa y no pausada; en cualquier otro caso se cierra sin emitir (`CierreOmitido`). Pruebas: «No es venta» → «Volver a revisar» con evento en `SeguirEn` no factura; pausar/reanudar con evento viejo no factura lo anterior a la reanudación.
9. **AD-2 (CP-49 y `AFacturar` final):** el vínculo manual (ADR 0035, dec. 6) solo toma cobros `Recibido`, y el integrado (dec. 8) escribe `pago_id` sin cambiar el estado: ninguno exige `AFacturar→ARevisar`. Un cobro en `AFacturar` o con comprobante nunca es candidato de otra venta (se agrega a `EmparejarTransferenciaManual` y se prueba); la venta que lo reclame queda en D1/`ARevisar` visible, sin tocar la factura.
10. **AD-3 (cruce venta/cobro):** el chequeo `pago_id IS NULL` y `CobroRecibidoFacturado` se hace dentro de la tx de `Aplicar` del worker, y la vinculación en la tx de la venta, ambas por la conexión de escritura única; prueba `TestCarreraPollerVsCaja` incluye el orden «el worker factura el cobro con `pago_id` nulo y luego se confirma la venta mixta» (resultado: la venta no factura ese pago).
11. **AD-4 (rubro):** el worker también verifica el rubro contra `CUIT_RUBRO` vigente; si no está habilitado, el cobro pasa a `ARevisar` con motivo.
12. **AD-6 (NC):** la NC de cobro busca el comprobante por `cobro_recibido_id` o, si el cobro está vinculado, por el `pago_id` de la venta; ambos caminos (pantalla de cobros y devolución, ADR 0044) usan **la misma reserva de saldo por inserción**. Prueba: Σ NC ≤ monto cruzando los dos caminos.
13. **Menores:** tope ilegible o error al leer la política → falla cerrado (`ARevisar`, no emite); reencender `ver_cobros` no recoge cobros anteriores a `facturar_desde` (RN-23.2); receptor: la factura de un cobro es siempre Consumidor Final 99/0/5, y una venta con receptor identificado que reclame un cobro ya facturado queda en D1/`ARevisar` (no se vincula, ver 9).

## Cambios de la Parada 1 (vuelta 2: Dueño delegado)
Sustituyen a los puntos 9, 12 y 13 de arriba en lo que contradigan.
- **9′ (CP-49, RN-23.3):** un cobro `AFacturar` (o con comprobante) **sin `pago_id`** SÍ es candidato de vínculo 1:1: se escribe `pago.id_externo` y `cobro_recibido.pago_id` sin cambiar el estado (como ADR 0035 dec. 8; el trigger `cobro_recibido_inmutable` permite `pago_id` NULL→valor en cualquier estado) y `planVenta` salta el pago (`facturacion.go:162`), así que la venta no emite otra factura. Se amplía `cobrosSinVinculo` y `VincularCobroRecibido` (hoy `estado IN ('Recibido','ARevisar')`) a `AFacturar`; el ADR 0047 anota que ajusta la dec. 6 del 0035. Pruebas de CP-49 por los dos caminos (integrado y manual): 0 comprobantes nuevos. Se retira de 9 la frase de que `AFacturar` no es candidato.
- **13′:** se quita la excepción de «venta con receptor identificado»: se vincula igual y no se emite otra factura (RN-23.3; `politica.go:118` ya lo contempla).
- **12′ (NC):** la migración 0031 recrea el trigger `comprobante_fiscal_nc_alta` (0026) para aceptar el mismo `cobro_recibido_id` (hoy exige `venta_id`), con el mismo tope por `cbte_asociado_id`; `InsertarNC` copia `cobro_recibido_id`; prueba de migración con NC de venta existentes. La pantalla de cobros hace NC solo de comprobantes con `cobro_recibido_id`; si la factura es de la venta (`pago_id`), la NC sale solo por la devolución (ADR 0044) y la pantalla lo bloquea con mensaje. Se retira de 12 el camino «por `pago_id` de la venta»; el cruce de reservas deja de existir.

## Precisiones para F3 (Dueño delegado, vuelta 3: APROBADO)
1. `VincularCobroRecibido` hoy hace `SET pago_id = ?, estado = 'ARevisar'`: para un cobro `AFacturar` debe conservar el estado (el trigger aborta `AFacturar→ARevisar`). La prueba de CP-49 por el camino manual afirma que el estado final sigue en `AFacturar`.
2. La prueba de migración de 12′ cubre también que una NC con `cobro_recibido_id` distinto al de su factura, o que mezcle venta y cobro, se rechaza.
