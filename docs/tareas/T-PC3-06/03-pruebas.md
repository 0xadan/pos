# Pruebas (F3, qa-pruebas) — T-PC3-06 Factura impresa y entrega digital

Solo pruebas y testdata; ningún código de producción tocado. Citan RF-55, RN-13, 11.1, CP-23/CP-47. Todo con adaptadores falsos (ARCA falso, `FakeImpresora`, wa.me interceptado). Golden `.bin/.txt` **sin generar**: los genera dev-backend con `-args -actualizar` y los revisa (los textos clave ya se verifican a mano en `contiene`).

## Estado en rojo
| Paquete | Rojo por |
| :--- | :--- |
| `backend/migrations` | **Aserción**: no existe 0023 ni el trigger (3 pruebas fallan; la de "inmutable 0019 no la bloquea" ya pasa: confirma que no hace falta tocar 0019) |
| `fiscal/adaptadores/http` | **Aserción**: rutas inexistentes (404) |
| `frontend lib/whatsapp.test.ts` | **Aserción**: `urlWhatsAppFactura` no existe (3 fallan, las 6 viejas pasan) |
| `fiscal/dominio`, `fiscal/servicio`, `hardware/dominio`, `hardware/servicio`, `hardware/adaptadores/fiscal`, `pos/servicio`, `pos/adaptadores/http`, `shared/outbox` | **No compilan** (símbolos nuevos, listados abajo) |
| `frontend comprobantesApi.test.ts`, `ComprobantesVenta.test.ts` | Módulo inexistente |
| Playwright `consultar-ventas-factura.spec.ts` | No corrido (necesita la implementación); el fixture `POS_ARCA=falso` ya existía en `servidor.sh` |

