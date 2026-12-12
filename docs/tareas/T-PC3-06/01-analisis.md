# Análisis — T-PC3-06 Factura impresa y entrega digital

## Tarea (del plan)
> Contenido de 11.1 (Factura C), QR de ARCA (nativo `GS ( k` o imagen `GS v 0`), entrega `impreso`/`digital`/`rechazado`, leyenda "Comprobante en trámite" (RF-55, RN-13). *Acepta:* golden test de una Factura C y envío `wa.me` con el enlace del comprobante.

Marcas: ninguna. Aviso del plan: T-PC2-08 sin tildar (solo [Persona] opcional; no bloquea).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-55 | Registrar entrega (`impreso`/`digital`/`rechazado`); ofrecer entrega digital (QR en visor o `wa.me`) | total; "QR en visor" solo hasta donde exista el visor (RF-52 es PC-5) |
| RN-13 | Impresión opcional; ventana 120 s; en facturadas se registra la entrega; `PendienteCAE` al irse el cliente -> ticket con "Comprobante en trámite" y, con CAE, ofrecer `Alt+T` o `wa.me` | total (la ventana 120 s y los avisos ya existen, ADR 0018) |
| 11.1 Factura C | Emisor: razón social, CUIT, domicilio, IIBB, inicio de actividades, cond. IVA; tipo y `PV-número`; receptor y cond. IVA; "A CONSUMIDOR FINAL"; CAE, vto CAE, QR ARCA; una factura por pago digital, impresas seguidas | total |
| 11.1 Ticket | Leyenda "Comprobante en trámite" si algún comprobante quedó `PendienteCAE` | solo la leyenda (el ticket PC-1 ya existe) |
| RN-04 | Una factura por pago digital; varias se imprimen seguidas | impresión |
| RN-16 | Emisor = CUIT de la cuenta que cobró | datos del emisor por comprobante |
| 7.x/CU fiscal (l.1025) | Paso 5: imprime o entrega digitalmente con QR de ARCA (RN-13) | total |
| RN-21 | `TICKET_REIMPRESO` auditado sin PIN | reimpresión de factura sigue esa regla |

### Escenarios de la etapa en curso
- Ningún Gherkin `@PC-3` cita RF-55 ni la impresión de la factura (los `@PC-3` son HU-08 y HU-21). Los de HU-08 los cubrió T-PC3-04/05. Se verifica solo con CP y el *Acepta*.

### Casos de prueba del criterio *Acepta*
- Golden de Factura C en `testdata/escpos/` (TM-T20II, 42/48 columnas, QR nativo) y un test del enlace `wa.me` (texto + enlace). No hay un CP dedicado: se anotan RF-55/RN-13 en las pruebas.
- Relacionados: CP-47 (factura de cobro de cuenta, también se imprime), CP-23 (`CondicionIVAReceptorId` en el CAE).

### Reglas de CLAUDE.md que aplican
- Outbox al menos una vez: la impresión de la factura va por un evento y es idempotente (dedup como `ticket`); nunca dentro de la transacción de la venta.
- Hardware: ESC/POS crudo PC858 (lo que no existe sale `?`), `FakeImpresora` y golden, ventana de 120 s, sin CUPS, QR con `GS ( k`.
- Dinero en centavos; fechas UTC guardadas y mostradas en America/Argentina/Buenos_Aires.
- Offline: la entrega por impresión funciona sin internet; `wa.me` solo arma un enlace (S9, nunca se envía solo).
- Auditoría: el cajón no se abre con una factura de pago digital. La reimpresión audita sin PIN.
- Interfaz: acción operable con botones, no solo con atajos; `H` muestra las teclas de etapas posteriores deshabilitadas.
- Mensajes en español rioplatense, cortos. CHANGELOG y ayuda `H` si hay teclas nuevas. Pruebas sin ARCA producción ni impresora real.

