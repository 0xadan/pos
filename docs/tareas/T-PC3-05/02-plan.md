# Plan — T-PC3-05 Validaciones al abrir el cobro

Estado: **borrador v3** (parada 1, 2.ª consulta incorporada) · Riesgo: alto (fiscal, cobros, migración)

## Resumen (lo que ve el Dueño)
En Configuración → CUIT, el Dueño marca qué rubros puede facturar cada CUIT (con PIN). Al abrir el cobro, el modal preselecciona solo cuentas cuyo CUIT tenga todos los rubros del ticket; si se elige otra, avisa «El CUIT A no puede facturar Fiambrería» y pide confirmar. Si un comprobante llega al tope de RN-09 ($10.000.000, igual o superior), el modal pide DNI/CUIT/CUIL y condición IVA antes de cobrar; con menos, identificar es opcional. La factura sale con ese receptor. Se prueba con ARCA y MP falsos: CP-08, CP-28 y los dos escenarios `@PC-3` de HU-08.

## Decisiones propuestas (huecos del análisis)
1. Hueco 1: se comparan los rubros de los ítems con `CUIT_RUBRO` del CUIT de la cuenta; `cuenta_cobro.rubro_id` (7.2) es de cobros recibidos (T-PC3-11).
2. Hueco 2: un CUIT **sin filas** en `cuit_rubro` habilita todos los rubros (provisorio; va a la propuesta 0030 como aclaración de RF-54). Configuración avisa «Sin rubros cargados: factura todos». El `PUT` con lista vacía se **rechaza** (`rubros_vacios`, «Marcá al menos un rubro»): una vez configurado, el CUIT no vuelve a «todos» por accidente.
3. Hueco 3: los ítems sin `rubro_id` (genéricos, seña, envase, ajuste) no cuentan.
4. Hueco 4: aviso con confirmación, no bloqueo. El backend rechaza con `rubro_no_habilitado` salvo `confirmo_rubro: true`. No va a auditoría (RN-21 no lo lista).
5. Hueco 5: el tope se compara **por comprobante**: el tramo digital (tarjeta con recargo, RN-04) o la parte `C` = efectivo neto de vuelto + fiado **acumulados de toda la venta**, validado en la tx que confirma (`CobrarTicket`; hoy los tramos previos de un mixto son siempre integrados, así que el acumulado es el de ese cierre).
6. Hueco 6: el efectivo o fiado sin `C` no genera comprobante: no pide documento y, si llega un `receptor`, el backend **lo ignora** (no valida ni guarda).
7. Hueco 7: receptor opcional, obligatorio desde el tope (tope 0 = nunca). DocTipo 96 DNI (7–8 dígitos), 80 CUIT u 86 CUIL (11 dígitos, DV con `shared/cuit`). Regla «condiciones 1, 4 y 6 exigen CUIT (80)» registrada en ADR 0041, a confirmar en homologación (T-PC3-10); un Id que venga de ARCA fuera del respaldo no tiene restricción de tipo.
8. Condiciones IVA: caché **persistida** en la tabla `arca_condicion_iva` (migración 0021) con respaldo fijo {1 RI, 4 Exento, 5 CF, 6 Monotributo} si está vacía. Se refresca con `FEParamGetCondicionIvaReceptor` (clase C) en una gorutina propia, **fuera de la cola por CUIT+PV**, como máximo una vez por día, disparada sin bloquear tras una emisión (ventana «al facturar» de ADR 0038), con timeout de 10 s; si falla, queda lo persistido. Abrir el modal nunca consulta ARCA (ADR 0041 + línea en `CLAUDE.md` Red).
9. Hueco 8, receptor: se guarda en la venta (migración 0021) en la misma tx que abre el cobro, **antes** de cualquier paso de estado. Al crear cada `comprobante_fiscal` se **copia** a sus columnas `doc_tipo`/`doc_nro`/`condicion_iva_receptor` (ya inmutables, 0019); reintentos y consultas leen del comprobante.
10. Precarga: desde `cliente.doc_nro` solo si valida como DNI o CUIT/CUIL; si no, no se precarga nada (nunca frena un cobro).
11. Reabrir el cobro: en `EnCurso` (sin tramo aprobado; `volverATicket` es el único camino de vuelta) el receptor nuevo **pisa** al anterior (o lo borra si viene vacío y no hace falta). En `EsperandoPago` (tramo ya aprobado) NULL→valor **siempre** se permite; el mismo valor se reutiliza; solo un valor **distinto** al ya guardado se rechaza con `receptor_fijado` («Ya se identificó al cliente con otro documento»). El receptor fijado en `EsperandoPago` vale para todos los comprobantes de la venta (se crean recién al confirmar).
12. Tope congelado: la primera apertura que genera comprobante guarda el tope vigente en `venta.receptor_tope_centavos` (inmutable una vez puesto); las siguientes usan ese valor. `VentaConfirmada`/`VentaFacturacionPedida` llevan `tope_centavos *int64` (`omitempty`) leído de la venta: **ausente** = evento viejo (99/"0"/5); **0** = tope apagado (aplica el receptor si lo hay, nunca exige). Así el worker verifica contra el mismo tope que validó la caja.
13. Hueco 9: `arca_condicion_iva_receptor_default` sigue en 5 y obligatorio al arrancar; el receptor de la venta lo pisa.
14. Hueco 10: **no hay teclas nuevas**. Campos dentro del `ModalCobro` (Tab o clic); aviso con botones «Cobrar igual» y «Elegir otra». Lector ignorado con sonido de error (RN-15).
15. Hueco 11: hasta T-PC3-09, el «CUIT sugerido» es la primera cuenta apta en el orden actual.
16. Worker (RN-09, «solo verifica»): con el tope congelado, un comprobante igual o superior sin receptor solo ocurre por un defecto. Ese comprobante no se crea; **los demás del evento se crean igual**; queda un `Warn` con `venta_id` y `pago_id` (nunca el documento) (solo en el log, no es insumo para T-PC3-08; caso de defecto). Eventos sin `tope_centavos` (anteriores) se facturan como hoy, 99/"0"/5.
17. `Alt+W` (cobro de cuenta, `CobroCCFacturacionPedida`): **fuera de alcance**, declarado en ADR 0041; sigue facturando a 99/"0"/5 como en T-PC3-04. Sin tarea asignada; lo decide el Dueño (anotado en AUTONOMO.md → Para revisar).
18. Pagos asíncronos: `confirmarIntegrado` y `resolverPago` **no revalidan** receptor, rubros ni caché; un pago aprobado siempre confirma aunque después cambien `cuit_rubro`, el tope o las condiciones. La validación vive solo en la apertura (y en `CobrarTicket` para la `C`).
19. Caché de condiciones: se valida contra ella solo el receptor **nuevo** de la apertura; el ya guardado en la venta no se revalida aunque su condición haya salido de la caché.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0021_cuit_rubro_receptor.sql` (+`cuit_rubro_receptor_test.go`) | N | `cuit_rubro`, `arca_condicion_iva`, receptor y tope en `venta`; triggers |
| `backend/internal/fiscal/dominio/rubros.go` (+test) | N | `HabilitaRubros(habilitados, delTicket) (ok, faltantes)`; vacío = todos |
| `backend/internal/fiscal/dominio/receptor.go` (+test) | N | `ValidarReceptor`, `ExigeIdentificacion(monto, tope)` (≥, 0 = nunca), respaldo |
| `backend/internal/fiscal/dominio/politica.go` (+test) | M | `VentaAFacturar.Receptor`, `TopeCentavos`; aplica receptor; omite solo el comprobante fallido |
| `backend/internal/fiscal/servicio/rubros.go` (+test) | N | Leer/guardar rubros (PIN + auditoría RN-21; rechaza vacío) |
| `backend/internal/fiscal/servicio/condiciones.go` (+test) | N | Caché persistida; refresco diario en gorutina propia, timeout 10 s |
| `backend/internal/fiscal/servicio/{facturacion,emision}.go` | M | Copia receptor al comprobante; `tope_centavos` del payload; señal de refresco |
| `backend/internal/fiscal/adaptadores/sqlite/{rubros,condiciones,facturacion}.go` | N/M | Tablas nuevas y columnas del receptor |
| `backend/internal/fiscal/adaptadores/http/rutas.go` (+test) | M | `GET`/`PUT /api/fiscal/cuits/{cuit}/rubros`, `GET /api/fiscal/condiciones-iva` |
| `backend/internal/pos/servicio/validacion_fiscal.go` (+test) | N | `ValidarAperturaCobro(tx, venta, cuit, montoCbte, receptor, confirmoRubro)`; pisa/conserva; tope congelado |
| `backend/internal/pos/servicio/{cobro,cobro_qr,cobro_point,cobro_transferencia}.go` | M | `Receptor` y `ConfirmoRubro` en cada pedido; validación y UPDATE antes del paso de estado |
| `backend/internal/pos/servicio/{factura_manual,cobro_parcial}.go` | M | `cuitFacturaDelCobro` da el CUIT de la `C` para los rubros; `confirmarIntegrado` solo lee el tope congelado (sin validar, dec. 18) |
| `backend/internal/pos/servicio/repartidor.go` | M | `tope_centavos` desde la venta al payload |
| `backend/internal/pos/adaptadores/fiscal/adaptador.go` | M | `RubrosHabilitados`, `CondicionesIVA` sobre `fiscal/servicio` |
| `backend/internal/pos/adaptadores/{http/rutas,http/ticket,sqlite/repositorio}.go` | M | `GET /api/caja/ticket/aptitud-cobro`; campos nuevos en los 4 POST; UPDATE del receptor y del tope |
| `frontend/src/lib/{cobro,cajaApi,fiscalApi}.ts` (+tests) | M | `cuentaPreseleccionada`, `avisoRubro`, `exigeReceptor`, `validarDocumento` (puras) |
| `frontend/src/components/ModalCobro.svelte` | M | Preselección, aviso con botones, bloque «Identificar cliente» |
| `frontend/src/components/configuracion/DatosFiscalesCuit.svelte` | M | Casillas de rubros, aviso «Sin rubros cargados», PIN |
| `frontend/e2e/validacion-cobro.spec.ts` | N | CP-28 y CP-08 en pantalla |
| `docs/decisiones/0041-cuit-rubro-receptor.md`, `docs/propuestas/0030-receptor-venta.md` | N | ADR (dec. 2, 7, 8, 11, 12, 16–19) y propuesta a 7.2 + aclaración RF-54 |
| `CHANGELOG.md`, `CLAUDE.md` (Red y Arquitectura), adaptadores regenerados | M | Línea visible; refresco de condiciones |

## Diseño
- **Módulos.** `fiscal` es dueño de `cuit_rubro`, las condiciones IVA y la regla de rubros. `pos` valida al abrir el cobro por el puerto `CuitsFacturables` (ampliado con `RubrosHabilitados(ctx, q, cuit)` y `CondicionesIVA(ctx, q)`, adaptador en `pos/adaptadores/fiscal`). El dominio no importa adaptadores. `pagos` y `contabilidad` no cambian.
- **Puertos.** No hay puertos externos nuevos: se reutiliza `WSFE.CondicionesIVAReceptor` (real y falso de T-PC3-02), llamado solo por el refresco.
- **Migración 0021** (solo hacia adelante; requiere ADR 0041 y propuesta 0030):
  - `cuit_rubro(cuit TEXT NOT NULL REFERENCES cuit_monotributo, rubro_id INTEGER NOT NULL REFERENCES rubro, created_at, PRIMARY KEY(cuit, rubro_id)) STRICT`. Configuración (admite DELETE dentro del PUT). Trigger: no habilita un rubro dado de baja.
  - `arca_condicion_iva(id INTEGER PRIMARY KEY, descripcion TEXT NOT NULL, actualizado_at TEXT NOT NULL) STRICT`: caché, se reemplaza entera en una tx.
  - `venta`: `receptor_doc_tipo INTEGER`, `receptor_doc_nro TEXT`, `receptor_condicion_iva INTEGER` (todas NULL = CF) y `receptor_tope_centavos INTEGER` (NULL = sin congelar).
  - Triggers: receptor todo o nada; `doc_tipo IN (80, 86, 96)` con longitud y dígitos; en `EnCurso` el receptor puede cambiar; en `EsperandoPago` solo pasa de NULL a valor (mixto con tramo aprobado); en `Confirmada` y los demás estados no cambia (`venta_estado_final` ya congela `facturar_manual`: no hay `C` posterior). `receptor_tope_centavos` solo pasa de NULL a valor ≥ 0.
- **Validación al abrir** (tx de `CobrarTicket` con tramo Manual o `C`, incluido el cierre de un mixto; `IniciarCobroQR`, `IniciarCobroPoint`, `IniciarCobroTransferencia`), en este orden. `AlternarFactura` (solo `EnCurso`) no abre cobro ni valida. `confirmarIntegrado` no valida: su `parteSinPago` es siempre 0 (sus tramos son integrados, ya validados al abrir; dec. 18).
  1. Si ningún tramo genera comprobante: se ignora el receptor y se sigue como hoy.
  2. Rubros del ticket contra los del CUIT de la cuenta o `cuit_factura`; si faltan y no hay `confirmo_rubro` → `rubro_no_habilitado`.
  3. Tope: congela si falta (dec. 12); monto del comprobante ≥ tope > 0 sin receptor (propio o ya fijado) → `falta_receptor` («Pedí DNI, CUIT o CUIL»).
  4. Receptor: el nuevo se valida contra la caché o el respaldo (el ya fijado no, dec. 19); pisa, completa o rechaza (dec. 11); UPDATE de la venta.
  5. Recién después: intento de cobro, pago o paso a `Confirmada`.

  Con un error no se crea el intento ni se llama a MP.
- **Estados (7.4).** Sin transiciones nuevas. El rechazo deja la venta como estaba (`EnCurso` o `EsperandoPago`); el comprobante nace en `[*] → PendienteCAE`.
- **Outbox.** `VentaConfirmada` y `VentaFacturacionPedida` suman `tope_centavos *int64` congelado (ausente ≠ 0, dec. 12). El receptor no viaja en el payload: el manejador lo lee de la venta y lo copia al comprobante en la misma tx que lo crea; la reentrega encuentra la fila y no la duplica. El documento no va al log ni al payload.
- **API.** `GET /api/caja/ticket/aptitud-cobro` → `{tope_centavos, rubros_ticket, cuentas:[{id, apta, faltantes}], cuits, condiciones:[{id, descripcion}], receptor_precargado, receptor_fijado}`. Los POST de cobro aceptan `receptor:{doc_tipo, doc_nro, condicion_iva}` y `confirmo_rubro`. Fiscal: `GET`/`PUT /api/fiscal/cuits/{cuit}/rubros {rubro_ids, pin}`, `GET /api/fiscal/condiciones-iva`. Todo JSON, reutilizable por Android.
- **Frontend.** `ModalCobro` pide la aptitud al abrir y preselecciona la primera cuenta apta del medio (si no hay, ninguna). Elegir una no apta muestra el aviso con botones (ADR 0028). Si el tramo alcanza el tope, el bloque de documento + `select` de condición (5 por defecto) es obligatorio; si no, queda plegado. Con `receptor_fijado` se muestra solo lectura. Lógica pura en `lib/cobro.ts`; sin cambios en `teclado/` ni `atajos.json`.

## Plan de pruebas
Centavos: tope 1.000.000.000. ARCA y MP falsos, SQLite en `t.TempDir()`, sin `Sleep`. Cada prueba cita sus IDs.

### Tanda 1 — dominio (tabla)
| Prueba | Paquete | Cubre |
| :--- | :--- | :--- |
| `TestExigeIdentificacion_CP08`: 1.000.000.000 → sí; 999.999.999 → no; tope 0 → no | `fiscal/dominio` | RN-09, CP-08 |
| `TestHabilitaRubros`: sin filas = todos; falta Fiambrería → [Fiambrería]; sin rubro ignorados | idem | RF-54, CP-28 |
| `TestValidarReceptor`: DNI 7/8, CUIT/CUIL con DV, DV malo, cond. 1/4/6 con DNI rechazada, Id de ARCA fuera del respaldo aceptado con DNI | idem | RN-11, dec. 7 |
| `TestPolitica_ReceptorAplicado` / `_SinReceptorSobreTope_NoCrea` (mixto: los demás comprobantes se crean; Warn con venta_id y pago_id, sin documento) / `_EventoViejo99` (sin campo) / `_TopeCero_ConReceptor` (0 → aplica el receptor, no exige) | idem | RN-09, dec. 12, 16 |
| Vitest `cuentaPreseleccionada`, `avisoRubro`, `exigeReceptor`, `validarDocumento` | `lib/cobro.test.ts` | RF-54, RN-16, CP-08, CP-28 |

### Tanda 2 — integración (SQLite + outbox)
| Prueba | Paquete | Cubre |
| :--- | :--- | :--- |
| `TestMigracion0021_*`: PK/FK, rubro de baja, receptor todo o nada, NULL→valor en `EsperandoPago` sí y cambio no, `Confirmada` inmutable, tope inmutable | `migrations` | datos |
| `TestAperturaCobro_CP28_*` (QR, Transferencia, Point, Manual, `C`): sin `confirmo_rubro` → error sin intento ni llamada a MP; con él → abre | `pos/servicio` | CP-28, RN-16, @PC-3 «Rubro no habilitado» |
| `TestAperturaCobro_CP08`: 1.000.000.000 sin receptor → `falta_receptor`; con DNI y cond. 5 → abre y guarda; 999.999.999 → abre; tope 0 → abre | idem | CP-08, @PC-3 «Identificación» |
| `TestAperturaCobro_TopePorComprobante`: dos QR de 600.000.000 → no pide; tarjeta 950.000.000 + recargo 60.000.000 → pide | idem | dec. 5, RN-04 |
| `TestAperturaCobro_EfectivoSinC_IgnoraReceptor` (receptor inválido no frena) / `_CConEfectivoSobreTope_Pide` / `_CAcumulada` (6.000.000 efectivo + 5.000.000 fiado con `C` → pide; mixto QR aprobado + efectivo `C` sobre el tope → pide al cerrar) | idem | dec. 5, 6, 9 |
| `TestAperturaCobro_Reabrir`: QR vencido (vuelve a `EnCurso`) y nuevo receptor → pisa; mixto con QR aprobado → igual se reutiliza, distinto → `receptor_fijado`; tramo aprobado sin receptor y tramo posterior sobre el tope en `EsperandoPago` → NULL→valor permitido | idem | dec. 11 |
| `TestPagoAsincrono_NoRevalida` (QR y Point): abrir, luego quitar el rubro al CUIT, subir el tope y vaciar la caché → el pago aprobado confirma y publica con el tope congelado | idem | dec. 18 |
| `TestAperturaCobro_CondicionFijadaFueraDeCache`: receptor fijado con cond. que sale de la caché → el tramo posterior abre; un receptor nuevo con esa cond. se rechaza | idem | dec. 19 |
| `TestAperturaCobro_TopeCongelado`: cambiar el tope entre apertura y confirmación → payload con el congelado, comprobante creado | idem | dec. 12 |
| `TestAperturaCobro_PrecargaInvalida`: `doc_nro` malo → sin precarga | idem | dec. 10 |
| `TestAperturaCobro_Offline`: caché vacía y sin red → respaldo; abrir no llama a WSFE | idem | offline, dec. 8 |
| `TestFacturacion_ConReceptor`: copia 96/DNI/5 y 80/CUIT/6 al comprobante; reentrega 2× → 1 fila; reintento usa el del comprobante | `fiscal/servicio` | RN-11, idempotencia |
| `TestFacturacion_ExistentesSinRubros` (CP-07, CP-35 de T-PC3-04) y `_CobroCCSinCambios` | idem | regresión, dec. 17 |
| `TestCondiciones_Refresco`: una vez por día, persiste, timeout → conserva, no bloquea la cola | idem | dec. 8 |
| `TestRubrosCUIT_PINyAuditoria`: sin PIN → 401/403; vacío → `rubros_vacios`; guarda y audita | `fiscal/adaptadores/http` | RN-21, dec. 2 |

### Tanda 3 — pantalla (Playwright, `validacion-cobro.spec.ts`)
- CP-28: CUIT A sin Fiambrería, ticket con fiambre → no preselecciona A; al elegirla, aviso; «Cobrar igual» abre el cobro.
- CP-08: $10.000.000 por transferencia → pide documento y condición; «Cobrar» deshabilitado hasta completarlos; $9.999.999,99 no los pide.
- Configuración: rubros con PIN; aviso «Sin rubros cargados»; desmarcar todo no se puede guardar.
- Lector durante el modal → ignorado con sonido (RN-15). Los e2e previos (`facturacion`, `cobro-*`) siguen en verde.

## Verificación
`make test`, `make lint`, `make test-e2e` con `POS_ARCA=falso` y `POS_MP=falso`. [Persona]: no aplica.

## Decisiones
- ADR 0041: dec. 2, 5, 7 (regla 1/4/6), 8, 11, 12, 16, 18, 19 y 17 (`Alt+W` fuera de alcance). Propuesta 0030: columnas de `venta`, `cuit_rubro`, `arca_condicion_iva` (7.2) y aclaración de RF-54 (vacío = todos). El maestro no se edita. Sin dependencias nuevas.

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-datos, revisor-pagos, revisor-caja, revisor-dinero, revisor-pruebas, revisor-seguridad (PIN, auditoría, documento fuera de logs).

## Fuera de alcance
- `Alt+W` (dec. 17); CUIT sugerido por tope anual (T-PC3-09); `cuenta_cobro.rubro_id` (T-PC3-11).
- «A revisar» y alerta (T-PC3-08); impresión del receptor (T-PC3-06); cargar las actividades reales de cada CUIT (Dueño con el contador).

## Riesgos
- Tocar 5 aperturas de cobro puede romper QR, Point y Transferencia: pruebas existentes en verde y validación antes de llamar a MP.
- El documento es dato personal: nunca a logs ni al payload.
- Descartadas: receptor solo en el payload (los QR asíncronos lo perderían); consultar condiciones al abrir (rompe offline y la regla de red); comprobante en estado bloqueado sin receptor (agrega un estado a 7.4).

## Precisiones de la 3.ª consulta (abogado: menores, incorporadas)
- Prueba del Repartidor (`repartidor.go`): `tope_centavos` se propaga de `VentaConfirmada` a `VentaFacturacionPedida` (valor, 0 y ausente) o prueba de punta a punta hasta el comprobante con receptor.
- Recargo de tarjeta: probar el tope por comprobante con el recargo incluido en los DOS caminos (Manual: recargo dentro de la tx después de `validarCierre`; Point: base en `validarTramo`, total en `montoTotal`). El monto comparado con el tope es el del comprobante con recargo.
- Notas del Dueño delegado: caso de prueba del tramo «pasado a Manual» (`esManualPendiente`) y comentario en `confirmarIntegrado` sobre validar el tope de la `C` si algún día entra un tramo efectivo/fiado.
