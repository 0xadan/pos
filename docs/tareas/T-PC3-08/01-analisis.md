# Análisis — T-PC3-08 Estados del comprobante y contingencia

## Tarea (del plan)
> `PendienteCAE`, `RechazadaARCA`, `Descartado` con PIN, reintentos, alerta a las 24 h, límite de 5 días (RN-19, 7.4). Acepta: CP-10.

Marcas: ninguna. Más lo que dejaron pendiente T-PC3-03/05/07/12 (AUTONOMO.md, «Decisiones del Dueño real» y «Para revisar»).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RN-19 | `PendienteCAE` alerta a las 24 h; ARCA no acepta comprobantes transmitidos con más de 5 días corridos de su fecha; CAEA se evalúa con el contador | Alerta 24 h + manejo del límite de 5 días. CAEA: no |
| 7.4 | `PendienteCAE→RechazadaARCA`; `RechazadaARCA→PendienteCAE` (corregir y reenviar); `RechazadaARCA→Descartado` (Dueño, PIN, auditado) | Las dos transiciones que faltan (la 1.ª ya existe, T-PC3-03) |
| CU-02 excepciones | ARCA caído → `PendienteCAE` con reintentos y alerta 24 h; rechazo por datos → `RechazadaARCA` con el mensaje de ARCA «para corregir y reenviar» | total |
| RN-10 / ADR 0039 pto. 6 y 10 | Serie bloqueada (`CONFLICTO_CAE`, `PV_CAMBIADO`, incierto eterno): «una persona la resuelve»; un evento cerrado no se re-emite solo, T-PC3-08 debe re-encolar | Acción manual del Dueño (decisión 2026-12-11) |
| RN-21 | Acciones sensibles con PIN y `LOG_AUDITORIA`. **No lista** descartar ni destrabar (ver hueco 1) | auditoría + PIN |
| RN-13 / 11.1 | Ticket con «Comprobante en trámite»; al obtener CAE se reimprime (`Alt+T`) | ya hecho (T-PC3-06); solo respetar |
| 7.4 (nota) | Venta con `PendienteCAE` no se devuelve hasta CAE o descarte | el «descarte» es de esta tarea |
| RF-75 | Aviso de `PendienteCAE`, certificado por vencer, etc. Etapa **PC-4** (T-PC4-04) | solo la fuente de datos mínima (hueco 3) |
| RF-89 / 7.4 | Un `Descartado` no cuenta como facturado; su pago aparece «descartado por el Dueño» | PC-5: dejar el estado consultable |

### Pendientes heredados (a traer)
1. **Destrabar serie** (T-PC3-03, Dueño 12-11): hoy nada libera una serie con comprobante `PendienteCAE` con número en vuelo (índice único, ADR 0039). Acción del Dueño con PIN y auditoría.
2. **Aviso en pantalla «comprobante omitido por falta de receptor»** (T-PC3-05/12): hoy solo `slog.Warn` (`facturacion.go`). Debe llegar a pantalla antes de producción.
3. **NC rechazada bloquea devoluciones** (T-PC3-07, decisión 5, más allá del maestro): `evaluarNC` devuelve `ErrComprobanteRechazado` si hay factura o NC `RechazadaARCA`; hoy no hay salida → se resuelve reenviando o descartando.
4. **Eventos de facturación en espera** (T-PC3-03/07): sin PV (`EsperaPuntoVentaFaltante`, reintento 10 min sin tope), sin certificado, o en `ERROR` (devolución sale sin NC con aviso). Hay que mostrarlos.

### Qué ya existe (no duplicar)
- Estados y grafo: `fiscal/dominio/comprobante.go` (`PuedePasarA`), CHECK y triggers en `0019_comprobante_fiscal.sql` (ya permiten `RechazadaARCA→PendienteCAE/Descartado`; `RechazadaARCA` exige `numero NULL`).
- `PendienteCAE→RechazadaARCA`: `Repositorio.MarcarRechazada` + `Emisor.Emitir` (libera número y fecha). Incierto: `RegistrarIncierto` (+`intentos`); reintento del outbox `SinTope` (`manejador.go`).
- Rechazo e incidentes **cierran el evento** con código (`rechazo_arca`, `CONFLICTO_CAE`, `PV_CAMBIADO`): nadie lo vuelve a encolar.
- `Descartado` ya figura en UNIQUE de pago/C y en `yaTieneComprobante`. `RechazadaARCA`/`PendienteCAE` ya los usan `nota_credito.go` y la UI (`ComprobantesVenta`, `comprobantesApi.ts`).
- `outbox.Reintentar` (ERROR→PENDIENTE). `alerta.go` solo alerta de certificado. API: `GET /api/fiscal/comprobantes`, `PUT .../entrega`.
- **No existe:** reenviar, descartar, destrabar, alerta 24 h, control de 5 días, listado de series bloqueadas, ni aviso en pantalla de omitido.

### Escenarios de la etapa en curso
- No hay Gherkin `@PC-3` con estas transiciones. El único cercano (pre-cierre, `RechazadaARCA`) es `@PC-5`. Se verifica con CP-10 y los de CU-02.

### Casos de prueba del criterio *Acepta*
- CP-10 — WSFEv1 sin respuesta: comprobante `PendienteCAE`, caja libre (venta confirmada, ticket «en trámite»), alerta a las 24 h (reloj falso).

