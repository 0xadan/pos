# Auditoría de etapa — PC-3 (ARCA)

- **Fecha:** 2026-12-12 · **Base:** `ea07a31` (tag `etapa-pc-2`) → `ff52d3b` (main) · 217 commits, 548 archivos, +57 723 / −386.
- **Alcance:** T-PC3-01 a T-PC3-12 (WSAA y certificados, WSFEv1, cola por serie e idempotencia, política por pago, validaciones al abrir el cobro, factura impresa, NC, contingencia, tope anual, homologación, cobros recibidos, receptor de `Alt+W`) y ADR 0037–0049. Además, un repaso de todo el outbox. T-PC3-10 está `cerrada salvo [Persona]`: la corrida real no cuenta como faltante.
- **Verificado sin hallazgos:**
  - **Capas.** `fiscal/dominio` solo importa `shared/{dinero,registro}`. Ningún módulo importa a otro fuera de `adaptadores/`. `guardarrailes.py --todo`: 0 errores.
  - **Emisión.** El número y la fecha se guardan en una transacción propia antes de `FECAESolicitar` (`servicio/emision.go:162-188`). Con número guardado se consulta `FECompConsultar` antes de reenviar (`:126-145`). Un rechazo con envío previo consulta antes de liberar (`:224-231`). ARCA nunca se llama dentro de una transacción: `Destrabar` consulta fuera de `EnTransaccion` (`contingencia.go:635`). La base sostiene un número en vuelo por serie y un número único (`0019:45,47`). El vencido no se reenvía (`emision.go:140`).
  - **Manejadores del outbox.** `VentaFacturacionPedida`, `CobroCCFacturacionPedida` y `CobroRecibidoFacturacionPedida` recalculan dentro de `Aplicar` y saltean lo que ya existe (`yaTieneComprobante`, también `Descartado`). Los respaldan los únicos `comprobante_fiscal_pago`, `_c_venta` y `_cobro_vigente`. `ComprobanteEmisionPedida` no hace nada sobre un comprobante resuelto. El destrabe y el reenvío son idempotentes (pruebas `DosVecesSeguidas…` y `DobleClic409`). `TestAutomaticoUnaFactura_CP48` entrega 3 veces el mismo evento. Hardware y el repartidor siguen idempotentes.
  - **Secretos.** Token y Sign se tachan de todo texto que sale del adaptador (`wsfe/cliente.go:120`) y los XML se guardan sin ellos. `clave_pem` entra como `registro.Secreto` y ningún JSON de salida expone certificado, clave, TA ni XML. Los logs de `fiscal` solo llevan CUIT, ids y códigos fijos.
  - **Documentación.** CHANGELOG cita T-PC3-01..12. La skill `arca-wsfev1` y `maquinas-estados` coinciden con ADR 0039–0048 (plazos de 8 y 9 s, `EsperaCAE` de 10 s, Vencido derivado, NC sin descarte). Los cambios del maestro vienen de las propuestas 0029–0031 y de la decisión 10.6 #4 del Dueño.
  - **`go test -race`.** 0 carreras de datos en `fiscal/...`, `pos/...` y `pagos/...` (ver H1).

## auditor-etapa — PC-3
Veredicto: CAMBIOS REQUERIDOS (0 BLOQUEANTE · 4 IMPORTANTE · 11 MENOR)

### Compuerta `-race`
- [IMPORTANTE] H1 `go test -race -timeout 40m ./internal/fiscal/... ./internal/pos/... ./internal/pagos/...` no da verde, aunque no hay ninguna `DATA RACE`:
  - (a) `fiscal/servicio/homologacion_cien_test.go:298` exige menos de 20 s de reloj real. Sin `-race` la corrida tarda 2,6 s; con `-race` tarda 36,6 s y la prueba falla (`TestCien_CortesOutboxCeroDuplicados`).
  - (b) con el timeout por defecto (10 min), `pos/servicio` sigue cortando con `panic: test timed out` (H14 de PC-2, sin retomar). Tarda 1854 s; `fiscal/servicio` tarda 1134 s y `pagos/servicio` 305 s.

  Regla: CLAUDE.md «Definición de terminado» (pruebas en verde). Propuesta: saltear el umbral de tiempo con `-race` (build tag `race`) o subirlo a un múltiplo; agregar un target `make test-race` con `-timeout 45m` acotado a `fiscal`, `pos` y `pagos`, para correr en el cierre de etapa y en CI nocturno. *Chico.*

