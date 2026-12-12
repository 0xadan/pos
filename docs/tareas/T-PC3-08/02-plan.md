# Plan — T-PC3-08 Estados del comprobante y contingencia

Estado: **aprobado por Dueño delegado (con ajustes)**, 2026-12-12 (sin PARAR: solo transiciones existentes de 7.4: `PendienteCAE→FacturadaCAE/RechazadaARCA`, `RechazadaARCA→PendienteCAE/Descartado`)

## Resumen (lo que ve el Dueño)
Un botón «Facturación pendiente (N)» aparece en la caja cuando hay algo para mirar; también se entra desde la ventana de `Alt+T`, sin atajos nuevos. La pantalla lista: comprobantes sin CAE hace más de 24 h, rechazados (con el texto de ARCA), series trabadas, comprobantes vencidos (más de 5 días), eventos de facturación en espera o con error, y ventas a las que no se les hizo la factura por falta de receptor. Botones con PIN del Dueño: **Reenviar** (para corregir el receptor), **Descartar** (con motivo) y **Destrabar** (con motivo; consulta a ARCA). Pruebas: Go con ARCA falso y reloj falso, Vitest y Playwright.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0027_outbox_cierres.sql` | N | Índice parcial `outbox (evento, created_at) WHERE estado='PROCESADO' AND ultimo_error IS NOT NULL` (series trabadas y omitidos sin recorrer todo el outbox). Sin columnas nuevas |
| `backend/migrations/outbox_cierres_test.go` | N | Índice presente y usado (`EXPLAIN QUERY PLAN`) |
| `fiscal/dominio/contingencia.go` (+`_test`) | N | `AlertaPendienteCAE=24h`, `DiasLimiteCbte=5`; `MasDe24h(creado, ahora)`, `Vencido(fechaCbte, ahora)` (día BA > fecha+5 corridos); `DecidirDestrabe` (tabla abajo); errores con código fijo |
| `fiscal/dominio/rechazo.go` (+`_test`) | N | `MotivosRechazo(respXML) []MotivoARCA` (Errors/Obs de `FECAESolicitar`; máx. 10, 300 letras c/u) |
| `fiscal/dominio/politica.go` | M | `Omitidos(v) []int64` (pagos sin receptor sobre el tope; 0 = la C), puro, misma regla que `receptorVenta` |
| `fiscal/servicio/emision.go` | M | `Emitir`: con número y `Vencido` → consulta; adopta si ARCA lo tiene, si no `ErrVencido` (no reenvía). `Destrabar(ctx,id)` bajo el candado de la serie |
| `fiscal/servicio/wsfe.go` | M | `ConsultarEnPV` y `UltimoEnPV` con el PV **del comprobante** (destrabe con PV cambiado) |
| `fiscal/servicio/manejador.go` | M | `ErrVencido` → cierre `VENCIDO` |
| `fiscal/servicio/facturacion.go` | M | Si `Omitidos` no vacío: `Cierre: "omitido_receptor"` (además de crear los demás) |
| `fiscal/servicio/contingencia.go` (+`_test`) | N | `Pendientes`, `Reenviar`, `Descartar`, `Destrabar` (PIN, motivo, auditoría, outbox) |
| `fiscal/adaptadores/sqlite/contingencia.go` | N | Lecturas del listado; `VolverAPendiente(id, receptor)`, `Descartar(id)`, `LiberarNumero(id)` con `WHERE estado=…` y filas==1 |
| `fiscal/adaptadores/sqlite/nota_credito.go` | M | `LeerNC` excluye `Descartado` (hoy entraría al reparto de NC) |
| `fiscal/adaptadores/http/contingencia.go` (+`_test`) | N | Endpoints de abajo; nunca loguea cuerpo ni texto de ARCA |
| `hardware/adaptadores/fiscal/fuente.go` (+`_test`) | M | L.73: `ultimo_error = 'omitido_receptor'` no es `ConError` (constante `dominio.CierreOmitidoReceptor`) |
| `hardware/servicio/manejadores.go` (+`_test`) | M | L.362: consume `ConError` ya filtrado; prueba de venta mixta (el ticket espera el CAE del otro pago) |
| `frontend/src/components/configuracion/DatosFiscalesCuit.svelte` | M | Aviso al cambiar el PV: «Antes de cambiar el punto de venta, resolvé la facturación pendiente.» |
| `fiscal/adaptadores/falso/wsfe.go` | M | Regla fija documentada: `DocNro` 11111111 → rechazo 10015 (para e2e del reenvío) |
| `cmd/server/inicio.go`, `rn21_test.go` | M | Cableado y acciones nuevas de auditoría |
| `frontend/src/lib/pendientesApi.ts` (+test) | N | Cliente tipado del contrato |
| `frontend/src/lib/pendientes.ts` (+test) | N | Textos por motivo, acciones visibles, antigüedad (`ahora` inyectado), validación de motivo y receptor |
| `frontend/src/stores/facturacionPendiente.svelte.ts` | N | Consulta cada 60 s y tras cada acción; cuenta `alertas` |
| `frontend/src/views/FacturacionPendiente.svelte` | N | Pantalla (`#/facturacion-pendiente`); secciones con tarjetas y botones; reusa `configuracion/ModalPIN.svelte` |
| `frontend/src/components/IndicadorFacturacion.svelte` | N | Botón visible en la cabecera de `CajaPC` si `alertas>0` |
| `CajaPC.svelte`, `ModalConsultarVentas.svelte`, `App.svelte`, `stores/ruta.svelte.ts` | M | Indicador, botón «Facturación pendiente» en `Alt+T`, ruta |
| `frontend/e2e/facturacion-pendiente.spec.ts` | N | Flujos de pantalla |
| `docs/decisiones/0045-contingencia-fiscal.md`, `docs/propuestas/0033-rn21-contingencia-fiscal.md`, `CHANGELOG.md` | N/M | Ver Decisiones |