## Estado actual del código (hallazgos)
- Ya existe: `comprobante_fiscal.entrega` (CHECK `IMPRESO|DIGITAL|RECHAZADO`, migración 0019), emisión con CAE (ADR 0038-0040), datos del emisor `CuitFiscal` (domicilio, IIBB, inicio, razón social), receptor guardado en el comprobante (ADR 0041), `frontend/src/lib/whatsapp.ts` (`wa.me`, teléfono AR) y `ModalConsultarVentas` (`Alt+T`).
- No existe: ningún código escribe `entrega`; no hay QR `GS ( k` ni `GS v 0` en `hardware/dominio/escpos.go`; no hay plantilla de Factura C ni evento de impresión de comprobante; el ticket no lleva la leyenda "Comprobante en trámite"; `comercio.json` solo tiene nombre, dirección y teléfono; no hay visor `/visor-cliente`.

## Fuera de alcance (y quién lo hace)
- Nota de Crédito (impresión y emisión) -> T-PC3-07.
- Visor del cliente con QR del comprobante (RF-52) -> PC-5.
- Aviso de CAE obtenido a posteriori con notificación en caja y reintentos de la cola -> ya en T-PC3-03; aquí solo se ofrece reimprimir o `wa.me`.
- Pantalla Fiscal, tope y recategorización (HU-21) -> T-PC3-08 y siguientes.
- Envío automático por WhatsApp: prohibido (S9).

## Dependencias
- Usa: T-PC3-02 (WSFE), 03 (cola), 04 (política), 05/12 (receptor), T-PC1-17 (impresión ESC/POS y ADR 0018), RF-44 `whatsapp.ts`.
- Deja preparado para: T-PC3-07 (NC reusa la plantilla y el QR) y PC-5 (visor).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | "Enlace del comprobante" del `wa.me`: el doc no define a qué apunta (no hay servidor público: el backend escucha solo en 127.0.0.1) | a) enlace al QR de ARCA (`afip.gob.ar/fe/qr/?p=...`, verificable, sin servidor propio) b) texto con CAE y datos, sin enlace c) PDF | a) + datos en el texto | sí |
| 2 | Cuándo se registra `digital` vs `impreso`: ¿al apretar el botón `wa.me`, al imprimir o ambos? ¿Qué es `rechazado` (cliente lo rechaza o ARCA rechazó)? | a) `impreso` al terminar la impresión OK, `digital` al abrir `wa.me`, `rechazado` cuando el cliente no lo quiere b) `rechazado` = RechazadaARCA | a) (el estado ARCA ya vive aparte) | sí |
| 3 | Reimpresión de una factura: ¿se sobreescribe `entrega` o se guarda el historial? (tabla de registro, de solo agregado) | a) sobrescribir último b) tabla `comprobante_entrega` de solo agregado | b) + columna como último valor | no |
| 4 | Modo de impresión (Siempre/Nunca/Preguntar, RF-47): ¿rige también para facturas? | a) sí b) las facturas se imprimen siempre salvo que se elija digital | a) | no |
| 5 | Datos del emisor faltantes (IIBB, inicio, domicilio vacíos): ¿se omite la línea (como `comercio.json`) o se bloquea? Condición IVA del emisor: la columna se ve como "Monotributo" fija | a) omitir línea b) bloquear la impresión | a); condición fija "Responsable Monotributo" | no |
| 6 | Falla de impresión de la factura: ¿misma ventana de 120 s y aviso que el ticket? Texto del aviso | a) igual al ticket, con "Factura Nº PV-número" | a) | no |
| 7 | Orden y corte: facturas seguidas con un corte cada una, y ¿el ticket no fiscal sale antes o después? | a) ticket y luego facturas b) solo facturas | a) | no |
| 8 | Receptor DNI: ¿se imprime el documento completo o enmascarado en el ticket? | a) completo (es lo que informa ARCA) b) parcial | a) | no |
| 9 | Leyenda "Comprobante en trámite": al tener CAE, "ofrecer" ¿notificación en caja o solo en `Alt+T`? | a) solo marca/botón en `Alt+T` b) además aviso en caja | a) (RN-13 nombra `Alt+T`) | no |

## Riesgos
- QR nativo `GS ( k`: modelo/tamaño y límite de datos del enlace de ARCA (JSON en base64, ~200 bytes): hay que fijar nivel de corrección y tamaño; el golden solo lo valida en bytes (la lectura real es [Persona] en la impresora).
- Idempotencia: reintento de la impresión por el outbox no debe duplicar la entrega ni dejar medio comprobante (ya hay riesgo de escritura parcial, ADR 0018).
- Tildes y `ñ` en razón social y domicilio: PC858 (`?` si falta).
