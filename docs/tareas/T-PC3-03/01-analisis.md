# Análisis — T-PC3-03 Cola por CUIT + PV e idempotencia

## Tarea (del plan)
> Número guardado antes de enviar; `FECompConsultar` antes de reintentar (RN-10). Acepta: CP-24.

Marcas: ninguna ([Persona] / [Bloquea] no aplican). Riesgo alto (fiscal, outbox).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RN-10 | Una cola por CUIT + PV; antes de reintentar se consulta si el número ya tiene CAE | total |
| RF-10 | Emitir Factura C con CAE por pago digital | solo el mecanismo de emisión idempotente (pasos 2-4 de CU-02); la política (qué pagos se facturan) es T-PC3-04 |
| CU-02 pasos 2-4 | Encola por CUIT+PV, TA cacheado, `FECompUltimoAutorizado`, **guarda el número** antes de `FECAESolicitar`, guarda CAE/vto/request/response | total |
| CU-02 Alt. "Respuesta perdida" | `FECompConsultar` con el número guardado antes de reintentar; si existe, recupera el CAE | total |
| RN-11 | `CondicionIVAReceptorId` en todo `FECAESolicitar` | ya lo hace `SolicitudCAE`/T-PC3-02; solo se respeta (default 5) |
| RF-09 / ADR 0037-0038 | TA por CUIT, cliente WSFEv1, incierto por defecto, `R` = rechazo | ya existen; esta tarea los consume |
| 7.4 (comprobante) | `PendienteCAE -> FacturadaCAE` (CAE obtenido o recuperado) | solo esa transición. `RechazadaARCA`, reintento tras corrección, `Descartado`: T-PC3-08 |

### Escenarios de la etapa en curso
- Ningún escenario `@PC-3` (HU-08, HU-21) lo cumple por sí solo: son de política/validación/tope (T-PC3-04/05/09). CP-24 es el criterio de aceptación (Borde, sin Gherkin).

### Casos de prueba del criterio *Acepta*
- CP-24 — corte de red tras enviar: `FECompConsultar` recupera el CAE; numeración sin duplicados (sin huecos ni número repetido por CUIT+PV+tipo).
- Pruebas propias a derivar (no CP): dos comprobantes concurrentes del mismo CUIT+PV se serializan; CUIT distinto o PV distinto corren en paralelo; reinicio del proceso entre "número guardado" y respuesta; consulta que dice "no existe" -> se reusa el mismo número (no se pide uno nuevo); `FECAESolicitar` incierto no avanza el número.

### Reglas de CLAUDE.md que aplican
- Idempotencia: guardar el número antes de `FECAESolicitar`; `FECompConsultar` antes de reintentar; nunca reintentar a ciegas.
- Outbox al menos una vez: el manejador debe ser idempotente; nunca llamar a ARCA dentro de la transacción de la venta.
- Una cola por CUIT + PV. Dinero en centavos `int64`. Fechas UTC; fecha de comprobante en Buenos Aires.
- Pruebas: solo `fiscal/adaptadores/falso`/homologación/`httptest`; nunca ARCA producción. Secretos fuera de logs (XML sin Token/Sign, ya así).
- Migraciones solo hacia adelante; tabla de comprobantes es de solo agregado (nunca se borra).
- Solo lectura de tablas existentes; `POS_ARCA` cualquier otro valor corta el arranque (ya vigente).

## Fuera de alcance (y quién lo hace)
- Política RN-01, un comprobante por pago digital (RN-04), tecla `C`, CUIT de la cuenta (RN-16), crear el `COMPROBANTE_FISCAL` al leer `VentaConfirmada`, cuentas corrientes FIFO -> T-PC3-04.
- Validaciones al abrir el cobro (CUIT_RUBRO, DNI, condición IVA) -> T-PC3-05.
- Ticket/QR de factura, entrega, "Comprobante en trámite" -> T-PC3-06. NC -> T-PC3-07.
- `RechazadaARCA`, `Descartado` con PIN, reintentos con alerta 24 h, límite 5 días, avisos RF-75 -> T-PC3-08.
- Tope anual -> T-PC3-09; homologación completa con cortes simulados -> T-PC3-10; facturación de cobros recibidos -> T-PC3-11.

