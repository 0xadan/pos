# T-PC3-12 — Pruebas (F3, escritas primero; sin commit)

Citan RN-09, RN-11, CP-08, CP-47. Adaptadores falsos, `POS_ARCA=falso`, SQLite temporal. Sin producción tocada.

## Archivos
| Archivo | Cubre |
| :--- | :--- |
| `backend/migrations/receptor_cobro_cc_test.go` | 0022: forma, solo en PAGO, trigger inmutable cubre las 3 columnas |
| `backend/internal/contabilidad/servicio/cobro_cc_receptor_test.go` | tope exacto/-1/0, facturable, sin rastro, sin cablear, condiciones, paridad, aptitud, tx, payload, logs |
| `backend/internal/contabilidad/adaptadores/http/cobro_cc_receptor_test.go` | 400 `falta_receptor`, 400 inválido, 201, aptitud GET |
| `backend/internal/fiscal/dominio/politica_cobro_cc_receptor_test.go` | `DecidirCC` (receptor, tope nil/0/>0, Warn) |
| `backend/internal/fiscal/servicio/facturacion_cobro_cc_receptor_test.go` | `planCC`: receptor al comprobante, evento viejo, omitido sin error, 2.ª entrega, idempotencia |
| `backend/cmd/server/receptor_cobro_cc_arranque_test.go` | `main.go` cablea `ConReceptorCC` (tope de features, ExigeIdentificacion, validar no nil) |
| `frontend/src/components/ModalCobroCC.receptor.test.ts` | API + lógica pura del modal (Vitest) |
| `frontend/e2e/cobro-cc-receptor.spec.ts` | Playwright: sobre el tope, bajo el tope (CP-47), precarga, respaldo `falta_receptor` |

## Editados (helpers y prueba superada)
- `contabilidad/servicio/cobro_cc_digital_test.go` y `.../http/cobro_cc_digital_test.go`: los helpers cablean `ConReceptorCC` con tope $10.000.000 (sin eso el cobro digital falla por diseño).
- `fiscal/servicio/facturacion_receptor_test.go`: `TestFacturacion_CobroCCSinCambios` mandaba `tope_centavos:1` y esperaba 99/0/5 (dec. 17 de T-PC3-05); T-PC3-12 la reemplaza: ahora usa evento viejo (sin tope). Avisar al revisor.

## Símbolos esperados
Backend contabilidad:
- `dominio.ReceptorCC{DocTipo int; DocNro string; CondicionIVA int}`; `PedidoCobroCC.Receptor *ReceptorCC`; `dominio.ErrFaltaReceptor = &Error{"falta_receptor","Pedí DNI, CUIT o CUIL."}` (400).
- `(*Servicio).ConReceptorCC(tope func() dinero.Centavos, exige func(monto, tope dinero.Centavos) bool, validar func(ctx, q db.Ejecutor, ReceptorCC) error) *Servicio` (alguna nil + cobro digital = error sin escribir; error de `validar` sale como `datos_invalidos`, sin repetir el documento).
- `(*Servicio).AptitudCobroCC(ctx, clienteID int64, medio string, monto dinero.Centavos) (dominio.AptitudCobroCC, error)`; `AptitudCobroCC{ExigeReceptor bool; FacturableCentavos, TopeCentavos dinero.Centavos}`; medio "" = EFECTIVO (facturable 0, no exige); falla igual si no está cableado.
- HTTP: POST `/api/clientes/{id}/pagos` acepta `receptor{doc_tipo,doc_nro,condicion_iva}`; `GET /api/clientes/{id}/aptitud-cobro-cc?medio=&monto=` -> `{exige_receptor,facturable_centavos,tope_centavos}` (400 datos_invalidos con monto/medio malo).
- Migración `0022_receptor_cobro_cc.sql` (receptor_* en `movimiento_cc`, triggers de forma, solo-PAGO e inmutable recreado). Evento `{pago_id, tope_centavos}` (siempre, incluso 0).
- `cmd/server/main.go`: una llamada `svcContabilidad.ConReceptorCC(<tope features.ArcaTopeConsumidorFinalCentavos>, fiscaldominio.ExigeIdentificacion, <validar no nil>)`.
Backend fiscal: `dominio.PagoCC{PagoID, CuitCuenta, Receptor *Receptor, TopeCentavos *int64}`; `DecidirCC` según tabla de la prueba; `planCC` lee `tope_centavos` y `movimiento_cc.receptor_*`; Warn con `pago_id`.
Frontend: `lib/clientesApi.ts` (`PedidoCobroCC.receptor?: ReceptorCobro` -> `receptor{doc_tipo,doc_nro,condicion_iva}` solo en medios digitales; `aptitudCobroCC(id, medio, montoCentavos)` y tipo `AptitudCobroCC{exigeReceptor,facturableCentavos,topeCentavos}`); `lib/receptorCobroCC.ts` nuevo y puro: `estadoReceptorCC`, `receptorAEnviarCC`, `precargarReceptorCC`, `crearConsultorAptitudCC` (firmas en el encabezado del test). `ModalCobroCC.svelte`: bloque `data-testid="bloque-receptor"` con etiquetas «Tipo de documento», «Número de documento», «Condición frente al IVA»; botón «Cobrar deuda».

## Estado: rojo
Fallan por símbolo inexistente (no compilan): contabilidad/servicio, contabilidad/adaptadores/http, fiscal/dominio, Vitest (`receptorCobroCC`). Fallan por aserción: migración 0022 (3 pruebas, falta la columna), `TestCmdServer_CableaReceptorCobroCC` (0 llamadas), fiscal/servicio (`TestPlanCC_ConReceptor_ComprobanteLoLleva`, `_ConReceptorCUIT`, `_TopeSinReceptor_NoCreaYAvisa`, `_Tope0_vs_Ausente`, `TestManejadorCC_Idempotente_DosEntregasUnComprobante`; las otras de fiscal pasan porque son compat.). Playwright no corrido (necesita implementación).