## Diseño
- **Módulo:** `fiscal` (dominio puro, servicio, sqlite, http). Sin módulos nuevos ni puertos nuevos: ARCA ya es puerto (`WSFE` real/falso); se usa `reloj.Reloj`.
- **Datos:** solo índice (0027). «Vencido», «más de 24 h» y «serie trabada» son **derivados** (no columnas). Trabado = `PendienteCAE` sin evento `ComprobanteEmisionPedida` abierto. Omitido = evento de facturación `PROCESADO` con `ultimo_error='omitido_receptor'` (persistente sin tabla nueva). 0019/0025/0026 no se tocan: sus triggers ya permiten corregir receptor sin número y el reintento de NC (`comprobante_fiscal_nc_reintento`).
- **Estados 7.4** (sin agregar nada):
  - `RechazadaARCA→PendienteCAE` (Reenviar; NC incluida, el trigger controla el saldo).
  - `RechazadaARCA→Descartado` (Descartar; solo tipo 11, la NC no se descarta, decisión 5).
  - `PendienteCAE→FacturadaCAE` y `PendienteCAE→RechazadaARCA` (Destrabar, con `LiberarNumero`).
- **Destrabar** (decisión 2; `DecidirDestrabe`, puro). Precondición: `PendienteCAE` **y** (trabado **o** más de 24 h **o** vencido); si no, 409 `no_trabado`. Toda liberación de un número exige además **10 min** desde el último intento (`updated_at`); antes, 409 `consulta_ambigua`:
  | Caso | Resultado |
  | :--- | :--- |
  | sin número, PV actual ≠ PV del cbte | `RechazadaARCA` (nada en ARCA; después Descartar) → `LIBERADO` |
  | sin número, mismo PV | evento nuevo → `REENCOLADO` (sin llamar a ARCA) |
  | con número: consulta (en su PV) falla, o existe sin CAE, o no existe y último ≠ N−1 | sin cambios → 409 `consulta_fallida` / `consulta_ambigua` |
  | existe con el mismo contenido | adopta CAE → `FACTURADO` (+`AplicarNC` si es NC) |
  | existe con otro contenido (monto, fecha o documento; el propio es inmutable desde que tiene número) | 1.er pedido: 409 `conflicto_arca` con `{arca, propio}` lado a lado (documentos enmascarados). 2.º pedido con `confirmar_conflicto: true`, PIN y motivo: se vuelve a consultar; si sigue igual, `LiberarNumero` → `RechazadaARCA` → `LIBERADO` (trigger de 0019; 7.4 sin cambios) |
  | no existe y último = N−1, mismo PV, no vencido | evento nuevo, mismo número por `Emitir` (vuelve a consultar) → `REENCOLADO` |
  | no existe y último = N−1, vencido o PV cambiado | `LiberarNumero` → `RechazadaARCA` → `LIBERADO`; Reenviar toma número y fecha nuevos (decisión 3) |
