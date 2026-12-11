# Análisis — T-PC3-02 Cliente WSFEv1 en homologación

## Tarea (del plan)
> `FECompUltimoAutorizado`, `FECAESolicitar` con `CondicionIVAReceptorId`, `FECompConsultar` y `FEParamGetCondicionIvaReceptor` (RN-11). *Acepta:* CP-23.

Marcas: ninguna (T-PC2-08 cerrada salvo [Persona]; no bloquea). Es un cliente (puerto + adaptador real + falso), sin flujo de venta.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RN-11 | Todo `FECAESolicitar` informa `CondicionIVAReceptorId`; 5 = Consumidor Final por defecto; valores vigentes de `FEParamGetCondicionIvaReceptor` (1 RI, 4 Exento, 6 Monotributo). ARCA rechaza sin el dato desde 01/12/2026 | total (el cliente lo exige y lo envía) |
| CP-23 | Todo CAE incluye `CondicionIVAReceptorId`; sin él, la prueba falla | total (criterio *Acepta*) |
| CU-02 pasos 3-4 | `FECompUltimoAutorizado`, armar comprobante (tipo 11, concepto 1, `DocTipo` 99 o el informado), `FECAESolicitar`, devolver CAE/vencimiento/request/response | solo la llamada al WS; armar/guardar el número y la cola no |
| RF-09 | Cliente usa el TA de WSAA cacheado por CUIT | solo consumo del TA (T-PC3-01 ya lo dejó) |
| RN-10 / RNF-13 | `FECompConsultar` antes de reintentar | solo exponer la operación `FECompConsultar`; la política de reintento es T-PC3-03 |
| RN-19 | ARCA no acepta comprobantes con más de 5 días de su fecha | solo mapear el rechazo; alerta a las 24 h no |

### Escenarios de la etapa en curso
- `@PC-3` HU-08 "Cobro QR en la cuenta del CUIT B": solo el tramo "CondicionIVAReceptorId = 5" en el pedido al WS (prueba del cliente). La emisión por venta es T-PC3-04.
- Los demás `@PC-3` (pago mixto, rubro no habilitado, identificación del consumidor final, HU-21) no son de esta tarea.