## Pruebas por archivo
| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `migrations/entrega_comprobante_test.go` | `TestEntregaTrigger0023_{Migracion,SoloConCAE,NuncaVuelveANulo,InmutableDe0019NoLaBloquea}` | entrega solo con CAE; nunca a NULL; sobrescribe IMPRESO→DIGITAL; `entrega`+`updated_at` en FacturadaCAE/ConNCParcial/AnuladaConNC; monto sigue inmutable |
| `fiscal/dominio/qr_test.go` | `TestURLQR` (CF 99/0, DNI 96, CUIT 80, centavos, $0,05, 999999,99), `_Incompleto`, `_FechaBuenosAires` | JSON exacto con `cuit`, `nroCmp`, `codAut` numéricos e `importe` con punto (enmienda 6) |
| `fiscal/dominio/entrega_test.go` | `TestValidarEntregaManual`, `TestNombreCondicionIVA`, `TestEtiquetaDoc` | dec. 2 |
| `fiscal/servicio/entrega_test.go` | `TestMarcarImpresos_{NoPisaLoDeliberado,SobrescribeConElBoton,SinCAEOInexistenteNoFalla,Idempotente}`, `TestRegistrarEntrega` | enmienda 5 |
| `fiscal/adaptadores/http/comprobantes_test.go` | `TestAPIComprobantes_{Listar,ListarBordes,Entrega,EntregaErrores}` | sin `doc_nro`/`doc_tipo`; `url_qr` solo con CAE; 400/404/409; sin auditoría; 401 |
| `hardware/dominio/escpos_qr_test.go` | `TestCodificarQR` (8 casos) | bytes `GS ( k` exactos, centrado, largo 300, no inyecta |
| `hardware/dominio/factura_test.go` | `TestComponerFactura_{ConsumidorFinal,Receptor,SinDatosEmisor}`, `TestImpresoFactura_{Errores,SinPulsoUnCorte}`, `TestTicket_ComprobanteEnTramite` | 11.1, dec. 5/7/8, enmienda 1 (nunca "Cobro de cuenta") |
| `hardware/dominio/golden_factura_test.go` | `TestGolden_Factura/{factura-c-cf-42,-cf-48,-dni-42,-cuit-ri-48,-sin-datos-emisor-42, ticket-en-tramite, venta-ticket-y-facturas-42, venta-reimpresion-y-factura-42}`, `TestVentaTicketYFacturas_Orden` | golden (3 cortes, sin pulso) |
| `hardware/dominio/ayudas_test.go` | `volcar` entiende `GS ( k` (solo ayuda de volcado) | legibilidad del `.txt` |
| `hardware/servicio/manejadores_factura_test.go` | `TestManejadorEsperaCAE_{PendienteSigue,LlegaElCAE,VenceLaEspera,VenceConUnaAutorizada,SinComprobantes,MixtaPulsoInmediato,NoPasaLaVentana,ErrorPrevioSinEspera}`, `TestManejadorMarcaImpreso_{OKDevuelveAplicar,ReentregaSinReimprimir,FallaImpresoraSinMarca,VencidoAvisoLiteral,SoloFacturaDelBoton,ReimpresionPNoPisa}`, `TestManejadorSinFacturasComoPC1` | enmiendas 3(i-iv), 4, 5; dec. 6/7 |
| `hardware/adaptadores/fiscal/fuente_test.go` | `TestFuente_{DatosDeLaFactura,EstadoDeLaFacturacion,FacturaSinCAE}` | CP-23, RN-16 emisor, enmienda 4 |
| `shared/outbox/esta_procesado_test.go` | `TestEstaProcesado`, `_ErrorNoCuenta` | lectura por PK |
| `pos/servicio/repartidor_factura_test.go` | `TestEsperaCAE_Constante`, `TestRepartidorFacturacionEventoID`, `TestRepartidorSinPolitica_SinEspera`, `TestRepartidorModoNunca_SinTicketNiFacturas` | dec. 4/7, enm. 3(iii) |
| `pos/servicio/reimpresion_comprobante_test.go` | `TestReimprimirComprobante` (4 subcasos), `TestReimprimirVentaIncluyeFacturas` | RN-21 `TICKET_REIMPRESO` sin PIN, 404, 409 |
| `pos/adaptadores/http/reimpresion_comprobante_test.go` (+ opción `conAPIComprobantes` en `cobro_test.go`) | `TestHTTP_ImprimirComprobante` | 202/400/404/409 |
| `frontend/src/lib/comprobantesApi.test.ts` | cliente: listar, imprimir, registrarEntrega, ids inválidos, 409, sin doc | RF-55 |
| `frontend/src/lib/whatsapp.test.ts` | `urlWhatsAppFactura` (texto literal, centavos, null sin teléfono, no entero) | dec. 1, enm. 2, S9 |
| `frontend/src/components/ComprobantesVenta.test.ts` | render SSR (`svelte/server`): estados, entrega, botones, "Sin teléfono", sin CAE, ocupado | ADR 0028, enm. 2 |
| `frontend/e2e/consultar-ventas-factura.spec.ts` | transferencia → ticket + factura (QR, sin pulso, IMPRESO) → Alt+T: Imprimir factura, WhatsApp sin/con teléfono (→ DIGITAL), No la quiere (→ RECHAZADO), Imprimir sobrescribe; venta en efectivo sin botones | enm. 7 |

## Nombres y firmas que esperan (respetar tal cual)
**`fiscal/dominio`**: `URLBaseQR = "https://www.afip.gob.ar/fe/qr/?p="`; `URLQR(c Comprobante) (string, error)`; `ErrQRIncompleto`; `type Entrega string` con `EntregaImpreso|EntregaDigital|EntregaRechazado`; `ErrSinCAE` (código `sin_cae`, "Esa factura todavía no tiene CAE."), `ErrEntregaInvalida` (código `entrega_invalida`); `ValidarEntregaManual(e Entrega, c Comprobante) error` (inválida gana a sin CAE); `NombreCondicionIVA(id int) string` (0→CF; 1/4/5/6 con los nombres de respaldo; otro ""); `EtiquetaDoc(tipo int) string` (80 CUIT, 86 CUIL, 96 DNI, resto "").

**`fiscal/servicio`** (`*Servicio`): `MarcarImpresos(ctx, tx, ids []int64, sobrescribir bool) error` (cambia la firma del plan: la enmienda 5 la exige); `RegistrarEntrega(ctx, id, dominio.Entrega) error`; `ComprobantesDeVenta(ctx, ventaID)` detrás del GET. `Rutas` no cambia. Rutas JSON: bare array; `numero`, `fecha_cbte`, `cae`, `cae_vto`, `entrega`, `url_qr` son `null` si faltan; PUT devuelve el comprobante. `estadoDe` mapea `entrega_invalida`→400.

**`shared/outbox`**: `EstaProcesado(ctx, q db.Ejecutor, id int64) (bool, error)`.

