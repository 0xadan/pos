# Plan — T-PC1-17 Impresora Epson TM-T20II y cajón

Estado: **aprobado** (2026-12-05)

## Resumen (lo que ve el Dueño)
Al confirmar una venta con efectivo se abre el cajón. Si se eligió imprimir, sale el ticket no fiscal (11.1) con acentos y ñ y corte parcial. `P` en Escaneo reimprime el último ticket del dispositivo con la línea "REIMPRESIÓN", con auditoría y sin PIN. Si la impresora falla, la venta queda igual: el pulso se descarta a los ~60 s, el ticket se reintenta ~2 min y la caja avisa. `pos-server prueba-impresora [cajon]` sirve para la prueba real.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/hardware/dominio/ticket.go` | N | `DatosTicket` y `ComponerTicket(d, columnas)`, puro: descripción hasta 2 líneas, `3 x $1.000,00`, `0,350 kg x $8.000,00/kg`, `dd/mm/aaaa hh:mm` Buenos Aires; dato del comercio faltante = sin línea |
| `…/hardware/dominio/escpos.go` | N | `ESC @` + `ESC t 19`, alineación, negrita, doble alto en total, avance, `GS V 66 0`; `PulsoCajon(pin)`; `PaginaPrueba` |
| `…/hardware/dominio/pc858.go` | N | Tabla propia Unicode→PC858; lo que falta sale `?` |
| `…/hardware/dominio/config.go` | N | `Comercio`, `ConfigImpresora` (`columnas` 42/48, `cajon_pin` 2/5) con validación |
| `…/hardware/servicio/puertos.go` | N | Puertos `Impresora` (`Enviar(ctx, []byte)`), `FuenteTicket`, `Avisador`; errores `ErrNoEnviado` y `ErrIncierto` |
| `…/hardware/servicio/manejadores.go` | N | Manejadores `CajonAperturaPedida` y `TicketImpresionPedida`: ventana, dedup en memoria, avisos |
| `…/hardware/servicio/config.go` | N | `CargarComercio` y `CargarConfigImpresora`, estrictos; sin archivo = valores por defecto |
| `…/hardware/adaptadores/usblp/impresora.go` | N | Real: no bloqueante, deadline 5 s, drenaje antes de `Close`, mutex |
| `…/hardware/adaptadores/falso/impresora.go` | N | `FakeImpresora` a `<POS_DIR_DATOS>/impresora-falsa.bin` o memoria; fallas programables |
| `…/hardware/adaptadores/pos/fuente.go` | N | `FuenteTicket` sobre `pos/servicio.DatosTicket` |
| `…/hardware/adaptadores/tiemporeal/avisador.go` | N | Mensaje WS `impresora` |
| `…/hardware/hardware.go` | N | Constructor y `Registrar(outbox)` con políticas |
| `backend/internal/pos/servicio/eventos.go` | N | Nombres, payloads y ventanas (60 s / 120 s) de los derivados |
| `…/pos/servicio/repartidor.go` | N | Manejador único de `VentaConfirmada`: publica los derivados en `Aplicar` |
| `…/pos/servicio/cobro.go` | M | `confirmada_en` (UTC) en el payload |
| `…/pos/servicio/reimpresion.go` | N | `ReimprimirUltimo`: busca, audita `TICKET_REIMPRESO` y publica en una tx; después `Despertar` |
| `…/pos/servicio/ticket_impreso.go` | N | `DatosTicket(ventaID)`: ítems activos, ajustes, operador, pagos, saldo |
| `…/pos/servicio/servicio.go` | M | Acción de auditoría y `SaldoHastaVenta` en el puerto `Clientes` |
| `…/pos/adaptadores/{sqlite,contabilidad,falso}` | M | `UltimaConfirmada`, `VentaParaTicket`, saldo y dobles |
| `…/pos/adaptadores/http/reimpresion.go`, `rutas.go` | N/M | `POST /api/caja/ticket/reimprimir-ultimo` |
| `…/contabilidad/adaptadores/sqlite/clientes.go` y servicio | M | `SaldoHastaVenta(cliente, venta)`: saldo hasta el cargo de esa venta |
| `…/shared/config/config.go` | M | `POS_IMPRESORA` (ruta, por defecto `/dev/epson-pos`, o `falso`) |
| `backend/cmd/server/main.go`, `pruebaimpresora.go` | M/N | Cableado (registro antes de `RecuperarHuerfanos`) y subcomando |
| `config/comercio.json`, `config/impresora.json` | N | Datos de ejemplo; `{"columnas":48,"cajon_pin":2}` |
| `Makefile`, `frontend/e2e/servidor.sh`, ayudas de prueba de `cmd/server` | M | `POS_IMPRESORA=falso` siempre |
| `testdata/escpos/*.bin` | N | Golden |
| `frontend/src/lib/impresora.ts`, `stores/impresora.svelte.ts`, `components/AvisoImpresora.svelte` | N | Llamada, estado y aviso que no bloquea |
| `frontend/src/teclado/caja.ts`, `views/CajaPC.svelte`, `lib/ws.ts` (y `acciones.ts` si hace falta) | M | `P` en Escaneo, `ACCIONES_IMPLEMENTADAS`, mensaje WS |
| `docs/decisiones/0018-impresora-escpos-ventana-corta.md`, `CHANGELOG.md`, `CLAUDE.md` | N/M | ADR y documentación |

## Diseño
- **Módulos:** `hardware` compone, codifica, envía y aplica la ventana; `pos` es dueño de eventos, repartidor, reimpresión y auditoría; `contabilidad` da el saldo. El dominio de `hardware` no hace IO ni lee el reloj.
- **Datos:** sin migración. **Estados (7.4):** sin transiciones nuevas.
- **Outbox:** el repartidor no tiene efectos externos; en `Aplicar` (misma tx que `PROCESADO`) publica primero `CajonAperturaPedida` (si `abrir_cajon`) y después `TicketImpresionPedida` (si `imprimir`). Cada uno lleva `vence_en = confirmada_en + ventana`; vencido o sin `confirmada_en`, no se publica. PC-3 solo suma su evento al repartidor.
- **Política:** si venció, `PROCESADO` sin efecto físico, Warn y aviso "descartado". `MaxIntentos: 8` de respaldo. Pulso: reintenta solo con `ErrNoEnviado`; con `ErrIncierto` se descarta. Ticket: reintenta con cualquier error dentro de la ventana. Ids ya enviados en memoria evitan duplicado si falla la Tx2. Riesgo aceptado: tras un reinicio o una escritura parcial puede salir un ticket (o medio) de más.
- **Vencimiento de la reimpresión:** `vence_en = pedida_en + 120 s` (no la fecha de la venta).
- **Errores de usblp:** no existe, sin permiso, ocupada, sin dispositivo o vencimiento sin ningún byte → `ErrNoEnviado`; escritura parcial o falla después de empezar → `ErrIncierto`. El límite de 5 s es inyectable.
- **Escala real:** con las esperas del outbox son unos 6 intentos del ticket y 5 del pulso.
- **Avisos:** "reintentando" en la primera falla, "descartado", y "ok" en el próximo envío que funcione.
- **API:** `POST /api/caja/ticket/reimprimir-ultimo` → `202 {numero_ticket}`; sin ticket `404 {codigo:"sin_ticket", mensaje:"No hay ticket para reimprimir."}`. Última venta Confirmada del dispositivo; no depende de `impresion_modo` ni toca el ticket en curso. WS `impresora`: `{estado, objeto: ticket|cajon, numero_ticket, dispositivo_id, mensaje}`.
- **Frontend:** `P` → POST, sonido ok y "Reimprimiendo ticket Nº 123"; 404 → sonido de error y mensaje. Avisos: "No se imprimió el ticket Nº 123. Revisá la impresora y apretá P para reimprimir." / "No se pudo abrir el cajón. Revisá la impresora." En `H`, `P` habilitada; `G` y `F6` no. El `P` del modal de cobro no cambia.
- **`prueba-impresora`:** encabezado, `áéíóúüñÑ¿¡º$`, regla de N columnas y corte, sin pulso; con `cajon`, solo el pulso. Mensajes claros para ocupada, sin permiso y no encontrada.

## Plan de pruebas
Impresora siempre falsa (`FakeImpresora` en memoria o `t.TempDir()`; `POS_IMPRESORA=falso` en `cmd/server` y Playwright). Ventanas y reintentos con `reloj.Falso` y `outbox.ProcesarUno`, sin `time.Sleep`.

### Tanda 1 — dominio y golden
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestPC858_Tabla` | tabla | RNF-05, 11.1 | `hardware/dominio/pc858_test.go` |
| `TestEscpos_Comandos`: init + `ESC t 19`, corte, pulso pin 2 y 5 | tabla | RNF-05, RF-39 | `dominio/escpos_test.go` |
| `TestComponerTicket_Lineas`: 42 y 48 columnas, descripción en 2 líneas, formatos, hora de Buenos Aires, comercio incompleto, ajustes, fiado, mixto, "REIMPRESIÓN", "Documento no válido como factura" | tabla | RF-04, 11.1, RN-13 | `dominio/ticket_test.go` |
| `TestGolden_Escpos`: `efectivo-vuelto`, `pesable`, `fiado-cliente-saldo`, `mixto-efectivo-fiado`, `acentos-enie`, `reimpresion`, `solo-pulso`, `pagina-prueba` (.bin) | golden | RF-04, RF-39, RF-47, CP-04 | `dominio/golden_test.go` |
| `TestConfigImpresora_Validacion`, `TestCargarConfig` | tabla / integración | RF-39, 11.1 | `dominio/config_test.go`, `servicio/config_test.go` |

Golden: se regeneran solo a mano (`go test ./internal/hardware/dominio -run TestGolden -args -actualizar`), con volcado legible al fallar, revisado en `03-implementacion.md` y anotado en `testdata/README.md`.

### Tanda 2 — integración
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestRepartidor_PublicaDerivados` (efectivo, fiado, mixto efectivo + fiado, sin imprimir, rollback) | integración | RF-39, RN-13, RNF-08, CP-04 | `pos/servicio/repartidor_test.go` |
| `TestRepartidor_EventoViejo` | integración | RNF-08 | ídem |
| `TestCajon_Ventana` (`ErrNoEnviado` reintenta, `ErrIncierto` descarta, 60 s, nunca `ERROR`) | integración | RF-39 | `hardware/servicio/manejadores_test.go` |
| `TestTicket_Ventana` (reintenta, 120 s, huérfano vencido no imprime) | integración | RN-13, RF-47 | ídem |
| `TestManejadores_Idempotencia`, `TestAvisos` | tabla | RNF-08, RF-47 | ídem |
| `TestUsblp_Errores` (ruta inexistente, sin permiso, FIFO sin lector, deadline, envíos en paralelo) | integración | RNF-05 | `hardware/adaptadores/usblp/impresora_test.go` |
| `TestFake_ArchivoYFallas` | tabla | RNF-05 | `hardware/adaptadores/falso/impresora_test.go` |
| `TestDatosTicket_Venta`, `TestSaldoHastaVenta` | integración | 11.1 | `pos/servicio/ticket_impreso_test.go`, `contabilidad/adaptadores/sqlite/clientes_test.go` |
| `TestReimprimirUltimo` (dispositivo, cualquier turno, modo nunca, ticket en curso intacto, auditoría en la tx, sin ventas) | integración | RF-47, RN-21 | `pos/servicio/reimpresion_test.go` |
| `TestHTTP_ReimprimirUltimo` (202, 404, sesión) | integración | RF-47 | `pos/adaptadores/http/reimpresion_test.go` |
| `TestFlujo_CP04_Golden` | integración + golden | CP-04, @PC-1 HU-04 | `hardware/hardware_test.go` |
| `TestConfig_POSImpresora`, `TestPruebaImpresora` | tabla / integración | RNF-05, [Persona] | `shared/config/config_test.go`, `cmd/server/pruebaimpresora_test.go` |
| `TestSinImpresoraReal`: ninguna prueba usa el dispositivo real y todas las ayudas fijan `falso` | tabla | CLAUDE.md | `cmd/server/sin_impresora_real_test.go` |

### Tanda 3 — pantalla
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `P` por modo (Escaneo reimprime, Búsqueda escribe, cobro sin cambios) | Vitest | RF-47, RN-15 | `teclado/caja.test.ts` |
| `P` implementada; `G` y `F6` deshabilitadas | Vitest | ayuda `H` | `teclado/mapa.test.ts` |
| Store de impresora: 202, 404, avisos WS | Vitest | RF-47 | `stores/impresora.test.ts` |
| CP-04 de punta a punta; `P` sin ventas; el aviso no bloquea | Playwright | CP-04, HU-04, RF-39, RF-47 | `e2e/caja-impresora.spec.ts` |
| Ayuda `H` con `P` habilitada | Playwright | ayuda `H` | `e2e/caja-cobro.spec.ts` |

Cambian a propósito dos aserciones "Próximamente" de `P` (`mapa.test.ts`, `caja-cobro.spec.ts`).
Sin cobertura automática (quedan para la [Persona]): `EBUSY`, drenaje de usblp y tiempos del pulso.

## Verificación
- `make test`, `make lint`, `make test-e2e`.
- Manual con `make dev`: cobrar en efectivo con `P` y ver crecer `impresora-falsa.bin`; `P` en Escaneo; con una ruta inexistente, ver el aviso.
- [Persona]: en la PC del local, `pos-server prueba-impresora` y `prueba-impresora cajon`; venta real en efectivo con `P` y reimpresión. Si la regla sale cortada se ajusta `columnas`; si no abre el cajón, `cajon_pin`.

## Decisiones
- ADR 0018: repartidor, eventos derivados, ventana corta, reintentos, `POS_IMPRESORA`, archivos de configuración, PC858 propia, duplicado aceptado.
- Propuestas al documento maestro: TM-T20 → TM-T20II; pendiente 7 resuelto (y 11 cuando estén los datos reales); ventana corta y aviso en RF-39/RN-13; línea "REIMPRESIÓN" en 11.1.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja.

## Fuera de alcance
`G` (T-PC1-19); tickets internos y `F6` (T-PC1-18); reimpresión desde `Alt+T` (T-PC1-22); medios Manual y HU-16 (T-PC1-23); pantalla de configuración (T-PC1-24); udev, CUPS e instalación (T-PC1-26); factura, QR, "Comprobante en trámite" (PC-3); `DLE EOT`; recuperar el aviso al reconectar el WS.

## Riesgos
- Tarea grande: si no entra en una sesión, cortar después de la tanda 1.
- Drenaje de usblp y tiempos del pulso se validan recién en la [Persona].
- Un solo worker de outbox: cada envío fallido lo frena hasta 5 s (anotar para PC-3).
- Toda prueba de `cmd/server` fija `POS_IMPRESORA=falso` para no imprimir en una máquina con impresora.
- Descartado: varios manejadores por tipo; que `hardware` consuma `VentaConfirmada`; reimpresión síncrona por HTTP.

## Tandas de F3
1. **Dominio:** `hardware/dominio`, cargadores de configuración, golden, `config/*.json`.
2. **Integración:** puertos, adaptadores, manejadores, repartidor, consultas, saldo, reimpresión y HTTP, `POS_IMPRESORA`, `main.go`, subcomando, Makefile y `servidor.sh`.
3. **Pantalla:** `P`, aviso, ayuda `H`, e2e.
