# T-PC3-03 — Implementación

## Tanda T1 — pruebas de la migración 0019_comprobante_fiscal (rojo)
Archivo: `backend/migrations/comprobante_fiscal_test.go` (solo pruebas; sin código de producción ni stubs).

| Prueba | Cubre |
| :--- | :--- |
| `TestComprobanteFiscal_Migracion0019` | 0019 registrada, columnas de 7.2, sin `error_codigo` (v2) |
| `_UnicoNumeroPorSerie` | RN-10, CP-24: UNIQUE (cuit, pv, tipo, numero) con número no nulo; otras series y varios NULL conviven |
| `_UnNumeroEnVueloPorSerie` | v2.5: índice parcial (numero NOT NULL, cae NULL, PendienteCAE); otra serie en paralelo; se libera al facturar |
| `_SoloAgregado` | DELETE, INSERT OR REPLACE, N→M, cambio de cae/cae_vto, columnas de origen inmutables |
| `_LiberarNumeroSoloConRechazo` | v2.5: N→NULL solo con paso a RechazadaARCA y fecha_cbte NULL; el número liberado se reusa |
| `_FacturadaExigeNumeroYCAE` | 7.4: FacturadaCAE exige número y CAE |
| `_TransicionesEstado` | grafo completo de 7.4 (6x6 + ConNCParcial→ConNCParcial) y estado inexistente |
| `_Origen` | v2.1: no ambos venta/cobro; al menos uno de venta/cobro/pago; FK |
| `_TipoYMonto` | tipo 11/13, monto > 0 |
| `_UnPagoUnaFactura` | RN-04 solo como restricción de datos: UNIQUE(pago_id) tipo 11 no descartado; NC y Descartado no bloquean |

### Evidencia de rojo
`go test ./migrations/ -run ComprobanteFiscal`: las 10 pruebas fallan con `no such table: comprobante_fiscal` y
`falta 0019_comprobante_fiscal.sql en schema_migraciones` (motivo correcto: la migración no existe).

### Supuestos para quien escriba la migración (T1 código)
- `fecha_cbte` y `cae_vto` se prueban como texto `'AAAA-MM-DD'`; `cae` como texto de 14 dígitos.
- Se inserta siempre en `PendienteCAE`; INSERT directo en `FacturadaCAE` sin número/CAE debe fallar.
- Inmutables: `venta_id`, `cobro_recibido_id`, `pago_id`, `cuit`, `punto_venta`, `tipo_cbte`.
- Sí se pueden actualizar: `intentos`, `request_xml`, `response_xml`, `entrega`, `updated_at`.
- `RechazadaARCA` sigue ocupando el pago (solo `Descartado` lo libera); la NC (tipo 13) no cuenta para UNIQUE(pago_id).
- `numero NULL→N` también puede venir en el mismo UPDATE que pasa a FacturadaCAE.

## Tanda T1 — código: migración 0019 (verde)
Archivo: `backend/migrations/0019_comprobante_fiscal.sql` (sin tocar migraciones previas).
- Tabla `comprobante_fiscal` STRICT con las columnas de 7.2 + `created_at`/`updated_at`, sin `error_codigo`.
- CHECK: tipo 11/13, monto > 0, origen (no ambos venta/cobro; al menos uno de venta/cobro/pago), `numero` y `fecha_cbte` juntos o ambos NULL, `cae`/`cae_vto` juntos, y `cae` presente si y solo si el estado es FacturadaCAE/ConNCParcial/AnuladaConNC (esto da "Facturada exige número y CAE").
- Índices únicos: `(cuit, pv, tipo, numero)` con número no nulo; uno en vuelo por serie (`numero` NOT NULL, `cae` NULL, PendienteCAE); `pago_id` para tipo 11 no Descartado.
- Triggers: `_alta` (solo PendienteCAE y aborta si pisaría una fila: id, número, en vuelo o pago, para que `INSERT OR REPLACE` no borre nada), `_sin_delete`, `_inmutable` (origen, cuit/pv/tipo, created_at, cae/cae_vto puestos, número solo N→NULL con rechazo + fecha NULL + sin CAE, fecha congelada), `_transicion` (grafo de 7.4).

### Rojo → verde
`go test ./migrations/...`: 10 pruebas de `comprobante_fiscal_test.go` en verde. `make test` en verde.

