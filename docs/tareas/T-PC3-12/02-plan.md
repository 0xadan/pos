# Plan — T-PC3-12 Receptor en el cobro de cuenta (`Alt+W`)

Parte de `01-analisis.md`. RN-09, RN-11, RN-01; ADR 0040 y 0041 (#21). No se edita el maestro (propuesta aparte, hueco 6).

## Decisiones de los 10 huecos
1. **Monto** = lo facturable imputado (`imputar` devuelve `facturable`), no el abono. `>=` tope; tope 0 = nunca.
2. **Dónde**: columnas `receptor_*` en `movimiento_cc` (la fila del abono; `pago` y `movimiento_cc` son inmutables por trigger, así que se escriben en el INSERT). El worker lee por `pago.movimiento_cc_id`. Nunca en el payload.
3. **Tope**: se lee el vigente dentro de la tx del POST y viaja en el evento como `tope_centavos` (`*int64`, `omitempty`). El worker verifica contra ese valor. Sin tope = evento viejo.
4. Bajo el tope (tope>0) con receptor enviado: se ignora **sin validarlo** ni guardarlo (ADR 0041 #14). La forma se valida solo cuando se va a guardar: exige, o tope 0 con receptor enviado (#8).
5. Efectivo o facturable 0: nunca pide receptor ni lo guarda.
6. Sin escenario `@PC-3` propio: pruebas propias citando RN-09/CP-08/CP-47, y propuesta al Dueño en `docs/propuestas/` (la redacta el documentador, F6).
7. **UI (opción a, vuelta 1)**: endpoint de solo lectura `GET /api/clientes/{id}/aptitud-cobro-cc?medio=&monto=` (dry-run con `facturableDe`, devuelve `{exige_receptor, facturable_centavos, tope_centavos}`; no escribe nada). El modal lo consulta al elegir medio digital y monto, antes de cobrar. Muestra el bloque de receptor solo si `exige_receptor` (obligatorio) o tope 0 (opcional); si no corresponde, el frontend no envía receptor. Si la consulta falla (offline), el modal cobra igual y, si el backend responde `falta_receptor`, abre el bloque obligatorio y reenvía (el backend manda siempre).
8. Sin auditoría nueva: `COBRO_DIGITAL_MANUAL` sigue igual, sin documento.
9. Precarga desde `cliente.doc_nro` solo si valida como DNI, CUIT o CUIL; si no valida, el campo queda vacío y no frena (ADR 0041 #17). El tipo de documento queda visible y editable (un CUIL de 11 dígitos puede precargarse como CUIT). Condición 5 por defecto.
10. Eventos viejos (sin `tope_centavos`) y cobros sin receptor guardado: 99/"0"/5 como hoy (compat.), sin Warn.

## Diseño por archivo
**Migración `backend/migrations/0022_receptor_cobro_cc.sql`** (0021 es la última):
- `ALTER TABLE movimiento_cc ADD COLUMN receptor_doc_tipo INTEGER`, `receptor_doc_nro TEXT`, `receptor_condicion_iva INTEGER CHECK (... IS NULL OR > 0)`.
- `TRIGGER movimiento_cc_receptor_forma BEFORE INSERT ON movimiento_cc WHEN NOT (todo NULL, o todo presente con la forma de 0021: 96 de 7-8 dígitos, 80/86 de 11, solo dígitos)` -> ABORT. Y `movimiento_cc_receptor_solo_pago`: receptor no NULL solo si `tipo='PAGO'`.
- **`movimiento_cc_inmutable` (verificado en 0007:101): lista columnas una por una, no cubre las nuevas.** La 0022 hace `DROP TRIGGER movimiento_cc_inmutable` y lo recrea idéntico más `OR NEW.receptor_doc_tipo IS NOT OLD...` (las tres). La 0007 no se toca. El runner aplica cada migración en una transacción (`shared/db/migrar.go:75`, `tx.ExecContext`), así que el DROP/CREATE no deja ventana sin trigger.

**contabilidad/dominio**: `PedidoCobroCC.Receptor *ReceptorCC{DocTipo int, DocNro string, CondicionIVA int}`; error `ErrFaltaReceptor` (código `falta_receptor`, "Pedí DNI, CUIT o CUIL.", 400) reutilizando el patrón de `pos/dominio`.
**contabilidad/servicio/clientes.go** (`CobrarCuentaCorriente`): dependencias inyectadas (sin importar fiscal ni copiar la regla): `TopeReceptor func() dinero.Centavos`, `ExigeIdentificacion func(monto, tope dinero.Centavos) bool` (cableada con `fiscal/dominio.ExigeIdentificacion`) y `ValidarReceptor func(ctx, q db.Ejecutor, ReceptorCC) error` (con `fiscal/dominio.ValidarReceptor`; lee la caché `arca_condicion_iva` con la `q` que se le pasa: la tx del POST, una sola conexión de escritura). Se cablean en `cmd/server` como `ConTopeReceptor` en pos. Si alguna es nil en el camino digital -> error (como `errSinOutbox`); el evento nunca lleva tope 0 por falta de cableado. Flujo:
- Dentro de la misma tx de escritura y antes de cualquier INSERT, `facturableDe(deudas, remanentes, monto)` (función pura sobre una copia de `DeudasConSaldo` y `AbonosConRemanente`, simulando la misma secuencia que `imputar`: primero los remanentes de abonos anteriores, después el abono nuevo) calcula el facturable. **Primero se evalúa `digital && facturable>0`; si no se cumple, el receptor enviado se ignora sin validar ni guardar (incluye tope 0: efectivo o facturable 0 nunca lo guardan).** Si no, si `ExigeIdentificacion(facturable, tope)` y no hay receptor -> `ErrFaltaReceptor`; sin escribir nada. Si exige, o tope 0 con receptor enviado (ya con `digital && facturable>0`), se valida la forma (`datos_invalidos` si falla) y se guarda en el INSERT del movimiento; bajo el tope con tope>0 se ignora sin validar. Tras `imputar` se comprueba igualdad con su resultado (si difiere, error interno y rollback).
- El endpoint de aptitud usa el mismo `facturableDe` en lectura (sin tx de escritura).
- Evento: `{pago_id, tope_centavos}` (`TopeCentavos *int64 json:"tope_centavos,omitempty"`), publicado en la misma tx. Se envía siempre que el tope se leyó, **incluso 0** (apagado: puntero a 0 no se omite); ausente = evento viejo. Sin PII.
**contabilidad/adaptadores/http**: el POST acepta `receptor:{doc_tipo, doc_nro, condicion_iva}` opcional; mapea `falta_receptor` y errores de forma al formato de error con `codigo`. Nunca se loguea el cuerpo ni el documento (slog con filtro; revisar que el middleware no vuelque cuerpos).
**contabilidad/adaptadores/sqlite**: INSERT del movimiento con las columnas nuevas; lectura sin cambios.
**fiscal/dominio**: `DecidirCC(p PagoCC, facturable)` recibe `PagoCC{..., Receptor *Receptor, TopeCentavos *int64}`: si hay receptor lo usa; si `TopeCentavos != nil && ExigeIdentificacion(facturable, *tope)` y no hay receptor devuelve nil (no crea). Sin receptor ni tope = 99/"0"/CondicionIVA (hoy).
**fiscal/servicio/facturacion.go** (`planCC`): parsea `tope_centavos` (nil si falta); lee `receptor_*` del `movimiento_cc` del pago; si hace falta receptor (`TopeCentavos != nil`, tope>0, facturable >= tope) y no está: **no es error ni reintento**; no crea comprobante, `slog.Warn` solo con `pago_id`, el evento se da por procesado y una 2.ª entrega tampoco crea (RN-09, ADR 0041 #22; el aviso visible llega con T-PC3-08). `yaTieneComprobante` sigue como idempotencia (un pago, una C tipo 11). El receptor se copia al comprobante como en `planVenta`.
**Frontend**: `lib/clientesApi.ts` (`PedidoCobroCC.receptor?`, mapeo JSON snake_case, `CODIGO_FALTA_RECEPTOR`); `ModalCobroCC.svelte` + `clientesApi.ts` (`aptitudCobroCC`): consulta de aptitud al cambiar medio/monto (con descarte de respuestas viejas); bloque receptor (tipo doc, número `data-texto-libre`, condición IVA desde `GET /api/fiscal/condiciones-iva`), botón visible, reapertura obligatoria ante `falta_receptor` (respaldo offline), validación local con la lógica de `lib/cobro.ts`/`aptitudApi.ts` (reutilizar, no duplicar). Solo en medios digitales. Sin teclas nuevas; CHANGELOG y ayuda `H` (sin cambios de atajos).

## Documentación F6
- **ADR 0042** nuevo, reemplaza el punto 21 del ADR 0041 (receptor en `movimiento_cc`, `tope_centavos` en el evento con 0 = apagado y ausente = viejo, endpoint de aptitud de cobro de cuenta). No se edita el 0041.
- Actualizar en `CLAUDE.md` la regla «Receptor, rubros y tope» (cita 0042), CHANGELOG, propuesta al Dueño por el escenario `@PC-3` faltante.

## Compatibilidad y seguridad
- Eventos viejos sin `tope_centavos` -> 99/"0"/5, igual que hoy. Filas viejas de `movimiento_cc`: receptor NULL.
- El documento solo vive en `movimiento_cc` y el comprobante. No va a logs, auditoría (`detalleCobroDigitalCC` no cambia), payload del outbox ni mensajes de error.

## Plan de pruebas (nombres)
Go dominio/servicio contabilidad (SQLite temporal, adaptadores falsos):
- `TestCobroCC_TopeExacto_PideReceptor` (RN-09, CP-08), `TestCobroCC_TopeMenosUnCentavo_NoPide`, `TestCobroCC_Tope0_NuncaPide_PeroGuardaSiViene`.
- `TestCobroCC_FacturableEsElMontoQueCuenta` (abono grande, facturable bajo el tope -> no pide; abono chico con facturable sobre el tope no existe; abono parcial a cargos ya facturados).
- `TestCobroCC_SinReceptor_RechazaYNoDejaRastro` (sin movimiento, pago, imputación, auditoría ni evento; saldo intacto).
- `TestCobroCC_Tope0_Efectivo_NoGuardaReceptor`, `TestCobroCC_Tope0_FacturableCero_NoGuarda`, `TestCobroCC_SinCablear_ErrorYNoPublica` (TopeReceptor/ExigeIdentificacion/ValidarReceptor nil -> error, sin evento), `TestCobroCC_Efectivo_NuncaPideReceptor`, `TestCobroCC_BajoTope_IgnoraReceptorEnviado`.
- `TestCobroCC_Receptor_CondicionesExigenCUIT` (1, 4, 6 con DNI -> error; 5 con DNI ok; CUIT con DV malo) (RN-11, ADR 0041 #12).
- `TestCobroCC_FacturableDe_ParidadConImputar` (tabla, incluye remanentes de abonos anteriores, abono parcial y cargos ya facturados), `TestCobroCC_BajoTope_ReceptorInvalidoSeIgnoraSinValidar`, `TestCobroCC_Tope0_ReceptorInvalido_Rechaza`, `TestAptitudCobroCC_*` (exige / no exige / tope 0 / efectivo / facturable 0 con medio digital no exige; no escribe filas), `TestCmdServer_CableaReceptorCobroCC` (cableado real en `cmd/server`: las tres dependencias no son nil y el tope sale de `features.json`), `TestCobroCC_ValidarReceptor_UsaLaTxDelPOST` (caché IVA leída en la misma tx).
- `TestCobroCC_EventoLlevaTopeYNoLlevaReceptor` (payload sin `doc_nro`; con `tope_centavos`).
- `TestCobroCC_Logs_NoContienenDocumento` (captura slog + auditoría).
Migración: `TestMigracion0022_TriggerInmutableCubreReceptor` (UPDATE de receptor_* aborta), `..._ReceptorForma`, `..._SoloEnPago`.
Fiscal: `TestPlanCC_ConReceptor_ComprobanteLoLleva`, `TestPlanCC_SinTope_EventoViejo_Va99_0_5` (compat.), `TestPlanCC_TopeSinReceptor_NoCreaYAvisa` (sin error, Warn solo con pago_id, 2.ª entrega tampoco crea), `TestPlanCC_Tope0_vs_Ausente` (tope_centavos 0 = apagado -> 99/0/5; ausente = evento viejo; distintos en `DecidirCC` y en el JSON del evento), `TestPlanCC_TopeBajo_99_0_5` (CP-47), `TestManejadorCC_Idempotente_DosEntregasUnComprobante`, `TestDecidirCC_Receptor`.
HTTP: `TestPOSTPagosCC_FaltaReceptor_400Codigo`, `..._ReceptorInvalido_400`, `..._ConReceptor_201`.
Vitest: `ModalCobroCC.receptor.test.ts` (consulta aptitud al elegir medio y monto; bloque solo si exige o tope 0; no envía receptor si no corresponde; efectivo no; `falta_receptor` abre obligatorio y reenvía; bloquea con documento inválido; precarga solo si `doc_nro` valida, si no queda vacío y no frena). Playwright `cobro-cc-receptor.spec.ts` (QR sobre el tope: rechazo -> completa -> factura con receptor; bajo el tope: sin pedir, CP-47).
Todo con `POS_ARCA=falso`/homologación falsa.

## Riesgos
- Aptitud y cobro pueden discrepar si cambia la deuda entre ambos: el backend manda (`falta_receptor`). Dos módulos sin importarse: el receptor viaja por la base, la validación por funciones inyectadas.
- Divergencia entre `facturableDe` e `imputar`: test de paridad y chequeo final con rollback.
- Evento viejo en el outbox al desplegar: compat. por `omitempty`/nil.
- Receptor equivocado queda en un comprobante ya emitido: corrección = NC (T-PC3-07), fuera de alcance.

## Revisores (F4)
revisor-fiscal (DecidirCC/planCC, receptor, RN-09/11), revisor-dinero (facturable, `>=`, tope 0), revisor-datos (0022, triggers, tx, outbox), revisor-pruebas (mutación de `>=` en `ExigeIdentificacion` inyectada: debe fallar un test del camino de contabilidad, y paridad), revisor-seguridad (PII fuera de logs/auditoría/payload), revisor-caja (modal, ADR 0028, rioplatense), revisor-alcance (sin rubros, sin T-PC3-08/10, maestro intacto), revisor-pagos (cuenta corriente y outbox).