## Dependencias
- Usa: `ClienteWSFE` (`UltimoAutorizado`, `SolicitarCAE`, `ConsultarComprobante`), `ProveedorTA`, `RespuestaCAE`, `RechazoARCA`/`ErrResultadoIncierto` (T-PC3-02); `shared/outbox` (`Preparador`, `Politica`, reintentos); `cuit_monotributo.punto_venta` (0018).
- Falta hoy: no hay migración ni tabla `comprobante_fiscal` (última migración 0018); `ConWSFE` sin cablear en `cmd/server/main.go`; ningún worker fiscal registrado en el outbox.
- Deuda heredada de T-PC3-02 (04-revision.md): reusar un `http.Client` al cablear; `RequestXML`/`ResponseXML` no viajan en rechazo ni incierto (persistir); `RechazoARCA.Error()` trae texto de ARCA (mostrar mensaje fijo al conectar a la API).
- Deja preparado para: T-PC3-04 (crea comprobantes y llama al servicio de emisión), T-PC3-06/07/08.
- Nota: el plan avisa T-PC2-08 sin tildar; no parece relacionada (confirmar).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Hoy no existe `COMPROBANTE_FISCAL` y CU-02 lo crea T-PC3-04. ¿Quién crea la tabla (migración 0019)? | a) esta tarea, con las columnas del modelo (pto_venta, número, estado, cae, xml, intentos) y T-PC3-04 solo inserta filas; b) tabla mínima propia de cola/numeración | a: el modelo de 7.4 ya la define y evita duplicar | sí (arquitecto) |
| 2 | ¿Cómo se prueba la tarea sin T-PC3-04? No hay quien dispare la emisión. | a) servicio `Emitir(comprobanteID)` + manejador de outbox con tipo propio, probado con comprobantes insertados por la prueba; b) cablear a `VentaConfirmada` | a; conectar `VentaConfirmada` es de T-PC3-04 | no |
| 3 | Cola por CUIT+PV: ¿en memoria (mutex por clave) o durable en DB? ¿Dentro del mismo tipo de comprobante o todos (11 y 13 comparten PV pero numeran por tipo)? | a) mutex por CUIT+PV + `UNIQUE(cuit, pv, tipo, numero)` en DB; b) solo cola del outbox con concurrencia 1 | a, con el UNIQUE como red de seguridad; la secuencia es por tipo (ARCA numera por tipo), la cola por CUIT+PV | sí (arquitecto) |
| 4 | Número ya guardado y consulta devuelve "no existe": ¿se reusa el mismo número? | a) sí, reenviar el mismo número; b) pedir un nuevo `UltimoAutorizado` | a; si `UltimoAutorizado` ya lo superó con otro comprobante, es incidente (no auto-resolver) | sí (fiscal) |
| 5 | Número guardado y la consulta devuelve un CAE de otro contenido (monto/doc/fecha distintos). | a) tratar como conflicto y no adoptar, dejar para revisión; b) adoptar el CAE | a; comparar con `ComprobanteARCA` (monto, DocTipo/DocNro, fecha) | sí (fiscal) |
| 6 | Resultado incierto reiterado (ARCA caído): ¿cuántos reintentos y espera antes de T-PC3-08? | a) política del outbox existente (`Espera`) sin fin, comprobante sigue `PendienteCAE`; b) tope propio | a; alertas/límites 24 h/5 días son T-PC3-08 | no |
| 7 | Rechazo `R` en esta tarea: sin estado `RechazadaARCA` (T-PC3-08). | a) guardar error y dejar el comprobante sin avanzar, marcado como fallo no reintentable en el outbox; b) adelantar el estado | a, sin reintento automático; el estado formal llega en T-PC3-08. Si se prefiere b, requiere decisión del Dueño | sí (alcance) |
| 8 | Cablear `ConWSFE` y el worker en `main.go` sin romper el arranque cuando no hay CUIT con PV/cert. | a) cablear y que el worker solo actúe con comprobantes pendientes; b) diferir | a (lo prometió T-PC3-02) | no |
| 9 | `fecha_cbte` del número ya guardado: ¿se congela al guardar o se recalcula al reintentar? (ARCA admite ±5 días en servicios; para productos ±5 días con regla propia). | a) congelar al guardar; b) recalcular | a, es parte de lo que se consulta/compara | no |

## Riesgos
- Duplicar numeración si el guardado del número y la llamada a ARCA no se separan en transacciones distintas, o si dos procesos/workers comparten CUIT+PV.
- Adelantar T-PC3-04/08 (estados, política) por comodidad.
- Persistir XML con secretos (ya vienen sin Token/Sign; mantenerlo) y mostrar texto de ARCA al usuario.
