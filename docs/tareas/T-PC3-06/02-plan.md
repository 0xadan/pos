# Plan — T-PC3-06 Factura impresa y entrega digital

Estado: **borrador** (pendiente de Parada 1: Dueño delegado + abogado del diablo). Lo redactó el arquitecto; el plan de pruebas lo detalla qa-pruebas al empezar F3.

## Resumen (lo que ve el Dueño)
- En una venta facturada, la impresora saca primero el ticket de siempre y después cada Factura C seguida, con su propio corte. Cada factura lleva los datos del emisor, el `PV-número`, el receptor, el CAE con su vencimiento y el QR de ARCA.
- Si ARCA tarda más de unos segundos, el ticket sale igual con la leyenda "Comprobante en trámite". Más tarde, en `Alt+T`, cada factura con CAE tiene tres botones: **Imprimir factura**, **Enviar por WhatsApp** y **No la quiere**.
- Cada comprobante guarda cómo se entregó: `IMPRESO`, `DIGITAL` o `RECHAZADO`.
- El modo Siempre/Nunca/Preguntar también rige para las facturas. No hay teclas nuevas.
- Se prueba con golden ESC/POS de la Factura C, Vitest del enlace `wa.me` y pruebas de integración con ARCA falso y `FakeImpresora`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0023_entrega_comprobante.sql` | nuevo | Trigger de red de seguridad para `entrega`: solo con CAE y nunca vuelve a NULL. No se toca 0019 |
| `backend/internal/fiscal/dominio/entrega.go` (+`_test`) | nuevo | Tipo `Entrega` (`IMPRESO\|DIGITAL\|RECHAZADO`), `ValidarEntregaManual` (por API solo `DIGITAL`/`RECHAZADO`), errores `ErrSinCAE` y `ErrEntregaInvalida` |
| `backend/internal/fiscal/dominio/qr.go` (+`_test`) | nuevo | `URLQR(c Comprobante) (string, error)`: JSON de ARCA v1 en base64, puro y sin float. También `NombreCondicionIVA` y `EtiquetaDoc` |
| `backend/internal/fiscal/dominio/comprobante.go` | modif. | Suma `Entrega`, `VentaID` y `PagoID` al `Comprobante` |
| `backend/internal/fiscal/adaptadores/sqlite/comprobantes.go` | modif. | `ListarPorVenta`, `DatosImpresion` (comprobante + `cuit_monotributo`) y `FijarEntrega` (`UPDATE` de `entrega` y `updated_at` con `WHERE cae IS NOT NULL`) |
| `backend/internal/fiscal/servicio/entrega.go` (+`_test`) | nuevo | `ComprobantesDeVenta`, `DatosFactura`, `RegistrarEntrega` (API) y `MarcarImpresos(ctx, tx, ids)` (para hardware) |
| `backend/internal/fiscal/adaptadores/http/rutas.go` + `comprobantes.go` (+`_test`) | modif./nuevo | `GET /api/fiscal/comprobantes?venta_id=` y `PUT /api/fiscal/comprobantes/{id}/entrega` |
| `backend/internal/shared/outbox/outbox.go` (+`_test`) | modif. | `EstaProcesado(ctx, q, id) (bool, error)`: lectura por PK, sin cambiar el contrato |
| `backend/internal/hardware/dominio/escpos.go` (+`_test`) | modif. | `Linea.QR`: secuencia `GS ( k` (modelo 2, módulo 5, corrección M, store y print), centrada |
| `backend/internal/hardware/dominio/factura.go` (+`_test`) | nuevo | `DatosFactura`, `ComponerFactura` e `ImpresoFactura` (11.1; se omite la línea del dato que falta) |
| `backend/internal/hardware/dominio/ticket.go` | modif. | `DatosTicket.ComprobanteEnTramite` agrega la leyenda "Comprobante en trámite" |
| `backend/internal/hardware/dominio/golden_test.go` | modif. | Casos nuevos de golden |
| `testdata/escpos/factura-c-*.{bin,txt}`, `ticket-en-tramite.*`, `venta-ticket-y-facturas-42.*` | nuevo | Golden |
| `backend/internal/hardware/servicio/puertos.go` | modif. | Puertos `FuenteFacturas` y `RegistroEntrega` |
| `backend/internal/hardware/servicio/manejadores.go` (+`manejadores_factura_test.go`) | modif./nuevo | Espera corta del CAE, un solo trabajo con ticket y facturas, solo-factura, `Aplicar` que marca `IMPRESO`, recuerdo de ids impresos |
| `backend/internal/hardware/adaptadores/fiscal/fuente.go` (+`_test`) | nuevo | Implementa `FuenteFacturas` y `RegistroEntrega` sobre `fiscal/servicio` y `outbox.EstaProcesado` |
| `backend/internal/pos/servicio/eventos.go` | modif. | `payloadTicket` suma `facturacion_evento_id`, `espera_cae_hasta` y `comprobante_id`. Constante `EsperaCAE` |
| `backend/internal/pos/servicio/repartidor.go` (+`repartidor_factura_test.go`) | modif. | Guarda el id de `VentaFacturacionPedida` y lo pasa al ticket con `espera_cae_hasta = confirmada + EsperaCAE` |
| `backend/internal/pos/servicio/reimpresion.go` (+`reimpresion_comprobante_test.go`) | modif. | `ReimprimirComprobante(ventaID, comprobanteID)`: audita `TICKET_REIMPRESO` sin PIN y publica el ticket solo-factura |
| `backend/internal/pos/servicio/servicio.go` | modif. | Puerto `ComprobantesVenta.ComprobanteImprimible(ctx, q, ventaID, cid)` |
| `backend/internal/pos/adaptadores/fiscal/adaptador.go` (+`_test`) | modif. | Implementa ese puerto |
| `backend/internal/pos/adaptadores/http/rutas.go` + handler (+`_test`) | modif. | `POST /api/ventas/{id}/comprobantes/{cid}/imprimir` |
| `backend/cmd/server/main.go` | modif. | Cableado de `FuenteFacturas`, `RegistroEntrega` y `ComprobantesVenta` |
| `frontend/src/lib/comprobantesApi.ts` (+`.test.ts`) | nuevo | Cliente: listar, imprimir y registrar la entrega |
| `frontend/src/lib/whatsapp.ts` (+`.test.ts`) | modif. | `urlWhatsAppFactura(telefono \| null, datos)`. Sin teléfono va a `https://wa.me/?text=…` |
| `frontend/src/components/ComprobantesVenta.svelte` (+`.test.ts`) | nuevo | Lista de comprobantes con estado, entrega y tres botones. Solo vista; la lógica en `lib/` |
| `frontend/src/components/ModalConsultarVentas.svelte` | modif. | Monta `ComprobantesVenta` en el detalle y suma campo opcional "Teléfono" (precargado con el del cliente) |
| `frontend/e2e/…consultar-ventas-factura.spec.ts` | nuevo | Flujo `Alt+T` con ARCA falso (si el fixture lo permite; lo decide qa-pruebas) |
| `docs/decisiones/0043-factura-impresa-entrega.md` | nuevo | ADR |
| `CHANGELOG.md`, `CLAUDE.md` (Hardware: factura, espera del CAE, ADR 0043) | modif. | Registro |

## Diseño

**Módulos.** `fiscal` (datos del comprobante, URL del QR, registro de la entrega); `hardware` (arma los bytes y decide la espera); `pos` (publica pedidos y audita la reimpresión); `shared/outbox` (una lectura nueva). `hardware/adaptadores/fiscal` y `pos/adaptadores/fiscal` dependen de `fiscal/servicio`; ningún dominio importa adaptadores y `hardware/dominio` no conoce `fiscal`: recibe `DatosFactura` armado, con la URL del QR como texto.

**Puertos.** `Impresora` no cambia. `FuenteFacturas`: `FacturasDeVenta(ctx, ventaID, facturacionEventoID) (FacturasVenta{Resuelta bool; Pendientes int; Facturas []DatosFactura}, error)` y `Factura(ctx, comprobanteID)`. `RegistroEntrega`: `MarcarImpresos(ctx, tx, ids)`. Ambos opcionales en `Dependencias`: con nil todo sigue como PC-1. Sin sistemas externos nuevos (el QR no consulta ARCA; `wa.me` es solo un enlace).

**Datos.** El trigger `comprobante_fiscal_inmutable` de 0019 no menciona `entrega` ni `updated_at` y `comprobante_fiscal_transicion` es `UPDATE OF estado`: se puede actualizar `entrega` sin tocar 0019 (**verificar en F3 con prueba**). La 0023 agrega `comprobante_fiscal_entrega BEFORE UPDATE OF entrega`: aborta si `NEW.entrega IS NOT NULL AND NEW.cae IS NULL` o si `OLD.entrega IS NOT NULL AND NEW.entrega IS NULL`. Sin columnas nuevas; la entrega se sobrescribe y el rastro es `TICKET_REIMPRESO`.

**Estados (7.4).** Sin transiciones ni estados nuevos. Lee `PendienteCAE` para la leyenda y la espera. Solo imprime y entrega comprobantes con CAE (`tipo_cbte = 11`).

**Outbox.** Sin evento nuevo: se extiende `TicketImpresionPedida` (idempotente).
1. Repartidor: si hay `Politica`, publica `VentaFacturacionPedida`, guarda su id y lo pone en el ticket con `espera_cae_hasta = confirmada + EsperaCAE` (10 s, ADR 0043). La venta no se toca; la ventana de 120 s sigue mandando.
2. Manejador del ticket de venta: si no es reimpresión, trae `facturacion_evento_id`, `ahora < espera_cae_hasta` y la facturación no está resuelta (`!Resuelta || Pendientes > 0`) → `SeguirEn` 2 s (sin sumar intento ni avisar). Después arma `ImpresoTicket` (con la leyenda si sigue sin resolverse) más un `ImpresoFactura` por comprobante con CAE, cada uno con su corte, en **un solo `Enviar`**. Sin pulso de cajón. Solo-factura (`comprobante_id`): imprime solo esa.
3. Marca de entrega: si `Enviar` sale bien, devuelve `Resultado.Aplicar` con `MarcarImpresos(ids)` en la misma transacción que cierra el evento. `resueltos[ev.ID]` guarda `{vence, ids}`: si el cierre falló y el evento vuelve, no reimprime pero devuelve el mismo `Aplicar`.
4. Fallas: se mantienen ventana, reintento y avisos con los **textos literales de RN-13** (decisión 6); `numero_ticket` viaja en el payload y `desde_consulta` elige "apretá P" o "desde Alt+T". Una escritura parcial repite el trabajo entero (riesgo ya aceptado en ADR 0018).
5. Reimpresión de la venta (`P` y botón de `Alt+T`): ticket con "REIMPRESIÓN" más sus facturas con CAE, sin espera, con la leyenda si hay `PendienteCAE`.

**Contenido de la Factura C (11.1).** Emisor: razón social (negrita, centrada); fantasía, dirección y teléfono de `comercio.json` si están; `CUIT`, `Ing. Brutos`, `Domicilio`, `Inicio de actividades`; "Responsable Monotributo" fijo (dec. 5). Comprobante: "FACTURA C" doble alto, "Cód. 011", `Nº 00002-00000123`, fecha. Receptor: "A CONSUMIDOR FINAL" si condición 5; con documento ≠ 99: `DNI/CUIT/CUIL` completo (dec. 8); `Cond. IVA` desde caché `arca_condicion_iva` o respaldo {1,4,5,6}. Concepto: "Según ticket Nº N" (o "Cobro de cuenta") y `TOTAL $ …` con `dinero.FormatearImpreso`. Pie: CAE, `Vto. CAE` y QR. PC858; fechas en Buenos Aires.

**QR (`fiscal/dominio/qr.go`).** URL `https://www.afip.gob.ar/fe/qr/?p=` + base64 estándar del JSON `{"ver":1,"fecha","cuit","ptoVta","tipoCmp":11,"nroCmp","importe","moneda":"PES","ctz":1,"tipoDocRec","nroDocRec","tipoCodAut":"E","codAut"}`, armado con `strconv` en orden fijo, sin float (`dinero.FormatearPunto`). Error si faltan CAE, número o fecha. Solo `GS ( k` nativo; `GS v 0` no se implementa (ADR). La URL base en una constante.

**API.** `GET /api/fiscal/comprobantes?venta_id=N` → `[{id, tipo_cbte, punto_venta, numero, fecha_cbte, monto_centavos, estado, cae, cae_vto, entrega, cuit, razon_social, url_qr}]` (sin `doc_nro`). `PUT /api/fiscal/comprobantes/{id}/entrega {entrega: "DIGITAL"|"RECHAZADO"}` (404; 409 `sin_cae` "Esa factura todavía no tiene CAE."; 400 `entrega_invalida`; sin auditoría, no está en RN-21). `POST /api/ventas/{id}/comprobantes/{cid}/imprimir`: verifica pertenencia y CAE, audita `TICKET_REIMPRESO` sin PIN (`{venta_id, numero_ticket, comprobante_id}`), publica el ticket solo-factura con `vence_en = ahora + 120 s` y `desde_consulta`. Errores 404 y 409 `sin_cae`. Todo en `*_centavos`.

**Frontend.** `ComprobantesVenta.svelte` dentro del detalle de `ModalConsultarVentas`: fila "Factura C 00002-00000123 · $ … · Autorizada / En trámite / Rechazada · Entregada: Impresa / Enviada / No la quiso / —"; botones grandes (**Imprimir factura**, **Enviar por WhatsApp**, **No la quiere**) habilitados solo con CAE. WhatsApp: `<a target="_blank">` con `urlWhatsAppFactura` (tipo, PV-número, fecha, monto, CAE, vencimiento, razón social y enlace del QR); al hacer clic registra `DIGITAL`; nunca se envía solo (S9). Campo opcional "Teléfono" precargado. Sin teclas nuevas.

## Plan de pruebas (borrador para qa-pruebas)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestURLQR` (CF 99/0, DNI, CUIT, importe con centavos, falta CAE → error) | tabla | RF-55, 11.1 QR, CP-23 | `fiscal/dominio/qr_test.go` |
| `TestValidarEntregaManual` / `TestNombreCondicionIVA` | tabla | RF-55, dec. 2 | `fiscal/dominio/entrega_test.go` |
| `TestEntregaTrigger0023` (sin CAE aborta, no vuelve a NULL, sobrescribe IMPRESO→DIGITAL, `inmutable` no la bloquea) | integración SQLite | RF-55, dec. 3 | `fiscal/adaptadores/sqlite/…_test.go` |
| `TestCodificarQR` (bytes exactos de `GS ( k`) | tabla | 11.1 QR | `hardware/dominio/escpos_test.go` |
| Golden `factura-c-cf-42/48`, `factura-c-dni-42`, `factura-c-cuit-ri-48`, `factura-c-sin-datos-emisor-42`, `ticket-en-tramite`, `venta-ticket-y-facturas-42` (ticket + 2 facturas, 3 cortes, sin pulso) | golden | 11.1, RN-04, RN-13, dec. 5/7/8 | `hardware/dominio/golden_test.go` |
| `TestManejadorEsperaCAE` (pendiente → SeguirEn sin intento ni aviso; CAE dentro de la espera → ticket+factura; vencida → ticket con leyenda sin factura; sin comprobantes → ticket sin leyenda) | integración fakes | RN-13, dec. 7 | `hardware/servicio/manejadores_factura_test.go` |
| `TestManejadorMarcaImpreso` (OK → `Aplicar`; falla del cierre → reentrega sin reimprimir; falla de impresora → sin marca; vencido → aviso literal RN-13) | integración | RF-55, dec. 2/6, idempotencia | ídem |
| `TestRepartidorFacturacionEventoID` y modo Nunca → sin ticket ni facturas | tabla | dec. 4, RN-13 | `pos/servicio/repartidor_factura_test.go` |
| `TestReimprimirComprobante` (audita sin PIN; sin CAE → 409; otra venta → 404) y `TestReimprimirVentaIncluyeFacturas` | integración | RN-21, dec. 9 | `pos/servicio/reimpresion_comprobante_test.go` |
| `TestAPIComprobantes` (GET sin doc_nro; PUT DIGITAL/RECHAZADO; IMPRESO por API → 400) | HTTP | RF-55 | `fiscal/adaptadores/http/comprobantes_test.go` |
| Punta a punta: venta transferencia + ARCA falso → `impresora-falsa.bin` = ticket + factura; `entrega = IMPRESO` | integración | CU-02 paso 5, RN-04, RN-16 | `cmd/server/…_test.go` |
| `urlWhatsAppFactura` (texto completo; sin teléfono → `wa.me/?text=`) | Vitest | RF-55, S9 | `frontend/src/lib/whatsapp.test.ts` |
| `comprobantesApi` / `ComprobantesVenta` (botones deshabilitados sin CAE; clic WhatsApp → PUT DIGITAL) | Vitest | RF-55, ADR 0028 | frontend |
| `Alt+T` → detalle → Imprimir factura / No la quiere | Playwright (si el fixture existe) | RN-13, dec. 9 | `frontend/e2e/` |

No hay Gherkin `@PC-3` que cite RF-55; las pruebas anotan `// RF-55 RN-13 11.1` y CP-23/CP-47 donde corresponda.

## Verificación
`make test`, `make lint`, `make test-e2e` (toca `Alt+T`). Manual del Dueño con `make dev`: vender con transferencia y ver ticket + factura en `impresora-falsa.bin`; en `Alt+T` "Enviar por WhatsApp" y ver el texto con el enlace del QR. [Persona] opcional: escanear el QR impreso en la TM-T20II.

## Decisiones
- **ADR 0043 `factura-impresa-entrega`:** un solo trabajo con ticket y facturas con corte cada una; `EsperaCAE` = 10 s; reimpresión incluye las facturas con CAE; QR nativo `GS ( k` (modelo 2, módulo 5, corrección M) con URL de ARCA; `GS v 0` sin implementar; `IMPRESO` por `Aplicar`, `DIGITAL`/`RECHAZADO` por API sobrescribiendo, con trigger 0023; concepto "Según ticket Nº N"; `wa.me` sin número permitido.
- **Para confirmar en la Parada 1:** (1) `EsperaCAE` 10 s; (2) concepto "Según ticket Nº"; (3) factura del cobro de cuenta (`Alt+W`, CP-47): API genérica sin botón en esta tarea → T-PC3-08 o T-PC3-11; (4) reimpresión de la venta incluye facturas.
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-datos, revisor-pagos, revisor-caja, revisor-dinero, revisor-seguridad, revisor-pruebas (riesgo alto).

## Fuera de alcance
NC (T-PC3-07); visor del cliente (PC-5); avisos nuevos en caja al obtener el CAE (dec. 9); reintentos/contingencia (T-PC3-08); botón para factura de cobro de cuenta y cobros recibidos (T-PC3-11); `GS v 0`; envío automático por WhatsApp (S9).

## Riesgos
- La espera del CAE demora el ticket (≥ 2 s + latencia); un solo worker del outbox. Mitigación: espera acotada y luego leyenda.
- QR ilegible: el golden valida bytes; prueba de tabla del JSON y [Persona] opcional.
- Falla el cierre tras imprimir: `resueltos` guarda ids y repite el `Aplicar`; un reinicio entre envío y cierre reimprime (ADR 0018).
- Escritura parcial repite el trabajo entero (ADR 0018).
- `afip.gob.ar/fe/qr` podría migrar: URL en una constante.
- Tamaño: si no alcanza una sesión, partir en 06a (backend) y 06b (`Alt+T` y `wa.me`).

**Alternativas descartadas:** ticket ya y facturas al llegar el CAE (leyenda casi siempre y facturas intercaladas con la venta siguiente); que fiscal publique el ticket (ata PC-1 a la espera de 5 min); buscar `VentaFacturacionPedida` con `json_extract` (recorre la tabla); tabla `comprobante_entrega` (dec. 3); evento `FacturaImpresionPedida` (duplica ventana, avisos y dedup).

---

## Enmiendas de la Parada 1 (Dueño delegado + abogado del diablo, 2026-12-11) — MANDAN sobre el texto de arriba
Estado del plan: **APROBADO con estos cambios** (el Dueño delegado dijo que con a–e aplicados no hace falta otra vuelta).

1. **Sin concepto "Cobro de cuenta".** `ComponerFactura` solo usa "Según ticket Nº N". La factura del cobro de cuenta (`Alt+W`, CP-47) queda **fuera y sin dueño**: va a AUTONOMO.md "Para revisar" como hueco que necesita una propuesta del Dueño (no se asigna a T-PC3-08 ni a T-PC3-11).
2. **WhatsApp sin teléfono:** `urlWhatsAppFactura` devuelve `null` sin teléfono válido (patrón de `urlWhatsApp`, RF-44, CP-63); botón deshabilitado "Sin teléfono"; el campo "Teléfono" de `Alt+T` permite tipearlo. Se elimina `wa.me/?text=` sin número (también del ADR 0043).
3. **La espera del CAE no demora lo que no hay que facturar.** Esperar solo si la facturación de la venta no está resuelta **y** el evento de facturación no registra intentos fallidos/inciertos ni serie bloqueada (si no, imprimir ya con la leyenda). Pruebas en `TestManejadorEsperaCAE`: (i) venta con política y cero comprobantes → imprime sin `SeguirEn`; (ii) venta mixta efectivo + transferencia: el pulso del cajón sale de inmediato (evento aparte); (iii) `espera_cae_hasta ≤ vence_en`; (iv) evento de facturación con error previo → sin espera. Confirmar en F3 que la llamada a ARCA no corre en el mismo worker que imprime; si corre, acotar el timeout por debajo de la espera.
4. **Leyenda en reimpresión:** mismo criterio que el ticket original (`!Resuelta || Pendientes > 0`).
5. **Entrega sin pisar:** `MarcarImpresos` (impresión automática y reimpresión `P`) solo escribe `IMPRESO` cuando `entrega IS NULL`; el botón explícito "Imprimir factura" de `Alt+T` y el PUT manual sí sobrescriben (acción deliberada). Pruebas: `P` no pisa `DIGITAL`/`RECHAZADO`; el botón sí; un `Aplicar` fallido no reimprime en la reentrega. Golden de reimpresión = ticket con "REIMPRESIÓN" + factura.
6. **QR:** `cuit`, `nroCmp` y `codAut` son números en el JSON (fijado en `TestURLQR`). El escaneo con celular de la factura impresa queda como [Persona] **recomendado antes de producción** (anotar en AUTONOMO.md "Para el Dueño"); si el símbolo no entra, la impresora lo omite sin error.
7. **Playwright de `Alt+T` obligatorio** (con `POS_ARCA=falso`; se crea el fixture si falta): Imprimir factura, No la quiere, WhatsApp deshabilitado sin teléfono y habilitado al tipearlo.
8. **ADR 0043 / "Para revisar":** anotar el concepto "Según ticket Nº" (a ver con el contador) y el hueco de la factura del cobro de cuenta. Emisor con datos faltantes: se omite la línea (dec. 5); anotar en "Para revisar" que 11.1 pide domicilio/IIBB/inicio de actividades como mínimos.