### Desvíos
- Se editó `backend/migrations/esquema_test.go` (línea 214, `TestEsquema_TablasStrict`): sumé `comprobante_fiscal` a la lista de tablas STRICT. No es un cambio de criterio: la lista es exhaustiva y la tabla nueva es STRICT.
- El plan decía "exactamente uno de venta/cobro"; se implementó el CHECK de v2.1 (el de las pruebas).
- `INSERT` solo en `PendienteCAE` (trigger), no pedido explícitamente por el plan; las pruebas lo suponen.
- `ConNCParcial -> ConNCParcial` no es transición de estado (no cambia), por eso el trigger no la menciona.

## Tanda T2 — pruebas: dominio y adaptadores WSFE (rojo)
Solo pruebas (sin stubs: no compilan hasta que el dev cree los símbolos; el contrato está en el encabezado de cada archivo).
| Archivo / prueba | Cubre | Rojo por |
| :--- | :--- | :--- |
| `dominio/emision_test.go`: `Comprobante_SerieYSolicitud`, `EstadoComprobante_PuedePasarA` (6x6), `MismoContenido`, `DecidirTrasConsulta`, `DecidirTrasRechazo` (v2.1.3), `ErroresEmision_CodigoFijo` | RN-10, RN-11, CP-24, 7.4 | `undefined: Comprobante` etc. |
| `dominio/wsfe_test.go`: `RechazoARCA_MensajeFijo` | deuda T-PC3-02 | compila con lo anterior; hoy `Error()` trae el texto de ARCA |
| `adaptadores/wsfe/cliente_test.go`: `Cliente_XMLEnRechazoEIncierto` | RN-10, RNF-04 | `RequestXML = ""` (falla en aserción) |
| idem: `Cliente_ReusaHTTPClient` | deuda T-PC3-02 | **hoy pasa** (el pool de `DefaultTransport` ya reusa la conexión); queda como guarda contra regresión |
| `adaptadores/falso/wsfe_test.go`: `EmitirPorFuera`, `AlterarEmitido`, `PerderRespuestaVeces` | RN-10, CP-24 | `undefined: EmitirPorFuera` |

Decisiones para el dev: `Decision` = {Adoptar, Reenviar, Incierto, Conflicto, RechazoReal}; con `Intentos>0`, existe con otro contenido tras rechazo es `Incierto` (literal v2.1.3); `Comprobante.Numero 0` = sin número; `CondicionIVAReceptor 0` → 5.

## Tanda T2 — código: dominio y adaptadores WSFE (verde)
- `dominio/comprobante.go` (nuevo): `EstadoComprobante` + `PuedePasarA` (grafo 7.4), `Serie`, `Comprobante` (`Serie()`, `Solicitud()`; condición 0 → 5).
- `dominio/emision.go` (nuevo): `Decision`, `MismoContenido`, `DecidirTrasConsulta`, `DecidirTrasRechazo`, errores `SERIE_OCUPADA`, `NUMERO_AJENO`, `CONFLICTO_CAE`, `PV_CAMBIADO`.
- `dominio/wsfe_errores.go`: `RechazoARCA.Error()` fijo con los códigos ("ARCA rechazó el comprobante (códigos 10016, 10245).").
- `adaptadores/wsfe/cliente.go`: `Cliente.http` único (creado en `NuevoCliente`, sin redirecciones); `SolicitarCAE` devuelve `RequestXML`/`ResponseXML` (sin Token/Sign) también con rechazo, incierto y TA rechazado. Sin respuesta: solo `RequestXML`. Sin conexión: nada.
- `adaptadores/falso/wsfe.go`: `EmitirPorFuera`, `AlterarEmitido`, `PerderRespuestaVeces`.
- `adaptadores/wsfe/cliente_interno_test.go` (nuevo): `TestCliente_UnSoloHTTPClient` mira el campo `http` (la prueba externa de conexiones ya pasaba en rojo).

### Desvíos
- Ajuste del orquestador: `DecidirTrasRechazo` con `Intentos>0` y comprobante existente con OTRO contenido devuelve `Conflicto` (decisión 5a), no `Incierto`. Se cambió esa fila de `emision_test.go` y su encabezado.
- Se borró `ErrNoImplementado` de `errores.go` (stub sin usos).

### Verde
`go test ./internal/fiscal/...`, `make test` y `make lint` en verde.
