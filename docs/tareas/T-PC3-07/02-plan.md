# Plan — T-PC3-07 Nota de Crédito total y parcial

Estado: **aprobado** (Dueño delegado, 3.ª consulta, 2026-12-12). Orden de lectura: vuelta 2 manda sobre vuelta 1, que manda sobre el plan.

## Resumen (lo que ve el Dueño)
Al devolver en `Alt+T` una venta con factura, el sistema emite solo la Nota de Crédito C contra esa factura: si es total, una por factura y por lo que le queda; si es parcial, por lo devuelto en ese medio. Si hay varias facturas posibles para un medio, el cajero elige una tocando su tarjeta. Cada factura muestra su monto, las NC con CAE y el saldo, y la NC se imprime o se entrega desde su tarjeta. Si ARCA está caído, la devolución se confirma igual y la NC sale después. Se prueba con CP-11 (total y parcial) contra el WSFE falso.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0025_nota_credito.sql` | nuevo | Vínculo devolución↔NC y triggers de reserva y transición (ver Datos) |
| `backend/migrations/nota_credito_test.go` | nuevo | Triggers: tope, asociado válido, solo agregado, transición según la suma |
| `backend/internal/fiscal/dominio/wsfe.go` | modif. | `CbteAsoc`; `Validar` acepta el tipo 13 con un solo asociado de tipo 11 y el tipo 11 sin asociado |
| `backend/internal/fiscal/dominio/comprobante.go` | modif. | `CbteAsociadoID` y `Asociado *CbteAsoc` en `Comprobante`; `Solicitud()` arma `CbtesAsoc` |
| `backend/internal/fiscal/dominio/emision.go` | modif. | `MismoContenido` compara el asociado en el tipo 13 cuando ARCA lo devuelve |
| `backend/internal/fiscal/dominio/nota_credito.go` | nuevo | `RepartirNC` (puro) y `EstadoTrasNC(monto, ΣconCAE)`; errores fijos con mensaje |
| `backend/internal/fiscal/adaptadores/wsfe/cliente.go` | modif. | `<CbtesAsoc>` en `FECAESolicitar`; lee `CbtesAsoc` en `FECompConsultar` |
| `backend/internal/fiscal/adaptadores/falso/wsfe.go` | modif. | Guarda y devuelve el asociado; rechaza si el asociado no fue emitido (código fijo) |
| `backend/internal/fiscal/adaptadores/sqlite/comprobantes.go` | modif. | Lee el asociado (JOIN); `AplicarNC`; `InsertarNC`; listado con medio, NC con CAE y saldo |
| `backend/internal/fiscal/servicio/emision.go` | modif. | `facturar`: en la misma transacción, si es tipo 13, `AplicarNC` sobre el asociado |
| `backend/internal/fiscal/servicio/nota_credito.go` | nuevo | `PlanNCEnLectura` y `ReservarNCEnTx`: bloqueos, reparto, insertar NC, vínculo y `ComprobanteEmisionPedida` |
| `backend/internal/fiscal/servicio/entrega.go` | modif. | `ComprobanteVenta` suma `Medio`, `NCConCAE`, `Saldo` y el asociado |
| `backend/internal/fiscal/adaptadores/http/comprobantes.go` | modif. | Campos nuevos del JSON (ver API) |
| `backend/internal/pos/dominio/devolucion.go` | modif. | `TramoDevolucion.ComprobanteID int64` (0 = automático) |
| `backend/internal/pos/servicio/devolucion.go` | modif. | Puerto `NotasCredito`: plan en lectura antes del PIN y reserva en la transacción; NC en la auditoría y el resultado |
| `backend/internal/pos/servicio/servicio.go` | modif. | Puerto `NotasCredito` y `ConNotasCredito` |
| `backend/internal/pos/adaptadores/fiscal/adaptador.go` | modif. | Implementa `NotasCredito`, traduce los errores a `pos/dominio.Error`; `ComprobanteImprimible` acepta el 13 |
| `backend/internal/pos/adaptadores/falso/adaptadores.go` | modif. | `NotasCredito` falso (sin NC) para las pruebas de pos existentes |
| `backend/internal/pos/adaptadores/http/devoluciones.go` | modif. | `tramos[].comprobante_id` y `notas_credito` en la respuesta |
| `backend/internal/hardware/dominio/factura.go` | modif. | `TipoCbte` y `Asociado` en `DatosFactura`; título «NOTA DE CRÉDITO C», «Cód. 013» y la línea del asociado |
| `backend/internal/hardware/adaptadores/fiscal/fuente.go` | modif. | `Factura` admite el 13; `FacturasDeVenta` cuenta como pendientes solo los tipo 11 |
| `testdata/escpos/nota-credito-c-{42,48}.{bin,txt}` | nuevo | Golden de la NC |
| `backend/cmd/server/main.go` | modif. | Cablea `ConNotasCredito` |
| `frontend/src/lib/comprobantesApi.ts`, `lib/devolucionesApi.ts` | modif. | Tipos y campos nuevos |
| `frontend/src/lib/notaCredito.ts` | nuevo | Candidatos por medio y bloqueo (puro, Vitest) |
| `frontend/src/components/ComprobantesVenta.svelte` | modif. | Monto, NC con CAE, saldo; tarjeta de NC; botón «Hacer nota de crédito» |
| `frontend/src/components/ModalConsultarVentas.svelte` | modif. | Elegir la factura por medio, aviso de bloqueo, resumen de las NC creadas |
| `frontend/e2e/nota-credito.spec.ts` | nuevo | CP-11 en la caja |
| `docs/decisiones/0044-nota-credito.md`, `docs/propuestas/00xx-nc-en-11-1.md`, `CHANGELOG.md` | nuevo/modif. | ADR, propuesta y registro de cambios |

## Diseño
- **Módulos:** `fiscal` (dominio, emisión, NC), `pos` (devolución y puerto), `hardware` (impresión). `contabilidad` no cambia: los tramos digitales siguen con `PAGO` negativo y sin reembolso (decisión 4).
- **Puertos:** `pos/servicio.NotasCredito { Planificar(ctx, q, ventaID, total, tramos) ([]NCPlan, error); Reservar(ctx, tx, devID, ventaID, total, tramos) ([]NCReservada, error) }`, con adaptador real en `pos/adaptadores/fiscal` y falso en `pos/adaptadores/falso`. El WSFE ya es un puerto con real y falso: solo se amplía.
- **Datos (`0025_nota_credito.sql`, sin tocar 0019):**
  - Tabla `devolucion_nc(id, devolucion_id → devolucion, comprobante_id → comprobante_fiscal (factura asociada), nota_credito_id → comprobante_fiscal UNIQUE, monto_centavos > 0, created_at)` con `UNIQUE(devolucion_id, comprobante_id)` y triggers de solo agregado (sin update, delete ni replace). No está en 7.2: lo cubre el ADR 0044.
  - Trigger `comprobante_fiscal_nc_alta` (BEFORE INSERT) aborta si:
    - un tipo 13 viene sin asociado o con `pago_id`;
    - el asociado no es tipo 11 en `FacturadaCAE`/`ConNCParcial`;
    - el CUIT, el PV o la `venta_id` son distintos de los del asociado;
    - `NEW.monto + Σ monto(NC del asociado en PendienteCAE, FacturadaCAE) > asociado.monto`;
    - un tipo 11 trae `cbte_asociado_id`.
  - Trigger `comprobante_fiscal_nc_reintento`: el mismo tope en el paso `RechazadaARCA → PendienteCAE` de un 13 (deja preparado T-PC3-08).
  - Trigger `comprobante_fiscal_nc_asociado` (BEFORE UPDATE OF estado de un 11): solo pasa a `AnuladaConNC` si Σ NC `FacturadaCAE` = monto, y a `ConNCParcial` si 0 < Σ < monto.
  - Índice `comprobante_fiscal_asociado (cbte_asociado_id)`.
  - Convivencia con 0019: el alta sigue siendo `PendienteCAE` sin número; `monto_centavos` y `cbte_asociado_id` ya quedan congelados desde que hay número. Los triggers nuevos solo agregan condiciones.
- **Reserva:** insertar la NC `PendienteCAE` es la reserva. El saldo reservable es monto − Σ NC en `PendienteCAE` o `FacturadaCAE`. Un rechazo (`RechazadaARCA`) sale de la suma y libera el saldo (decisión 13). La concurrencia la resuelve la escritura única de SQLite (ADR 0005): `ReservarNCEnTx` vuelve a leer y a validar dentro de la transacción, y el trigger es la red de seguridad.
- **Estados (7.4), sin estados nuevos:**
  - NC: `PendienteCAE → FacturadaCAE | RechazadaARCA`, con el `Emisor` actual.
  - Factura: `FacturadaCAE → ConNCParcial → AnuladaConNC` (o `FacturadaCAE → AnuladaConNC`). Se aplica en `Emisor.facturar`, en la misma transacción que el CAE de la NC: primero `MarcarFacturada(NC)` y después `AplicarNC(asociado)` con `EstadoTrasNC`. Es idempotente porque quedarse en `ConNCParcial` no es una transición.
  - Venta: las transiciones de devolución existentes no cambian.
- **Bloqueos (decisiones 5 y 6):** se chequean en la lectura previa al PIN y de nuevo en la transacción. Mensajes (409):
  - `comprobante_pendiente`: «Esta venta tiene una factura esperando el CAE de ARCA. Probá de nuevo cuando esté autorizada.»
  - `comprobante_rechazado`: «Esta venta tiene un comprobante rechazado por ARCA. Hay que resolverlo antes de devolver.» Vale para una factura o una NC rechazada.
  - `nc_pendiente`: «La nota de crédito anterior de esta venta todavía espera el CAE. Probá de nuevo en un rato.»
  - `facturacion_en_curso`: «La factura de esta venta se está generando. Probá de nuevo en un rato.» Se aplica si hay un `VentaConfirmada` o un `VentaFacturacionPedida` de la venta sin `PROCESADO`. Es la interpretación mía de 7.4 → «Para revisar».
- **Reparto (`RepartirNC`, decisión 3):**
  - Candidatos por medio:
    - un pago digital: la factura tipo 11 de cada pago de la venta con ese medio;
    - efectivo o fiado: la `C` de la venta (`pago_id` y `cobro_recibido_id` NULL).
    - En los dos casos, solo en `FacturadaCAE`/`ConNCParcial` y con saldo > 0.
  - Modo total: si `Total` es verdadero o la devolución deja la venta sin remanente, una NC por cada factura de la venta, por su saldo. Se ignora `comprobante_id`.
  - Modo parcial, por tramo:
    - 0 candidatos: no hay NC (decisión 4).
    - 1 candidato: va a ese.
    - Más de 1: se exige `comprobante_id` entre los candidatos. Si falta, error 400 `elegir_comprobante`: «Hay más de una factura para {Medio}. Elegí cuál anula la devolución.» Si no es candidato, 400 `comprobante_no_corresponde`.
  - Los tramos que caen en la misma factura se suman (por ejemplo, efectivo + fiado contra la `C`).
  - Si la suma supera el saldo, 409 `nc_supera_saldo`: «Esa factura admite hasta $X de nota de crédito. Elegí otra o devolvé menos.»
- **Datos de la NC:** CUIT, PV, `venta_id`, `doc_tipo`, `doc_nro` y `condicion_iva_receptor` se copian del asociado (decisión 8). La fecha y el número los pone el `Emisor` al emitir (decisión 9).
- **Outbox:** sin evento nuevo. `ReservarNCEnTx` publica `ComprobanteEmisionPedida {"comprobante_id": <NC>}` (sin datos personales) en la transacción de la devolución, y pos llama a `Despertar` después de confirmar. Lo maneja el `ManejadorEmision` actual con la cola de ADR 0039: serie propia CUIT+PV+13, número y fecha guardados antes de `FECAESolicitar`, `FECompConsultar` antes de reintentar e incidentes (`CONFLICTO_CAE`, `PV_CAMBIADO`) que bloquean solo la serie 13. Es idempotente: `Emitir` sobre una NC resuelta no hace nada, y el `UNIQUE(devolucion_id, comprobante_id)` impide duplicar NC.
- **SOAP:** `<CbtesAsoc><CbteAsoc><Tipo>11</Tipo><PtoVta/><Nro/><Cuit/><CbteFch>AAAAMMDD</CbteFch></CbteAsoc></CbtesAsoc>` va después de `<CondicionIVAReceptorId>` (orden de `FEDetRequest` del WSDL; se fija en la prueba de XML). `CondicionIVAReceptorId` va siempre (RN-11).
- **API (contrato):**
  - `POST /api/ventas/{id}/devoluciones`:
    - Entrada: `tramos[]: {"medio","monto_centavos","comprobante_id"?: int>0}`.
    - Respuesta 201: lo de hoy más `"notas_credito": [{"id","comprobante_id","monto_centavos","estado":"PendienteCAE"}]`, o `[]` si no hay.
    - Errores: los de Bloqueos y Reparto.
  - `GET /api/fiscal/comprobantes?venta_id=N`: cada ítem suma `"medio"` (`"TRANSFERENCIA"|"QR"|"TARJETA"|null`; null = `C` o NC), `"cbte_asociado_id"` (int|null), `"asociado"` (`{"tipo_cbte","punto_venta","numero"}`|null), `"nc_con_cae_centavos"` (int; 0 en una NC) y `"saldo_centavos"` (monto − NC con CAE; null en una NC; decisión 12).
  - `POST /api/ventas/{id}/comprobantes/{cid}/imprimir` y `PUT /api/fiscal/comprobantes/{id}/entrega`: el mismo contrato, ahora también para una NC con CAE. Sin CAE: 409 `comprobante_sin_cae`.
- **Frontend (`Alt+T`, ADR 0028, sin teclas nuevas):**
  - Cada factura muestra monto, NC con CAE, saldo y el estado en texto («Con NC parcial», «Anulada con NC»).
  - Cada NC se muestra como «Nota de crédito C Nº …», con el comprobante asociado, el estado y los botones Imprimir / Entregué digital / No la quiso.
  - El botón «Hacer nota de crédito» en una factura con saldo abre el panel de devolución que ya existe, con esa factura elegida para su medio.
  - En el reparto por medio, si hay más de un candidato, se muestran tarjetas tocables con la factura y su saldo.
  - Si hay un bloqueo, el botón Devolver queda deshabilitado con el mensaje. Al terminar, aparece «Se pidió la nota de crédito por $X».
  - En la ayuda `H` solo cambia el texto de la acción de `Alt+T`.
- **Impresión (decisión 10):** no hay impresión automática: solo desde `Alt+T`, sin cajón. Es el layout de 11.1 con «NOTA DE CRÉDITO C», «Cód. 013», la línea «Asoc. Factura C Nº 00002-00000124» y el QR con `tipoCmp` 13. `FacturasDeVenta` ignora las NC, así que el ticket y `P` no cambian.
- **Auditoría (decisión 7):** el detalle de `DEVOLUCION_REGISTRADA` suma `"notas_credito": [{"comprobante_id","nota_credito_id","monto_centavos"}]`, sin el documento del cliente. No se crea `NC_EMITIDA` y no hay otro PIN.

## Plan de pruebas (mínimo por tanda; la tabla la completa qa-pruebas)
- **Tanda 1, dominio:**
  - `TestRepartirNC` (RF-38, CP-11): total; parcial con 1 candidato; con varios candidatos (sin elección, elección inválida, elección válida); `C` con efectivo + fiado; sin comprobante; supera el saldo.
  - `TestEstadoTrasNC`.
  - `TestSolicitudCAEValidarNC` (RN-11).
  - `TestMismoContenidoNC`.
  - Golden `TestComponerNotaCredito42/48`.
  - Cliente WSFE: `TestSolicitarCAEConCbtesAsoc` (XML) y `TestConsultarLeeCbtesAsoc`.
  - Falso: `TestFalsoRechazaAsociadoInexistente`.
- **Tanda 2, integración:**
  - Migración: `TestNCSuperaSaldoTrigger`, `TestNCAsociadoInvalido`, `TestDevolucionNCSoloAgregado`, `TestTransicionAsociadoSegunSuma`.
  - Fiscal y pos:
    - `TestCP11NCTotal` y `TestCP11NCParcial`: CAE de la NC, asociado en `ConNCParcial` y luego en `AnuladaConNC`, saldo descontado.
    - `TestDevolucionBloqueaPendienteRechazadaNCPendiente`, `TestDevolucionBloqueaFacturacionEnCurso`.
    - `TestNCRechazadaLiberaSaldoNoRevierte` (decisión 13).
    - `TestNCInciertaConsultaAntesDeReintentar` (RN-10).
    - `TestSerie13IndependienteDe11`.
    - `TestOutboxReentregaNoDuplicaNC`.
    - `TestDevolucionesConcurrentesNoSuperanSaldo`.
    - `TestDevolucionOfflineConfirmaConNCPendiente` (decisión 6).
    - `TestAuditoriaDevolucionConNC` (sin documento).
  - HTTP: contratos nuevos y errores, y `TestImprimirYEntregarNC`.
  - `FacturasDeVenta` ignora las NC.
  - HU-17 y CP-41 existentes, en verde.
- **Tanda 3, pantalla:**
  - Vitest de `notaCredito.ts` y `ComprobantesVenta.test.ts` (saldo y NC).
  - Playwright `nota-credito.spec.ts`: CP-11 total y parcial con elección de factura, y bloqueo con `PendienteCAE`.
  - `ajustes-devoluciones.spec.ts` (HU-17 `@PC-1`) y `consultar-ventas-factura.spec.ts`, en verde.

## Verificación
- `make test`, `make lint`, `make test-e2e` (la tarea toca la caja).
- Criterio para el Dueño: vender con QR y con `C`, devolver una parte en `Alt+T`, ver la NC con CAE y el saldo descontado; devolver el resto y ver «Anulada con NC».
- [Persona]: ninguna. Homologación real opcional, fuera de `make test`.

## Decisiones
- ADR 0044 «Nota de Crédito por devolución»: tabla `devolucion_nc` (fuera de 7.2), reserva por inserción, triggers de 0025, reuso de `ComprobanteEmisionPedida`, el bloqueo `facturacion_en_curso`, orden de `CbtesAsoc` y comparación del asociado en `MismoContenido`.
- Propuesta a 11.1: la NC impresa (título, código 013, línea del asociado). No bloquea.
- «Para revisar»:
  - el bloqueo por `RechazadaARCA` va más allá del maestro (decisión 5);
  - una NC rechazada bloquea las devoluciones siguientes de la venta hasta T-PC3-08;
  - el fiado facturado por `Alt+W` queda sin NC (decisión 11);
  - un pago vinculado a un cobro recibido facturado queda sin NC (T-PC3-11);
  - el bloqueo `facturacion_en_curso`.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-fiscal, revisor-datos (migración y triggers), revisor-pruebas, revisor-caja (`Alt+T`), revisor-pagos (devolución), revisor-seguridad (auditoría), verificador.

## Fuera de alcance
- Descartar, reencolar o corregir una NC rechazada y destrabar una serie (T-PC3-08).
- Tope anual y acumulado por CUIT (T-PC3-09).
- NC de cobros recibidos y de `Alt+W` (T-PC3-11).
- Reembolso por Mercado Pago (va a `docs/ideas.md`).
- Exportación y conciliación (T-PC5-08).
- NC suelta sin devolución.

## Riesgos
- **NC duplicada:** el `UNIQUE(devolucion_id, comprobante_id)` y el `UNIQUE(nota_credito_id)`, más `Emitir` idempotente y la consulta antes de reenviar.
- **NC mayor que el saldo:** se valida en la transacción, el trigger de alta y el de reintento lo frenan, y la escritura única de SQLite serializa.
- **Devolución confirmada con la NC rechazada:** queda `RechazadaARCA`, visible en `Alt+T`, con el saldo liberado y la corrección en T-PC3-08. Es una inconsistencia fiscal conocida y aceptada (decisión 13).
- **Serie 13 bloqueada por un incidente:** solo frena las NC de ese CUIT+PV; la venta queda bloqueada para otra devolución por `nc_pendiente`.
- **PV cambiado desde la factura:** `PV_CAMBIADO`, que resuelve T-PC3-08.
- **Orden de `CbtesAsoc` en el WSDL:** si no coincide, ARCA lo rechaza. Se verifica contra el WSDL de homologación en la prueba de XML.
- **Alternativa descartada:** el evento `DevolucionNCPedida`, que crea la NC fuera de la transacción y no puede reservar (decisión 2).

## Enmiendas de la Parada 1 (vuelta 1)

Estas enmiendas mandan sobre el texto anterior del plan. Lo que dicen sobre el código lo verifiqué en b8fdf96.

**E1. Bloqueo por facturación (puntos 1, 2 y 3 del Dueño delegado).** Reemplaza la viñeta `facturacion_en_curso` de Diseño → Bloqueos.
- **Qué eventos se miran.** Solo los `VentaConfirmada` y `VentaFacturacionPedida` de la venta con `politica` no vacía. Un `VentaConfirmada` sin `politica` no publica facturación (`pos/servicio/repartidor.go:73`), así que nunca bloquea (ADR 0040).
- **Cuándo un evento bloquea.** Solo si crearía un comprobante. Se calcula con el mismo cálculo del manejador (`planVenta` + `armar`, con la política callada) dentro de la lectura. Si no crearía nada (por ejemplo, efectivo sin `C`), no bloquea.
- **`PENDIENTE` o `EN_PROCESO` que crearía comprobante, sin `ultimo_error`:** 409 `facturacion_en_curso`. Mensaje: «La factura de esta venta se está generando. Probá de nuevo en unos segundos.»
- **Falta el punto de venta** (`faltaPV`, el evento se reprograma con `SeguirEn`): 409 `falta_punto_venta`. Mensaje: «Al CUIT {cuit} le falta el punto de venta y la factura de esta venta no salió. Cargalo en la pantalla de CUIT de facturación y volvé a intentar.» El CUIT es del comercio, no del cliente.
- **`PENDIENTE` con `ultimo_error`** (el manejador falla siempre, por ejemplo un CUIT que no está dado de alta): 409 `facturacion_con_error`. Mensaje: «La factura de esta venta no se pudo generar. Revisá los CUIT de facturación y volvé a intentar.» Bloquea hasta que se corrija la configuración y el mensaje dice qué hacer.
- **`ERROR`.** Solo le puede pasar a `VentaConfirmada`, que tiene tope de 10 intentos; `VentaFacturacionPedida` tiene `SinTope` y nunca llega a `ERROR`. No hay pantalla para reintentar, así que **no bloquea**:
  - la devolución sale sin NC;
  - la respuesta suma `"aviso": "La factura de esta venta quedó con error: la devolución sale sin nota de crédito. Avisá al Dueño."`;
  - el detalle de `DEVOLUCION_REGISTRADA` suma `"facturacion_con_error": true`.
  - «Para revisar» (T-PC3-08): si alguien reintenta ese evento después, se crearía una factura sin NC.

**E2. Fiado con `C` e imputación FIFO (falla A).** Verifiqué en el código que la falla es real. La devolución de fiado inserta un `AJUSTE` negativo sin imputar (`contabilidad/servicio/clientes.go`, rama `FIADO` de `RegistrarDevolucionEnTx`). Después, `imputar` lo regulariza como abono con remanente contra la deuda más vieja (`AbonosConRemanente` → `ImputarFIFO`, facturable 0). Además existe una variante sin `C`: el abono digital factura el cargo de la venta ya devuelta.
- **Opción (a), recomendada.** En la misma transacción de la devolución, imputar el `AJUSTE` al `CARGO` de su propia venta, por `min(tramo, monto del cargo − lo ya imputado)`, con `imputacion_cc.facturable = 0`.
  - El trigger `imputacion_cc_alta` lo admite: abono negativo, deuda positiva, mismo cliente, no facturable.
  - Ninguna prueba existente combina devolución de fiado e imputación (las de `imputacion_test.go` son de dominio puro), así que no cambia ninguna.
  - Corrige también la variante sin `C`.
  - Queda un resto si el cargo ya estaba pagado en parte: sigue por FIFO como crédito («Para revisar», con prueba).
- **Opción (b).** No emitir NC contra la `C` por el tramo fiado y dejarlo en «Para revisar». La `C` queda facturada por plata que el cliente ya no debe (factura de más, RN-01). Tiene más riesgo fiscal y no arregla la variante sin `C`.
- **Recomiendo (a).** Elige el Dueño delegado.
- **Archivos si se elige (a):** `contabilidad/servicio/clientes.go` (modif., imputar el `AJUSTE`) y `contabilidad/adaptadores/sqlite/imputaciones.go` (modif., `CargoDeVenta(ctx, tx, ventaID)` con lo que le queda libre).

**E3. Modo total (falla B).** El total usa el mismo filtro que el parcial: solo `FacturadaCAE`/`ConNCParcial` con saldo > 0. Una factura `AnuladaConNC` o sin saldo se saltea y nunca genera una NC de $0.

**E4. Candidatos por pago, no solo por medio (falla C).** Verifiqué que el tramo de pos (`TramoDevolucion`) no identifica ni el pago ni la cuenta. `contabilidad` toma la cuenta del último pago de ese medio (`cuentaPorMedio`), así que no sirve para acotar los candidatos. Reemplaza «1 candidato: va a ese».
- **Digital.** Se asigna solo si la venta tiene **un único pago aprobado** de ese medio (`devolucion_id IS NULL`):
  - 1 candidato: va a ese;
  - 0 candidatos: no hay NC.
- **Con más de un pago del medio** hace falta `comprobante_id` o `sin_nota_credito: true`. Si falta, 400 `elegir_comprobante`: «Esta venta tiene más de un pago con {Medio}. Elegí la factura del pago que devolvés, o marcá "Sin nota de crédito" si ese pago no se facturó.» Si vienen los dos campos juntos, 400 `datos_invalidos`.
- **Efectivo y fiado.** Siguen automáticos contra la `C`, que cubre todo el efectivo y el fiado de la venta.
- **Contrato.** `tramos[]: {"medio","monto_centavos","comprobante_id"?: int>0, "sin_nota_credito"?: bool}`. `GET /api/fiscal/comprobantes` suma `"pago_id"` (int|null). En el modo total se ignoran los dos campos.
- **Auditoría.** El detalle de `DEVOLUCION_REGISTRADA` guarda los tramos con `sin_nota_credito`.
- **Frontend.** Junto a las tarjetas de factura de ese medio, una tarjeta tocable «Sin nota de crédito», y cada factura muestra el monto de su pago.

**E5. Archivos (agregados a la tabla).**
- `docs/ideas.md` (modif.): reembolso por Mercado Pago (decisión 4).
- `backend/internal/fiscal/servicio/facturacion.go` (modif.): expone el cálculo de lo que crearía el evento para E1, sin escribir.
- Los dos archivos de `contabilidad` de E2.
- `backend/internal/contabilidad/servicio/devolucion_imputacion_test.go` (nuevo).
- `frontend/src/lib/notaCredito.ts` suma la regla de pagos por medio y `sin_nota_credito`.

**E6. Pruebas (agregadas o cambiadas).**
- `TestRepartirNC`, casos nuevos:
  - total con una factura `AnuladaConNC` y otra con saldo (E3);
  - dos QR con una sola factura, sin elección → `elegir_comprobante`;
  - el mismo caso con `sin_nota_credito` → sin NC;
  - el mismo caso con `comprobante_id` → NC con el CUIT de esa factura (RN-16).
- `TestCP11NCTotal` y `TestCP11NCParcial` comprueban de forma explícita que la NC copia del original el CUIT, el PV, `doc_tipo`, `doc_nro` y `condicion_iva_receptor`. También comprueban que la `SolicitudCAE` capturada por el WSFE falso lleva `CbtesAsoc` (tipo 11, PV, número, CUIT, fecha) y `CondicionIVAReceptorId`. El total suma el caso de E3.
- Bloqueos (E1):
  - `TestBloqueoVentaConfirmadaSinPoliticaNoBloquea`;
  - `TestBloqueoEventoEnErrorNoBloqueaYAvisa` (aviso y auditoría);
  - `TestBloqueoFaltaPuntoVenta` (código y mensaje);
  - `TestBloqueoFacturacionConErrorPersistente`;
  - `TestBloqueoEnCursoSoloSiCreariaComprobante`.
- `TestDevolucionEfectivoSinFacturaRecienVendida`: con el `VentaConfirmada` y el `VentaFacturacionPedida` todavía pendientes, la devolución pasa sin NC.
- En pantalla, `ajustes-devoluciones.spec.ts` (HU-17 `@PC-1`) devuelve apenas termina de vender, sin esperar al outbox. En la verificación se corre con `--repeat-each=3`.
- Si se elige (a), del fallo A:
  - `TestDevolucionFiadoImputaAjusteASuCargo`;
  - `TestAltWTrasDevolucionFiadoConCFacturaElOtroCargo` (el escenario A completo: facturable $10.000 sobre el cargo A);
  - `TestDevolucionFiadoCargoPagadoEnParteDejaResto`.

**E7. Propuesta al documento maestro.** La propuesta suma la tabla `devolucion_nc` a 7.2 (columnas y `UNIQUE`), además de la NC en 11.1. «Para revisar» suma E1-`ERROR` y el resto de E2.

## Enmiendas de la Parada 1 (vuelta 2)

Mandan sobre todo lo anterior (plan y vuelta 1). Origen: Dueño delegado (2.ª consulta) y abogado del diablo (2.ª vuelta).

**V1. E2: se elige la opción (a)** (Dueño delegado). La opción (b) queda descartada (contradice 7.4, CU-02 y la decisión 3).
- Vale para **toda** devolución de fiado, con o sin `C`: en la misma transacción el `AJUSTE` se imputa al `CARGO` de su propia venta por `min(tramo, monto del cargo − lo ya imputado)`, `facturable = 0`.
- Si ese mínimo es 0 (cargo ya pagado entero), **no se inserta imputación** (el `CHECK (monto_centavos > 0)` de 0020 abortaría la devolución); el ajuste sigue por FIFO como hoy.
- ADR 0044 lo registra como precisión de ADR 0040 punto 7; si cambia la regla de «Facturación por pago» de `CLAUDE.md`, se actualiza `CLAUDE.md`.
- Pruebas: `TestDevolucionFiadoImputaAjusteASuCargo` (montos exactos, `facturable = 0`, también con el cargo ya facturado por `Alt+W`), `TestDevolucionFiadoCargoPagadoEnParteDejaResto`, `TestDevolucionFiadoCargoPagadoEnteroNoImputa`, `TestAltWTrasDevolucionFiadoConCFacturaElOtroCargo`, y un caso nuevo en la prueba de paridad `facturableDe`/`imputar` (ADR 0042) con el `AJUSTE` ya imputado a su cargo.

**V2. E4: `sin_nota_credito` acotado y validado en el backend** (dentro de `Reservar`, en la transacción).
- Solo se acepta si los pagos aprobados de ese medio son más que sus facturas candidatas; si no, 400 `nota_credito_obligatoria`: «Todos los pagos con {Medio} tienen factura. Elegí cuál anula la devolución.» Con un único pago del medio que tiene factura, el campo se rechaza con ese mismo error.
- Además, `tramo ≤ disponible del medio − Σ saldo de las facturas candidatas de ese medio`; si no, 409 `corresponde_nota_credito`: «De {Medio} sin factura quedan $X para devolver. Por el resto elegí la factura.»
- La tarjeta «Sin nota de crédito» se muestra solo cuando el backend la aceptaría (mismo cálculo en `notaCredito.ts`).
- Pruebas: `TestRepartirNC` suma (i) dos QR con dos facturas + `sin_nota_credito` → `nota_credito_obligatoria`; (ii) un QR facturado y otro no, dos devoluciones «sin NC» que superan lo no facturado → `corresponde_nota_credito`; (iii) un solo pago con factura + `sin_nota_credito` → error. Un caso HTTP y uno en el Vitest de `notaCredito.ts`.

**V3. E1: el chequeo se repite dentro de la transacción.** El triple chequeo (eventos con `politica`, «crearía comprobante», `faltaPV`) y los bloqueos por estado se calculan en la lectura previa al PIN **y se recalculan en `Reservar`**, dentro de la transacción de la devolución (escritura única: o el evento sigue abierto, o el comprobante ya existe y bloquea `comprobante_pendiente`). Si el cálculo mismo falla antes del primer intento del manejador (sin `ultimo_error`, por ejemplo un CUIT sin alta), se responde 409 `facturacion_con_error`, nunca 500. Prueba: `TestBloqueoSeRecalculaEnLaTransaccion`.

**V4. Propuesta y «Para revisar».** La propuesta al maestro suma, además de 11.1 y `devolucion_nc` en 7.2, una aclaración a RN-01 y RF-86: el ajuste por devolución de fiado se imputa primero a su propio cargo. No bloquea; el maestro no se edita. «Para revisar» suma: efecto en la antigüedad de RF-86 (PC-4) y el uso de `sin_nota_credito`.

**V5. Revisores de F4:** revisor-alcance, revisor-fiscal, revisor-datos, revisor-pagos, revisor-dinero (por `contabilidad`), revisor-seguridad (auditoría), revisor-caja (`Alt+T`), revisor-pruebas, verificador.

## Notas para F3 (Dueño delegado, 3.ª consulta)
1. Varios pagos del medio y **ninguna** factura candidata: vale «0 candidatos: no hay NC», sin elección ni error (HU-17 con el frontend actual). Caso en `TestRepartirNC`.
2. Las viñetas originales «1 candidato: va a ese» y `facturacion_en_curso` quedan reemplazadas por E4+V2 y E1+V3.
3. En `corresponde_nota_credito` el saldo de las candidatas es el **reservable** (monto − NC en `PendienteCAE` o `FacturadaCAE`); el `saldo_centavos` de la API sigue siendo solo con CAE.
4. El frontend deduce los bloqueos por estado desde la lista de comprobantes; los de facturación llegan como 409 al enviar y se muestra ese mensaje. Sin endpoint nuevo.
5. Números: migración 0025, ADR 0044, propuesta 0032.
6. «Acumulado descontado» de CP-11 = saldo por comprobante; «Para revisar»: T-PC3-09 debe restar las NC con CAE del acumulado por CUIT.