**`hardware/dominio`**: `Linea.QR string`, `MaxQR = 700`; `DatosTicket.ComprobanteEnTramite bool` (leyenda centrada tras "Documento no válido como factura"); `DatosFactura{Comercio; RazonSocial, CUIT, IIBB, Domicilio, InicioActividades; PuntoVenta int; Numero int64; FechaCbte time.Time; DocTipo int; DocNro int64; CondicionIVAID int; CondicionIVA string; NumeroTicket int64; MontoCentavos; CAE, CAEVto, URLQR string}`; `ComponerFactura`, `ImpresoFactura(d, columnas)`; `ErrFacturaSinCAE`. El orden y texto exacto de las líneas está en el comentario de cabecera de `factura_test.go`. QR: ESC a (si cambia), modelo 2, módulo 5, nivel M (0x31), guardar, imprimir; sin LF.

**`hardware/servicio`**: `FacturaImprimible{ComprobanteID; Datos}`; `FacturasVenta{Resuelta, Pendientes, ConError, Facturas}` (`ConError` es nuevo: lo exige la enmienda 3-iv); `FuenteFacturas{FacturasDeVenta(ctx, ventaID, facturacionEventoID), Factura(ctx, id)}`; `RegistroEntrega{MarcarImpresos(ctx, tx, ids, sobrescribir bool)}`; `Dependencias.Facturas` y `.Entrega`; `EsperaCAE` vive en `pos/servicio`. Payload suma `facturacion_evento_id`, `espera_cae_hasta`, `comprobante_id`. El manejador completa `Comercio` en cada factura. `sobrescribir = (comprobante_id != 0)`.

**`hardware/adaptadores/fiscal`**: `Nuevo(b *db.Base, svc *fiscalservicio.Servicio) *Fuente` (implementa las dos interfaces). `Resuelta` = true si `facturacionEventoID == 0`; `ConError` = algún PendienteCAE con `intentos > 0` o el evento con `ultimo_error`.

**`pos/servicio`**: `EsperaCAE = 10 * time.Second`; `payloadTicket` con `facturacion_evento_id`/`espera_cae_hasta` (omitempty) y `comprobante_id`; `ComprobantesVenta.ComprobanteImprimible(ctx, q, ventaID, cid) error`; `(*Servicio).ConComprobantes(c) *Servicio`; `ReimprimirComprobante(ctx, ventaID, cid) (ResultadoReimpresion, error)`; `pos/dominio.ErrComprobanteSinCAE` (`sin_cae`). Ruta `POST /api/ventas/{id}/comprobantes/{cid}/imprimir` → 202 `{numero_ticket}`.

**Frontend**: `lib/comprobantesApi.ts` (`crearClienteComprobantes(api)`, tipos `ComprobanteVenta`, `Entrega`); `urlWhatsAppFactura(telefono, datos)` y `DatosFacturaWhatsApp` en `lib/whatsapp.ts`, texto: `Hola, te enviamos tu Factura C 00002-00000123 del 05/12/2026 por $4.950 de <razón social>. CAE <cae> (vence dd/mm/aaaa). Verificala acá: <urlQr>`; `ComprobantesVenta.svelte` con props `comprobantes, telefono, ocupado?, alImprimir, alWhatsApp, alRechazar` y los `data-testid` de la cabecera del test; campo `Teléfono` en `ModalConsultarVentas`.

## Hallazgos para el orquestador
1. **Enmienda 3 (worker único)**: confirmado, `cola.Correr` es un solo worker serie y el timeout de ARCA es 30 s (`wsfe/cliente.go`). `VentaFacturacionPedida` se publica antes que cajón y ticket (`ORDER BY id`): una llamada lenta a ARCA retrasa el pulso (ventana 60 s) y el ticket detrás de ella. La espera del CAE sola no lo arregla. Hay que acotar el timeout de la emisión por debajo de la espera (o sacar la facturación del worker); `TestManejadorEsperaCAE_MixtaPulsoInmediato` solo prueba que la espera del ticket no bloquea al pulso. Decisión pendiente del arquitecto.
2. No toqué ningún golden existente. `ayudas_test.go` y `cobro_test.go` (http) recibieron ayudas de prueba mínimas (`volcar` para `GS ( k`; opción `conAPIComprobantes`).
3. Los golden nuevos fallan hasta generarlos; revisar el `.txt` contra los `contiene`.
4. El Playwright no se pudo correr acá (necesita la implementación); lo escribí contra los `data-testid` de arriba.
