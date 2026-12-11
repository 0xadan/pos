# Plan — T-PC3-05 Validaciones al abrir el cobro

Estado: **borrador** · Riesgo: alto (fiscal, cobros, migración)

## Resumen (lo que ve el Dueño)
En Configuración → CUIT, el Dueño marca qué rubros puede facturar cada CUIT (con PIN). Al abrir el cobro, el modal preselecciona solo cuentas cuyo CUIT tenga todos los rubros del ticket; si se elige otra, avisa «El CUIT A no puede facturar Fiambrería» y pide confirmar. Si un comprobante llega al tope de RN-09 ($10.000.000, igual o superior), el modal pide DNI/CUIT/CUIL y condición IVA antes de cobrar; con menos, identificar es opcional. La factura sale con ese receptor. Se prueba con ARCA y MP falsos: CP-08, CP-28 y los dos escenarios `@PC-3` de HU-08.

## Decisiones propuestas (huecos del análisis)
1. Hueco 1: se comparan los rubros de los ítems con `CUIT_RUBRO` del CUIT de la cuenta; `cuenta_cobro.rubro_id` (7.2) no se usa acá: es de cobros recibidos, T-PC3-11 (decisión propuesta).
2. Hueco 2: un CUIT **sin filas** en `cuit_rubro` habilita todos los rubros; Configuración avisa «Sin rubros cargados: factura todos». No rompe T-PC2/T-PC3-04 ni e2e (decisión propuesta).
3. Hueco 3: los ítems sin `rubro_id` (genéricos sin rubro, seña, envase, ajuste) no cuentan (decisión propuesta).
4. Hueco 4: es un aviso con confirmación, no un bloqueo. El backend rechaza con `rubro_no_habilitado` salvo `confirmo_rubro: true`. No va a auditoría: RN-21 no lo lista (decisión propuesta).
5. Hueco 5: el tope se compara **por comprobante**: el monto del tramo digital (tarjeta con recargo, RN-04) o la parte `C` (efectivo neto de vuelto + fiado). No se compara el total de la venta (decisión propuesta).
6. Hueco 6: el efectivo o fiado sin `C` no genera comprobante, así que no pide documento (decisión propuesta).
7. Hueco 7: el receptor es opcional y pasa a ser obligatorio solo desde el tope (tope 0 = nunca). DocTipo: 96 DNI (7–8 dígitos), 80 CUIT u 86 CUIL (11 dígitos, dígito verificador con `shared/cuit`). Las condiciones 1, 4 y 6 exigen CUIT (80). Condiciones: caché en memoria de `FEParamGetCondicionIvaReceptor` (clase C) con respaldo fijo {1 RI, 4 Exento, 5 CF, 6 Monotributo} (decisión propuesta).
8. Hueco 7, red: la caché se refresca solo dentro del worker fiscal, como máximo una vez por día y justo después de una emisión (la ventana «al facturar» de ADR 0038). Nunca se consulta al abrir el modal: el cobro sigue offline (decisión propuesta, ADR 0041 + línea en `CLAUDE.md` Red).
9. Hueco 8: el receptor se guarda en la venta (migración 0021) en la misma tx que abre el cobro y se precarga desde `cliente.doc_nro` si hay cliente asignado. Vale para todos los comprobantes de la venta (decisión propuesta, propuesta 0030 a 7.2).
10. Hueco 9: `arca_condicion_iva_receptor_default` sigue en 5 y el arranque sigue exigiéndolo. El receptor de la venta lo pisa (decisión propuesta).
11. Hueco 10: **no hay teclas nuevas**. Los campos están dentro del `ModalCobro` (Tab o clic) y el aviso tiene botones «Cobrar igual» y «Elegir otra». El lector se ignora con sonido de error (RN-15) (decisión propuesta).
12. Hueco 11: hasta T-PC3-09, el «CUIT sugerido» es la primera cuenta apta en el orden actual (decisión propuesta).
13. Worker (RN-09, «solo verifica»): si llega un comprobante igual o superior al tope del payload sin receptor identificado (caso defensivo), no se crea, queda un `Warn` sin el documento y una nota para T-PC3-08 («A revisar»). Los eventos sin `tope_centavos` (anteriores a la tarea) se facturan como hoy, a 99/"0"/5 (decisión propuesta).

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0021_cuit_rubro_receptor.sql` (+`cuit_rubro_receptor_test.go`) | N | `cuit_rubro`; receptor en `venta`; triggers |
| `backend/internal/fiscal/dominio/rubros.go` (+test) | N | `HabilitaRubros(habilitados, delTicket) (ok, faltantes)`; vacío = todos |
| `backend/internal/fiscal/dominio/receptor.go` (+test) | N | `ValidarReceptor`, `ExigeIdentificacion(monto, tope)` (≥, 0 = nunca), respaldo de condiciones |
| `backend/internal/fiscal/dominio/politica.go` (+test) | M | `VentaAFacturar.Receptor *Receptor` y `TopeCentavos`; aplica el receptor; verifica el tope |
| `backend/internal/fiscal/servicio/rubros.go` (+test) | N | Leer/guardar rubros de un CUIT (PIN + auditoría de configuración, RN-21) |
| `backend/internal/fiscal/servicio/condiciones.go` (+test) | N | Caché de condiciones IVA, refresco diario después de emitir |
| `backend/internal/fiscal/servicio/{facturacion,emision}.go` | M | Lee el receptor de la venta y `tope_centavos` del payload; dispara el refresco |
| `backend/internal/fiscal/adaptadores/sqlite/{rubros,facturacion}.go` | N/M | `cuit_rubro` y columnas del receptor |
| `backend/internal/fiscal/adaptadores/http/rutas.go` (+test) | M | `GET`/`PUT /api/fiscal/cuits/{cuit}/rubros`, `GET /api/fiscal/condiciones-iva` |
| `backend/internal/pos/servicio/validacion_fiscal.go` (+test) | N | `ValidarAperturaCobro(tx, venta, cuit, montoCbte, receptor, confirmoRubro)`; `AptitudCobro` |
| `backend/internal/pos/servicio/{factura_manual,cobro,cobro_parcial,cobro_qr,cobro_point,cobro_transferencia}.go` | M | Puerto ampliado; `Receptor` y `ConfirmoRubro` en cada pedido; validación en la tx; `tope_centavos` en el payload |
| `backend/internal/pos/servicio/repartidor.go` | M | Pasa `tope_centavos` a `VentaFacturacionPedida` |
| `backend/internal/pos/adaptadores/fiscal/adaptador.go` | M | `RubrosHabilitados`, `CondicionesIVA` sobre `fiscal/servicio` |
| `backend/internal/pos/adaptadores/{http/rutas,http/ticket,sqlite/repositorio}.go` | M | `GET /api/caja/ticket/aptitud-cobro`; `receptor` y `confirmo_rubro` en los 4 POST de cobro; UPDATE del receptor |
| `frontend/src/lib/{cobro,cajaApi,fiscalApi}.ts` (+tests) | M | `cuentaPreseleccionada`, `avisoRubro`, `exigeReceptor`, `validarDocumento` (puras); llamadas |
| `frontend/src/components/ModalCobro.svelte` | M | Preselección, aviso con botones, bloque «Identificar cliente» |
| `frontend/src/components/configuracion/DatosFiscalesCuit.svelte` | M | Casillas de rubros + aviso «Sin rubros cargados» + PIN |
| `frontend/e2e/validacion-cobro.spec.ts` | N | CP-28 y CP-08 en pantalla |
| `docs/decisiones/0041-cuit-rubro-receptor.md`, `docs/propuestas/0030-receptor-venta.md` | N | ADR y propuesta a 7.2 |
| `CHANGELOG.md`, `CLAUDE.md` (Red y Arquitectura), adaptadores regenerados | M | Línea visible; refresco de condiciones |

## Diseño
- **Módulos.** `fiscal` es dueño de `cuit_rubro`, las condiciones IVA y la regla de rubros. `pos` valida al abrir el cobro a través del puerto `CuitsFacturables` (ampliado con `RubrosHabilitados(ctx, q, cuit)` y `CondicionesIVA(ctx)`, adaptador en `pos/adaptadores/fiscal`). El dominio no importa adaptadores. `pagos` no cambia.
- **Puertos y adaptadores.** No hay puertos externos nuevos. Se reutiliza `WSFE.CondicionesIVAReceptor` (real y falso de T-PC3-02); la caché lo llama solo desde el worker.
- **Migración 0021** (solo hacia adelante; las columnas nuevas de `venta` requieren ADR y propuesta 0030):
  - `cuit_rubro(cuit TEXT NOT NULL REFERENCES cuit_monotributo, rubro_id INTEGER NOT NULL REFERENCES rubro, created_at, PRIMARY KEY(cuit, rubro_id)) STRICT`. Es configuración, no registro: admite DELETE para quitar un rubro. Un trigger impide habilitar un rubro dado de baja.
  - Columnas en `venta`: `receptor_doc_tipo INTEGER`, `receptor_doc_nro TEXT`, `receptor_condicion_iva INTEGER`, todas NULL = CF.
  - Triggers INSERT y UPDATE: todas NULL o todas con valor; `doc_tipo IN (80, 86, 96)`; longitud y dígitos según el tipo; las tres no cambian fuera de `EnCurso` (se congelan con la venta confirmada).
- **Validación al abrir** (en la tx de `CobrarTicket` (tramos digitales Manual y `C`), `IniciarCobroQR`, `IniciarCobroPoint` e `IniciarCobroTransferencia`):
  1. Rubros del ticket (`item_venta.rubro_id` no nulo, sin repetir) contra los habilitados del CUIT de la cuenta o de `cuit_factura`. Si faltan y no viene `confirmo_rubro`, error `rubro_no_habilitado` con el texto «El CUIT A no puede facturar Fiambrería».
  2. Monto del comprobante igual o superior al tope (> 0) sin receptor identificado: error `falta_receptor` («Pedí DNI, CUIT o CUIL»).
  3. Receptor presente: se valida (doc y condición en la caché o el respaldo) y se guarda en la venta, en la misma tx que el intento.

  Con un error no se crea el intento ni se llama a MP. No se agregan estados.
- **Estados (7.4).** Sin transiciones nuevas. El rechazo deja la venta en `EnCurso`; el comprobante sigue naciendo en `[*] → PendienteCAE`.
- **Outbox.** `VentaConfirmada` y `VentaFacturacionPedida` suman `tope_centavos` (el vigente al confirmar). El receptor no viaja en el payload: se lee de la venta congelada, y así el manejador sigue idempotente. No se registran secretos y el documento no va al log.
- **API.**
  - `GET /api/caja/ticket/aptitud-cobro` → `{tope_centavos, rubros_ticket, cuentas:[{id, apta, faltantes}], cuits:[…], condiciones:[{id, descripcion}], receptor_precargado}`.
  - Los POST de cobro aceptan `receptor:{doc_tipo, doc_nro, condicion_iva}` y `confirmo_rubro`.
  - Fiscal: `GET`/`PUT /api/fiscal/cuits/{cuit}/rubros {rubro_ids, pin}` y `GET /api/fiscal/condiciones-iva`. Todo en JSON y reutilizable por Android.
- **Frontend.**
  - `ModalCobro` pide la aptitud al abrir. Preselecciona la primera cuenta apta del medio (si no hay, no preselecciona nada).
  - Al elegir una no apta muestra el aviso con botones (ADR 0028). Si el monto del tramo alcanza el tope, muestra el bloque de documento + `select` de condición (5 por defecto) como obligatorio; si no, queda plegado («Identificar cliente»).
  - La lógica pura va en `lib/cobro.ts`. Sin cambios en `teclado/` ni en `atajos.json`.

## Plan de pruebas
Centavos: tope 1.000.000.000. ARCA y MP falsos, SQLite en `t.TempDir()`, sin `Sleep`. Cada prueba cita sus IDs.

### Tanda 1 — dominio (tabla)
| Prueba | Paquete | Cubre |
| :--- | :--- | :--- |
| `TestExigeIdentificacion_CP08`: 1.000.000.000 → sí; 999.999.999 → no; tope 0 con 5.000.000.000 → no | `fiscal/dominio` | RN-09, CP-08 |
| `TestHabilitaRubros`: sin filas = todos; falta Fiambrería → faltantes [Fiambrería]; ítems sin rubro ignorados | idem | RF-54, CP-28, dec. 2–3 |
| `TestValidarReceptor`: DNI 7/8, CUIT/CUIL 11 con DV, DV malo, cond. 1 con DNI rechazada, cond. fuera de la lista | idem | RN-11, dec. 7 |
| `TestPolitica_ReceptorAplicado` / `_SinReceptorSobreTope_NoCrea` / `_EventoViejo99` | idem | RN-11, RN-09 (worker verifica), dec. 13 |
| Vitest `cuentaPreseleccionada`, `avisoRubro`, `exigeReceptor`, `validarDocumento` | `lib/cobro.test.ts` | RF-54, RN-16, CP-08, CP-28 |

### Tanda 2 — integración (SQLite + outbox)
| Prueba | Paquete | Cubre |
| :--- | :--- | :--- |
| `TestMigracion0021_*`: PK y FK, rubro dado de baja, receptor todo o nada, congelado en `Confirmada` | `migrations` | datos |
| `TestAperturaCobro_CP28_QR` (y Transferencia, Point, tramo Manual, `C`): cuenta del CUIT A con fiambres → `rubro_no_habilitado`, sin intento ni llamada a MP; con `confirmo_rubro` → abre | `pos/servicio` | CP-28, RN-16, @PC-3 HU-08 «Rubro no habilitado» |
| `TestAperturaCobro_CP08`: transferencia 1.000.000.000 sin receptor → `falta_receptor`; con DNI y cond. 5 → abre y guarda; 999.999.999 sin receptor → abre; tope 0 → abre | idem | CP-08, RN-09, @PC-3 HU-08 «Identificación» |
| `TestAperturaCobro_TopePorComprobante`: venta 1.200.000.000 en dos QR de 600.000.000 → no pide; tarjeta 950.000.000 + recargo 60.000.000 → pide | idem | dec. 5, RN-04 |
| `TestAperturaCobro_EfectivoSinC_NoPide` / `_CConEfectivoSobreTope_Pide` | idem | dec. 6 |
| `TestAperturaCobro_Offline`: con la caché vacía y sin red se usa el respaldo; abrir no llama a WSFE | idem | offline, dec. 8 |
| `TestFacturacion_ConReceptor`: comprobante con 96/DNI/5 y 80/CUIT/6; reentrega 2× → 1 fila | `fiscal/servicio` | RN-11, idempotencia |
| `TestFacturacion_ExistentesSinRubros`: CP-07 y CP-35 de T-PC3-04 siguen en verde | idem | regresión dec. 2 |
| `TestCondiciones_RefrescoTrasEmitir`: una vez por día, falla → respaldo | idem | dec. 8 |
| `TestRubrosCUIT_PINyAuditoria`: sin PIN → 401/403; guarda y audita | `fiscal/adaptadores/http` | RN-21 |

### Tanda 3 — pantalla (Playwright, `validacion-cobro.spec.ts`)
- CP-28: CUIT A sin Fiambrería, ticket con fiambre → el modal no preselecciona la cuenta de A; al elegirla aparece el aviso; «Cobrar igual» abre el cobro.
- CP-08: venta de $10.000.000 por transferencia → pide documento y condición; «Cobrar» queda deshabilitado hasta completarlos; con $9.999.999,99 no los pide.
- Configuración: marcar rubros con PIN; aviso «Sin rubros cargados».
- Lector durante el modal → ignorado con sonido (RN-15). Los e2e previos (`facturacion`, `cobro-*`) siguen en verde.

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca la caja). Siempre con `POS_ARCA=falso` y `POS_MP=falso`.
- [Persona]: no aplica.

## Decisiones
- ADR 0041: `cuit_rubro` y vacío = todos; receptor en la venta; tope por comprobante; validación en las 4 aperturas; caché de condiciones refrescada solo al emitir; verificación defensiva del worker.
- Propuesta 0030: columnas `receptor_*` en VENTA (7.2). El maestro no se edita.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-datos, revisor-pagos, revisor-caja, revisor-dinero, revisor-pruebas (riesgo alto), revisor-seguridad (PIN, auditoría, documento fuera de los logs).

## Fuera de alcance
- CUIT sugerido por margen del tope anual (T-PC3-09); `cuenta_cobro.rubro_id` y cobros recibidos (T-PC3-11).
- «A revisar» y alerta del comprobante sin receptor (T-PC3-08); impresión del receptor (T-PC3-06).
- Cargar las actividades reales de cada CUIT (las carga el Dueño, con el contador).

## Riesgos
- Tocar las 4 aperturas de cobro puede romper los flujos QR, Point y Transferencia: se cubre con las pruebas existentes en verde y validación antes de cualquier llamada a MP.
- El tope puede cambiar entre la apertura y la confirmación: el worker verifica contra `tope_centavos` del payload (dec. 13).
- El documento del cliente es un dato personal: nunca va a logs ni al payload.
- Descartada: receptor solo en el payload (los QR asíncronos lo perderían). Descartada: consultar las condiciones online al abrir el modal (rompe offline y la regla de red).