- **Límite de 5 días** (decisión 3): `Emitir` no reenvía un número vencido: lo consulta, lo adopta si está y, si no, cierra con `VENCIDO`. La serie queda trabada hasta el destrabe.
- **Reenviar** (decisión 4): el receptor completo se lee solo con PIN al abrir el formulario; receptor opcional `{doc_tipo, doc_nro, condicion_iva}`, validado con `receptor.go` y la regla de condición IVA. Tope de RN-09: `venta.receptor_tope_centavos`; en cobro de cuenta, el `tope_centavos` del evento `CobroCCFacturacionPedida` del pago; sin tope hallado se exige receptor identificado. Monto, CUIT, PV y tipo nunca cambian. NC: sin corrección (receptor igual al de la factura, ADR 0044). PV actual ≠ PV del cbte → 409 `pv_cambiado` «Cambió el punto de venta. Volvé a poner el N.º X y reenviá.» (X = PV del comprobante): es la salida de una NC, que no se descarta. La venta conserva su receptor original (registro).
- **Outbox:** Reenviar y los dos `REENCOLADO` publican `ComprobanteEmisionPedida {comprobante_id}` en la **misma tx** que el cambio y la auditoría. Al menos una vez: `Emitir` no hace nada si no está `PendienteCAE`, y con número siempre `FECompConsultar` antes de reenviar (número y fecha ya guardados, ADR 0039). Un evento viejo aún abierto + uno nuevo es inofensivo (candado de la serie y estado). Destrabar corre bajo el mismo candado que `Emitir` y **fuera** de toda tx mientras habla con ARCA (plazo `PlazoEmision`).
- **PIN y auditoría** (decisiones 1 y 10): `COMPROBANTE_REENVIADO`, `COMPROBANTE_DESCARTADO`, `SERIE_DESTRABADA`, con `VerificarDueno` y auditoría en la tx del cambio. Detalle: `comprobante_id, venta_id, pago_id, cuit, punto_venta, tipo_cbte, numero, monto_centavos, motivo, resultado, corrigio_receptor`; **nunca** `doc_nro` ni texto de ARCA. Motivo obligatorio (1–200) en descartar y destrabar; reenviar no lo pide. Sin cambio de estado no se audita (el PIN rechazado ya se audita en `usuarios`).
- **Texto de ARCA y documento** (decisión 7): el texto sale solo en `GET /api/fiscal/pendientes` (pantalla del Dueño), extraído de `response_xml`, con toda secuencia de 7 o más dígitos enmascarada; nunca en slog, `ultimo_error` ni auditoría. El listado muestra `doc_nro` enmascarado (`*****123`). El documento completo, solo con PIN en `POST …/receptor`. La pantalla avisa: «No pongas el DNI ni el CUIT en el motivo».
- **Omitidos:** la lista muestra 30 días y el indicador cuenta solo los de menos de 24 h. Es una decisión de diseño y queda en el ADR 0045.
- **API** (JSON; importes en centavos; fechas ISO UTC, `fecha_cbte` AAAA-MM-DD):
  - `GET /api/fiscal/pendientes` → `{alertas, comprobantes:[{id, venta_id|null, pago_id|null, cuit, punto_venta, tipo_cbte, numero|null, fecha_cbte|null, limite_fecha|null, monto_centavos, estado, intentos, creado, motivo:"MAS_DE_24H"|"RECHAZADO"|"SERIE_TRABADA"|"VENCIDO"|"EN_TRAMITE", codigo|null, receptor:{doc_tipo, doc_nro_enmascarado, condicion_iva}, rechazo:[{codigo, mensaje}], acciones:["reenviar"|"descartar"|"destrabar"], alerta}], eventos:[{id, evento, estado:"PENDIENTE"|"ERROR", motivo:"SIN_PUNTO_VENTA"|"ERROR"|"EN_ESPERA", codigo|null, venta_id|null, pago_id|null, intentos, creado, alerta}], omitidos:[{evento_id, venta_id|null, pago_id|null, creado, alerta}]}`. Entran todos los `PendienteCAE` y `RechazadaARCA`, los eventos de facturación abiertos con intentos>0 o en ERROR, y los omitidos de los últimos 30 días. `alerta`: más de 24 h, rechazado, trabado, vencido, evento en ERROR o en espera más de 24 h, omitido de menos de 24 h. `SIN_PUNTO_VENTA` se calcula con `planVenta` en lectura, como `bloqueoDeVenta`.
  - `POST /api/fiscal/comprobantes/{id}/receptor` `{pin}` → 200 `{doc_tipo, doc_nro, condicion_iva}` (solo `RechazadaARCA`; sin log del cuerpo).
  - `POST /api/fiscal/comprobantes/{id}/reenviar` `{pin, receptor|null}` → 200 comprobante.
  - `POST /api/fiscal/comprobantes/{id}/descartar` `{pin, motivo}` → 200 comprobante.
  - `POST /api/fiscal/comprobantes/{id}/destrabar` `{pin, motivo, confirmar_conflicto?: bool}` → 200 `{resultado:"FACTURADO"|"REENCOLADO"|"LIBERADO", comprobante}`.
  - Errores `{codigo, mensaje}`: 400 `datos_invalidos` (motivo, receptor); 403 `pin_incorrecto`; 404 `no_existe`; 409 `pin_requerido`, `falta_dueno`, `no_rechazado`, `nc_no_se_descarta`, `no_trabado`, `pv_cambiado`, `receptor_requerido`, `consulta_fallida`, `consulta_ambigua`, `conflicto_arca` (con `arca` y `propio`: `{numero, fecha_cbte, monto_centavos, doc_tipo, doc_nro_enmascarado}`). Mensajes cortos en rioplatense (ej.: «No se pudo consultar a ARCA. Probá más tarde.»).