### Reglas de CLAUDE.md que aplican
- Idempotencia ARCA (número guardado antes, `FECompConsultar` antes de reintentar); un número en vuelo por serie (ADR 0039); rechazo libera número solo sin envío previo.
- Tablas de registro de solo agregado: `Descartado` es estado, no borrado; auditoría RN-21 con PIN del Dueño.
- Offline primero; mensajes cortos en español rioplatense; operable con mouse/táctil (ADR 0028); sin secretos ni texto de ARCA en logs; nunca ARCA real en pruebas.

## Fuera de alcance (y quién lo hace)
- Avisos de salud generales y Cierre Z (RF-75) → T-PC4-04. CAEA → contador/futuro. Conciliación con «descartado» (RF-89) → T-PC5-08. Tope anual → T-PC3-09. Cobros recibidos → T-PC3-11. Factura de `Alt+W` (CP-47) → propuesta del Dueño.

## Dependencias
- Usa T-PC3-03 (emisor, series), T-PC3-04/05/12 (eventos, receptor), T-PC3-06 (entrega, «en trámite»), T-PC3-07 (NC, bloqueos). T-PC2-08 sin tildar: no se necesita.
- Deja para: T-PC3-09 (restar NC), T-PC3-10 (pruebas de corte de red), T-PC4-04 (avisos), T-PC5-08.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | RN-21 no lista descartar, reenviar ni destrabar. ¿Con PIN y auditadas? (el maestro no se edita: va propuesta) | a) PIN solo en descartar y destrabar; reenviar sin PIN, auditado. b) PIN en las tres. c) sin PIN | b (conservadora, es dinero fiscal); proponer 0033 | sí (aprobación de la propuesta; se implementa igual) |
| 2 | ¿Qué hace «destrabar» según el caso? Incierto/`CONFLICTO_CAE`: ¿marcar a mano «ARCA lo tiene (cargar CAE)», «ARCA no lo tiene (liberar número y reenviar)», o descartar? | a) solo descartar el comprobante con número en vuelo (nuevo estado/transición; 7.4 no permite `PendienteCAE→Descartado`). b) volver a consultar y decidir con el Dueño mostrando lo que dice ARCA. c) ambas | b, y para liberar usar una transición nueva autorizada: pide **actualizar 7.4** (propuesta). Sin tocar 7.4: solo re-consultar y re-encolar | sí |
| 3 | «Alerta a las 24 h»: ¿dónde se ve antes de PC-4? | a) pantalla propia «Facturación pendiente» con lista (24 h, rechazados, series bloqueadas, eventos en espera/ERROR, omitidos) + indicador en la caja. b) solo endpoint + indicador. c) solo log | a (usa ADR 0028); RF-75 la reutiliza | no |
| 4 | Límite de 5 días: ¿qué pasa al cumplirse con número y fecha guardados (ARCA rechazaría)? | a) dejar de reenviar y pasar a «Vencido, requiere decisión del Dueño» sin estado nuevo (se queda `PendienteCAE`, marcado y bloqueando la serie). b) pasar a `RechazadaARCA` (hoy exige liberar número: riesgo de hueco). c) permitir reenviar con fecha de hoy si `FECompConsultar` dice que no existe | a, con consulta previa; luego el Dueño descarta o reenvía | sí |
| 5 | «Reintentos» de un `RechazadaARCA`: ¿corregir qué? (receptor, condición IVA, PV, monto) y ¿se crea un comprobante nuevo o vuelve a `PendienteCAE` el mismo? | a) mismo comprobante, editando solo receptor/condición (triggers de 0019 hoy bloquean cambiar documento y monto con número o CAE; sin número se podría). b) solo reenviar sin corregir. | a, solo receptor y condición IVA; monto nunca | sí |
| 6 | Texto de ARCA del rechazo: el maestro dice mostrarlo para corregir; ADR 0039 lo deja fuera de logs y `ultimo_error` (queda en `response_xml`). | a) mostrarlo solo en pantalla del Dueño, extraído de `response_xml`. b) código fijo y causa genérica | a (nunca en logs) | no |
| 7 | NC `RechazadaARCA`: ¿reenviar/descartar libera la devolución? Descartar una NC deja la factura entera y el dinero ya devuelto | a) reenviar solo; descartar NC no permitido (hay devolución hecha). b) permitir con PIN y aviso | a (conservadora) | sí |
| 8 | Descartar una factura de pago digital: ¿queda el pago sin factura (válido), se permite refacturar (UNIQUE ignora `Descartado`) o se bloquea? | a) permitir; el pago se ve en RF-89. b) bloquear | a (así lo prevé 7.2) | no |
| 9 | «Omitido por falta de receptor»: ¿bloquea algo o es solo aviso con acción (cargar receptor y facturar a mano)? | a) aviso persistente, con acción de facturar después (reusa política). b) solo aviso | b (sin ampliar), a si el Dueño lo pide | no |
| 10 | Motivo obligatorio al descartar/destrabar (como las devoluciones) | a) sí, texto libre. b) no | a | no |

## Riesgos
- Hay series ya paradas sin forma de salir; hasta resolver 2 y 4, el POS no debe usarse con ARCA real.
- Reenviar un rechazado con envío previo sin consulta duplica números: toda salida pasa por `Emitir` (consulta antes).
- Tocar 0019 (inmutable): todo cambio de esquema va en migración nueva, solo hacia adelante.
- El reintento «cada 10 min sin tope» de eventos sin PV/certificado es silencioso: sin 3 no hay aviso.
