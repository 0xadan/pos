# Plan — T-PC3-03 Cola por CUIT + PV e idempotencia

Estado: **v2.1 APROBADO por el Dueño delegado (2.ª consulta, con 5 cambios incorporados abajo)**

## Resumen (lo que ve el Dueño)
Nada visible todavía. Queda la base de la facturación: cada comprobante guarda su número antes de pedirle el CAE a ARCA. Si la respuesta se pierde, primero se consulta a ARCA y se recupera el CAE, sin repetir números ni dejar huecos (CP-24). T-PC3-04 crea los comprobantes; esta tarea los emite. Se prueba con el ARCA falso, incluso con cortes y reinicios.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0019_comprobante_fiscal.sql` | nuevo | Tabla `comprobante_fiscal` (7.2), índices únicos y triggers de solo agregado y transiciones de 7.4 |
| `backend/migrations/comprobante_fiscal_test.go` | nuevo | Restricciones de la tabla |
| `backend/internal/fiscal/dominio/comprobante.go` | nuevo | `Comprobante`, estados de 7.4, `Serie{CUIT,PV,Tipo}`, `Solicitud()` desde el comprobante |
| `backend/internal/fiscal/dominio/emision.go` | nuevo | Reglas puras: `DecidirTrasConsulta` (adoptar / reenviar el mismo número / incidente), `MismoContenido` (monto, doc, fecha, tipo) |
| `backend/internal/fiscal/dominio/emision_test.go` | nuevo | Pruebas de tabla |
| `backend/internal/fiscal/dominio/wsfe_errores.go` | modif. | `RechazoARCA.Error()` con mensaje fijo + código, sin texto de ARCA (deuda T-PC3-02); errores `ErrSerieOcupada`, `ErrNumeroAjeno`, `ErrConflictoCAE`, `ErrPVCambiado` |
| `backend/internal/fiscal/dominio/wsfe.go` | modif. | `SolicitarCAE` devuelve `RequestXML`/`ResponseXML` también con rechazo o incierto |
| `backend/internal/fiscal/adaptadores/wsfe/cliente.go` | modif. | Un solo `http.Client` reutilizado; XML en rechazo e incierto |
| `backend/internal/fiscal/adaptadores/falso/wsfe.go` | modif. | Simular número emitido por fuera, CAE con otro contenido, respuesta perdida N veces |
| `backend/internal/fiscal/adaptadores/sqlite/comprobantes.go` | nuevo | Repositorio: leer, guardar número, CAE, rechazo/incidente, número en vuelo por serie |
| `backend/internal/fiscal/servicio/emision.go` | nuevo | `Emisor.Emitir(ctx, id)`: candado por CUIT+PV, número guardado antes de enviar, consulta antes de reintentar |
| `backend/internal/fiscal/servicio/manejador.go` | nuevo | Evento `ComprobanteEmisionPedida` `{comprobante_id}` y manejador idempotente |
| `backend/internal/fiscal/fiscaltest/fiscaltest.go` | modif. | Fixture: venta, pago y comprobante `PendienteCAE` |
| `backend/cmd/server/arca.go` + `main.go` | modif. | `wsfeDe(modoARCA)`, `NuevoClienteWSFE`, `Emisor`, registro en el outbox |
| `docs/decisiones/0039-cola-cuit-pv-idempotencia.md` | nuevo | ADR |
| `CHANGELOG.md` | modif. | Una línea interna |

## Diseño
- Todo en `fiscal`; `shared/outbox` sin cambios; `cmd/server` solo cablea. Puerto `dominio.WSFE` reutilizado (real y falso). Sin puerto nuevo.
- Migración 0019: columnas de 7.2 (`id, venta_id, cobro_recibido_id, pago_id, cuit, punto_venta, tipo_cbte, numero, fecha_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos, cae, cae_vto, cbte_asociado_id, estado, entrega, intentos, request_xml, response_xml`) + `created_at`/`updated_at` (SIN `error_codigo`: ver v2).
  - CHECK: exactamente uno de `venta_id`/`cobro_recibido_id`; `tipo_cbte IN (11,13)`; estados de 7.4; `monto_centavos > 0`.
  - `UNIQUE(cuit, punto_venta, tipo_cbte, numero) WHERE numero IS NOT NULL`; `UNIQUE(pago_id)` para tipo 11 no descartado.
  - Triggers: sin DELETE ni REPLACE; columnas de origen inmutables; `numero` solo NULL→N, o N→NULL si no hay CAE; `cae`/`cae_vto` inmutables una vez puestos; `FacturadaCAE` exige número y CAE; transiciones según el grafo completo de 7.4.
- Estados: solo `PendienteCAE -> FacturadaCAE`.
- `Emitir(id)` bajo candado en memoria por CUIT+PV:
  0. Facturada o `RechazadaARCA` → no hace nada. PV del CUIT distinto del guardado → `PV_CAMBIADO`, no envía.
  1. Sin número: si otro comprobante de la serie+tipo tiene número sin CAE → `ErrSerieOcupada` (a lo sumo un número en vuelo). Si no, `UltimoAutorizado`+1; transacción propia guarda `numero` y `fecha_cbte` (congelada).
  2. Con número guardado: `ConsultarComprobante` primero. Mismo contenido → adopta CAE → `FacturadaCAE`. Otro contenido → `CONFLICTO_CAE` (no adopta). No existe y `UltimoAutorizado` = número−1 → reenvía el MISMO número. Si ARCA ya lo superó → `NUMERO_AJENO` (incidente).
  3. `SolicitarCAE`: aprobado → CAE+XML+`FacturadaCAE` en una transacción; `RechazoARCA` → `numero=NULL`, `fecha_cbte=NULL`, XML guardado, estado `RechazadaARCA`, sin reintento (ver v2.1 si hubo envío previo); incierto/sin conexión/TA rechazado → conserva número, `intentos+1`, error para que el outbox reintente.
  - ARCA nunca dentro de una transacción. Orden de candados fijo (serie, luego TA).
- Outbox: `ComprobanteEmisionPedida`, `Politica{MaxIntentos: SinTope}`; incierto → error con espera exponencial; `ErrSerieOcupada` → `SeguirEn: 5s`; rechazo/incidente → PROCESADO. `ultimo_error` y logs con códigos y mensajes fijos. NO se conecta a `VentaConfirmada` (T-PC3-04).
- API y frontend: sin cambios.

## Plan de pruebas
| Prueba | Tipo | Cubre |
| :--- | :--- | :--- |
| `TestComprobanteFiscal_UnicoNumeroPorSerie` | integración (migración) | RN-10, CP-24 |
| `TestComprobanteFiscal_SoloAgregado` (DELETE, REPLACE, N→M, cambiar CAE) | integración | registros, RN-10 |
| `TestComprobanteFiscal_TransicionesEstado` | tabla | 7.4 |
| `TestComprobanteFiscal_UnPagoUnaFactura` | integración | RN-04 |
| `TestDecidirTrasConsulta`, `TestMismoContenido` | tabla | RN-10, decisiones 4a, 5a |
| `TestRechazoARCA_MensajeFijo` | tabla | deuda T-PC3-02 |
| `TestCliente_XMLEnRechazoEIncierto`, `TestCliente_ReusaHTTPClient` | httptest | deudas T-PC3-02 |
| `TestEmitir_NumeroGuardadoAntesDeEnviar` (el falso lee la base dentro de `SolicitarCAE`) | integración | RN-10 |
| `TestEmitir_RespuestaPerdidaRecuperaCAE` (incierto → emisor nuevo = reinicio → consulta → Facturada; 1 sola `SolicitarCAE`) | integración | **CP-24** |
| `TestEmitir_NoExisteReenviaMismoNumero`, `_NumeroAjenoEsIncidente`, `_ConflictoNoAdopta` | integración | 4a, 5a |
| `TestEmitir_RechazoLiberaNumeroYNoReintenta` | integración | 7a |
| `TestEmitir_Idempotente` | integración | outbox al menos una vez |
| `TestEmitir_MismaSerieSerializa` (`-race`), `_OtraSerieEnParalelo` | integración | RN-10 |
| `TestEmitir_SecuenciaSinHuecos` (uno incierto en el medio) | integración | **CP-24** |
| `TestEmitir_FechaCongelada`, `_PVCambiado`, `_CondicionIVAPorDefecto5` | integración | 9a, RN-11 |
| `TestManejador_*` (incierto reintenta, serie ocupada sigue en 5 s, `ultimo_error` sin texto de ARCA) | integración outbox real | outbox |
| `TestArranque_POSARCAFalsoSinComprobantes` | integración | 8a |

Tandas F3: T1 migración; T2 dominio y adaptadores; T3 repositorio y `Emisor`; T4 manejador, cableado, CP-24 punta a punta y `-race`.

## Verificación
`make test`, `make lint`. e2e no aplica. Sin criterio manual ni [Persona] (homologación real: T-PC3-10).

## Decisiones
ADR 0039. Propuesta al maestro: sumar `error_codigo` a 7.2 (solo se propone). Sin dependencias nuevas.

## Revisores previstos
alcance, verificador, fiscal, datos, pagos, seguridad, pruebas (riesgo alto). Parada 1: Dueño delegado + abogado del diablo.

## Fuera de alcance
Crear comprobantes desde `VentaConfirmada`, RN-01/04, tecla `C`, RN-16 (T-PC3-04); validaciones al abrir cobro (05); impresión/QR (06); NC (07); reintento/`Descartado`, reintento manual, alertas, RF-75 (08); tope (09); homologación 100 (10); cobros recibidos (11); endpoints HTTP.

## Riesgos
- Si el Dueño usa el mismo PV que la web de ARCA, choca la numeración (`NUMERO_AJENO`): recomendar PV exclusivo (avisar en T-PC3-10).
- Un incierto sin resolver frena su serie (correcto para no dejar huecos); visible recién con T-PC3-08/RF-75.
- `ClienteWSFE` fuerza el PV vigente: se verifica igualdad (`PV_CAMBIADO`).
- Rechazo queda en `PendienteCAE` + `error_codigo` hasta T-PC3-08. Alternativa 7b: adelantar `PendienteCAE -> RechazadaARCA` (ya en 7.4); a decidir.

## v2 — Cambios tras el abogado del diablo (mandan sobre lo de arriba si hay contradicción)
1. **Sin columna `error_codigo`** (no se toca 7.2 ni se necesita propuesta). El rechazo `R` usa el estado que ya existe en 7.4: `PendienteCAE -> RechazadaARCA` (decisión 7b, mínima: solo esa transición; reintento, descarte, alertas y listado siguen en T-PC3-08). Los incidentes (`CONFLICTO_CAE`, `NUMERO_AJENO`, `PV_CAMBIADO`) no cambian de estado: el comprobante queda `PendienteCAE` con su número, se escribe una fila en `LOG_AUDITORIA` con el código y el evento del outbox termina como fallo definitivo (código fijo en `ultimo_error`). Sin texto de ARCA.
2. **Rechazo tras reenvío nunca libera el número sin consultar:** si `intentos>0` (hubo un envío incierto previo), un rechazo (incluido 10016) se trata como incierto: se vuelve a consultar y no se libera. Solo se libera el número (y `fecha_cbte` juntos, en repositorio y trigger) cuando el rechazo es del primer envío. Prueba `TestEmitir_RechazoEnReenvioConsultaAntesDeLiberar`.
3. **Un incidente bloquea su serie a propósito** (no se emite más con ese CUIT+PV+tipo hasta que lo resuelva una persona, T-PC3-08/RF-75). Es lo conservador: evita duplicar o saltear. Queda anotado en el ADR y en "Para revisar". El reintento por `ErrSerieOcupada` usa `SeguirEn` de 30 s.
4. **"No existe N" con `UltimoAutorizado >= N`** no es `NUMERO_AJENO` automático: se trata como incierto (demora de ARCA) y se vuelve a consultar. `NUMERO_AJENO` solo si la consulta devuelve N con otro contenido (= `CONFLICTO_CAE`) o `UltimoAutorizado` salta por encima de N con un comprobante de otro contenido consultable.
5. **Trigger de `numero` N→NULL** solo si el mismo UPDATE pasa el estado a `RechazadaARCA` (con `fecha_cbte` en NULL). Índice único parcial `(cuit, punto_venta, tipo_cbte) WHERE numero IS NOT NULL AND cae IS NULL AND estado='PendienteCAE'` impone "a lo sumo un número en vuelo" en la base.
6. **Instancia única:** se documenta en el ADR 0039 que la garantía es el UNIQUE y el índice anterior (la base, no la memoria); además `cmd/server` ya escucha en un puerto fijo (127.0.0.1) y un segundo proceso no arranca; se agrega una prueba de dos `Emisor` sobre la misma base que muestra que la red de seguridad de la base impide duplicar.
7. **Alcance de tabla:** el `UNIQUE(pago_id)` para tipo 11 y el grafo completo de 7.4 en los triggers quedan como red de seguridad de datos (no política: T-PC3-04 sigue creando comprobantes); `TestComprobanteFiscal_UnPagoUnaFactura` cita RN-04 solo como restricción de datos. Decisión explícita para la Parada 1.

## v2.1 — Cambios del Dueño delegado (2.ª consulta; mandan sobre v2)
1. **CHECK de origen** en 0019: no ambos `venta_id` y `cobro_recibido_id` a la vez, y al menos uno de `venta_id`, `cobro_recibido_id` o `pago_id` (un cobro digital de cuenta corriente es un `pago` sin venta, CP-47/T-PC3-04). Con prueba.
2. **Sin fila en `LOG_AUDITORIA`** para incidentes (no están en RN-21; sumarlas exige propuesta). Alcanza con el código fijo en `ultimo_error` del outbox y `slog` (sin texto de ARCA).
3. **Rechazo con `intentos>0`** (reemplaza el punto 2 de v2): tras el rechazo se consulta; existe con el mismo contenido → adopta el CAE; no existe y `UltimoAutorizado` = N−1 → rechazo real: `RechazadaARCA` y libera número y fecha; cualquier otro caso → incierto (conserva número). `TestEmitir_RechazoEnReenvioConsultaAntesDeLiberar` cubre las tres ramas.
4. **Resolución de incidentes (serie bloqueada):** pendiente del Dueño; propuesta a redactar en T-PC3-08. Se anota en el ADR 0039 y en `AUTONOMO.md`.
5. El texto viejo con `error_codigo` queda reemplazado por v2/v2.1.
