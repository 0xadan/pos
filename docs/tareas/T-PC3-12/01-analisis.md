# Análisis — T-PC3-12 Identificar al receptor en el cobro de cuenta (`Alt+W`)

## Tarea (del plan)
> Un cobro de cuenta igual o superior al tope de RN-09 pide DNI/CUIT/CUIL y condición IVA al abrirlo, como el cobro de una venta (ADR 0041, punto 21); el comprobante lleva ese receptor en vez de 99/0/5. Sin ticket, no valida rubros. Decisión del Dueño 2026-12-11.
> *Acepta:* un cobro de cuenta por encima del tope no se factura sin receptor; por debajo sigue igual (CP-08, CP-47).

Marcas: ninguna.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RN-09 | Receptor desde el tope (`>=`, tope 0 = nunca), al abrir el cobro con el cliente presente; el worker solo verifica; el monto se compara por comprobante; tope congelado | Aplicarlo al comprobante de `Alt+W`. Monto = lo **facturable imputado** (RN-01/RF-10 l.213), no el abono entero |
| RN-11 | Condición IVA elegida de la caché `arca_condicion_iva` o respaldo {1,4,5,6}; 5 por defecto; abrir no consulta ARCA | Mismo selector y misma validación (`ValidarReceptor`, 1/4/6 exigen CUIT, ADR 0041 #12) |
| RN-01 | `Alt+W` digital se imputa FIFO; se factura lo imputado a cargos no facturados | No cambia: solo suma receptor al comprobante resultante |
| ADR 0041 #21 | Declara este caso fuera de alcance de T-PC3-05 y lo manda a esta tarea | Total |
| ADR 0040 | `CobroCCFacturacionPedida`, FIFO, receptor 99/0/5 en T-PC3-04 | Cambia solo el receptor |

### Estado actual del código (verificado)
- `Alt+W` = un solo paso: `POST /api/clientes/{id}/pagos` -> `contabilidad/servicio/clientes.go` (cobro CC). No hay "abrir cobro" separado: en modo Manual (RF-77), la validación "al abrir" cae en este mismo POST, antes de insertar. Hoy no recibe receptor.
- `imputar` devuelve `facturable` dentro de la tx; si es > 0 y el pago es digital, publica `CobroCCFacturacionPedida {pago_id}`. El evento no lleva tope ni receptor.
- Fiscal: `planCC` -> `PoliticaDigitales.DecidirCC` fija `Receptor: pd.receptor()` (99/"0"/CondicionIVA de features). No hay chequeo de tope (a diferencia de `receptorVenta` para ventas).
- El receptor de ventas vive en `venta.receptor_*` (0021, con triggers); el cobro de cuenta no tiene venta. Hace falta un lugar donde guardarlo (ver hueco 2). Última migración: 0021.
- Frontend: `ModalCobroCC.svelte`, `lib/clientesApi.ts`; el receptor de ventas está en `ModalCobro.svelte`, `aptitudApi.ts`.

### Escenarios de la etapa en curso
- `@PC-3` HU-08 "Identificación del Consumidor Final al abrir el cobro" (maestro ~l.705): está redactado para venta; esta tarea lo extiende al cobro de cuenta. No hay escenario `@PC-3` propio de `Alt+W` con receptor (hueco 6).
- No hay escenario Gherkin `@PC-3` de cobro digital de cuenta; CP-47 (tabla de pruebas) debe seguir verde por debajo del tope.

### Casos de prueba del criterio *Acepta*
- CP-08 (borde): facturable = tope exacto -> pide receptor; tope - 1 centavo -> no pide; tope 0 -> nunca.
- CP-47: `Alt+W` QR $5.000 con $8.000 de cargos no facturados -> Factura C $5.000, CUIT de la cuenta, cargos facturados FIFO; sigue igual, con receptor 99/0/5.
- Propios (a derivar): sobre el tope sin receptor -> rechazo (400 `falta_receptor`) y no se crea movimiento, pago ni evento; con receptor -> comprobante con `doc_tipo/doc_nro/condicion_iva` del receptor; efectivo no pide nada.

### Reglas de CLAUDE.md que aplican
- Validaciones fiscales al abrir el cobro, con el cliente presente; el worker solo verifica; abrir no consulta ARCA.
- Dinero en centavos int64; tope `>=`; tope congelado (ADR 0041 #9) -> ver hueco 3.
- Idempotencia del outbox (manejador at-least-once; no duplicar comprobante, `yaTieneComprobante`).
- Una `C` por pago digital de cuenta (ADR 0040); el receptor no cambia número ni CUIT.
- Datos personales: el documento nunca va a logs, auditoría ni payload (ADR 0041 Consecuencias).
- Auditoría RN-21: `COBRO_DIGITAL_MANUAL` ya existe; no suma acción nueva con PIN (hueco 8).
- Interfaz (ADR 0028): campos visibles con mouse/táctil; sin teclas nuevas (RN-15: el campo de documento `data-texto-libre`, lector ignorado con error).
- Migraciones solo hacia adelante; API JSON reutilizable por Android; CHANGELOG y ayuda `H`.

## Fuera de alcance (y quién lo hace)
- Validar rubros en `Alt+W`: no aplica, no hay ticket (la tarea lo dice).
- Aviso/estado del comprobante omitido por falta de receptor, serie bloqueada -> T-PC3-08.
- Homologación del tipo de documento por condición IVA -> T-PC3-10.
- CUIT sugerido y tope anual -> T-PC3-09. Cobros recibidos sin venta -> T-PC3-11 (RN-23).
- Cobro de cuenta con MP/QR/Point integrados (hoy Alt+W digital es solo Manual, RF-77): sin cambio.

## Dependencias
- Usa: T-PC3-04 (imputación FIFO, `DecidirCC`), T-PC3-05 (`ValidarReceptor`, caché IVA, tope de `features.json`, `receptor_tope_centavos`, `GET /api/fiscal/condiciones-iva`, precarga desde `cliente.doc_nro`).
- Aviso del plan: T-PC2-08 sin tildar (no bloquea esta tarea).
- Deja preparado para: T-PC3-08 (comprobantes omitidos), T-PC3-10.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Con qué monto se compara el tope? | a) lo facturable imputado (RN-01 l.213, RN-09 "por comprobante"); b) el abono entero | a (es el monto del comprobante) | no |
| 2 | ¿Dónde se guarda el receptor del cobro de cuenta? | a) columnas `receptor_*` en `movimiento_cc` o `pago` (migración 0022 con triggers como 0021) y el manejador las copia; b) en el payload del evento; c) tabla nueva | a (patrón de ADR 0041 #13; no payload: dato personal, #Consecuencias) | no, pero fija el diseño |
| 3 | ¿Tope congelado también aquí? No hay "primera apertura" ni reapertura: es un solo POST | a) leer el tope vigente en el POST y llevarlo en el evento (`tope_centavos`, omitempty); el worker verifica contra él; b) sin congelar | a (mismo contrato que `VentaFacturacionPedida`; eventos viejos sin tope siguen 99/0/5) | no |
| 4 | Pago bajo el tope con receptor enviado: ¿se guarda? | a) se ignora (ADR 0041 #14); b) se usa si viene | a; con tope 0, si viene se aplica (#8) | no |
| 5 | Cobro en efectivo (sin comprobante) o facturable 0: ¿pide receptor? | a) nunca; b) siempre | a (#10) | no |
| 6 | El maestro no tiene escenario `@PC-3` de `Alt+W` con receptor ni texto de RN-09/CP-08 para cobro de cuenta | a) proponer al Dueño agregar escenario/ajuste (el agente no edita el maestro); b) cubrir con pruebas propias citando RN-09/CP-08 | b ahora, a como propuesta | no |
| 7 | UI: el modal no sabe el facturable antes de enviar; ¿cómo se pide el receptor? | a) endpoint de aptitud para cobro de cuenta (como `aptitud-cobro`), que calcula el facturable en dry-run; b) mostrar siempre los campos opcionales; c) intentar y reabrir con `falta_receptor` | a si es barato; c es el mínimo (backend manda igual) | no |
| 8 | ¿Auditar el receptor? | a) no (solo `COBRO_DIGITAL_MANUAL` existente, sin documento); b) acción nueva | a | no |
| 9 | Precarga: ¿desde `cliente.doc_nro` como en ventas (#17)? | a) sí; b) vacío | a (el cobro de cuenta siempre tiene cliente) | no |
| 10 | Cobros ya hechos con tope pendiente/evento viejo (sin receptor) | a) siguen a 99/0/5 (compat.); b) se omiten con Warn | a, igual que ventas viejas | no |

## Riesgos
- El cambio toca contabilidad (POST) y fiscal (`planCC`) a la vez: dos módulos sin importarse; el receptor debe viajar por la base, no por imports.
- Un cobro sobre el tope sin receptor, ya imputado, no se puede revertir: validar **antes** de insertar movimiento y pago (misma tx).
- Evento viejo en el outbox sin tope: debe seguir yendo a 99/0/5 (compatibilidad).
- Fiado de montos altos acumulados: el facturable puede superar el tope por varios cargos antiguos; el receptor se pide igual (RN-09, por comprobante).