### Arquitectura y duplicación
- [IMPORTANTE] H2 `fiscal` escribe la máquina de estados del cobro recibido, que es de `pagos`, por fuera de su dominio:
  - `fiscal/servicio/facturacion_cobro.go:135` hace `UPDATE cobro_recibido SET estado = ?` con los literales `'Recibido'`, `'ARevisar'` y `'AFacturar'`.
  - `fiscal/dominio/cobro_recibido.go:71-92` repite los literales de estado, los tipos `"TRANSFERENCIA_CVU"` y `"ENVIO_MP"`, y el plazo de 5 días (`LimiteDiasCobroRecibido`). Todo eso ya existe en `pagos/dominio` (`cobro_recibido.go:18`, `facturacion_cobro.go:42-62` `ElegibleRN23`, `LimiteDiasFacturacionCobro`).

  RN-23 queda escrita dos veces y unida solo por texto. El trigger `cobro_recibido_transicion` (0016:50) frena las transiciones inválidas, pero no un cambio de nombre ni que las dos reglas diverjan. Es el mismo patrón que el H2 de PC-2. Regla: CLAUDE.md «Arquitectura» (cuatro máquinas explícitas) y la skill `hexagonal-puertos`. Propuesta: una prueba de contrato que recorra los estados y tipos de `pagos/dominio` y los compare con los literales de `fiscal`, y un vector común `testdata/fiscal/rn23_elegibilidad.json` que lean las dos funciones. Opcional: un puerto `TransicionCobroRecibido` que implemente `pagos/adaptadores/sqlite` y que se use en la transacción de `Aplicar`. *Mediano.*
- [IMPORTANTE] H3 RN-09 («igual o superior al tope exige receptor; tope 0 = nunca») está escrita cuatro veces: `fiscal/dominio/receptor.go:16` (`ExigeIdentificacion`, la canónica, que `contabilidad` recibe inyectada en `main.go:380`), `pos/servicio/validacion_fiscal.go:126`, `pagos/dominio/facturacion_cobro.go:55` y `frontend/src/lib/cobro.ts:521`. No hay un vector compartido en `testdata/`. Regla: CLAUDE.md «Validaciones fiscales al abrir el cobro» y el rol de auditor (duplicación Go/frontend sin vector). Propuesta: inyectar `ExigeIdentificacion` en `pos` y `pagos`, como ya se hace en `contabilidad`, y crear `testdata/fiscal/rn09_tope.json` (bordes −1, =, +1 y tope 0) que lean Go y Vitest. *Chico.*
- [MENOR · ✅ corregido (T-PC6-13: `Llamada`, `Corte` y `Op` pasan a `fiscal/dominio/cortes.go`; `homologacion.go` ya no importa `cortes`)] H4 `fiscal/servicio/homologacion.go:13` importa `fiscal/adaptadores/cortes` (tipo `Llamada`). Regla: skill `hexagonal-puertos` (ningún servicio importa adaptadores). Propuesta: mover `VerificarSeries` y `VerificarSecuencia` al paquete `cortes` o a `cmd/server/homologacion.go`, o llevar `Llamada` al dominio. *Chico.*
- [MENOR · ✅ corregido (T-PC6-13: `Emisor.AdoptarEnTx` lo usan `emision.go` y `contingencia.go`; `TestEmisor_AdoptarEnTx`)] H5 `contingencia.go:654-669` (`DestrabeFacturado`) copia `Emisor.facturar` (`emision.go:253-273`): formato del vencimiento, `MarcarFacturada`, `AplicarNC` de la NC y `Disparar`. Además, `contingencia` entra a `s.emi.repo`, `.cli`, `.cond` y `.plazo`. Es el #3 de T-PC3-08, sin retomar. Propuesta: `Emisor.AdoptarEnTx(ctx, tx, c, a)` y `Emisor.ConsultarEnPV`. *Chico.*
- [MENOR · ✅ corregido (T-PC6-13: `dominio.BloqueoNC` único, `TestBloqueoNC_Prioridad`; un solo `publicarEmision`, que la contingencia delega)] H6 Los bloqueos de la NC (rechazada → pendiente → NC pendiente) están escritos dos veces, en `nota_credito.go:126-142` y `nota_credito_cobro.go:59-71`. `Publicar(EventoComprobanteEmisionPedida, …)` aparece cuatro veces (`facturacion.go:136`, `facturacion_cobro.go:117`, `nota_credito.go:108`, `contingencia.go:385`). Propuesta: `dominio.BloqueoNC(estado, ncRechazadas, ncPendientes)` y un solo `publicarEmision`. *Chico.*
- [MENOR · ✅ corregido (T-PC6-13: prueba de contrato de los eventos del outbox en `cmd/server`, `TestContrato_EventosDelOutbox`)] H7 El nombre del evento `VentaFacturacionPedida` está definido dos veces (`pos/servicio/factura_manual.go:14` y `fiscal/servicio/facturacion.go:25`) y `'VentaConfirmada'` va como literal en SQL (`fiscal/servicio/nota_credito.go:163`). El contrato del outbox es solo texto. Propuesta: una prueba de contrato en `cmd/server` que compare las constantes de ambos módulos. *Chico.*