- **Frontend** (ADR 0028): tarjetas por sección con botones grandes; «Reenviar» abre un formulario con el receptor precargado (editable salvo en NC) → PIN. «Descartar» y «Destrabar» piden motivo → PIN. Al destrabar se muestra «Consultando a ARCA…» y el resultado; en un conflicto, la comparación ARCA/propio en dos columnas y el botón «Liberar el número» (PIN y motivo). El aviso del PV va también en la pantalla de destrabe. Sin teclas nuevas: la ayuda `H` no cambia. El indicador no tapa la caja ni toma el foco.

## Plan de pruebas
Fuentes de tiempo: Go con `reloj.Falso` (`fiscaltest.Reloj`) en el servicio, el `Emisor` y el listado; Vitest pasando `ahora` a `pendientes.ts`; Playwright solo con estados reales del WSFE falso (sin esperar 24 h; el corte de 24 h lo cubre Go).
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| **Tanda 1: dominio** | | | |
| `TestMasDe24h` (23:59:59 / 24:00:00) | tabla | RN-19, CP-10 | `dominio/contingencia_test.go` |
| `TestVencido` (día 5 sí, día 6 no; 02:59Z vs 03:00Z, BA) | tabla | RN-19 | idem |
| `TestDecidirDestrabe` (las 7 filas + conflicto con y sin confirmar; precondición alternativa; 9:59 vs 10:00 desde el último intento, reloj falso) | tabla | 7.4, RN-10, ADR 0039 | idem |
| `TestEnmascarar` (doc y dígitos en el texto de ARCA) | tabla | decisión 7 | `dominio/rechazo_test.go` |
| `TestOmitidos` (sobre/bajo tope, C manual) | tabla | RN-09, pendiente 2 | `dominio/politica_test.go` |
| `TestMotivosRechazo` (Errors, Obs, XML roto, recorte) | tabla | CU-02 | `dominio/rechazo_test.go` |
| **Tanda 2: integración (SQLite temporal, WSFE falso)** | | | |
| `TestCP10_PendienteCAEAlerta24h`: WSFE sin respuesta → `PendienteCAE`, venta confirmada; reloj +24 h → `alerta` | integración | **CP-10**, RN-19 | `servicio/contingencia_test.go` |
| `TestEmitirVencidoNoReenvia` (consulta sí, `SolicitarCAE` 0 llamadas, cierre `VENCIDO`; adopta si ARCA lo tiene) | integración | RN-19, RN-10 | `servicio/emision_test.go` |
| `TestReenviar*`: corrige DNI → nuevo evento → `FacturadaCAE`; NC con receptor → 409; tope sin receptor → 409; PV cambiado → 409 con el N.º; NC: restaurar PV → Reenviar → `FacturadaCAE`; doble clic → 409 `no_rechazado`; auditoría sin `doc_nro` | integración | 7.4, RN-21, RN-09 | idem |
| `TestDescartar*`: tipo 11 → `Descartado` + auditoría; NC → 409; sin motivo → 400; PIN malo → 403 sin cambio; luego la devolución sale sin NC | integración | 7.4, RN-21, pendiente 3 | idem |
| `TestDestrabar*`: una por fila (conflicto sin confirmar o ambiguo: sin cambios ni auditoría; confirmado con PIN: `LIBERADO`); tras `LIBERADO` por vencido, Reenviar toma número y fecha nuevos y la serie vuelve a emitir; candado compartido con `Emitir`; `POST …/receptor` sin PIN → 409 | integración | 7.4, RN-10, ADR 0039 | idem |
| `TestFacturacionOmitidoCierre` + `TestPendientesListado` (eventos sin PV, ERROR, omitidos 24 h/30 días, trabados, doc enmascarado) | integración | pendientes 2 y 4 | `servicio/contingencia_test.go` |
| `TestOmitidoNoEsFalla`: evento cerrado `omitido_receptor` no es falla en `bloqueoDeVenta` ni bloquea la devolución | integración | pendiente 3 | `servicio/nota_credito_emision_test.go` |
| `TestTicketOmitidoEsperaCAE`: venta mixta con un pago omitido y otro facturable; el ticket espera el CAE del otro | integración | RN-13, ADR 0043 | `hardware/adaptadores/fiscal/fuente_test.go`, `hardware/servicio/manejadores_test.go` |
| `TestSinTextoARCAEnLogs` (slog capturado, `ultimo_error`, `log_auditoria`) | integración | decisión 7 | idem |
| `TestRutasContingencia` (contrato JSON y códigos HTTP) | integración | API | `http/contingencia_test.go` |
| RN-21: tres filas nuevas (con PIN y auditadas) | integración | RN-21 | `cmd/server/rn21_test.go` |
| `TestMigracion0027` | integración | datos | `migrations/outbox_cierres_test.go` |
| **Tanda 3: pantalla** | | | |
| textos, acciones por estado, motivo obligatorio con aviso de no poner DNI, receptor bloqueado en NC, comparación de conflicto, cuenta de alertas | Vitest | 7.4, decisiones 4, 5 y 10 | `lib/pendientes.test.ts`, `lib/pendientesApi.test.ts` |
| venta digital con DNI 11111111 → indicador «Facturación pendiente (1)» → Reenviar con DNI corregido + PIN → desaparece; otra venta → Descartar con motivo + PIN; entrada desde `Alt+T`; caja usable mientras tanto | Playwright | CU-02, CP-10 (caja libre), ADR 0028 | `e2e/facturacion-pendiente.spec.ts` |

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca la caja).
- Para el Dueño (sin prueba manual obligatoria): abrir «Facturación pendiente» desde la caja o desde `Alt+T` y ver las secciones.
- [Persona]: no aplica. Nunca ARCA real.