### Casos de prueba del criterio *Acepta*
- CP-23 — con adaptador falso/`httptest`: el XML de `FECAESolicitar` lleva `CondicionIVAReceptorId` (5 por defecto); un pedido sin el dato falla antes de salir. Contra homologación real: [Persona]/T-PC3-10.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`; ARCA pide importes con decimales: convertir en el borde del adaptador, sin `float`.
- Idempotencia: el cliente no reintenta solo `FECAESolicitar`; errores de red/timeout se devuelven tipados (resultado incierto) para que T-PC3-03 consulte.
- `CondicionIVAReceptorId` en todo `FECAESolicitar` (5 por defecto).
- Pruebas: nunca ARCA producción; homologación o falso (`POS_ARCA`). Sin credenciales reales en el repo.
- Secretos: TA y token/sign nunca en logs (usar `registro.Secreto`); `net/http` sin SDK.
- Hexagonal: puerto en `fiscal/dominio`, adaptador real y falso; nunca llamar a ARCA en la transacción de la venta.
- Red: agregar a CLAUDE.md la URL de WSFEv1 (homologación/producción) y los momentos de consulta; ADR nuevo (0038) con aprobación.
- Fechas: informar a ARCA en America/Argentina/Buenos_Aires.

## Fuera de alcance (y quién lo hace)
- Cola por CUIT+PV, guardar número antes de enviar, reintentos con `FECompConsultar` -> T-PC3-03 (CP-24).
- Política por pago, un comprobante por pago digital, tecla `C`, CUIT de la cuenta -> T-PC3-04.
- Validaciones al abrir el cobro, DNI/condición IVA en el modal (UI) -> T-PC3-05.
- Impresión, QR de ARCA, entrega digital -> T-PC3-06. Nota de Crédito (tipo 13, `CbtesAsoc`) -> T-PC3-07.
- Tope/recategorización -> T-PC3-09. 100 comprobantes reales con cortes de red -> T-PC3-10.
- Tablas de comprobantes/migraciones de `COMPROBANTE_FISCAL` -> T-PC3-03/04 (esta tarea no persiste).

## Dependencias
- Usa de T-PC3-01: `ObtenerTA`, `Credencial`, `POS_ARCA` (`cmd/server/arca.go`), CUIT/punto de venta en `cuit_monotributo`.
- Deja preparado: puerto `WSFE` con adaptador falso configurable (CAE, rechazo, timeout) para T-PC3-03/04.
- Menores diferidos de T-PC3-01 (ESTADO.md) que le tocan: (1) TA de respaldo sin comparar huella; (2) error SQL de `LeerTA` tomado como TA ilegible; (3) `ErrCertificadoVencido` como 409 propio; y `InvalidarTA(cuit)` en el puerto (TA rechazado por WSFE o hora desfasada).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Se expone el cliente por HTTP/UI? (la tarea no lo pide; CLAUDE.md dice que toda función PC va por API) | a) solo servicio interno b) endpoint Dueño "Probar WSFE" (`FEParamGetCondicionIvaReceptor`/`FECompUltimoAutorizado`, sin PIN, solo lectura) | a) interno; el endpoint de prueba lo evalúa T-PC3-10 | no |
| 2 | ¿Los valores de `FEParamGetCondicionIvaReceptor` se guardan? | a) solo se consultan, sin tabla b) cache en memoria con TTL c) tabla | a) sin persistir; T-PC3-05 decide el cache para el modal | no |
| 3 | Lista de fallback de condiciones si ARCA no responde (offline) | a) 5 fijo b) lista local mínima {1,4,5,6} marcada "sin verificar" | a) solo 5 hasta tener la lista | no |
| 4 | Fecha del comprobante (`CbteFch`) y concepto 1 | a) hoy en Buenos Aires b) la de la venta | a) hoy BA; el límite de 5 días queda como rechazo mapeado | no |
| 5 | Observaciones/errores de ARCA (`Errors`, `Obs`) y resultado `R` | a) mapear a errores tipados con el mensaje de ARCA b) texto crudo | a) tipados (`rechazo_datos`, `incierto`, `no_disponible`) con mensaje de ARCA | no |
| 6 | Cuándo invalidar el TA (código 600/`token expirado`) | a) reintentar una vez tras `InvalidarTA` en operaciones de solo lectura b) nunca reintentar | a) una vez, solo lectura; `FECAESolicitar` nunca | no |
| 7 | Tipo de comprobante: solo 11 (Factura C) ahora; 13 (NC C) | a) parametrizado desde ya b) solo 11 | a) el tipo es parámetro; NC y `CbtesAsoc` en T-PC3-07 | no |
| 8 | Los 3 menores diferidos de T-PC3-01: ¿se corrigen acá? | a) los 3 b) solo el 409 y `InvalidarTA` c) ninguno | b), el resto se anota otra vez (no son de WSFE) | no |
| 9 | ADR 0038 + actualizar CLAUDE.md (URLs WSFE, Red) | a) sí, con aprobación del Dueño | a) | no |

## Riesgos
- Esquema SOAP/XML y nombres de campos de WSFEv1 sin verificar contra el WSDL oficial: cubrir con investigador-apis; la homologación real recién en T-PC3-10.
- Riesgo `signingTime` de WSAA (ADR 0037) se confirma recién con WSFE real; sin red no se puede validar en esta tarea.
- Un timeout tras enviar `FECAESolicitar` es resultado incierto: nunca tratarlo como rechazo.
- Cuando el TA de WSAA venció pero la caja no tiene internet, el cliente debe fallar rápido sin tocar la caja.