### Código muerto y comentarios viejos
- [MENOR · ✅ corregido (T-PC6-13: comentario de `manejador.go`, eventos de `facturacion.go`, nombre de la prueba de ronda y `t.Skip` de `caja_test.go`)] H8 Comentarios y nombres que quedaron atrás:
  - `fiscal/servicio/manejador.go:14` dice «Lo publicará T-PC3-04 (no está conectado…)», y ya está conectado.
  - `facturacion.go:43` nombra dos eventos y el manejador atiende tres.
  - `facturacion_ronda1_test.go` tiene nombre de ronda (R8 de T-PC3-04).
  - `cmd/server/caja_test.go:243` conserva el `t.Skip` muerto (H7 de PC-2).

  Propuesta: limpieza. *Chico.*

### Secretos y logs
- [MENOR · ✅ corregido (T-PC6-13: el log de condiciones IVA registra solo el código, `atributosError`; `TestCondiciones_ErrorNoSeLoguea`)] H9 `fiscal/servicio/condiciones.go:123` registra `"error", err` crudo del WSFE (transporte o URL), mientras la emisión decidió no guardar errores crudos (`manejador.go:61-66`, #4 de T-PC3-03). No es un secreto, porque Token y Sign van en el cuerpo y se tachan, pero el criterio no es parejo. Propuesta: registrar solo el código de `*dominio.Error`. *Chico.*

### Documentación contra código
- [MENOR · ✅ corregido (T-PC6-13: (a) CLAUDE «ARCA» y la skill `arca-wsfev1` dicen cola por CUIT + PV + tipo; (c) ADR 0039 ya no dice pendiente, lo resuelve ADR 0045; (d) ADR 0047 cubre el doble clic (D5). (b) ya estaba bien en CLAUDE «Red»)] H10 Textos que contradicen o quedaron atrás de las decisiones:
  - (a) CLAUDE.md «ARCA» y la skill `arca-wsfev1` («Cola y orden») dicen «una cola por CUIT + Punto de Venta». ADR 0039 y el código serializan por CUIT + PV + **tipo** (`emision.go:71`): una NC no espera a la factura de su PV.
  - (b) CLAUDE.md «Red»: «El token va únicamente en el encabezado de autorización». Aparece pegado a WSFEv1 y no vale para ARCA, donde Token y Sign viajan en `<Auth>` del cuerpo SOAP (ADR 0038).
  - (c) El encabezado de ADR 0039 sigue con «Pendiente del Dueño: cómo se destraba», que ya resolvió ADR 0045.
  - (d) ADR 0047:49 marca la «revisión D5, abierta», aunque `insertar` + `yaTieneComprobante` ya lo cubren.

  Propuesta: ajustar la redacción. *Chico.*

### Archivos que crecieron de más
`CajaPC.svelte` 2686 · `ModalCobro.svelte` 2015 · `importador.go` 1330 · `ModalConsultarVentas.svelte` 1079 · `Clientes.svelte` 836 · `pos/servicio/ticket.go` 830 · `lib/ticket.ts` 817 · `contabilidad/servicio/clientes.go` 777 · `pos/dominio/ticket.go` 741 · `fiscal/servicio/contingencia.go` 738. Los que más cambiaron en la etapa: `contingencia.go` (nuevo), `fiscal/servicio/homologacion.go` (516), `wsfe/cliente.go` (484), `ModalCobro.svelte` (+372), `FacturacionPendiente.svelte` (365, nuevo) y `ModalConsultarVentas.svelte` (+341).
- [IMPORTANTE] H11 El H9 de PC-2 no se retomó y los archivos siguieron creciendo:
  - `CajaPC.svelte`: de 2590 a 2686 líneas, con 1868 de script y 87 funciones.
  - `ModalCobro.svelte`: de 1641 a 2015, con 1103 de script y 44 funciones.
  - `ModalConsultarVentas.svelte`: de 755 a 1079.

  El rediseño en Claude Design está previsto justo después de PC-3. Regla: CLAUDE.md «Interfaz gráfica» (ADR 0028, capa visual separada de la lógica). Propuesta: antes del rediseño, sacar de `CajaPC` el store `stores/cobroCaja.svelte.ts` (QR, Point, transferencia, mixto, factura `C`) y llevar la lógica del receptor y el tope de `ModalCobro` a `lib/cobro.ts` y `lib/receptor.ts`, con Vitest. Partir `ModalCobro` en `TramosCobro`, `SelectorCuenta` y `ReceptorFiscal`, y `ModalConsultarVentas` en lista + detalle de comprobantes. *Grande.*
- [MENOR · descartado (T-PC6-13: `contingencia.go` tiene 738 líneas, menos de 800; criterio del auditor)] H12 `fiscal/servicio/contingencia.go` (738) se acerca a 800 líneas. Propuesta: partirlo en `pendientes.go` (listado), `reenvio.go`, `descarte.go` y `destrabe.go`. *Chico.*

### Pendientes
- [MENOR · ✅ mayormente corregido (T-PC6-13: R7 con un único `Warn` por pago sin CUIT; trigger `venta_receptor_forma_insert` e índice `cuit_rubro_rubro` (migración 0050); `TestEmisor_Emitir_DisparaCondiciones`; T-PC3-11 D2 con `TestReanudarSinRubroNuevo`. Arrastres de PC-2: ver AUDITORIA-PC-2)] H13 Menores de `04-revision.md` que nadie retomó:
  - T-PC3-04 R7: un pago digital de una cuenta sin CUIT solo deja `Warn` cada 5 min, sin tope.
  - T-PC3-05: el trigger `venta_receptor_forma` es solo `BEFORE UPDATE` (`0021:33`) y no cubre INSERT; falta el índice `cuit_rubro(rubro_id)`; `Condiciones.Disparar` después de emitir no tiene prueba propia.
  - T-PC3-11 D2: `ConfigurarFacturacionCobros` exige un rubro nuevo aunque la cuenta ya tenga uno.
  - Arrastres de PC-2 todavía abiertos: H3 (esqueleto de cobro integrado), H4 (`limite()` perezoso, `cobros_recibidos.go:84`), H5 (`Point.Devolver` sin llamador), H6 (los `.py` en `docs/tareas/T-PC2-02/`), H8 (`"venta-%d-manual"`, `pos/servicio/cobro.go:255`), H11 (429 contra CLAUDE.md) y H16 (`configQR` se llama 3 veces en `main.go`).

  Propuesta: una tarea de corrección «menores PC-3», antes de PC-6 para H8. *Mediano.*
- [MENOR] H14 Esperan al Dueño (no bloquean):
  - la corrida real de T-PC3-10 en homologación y producción, con sus certificados;
  - las propuestas 0032, 0033 (RN-21 de la contingencia, citada como pendiente en ADR 0045) y 0034, sin aprobar;
  - la revisión del Dueño real de ADR 0041 (`Alt+W`, condiciones 1, 4 y 6);
  - los supuestos «sin verificar» de ADR 0037, 0038 y 0039, que se confirman en la corrida de T-PC3-10;
  - T-PC2-08 (persona);
  - el alta del PV exclusivo en ARCA y `POS_ARCA=produccion` al instalar.
- Un `TODO PC-4` con dueño (`contabilidad/servicio/clientes.go:363`, PIN de Cajero por RN-21). No hay `FIXME`. Pruebas salteadas: solo por entorno (root, FIFO, openssl, `POS_MEDIR`), más H8.

### Tiempos
- `make test`: **75 s** en verde (66 paquetes Go en caché; Vitest 67 archivos / 1978 pruebas). Sin caché (`-count=1`): `fiscal/servicio` 80 s · `pos/servicio` 68 s · `cmd/server` 37 s · `pagos/servicio` 8 s.
- Las 5 pruebas Go más lentas (nivel superior): `TestVerificarSeries_DetectaFallas` 6,0 s · `TestCien_SinCortesMismoResultado` 3,6 s · `TestAperturaCobro_CP28_RubroNoHabilitado` 2,8 s · `TestCien_CortesOutboxCeroDuplicados` 2,7 s · `TestHomologacion_Guardas` 2,4 s.
- `make test-e2e`: **no se volvió a medir** (para no chocar puertos con otra corrida). La última suite entera (F5 de T-PC3-12) dio 208 pruebas en verde; antes se midieron 205 en 334 s con 3 partes y 200 en 12 m 17 s.
- [MENOR] H15 e2e: hay 78 `waitForTimeout` fijos (64 en PC-2) y hubo fallas intermitentes en las verificaciones: `informe-ventas.spec.ts:65` falló 2 de 2 en T-PC3-04, y una corrida de 3 partes falló 2 veces antes de pasar. Propuesta: cambiar las esperas fijas de las specs de cobro y facturación por `expect.poll` o `toHaveText`. *Mediano.*

## Arreglos propuestos (por riesgo)
1. **H2** Contrato RN-23 y estados del cobro recibido entre `pagos` y `fiscal` (prueba de contrato + vector común). *Mediano.*
2. **H3** RN-09 en un solo lugar en Go + vector `testdata/fiscal/rn09_tope.json` para Go y Vitest. *Chico.*
3. **H1** Compuerta `-race` posible: umbral de tiempo fuera de `-race` y `make test-race` con `-timeout 45m`. *Chico.*
4. **H11** Partir `CajaPC`, `ModalCobro` y `ModalConsultarVentas` (stores y lógica pura con Vitest) antes del rediseño. *Grande.*
5. **H13** Menores PC-3 y arrastres de PC-2 (H8 antes de PC-6). *Mediano.*
6. **H5/H6/H7** `AdoptarEnTx`, `BloqueoNC`, un solo `publicarEmision` y contrato de nombres de evento. *Chico.*
7. **H15** Esperas fijas del e2e. *Mediano.*
8. **H4/H8/H9/H10/H12** Limpieza: import de `cortes`, comentarios viejos, log de condiciones IVA, redacción de CLAUDE.md, skill y ADR, partir `contingencia.go`. *Chico.*

## Decisión del Dueño delegado (2026-12-12)
Veredicto: APROBADO, con el cierre de PC-3 condicionado a 4 correcciones, una por iteración (flujo `corregir`, rama `corregir/pc-3-<n>`). Ninguna cambia el maestro.

| Orden | Hallazgo | Decisión | Estado |
| :--- | :--- | :--- | :--- |
| 1 | Cajero C1: `PUT /api/caja/ticket/factura` devuelve `venta.cliente = null` y traba el fiado con `C` (RN-04, CP-07, ADR 0040) | CORREGIR: prueba Go de la respuesta y e2e de fiado con `C` | corregido (`corregir/pc-3-1`, `docs/tareas/FIX-20261212-c1-pc3/`) |
| 2 | Cajero C2: sin botón visible para `Alt+T`, `Alt+W` ni para asignar cliente (`W`) sin cliente previo (ADR 0028) | CORREGIR: solo esas tres entradas visibles, sin rediseño ni los menores de 44 px | corregido (`corregir/pc-3-2`, `docs/tareas/FIX-20261212-c2-pc3/`) |
| 3 | H3: RN-09 escrita cuatro veces | CORREGIR: inyectar `ExigeIdentificacion` en `pos` y `pagos` y crear `testdata/fiscal/rn09_tope.json` para Go y Vitest, sin cambiar el comportamiento | corregido (`corregir/pc-3-3`, `docs/tareas/FIX-20261212-h3-pc3/`) |
| 4 | H2: estados del cobro recibido duplicados entre `pagos` y `fiscal` | CORREGIR, solo con pruebas: contrato de estados y tipos y vector `rn23_elegibilidad.json`. El puerto opcional va a `docs/ideas.md` | corregido (`corregir/pc-3-4`, `docs/tareas/FIX-20261212-h2-pc3/`) |
| — | H1: compuerta `-race` | DIFERIR: tarea «menores PC-3», antes del tag `etapa-pc-4` | en `docs/ideas.md` |
| — | H11: partir los componentes grandes | DIFERIR: primer paso del rediseño; mientras tanto, la lógica nueva va a `lib/` o `stores/` | en `docs/ideas.md` |
| — | Rendimiento I1 (y M1) | DIFERIR: medir en la PC del local; si pasa de 150 ms, migración con índice cubridor antes de instalar | en `docs/ideas.md` |

- Duda RN-09 del cajero (mixto con `C`): la resuelve el maestro (sección 4, RN-09: «el monto se compara por comprobante…, no por el total de la venta»). No se cambia nada.
- Los menores H4–H10, H12, H13 y H15 van a la tarea «menores PC-3» (anotada en `docs/ideas.md`). Los menores del cajero también están en `docs/ideas.md`.
- Después de las 4 correcciones: `make test`, `make lint` y `make test-e2e` en verde, `CIERRE-PC-3.md`, confirmación del Dueño delegado y tag `etapa-pc-3`.