## Decisiones
- ADR 0045 «Contingencia fiscal»: tabla de destrabe (conflicto confirmado con PIN, 10 min mínimos), límite de 5 días derivado, «trabado» y «omitido» derivados (cierre `omitido_receptor`, índice 0027), ventanas de omitidos (30 días en la lista, 24 h en el indicador), texto de ARCA y documento enmascarados, consulta en el PV propio y regla del DNI mágico del falso. **Limitación conocida:** con el PV cambiado, una factura sin número se libera y se descarta, y su pago queda sin factura; no se crea un comprobante nuevo (decisión 8). Por eso el aviso en Configuración.
- Propuesta 0033: sumar a RN-21 «Reenviar comprobante rechazado», «Descartar comprobante» y «Destrabar serie fiscal» (PIN y auditoría). Se implementa igual; espera la aprobación del Dueño. No se edita el maestro.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, fiscal, datos, pagos, seguridad, caja, pruebas.

## Fuera de alcance
- CAEA; avisos generales y Cierre Z (RF-75, T-PC4-04); «descartado por el Dueño» en conciliación (RF-89, T-PC5-08); tope anual (T-PC3-09); refacturar un pago descartado u omitido (decisiones 8 y 9); reintento manual de eventos ERROR (solo se muestran); el conflicto que cambia entre la primera y la segunda consulta (queda sin cambios); cambios a 7.4.

## Riesgos
- Liberar en un conflicto confía en la comparación de contenido: se exige que el Dueño vea los dos lados, confirme con PIN y que la segunda consulta coincida.
- `LiberarNumero` con «no existe y último = N−1» se apoya en la consulta hecha bajo el candado: otro proceso que emita en la misma serie (la web de ARCA) podría ocupar N después; lo frena el UNIQUE y la consulta del próximo `Emitir`.
- NC rechazada por PV cambiado: no se descarta (decisión 5); la salida es restaurar el PV original en la configuración y Reenviar (409 `pv_cambiado` con el N.º; hay prueba). Se documenta en el ADR.
- Cierre `omitido_receptor` sobre un evento que creó otros comprobantes: cubierto por `TestOmitidoNoEsFalla` y `TestTicketOmitidoEsperaCAE`.
- PV cambiado deja pagos sin factura (hallazgo 2): no se amplía; limitación en el ADR 0045 y aviso en Configuración.
- E2E con el DNI 11111111 comparte base con otras specs de su parte: la spec deja todo resuelto (reenvía o descarta).
- Alternativas descartadas: columna `vencido`/`trabado` (dato derivable, requería ADR de 7.2); tabla de avisos (el cierre del outbox ya persiste); estado nuevo «Vencido» (PARAR, 7.4).
