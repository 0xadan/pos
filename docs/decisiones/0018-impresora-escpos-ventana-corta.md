# 0018 — Impresora ESC/POS, repartidor de `VentaConfirmada` con ventana corta, reimpresión `P` y PC858 propia

- Estado: aceptada (2026-12-06)
- Cambiado en parte por: ADR 0074 (la emisión en ARCA ya no comparte worker con la impresora)
- Tarea: T-PC1-17
- Requisitos: RF-04, RF-05, RF-39, RF-47, RN-13, RN-21, RNF-05, RNF-08, CP-04, HU-04 (@PC-1), sec. 11.1, pendiente 7 (modelo de impresora, resuelto 2026-12-05)

## Contexto
Con `VentaConfirmada` ya publicada en el outbox (ADR 0017 §3, sin manejador hasta esta tarea), faltaba imprimir el ticket no fiscal (11.1), abrir el cajón con el pulso solo cuando el cobro incluye efectivo (RF-39) y reimprimir el último ticket con `P` (RF-47). Hay tres restricciones de diseño:

- El outbox admite **un solo manejador por tipo de evento** (ADR 0005). PC-3 también necesita `VentaConfirmada` para facturar, así que la impresora no puede ser el único consumidor.
- La impresora puede estar apagada, sin papel o desconectada. Ni la venta ni la facturación pueden frenarse por eso (RNF-08, offline primero).
- Nunca se imprime ni se abre el cajón dentro de la transacción de la venta (CLAUDE.md). Y el dominio no lee el reloj ni hace IO (`hardware/dominio` es puro).

Decisiones del Dueño (2026-12-05, `docs/tareas/T-PC1-17/ESTADO.md`): ventana corta ante falla (el pulso se descarta a los ~60 s, el ticket se reintenta ~2 min y la caja avisa; la venta no se toca) y datos del encabezado en `config/comercio.json`, con los reales en `/var/lib/pos/config/`.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Quién consume `VentaConfirmada` | `pos/servicio.Repartidor` (único manejador) publica en su `Aplicar`, en la misma tx que `PROCESADO`, los eventos derivados `CajonAperturaPedida` y `TicketImpresionPedida` | `hardware` se registra como manejador de `VentaConfirmada` | El outbox tiene un manejador por tipo; PC-3 suma su evento al repartidor en vez de pelear por el tipo |
| Ventana ante falla | Cajón 60 s, ticket 120 s desde `confirmada_en` (`vence_en` en el payload) | Reintentos largos (17 min, valor por defecto del outbox) | Un cajón que abre 15 min después de cobrar no sirve; el aviso en caja y `P` cubren lo que queda |
| Reintentos según el error | `ErrNoEnviado` (no llegó ningún byte): reintenta. `ErrIncierto` (escritura parcial): el cajón se descarta; el ticket reintenta igual | Mismo criterio para los dos | El pulso repetido abre el cajón dos veces; el ticket repetido solo duplica papel |
| Configuración de la impresora | `POS_IMPRESORA` (ruta absoluta o `falso`, por defecto `/dev/epson-pos`) + `config/impresora.json` (`columnas` 42/48, `cajon_pin` 2/5) + `config/comercio.json` | Todo en `features.json` o en la base | Ruta de máquina en variable de entorno (como `POS_*`); formato y datos del local en JSON versionado |
| Codificación PC858 | Tabla propia Unicode→PC858 en `hardware/dominio/pc858.go` (128 entradas, lo que no está sale `?`) | Dependencia `golang.org/x/text` | Sin dependencias nuevas; la tabla se prueba byte por byte contra un códec de referencia |
| Drenaje de `usblp` antes de `Close` | `ppoll` directo por `syscall.SYS_PPOLL` (`drenaje_linux.go`; no-op fuera de Linux) | `golang.org/x/sys` | Sin dependencias nuevas; el poller de Go solo espera tras un `EAGAIN` |
| Apertura del archivo de la impresora | Apertura no bloqueante con `SetWriteDeadline` de 5 s (inyectable) y mutex; solo acepta dispositivo de caracteres o FIFO | Escritura bloqueante | Con la impresora apagada, `usblp` espera sin límite; `EBUSY` y `EACCES` se informan con mensaje claro |

## Decisión
1. **Repartidor (`pos/servicio/repartidor.go`).** `NuevoRepartidor(pub, reloj, log)` es el único manejador de `VentaConfirmada`. En `Aplicar`, dentro de la misma tx que `PROCESADO`, publica primero `CajonAperturaPedida` (si `abrir_cajon`) y después `TicketImpresionPedida` (si `imprimir`). Cada derivado lleva `vence_en = confirmada_en + ventana` (cajón 60 s, ticket 120 s). Si `confirmada_en` falta, es ilegible o ya venció, no se publica nada y se marca `PROCESADO`. PC-3 solo suma su evento al repartidor.
2. **Payloads.** Cajón: `{venta_id, numero_ticket, dispositivo_id, vence_en}`; el del cobro de cuenta en efectivo (`Alt+W`) lleva `pago_id` en lugar de la venta y lo publica `contabilidad` en la transacción del cobro. Ticket: lo mismo más `reimpresion` (bool explícito). `confirmada_en` viaja en `VentaConfirmada` en UTC, truncado a milisegundos.
3. **Manejadores (`hardware/servicio/manejadores.go`).** `CajonAperturaPedida` envía `PulsoCajon(cajon_pin)` (`ESC p`, sin `ESC @`). `TicketImpresionPedida` envía `ImpresoTicket` con el comercio y la bandera `reimpresion`. Ambos son idempotentes: los ids ya enviados se guardan en memoria por manejador y se podan al pasar `vence_en`. El mismo evento no sale dos veces si falla la tx posterior al envío (Tx2).
4. **Política de reintentos.** Vencido, sin `vence_en` o payload ilegible: `PROCESADO` sin efecto, Warn, nunca `ERROR`. Pulso: reintenta solo con `ErrNoEnviado`; con `ErrIncierto` o error desconocido, descarta. Ticket: reintenta con cualquier error de impresora o de la fuente; si `ImpresoTicket` no puede componer el ticket (determinista), descarta enseguida. `MaxIntentos: 8` como respaldo. Con las esperas del outbox son unos 5 intentos del pulso y 6 del ticket.
5. **Avisos (WS `impresora`).** `{estado, objeto: ticket|cajon, numero_ticket, dispositivo_id, mensaje}`. "Reintentando" en la primera falla, "descartado" al vencer y "ok" en el próximo envío que sale. Mensajes de descarte: «No se imprimió el ticket Nº 123. Revisá la impresora y apretá P para reimprimir.» y «No se pudo abrir el cajón. Revisá la impresora.».
6. **Reimpresión (`pos/servicio/reimpresion.go`).** `POST /api/caja/ticket/reimprimir-ultimo` toma la última venta Confirmada del dispositivo, de cualquier turno, sin depender de `impresion_modo` y sin tocar el ticket en curso. Audita `TICKET_REIMPRESO` (sin `autorizado_por`, sin PIN; la primera impresión no se audita) y publica `TicketImpresionPedida` con `reimpresion: true` y `vence_en = ahora + 120 s` (no la fecha de la venta), todo en una tx. `Despertar` después del commit. Respuesta `202 {numero_ticket}`; sin ticket `404 {codigo: "sin_ticket", mensaje: "No hay ticket para reimprimir."}`.
7. **Impresora real (`usblp`).** No bloqueante, deadline de 5 s por escritura, drenaje antes de `Close`, mutex. Errores: inexistente, sin permiso, `EBUSY`, sin dispositivo o vencimiento sin ningún byte → `ErrNoEnviado`; escritura parcial o falla después de empezar → `ErrIncierto`.
8. **Impresora falsa.** `FakeImpresora` escribe a `<POS_DIR_DATOS>/impresora-falsa.bin` (0600, agrega) o a memoria, con fallas programables. `POS_IMPRESORA=falso` es obligatorio en `make dev-backend`, `frontend/e2e/servidor.sh`, `paquete.sh` y en toda prueba de `cmd/server` (`TestSinImpresoraReal`).
9. **Ticket (`ComponerTicket`, puro).** 48 columnas fuente A por defecto (42 configurable). Descripción en hasta dos líneas cortadas por palabra; detalle `3 x $1.000,00` o `0,350 kg x $8.000,00/kg`; fecha `dd/mm/aaaa hh:mm` en America/Argentina/Buenos_Aires; comercio incompleto = sin esa línea; fiado con saldo después de la venta; «Documento no válido como factura». Los caracteres fuera de PC858 salen `?`. Los importes solo se formatean con `dinero.FormatearImpreso` (centavos `int64`).
10. **Cajón.** Pulso solo si el cobro incluye efectivo (`abrir_cajon` lo fija `pos`). Primero el pulso, después el ticket. El pin del cajón (2 o 5) se elige en `config/impresora.json` (`cajon_pin`).
11. **Subcomando `pos-server prueba-impresora [cajon]`.** Sin argumento: página de prueba (encabezado, `áéíóúüñÑ¿¡º$`, regla de N columnas, corte; sin pulso). Con `cajon`: solo el pulso, con PIN del Dueño y auditoría (ver abajo). Mensajes claros para ocupada, sin permiso y no encontrada.
12. **Configuración.** `POS_IMPRESORA` en `shared/config` (`ImpresoraPorDefecto = "/dev/epson-pos"`, `ImpresoraFalsa = "falso"`). `config/impresora.json` y `config/comercio.json` se cargan en `main.go` de forma estricta: campo desconocido, faltante, tipo erróneo o datos de más son error y no arranca; sin archivo, valores por defecto (`{48, 2}` y comercio vacío).

### Prueba de cajón con PIN y auditoría (decidido por el Dueño, 2026-12-06, RN-21)
`pos-server prueba-impresora cajon` pide el PIN del Dueño sin eco (por terminal con `golang.org/x/term`, igual que `dueno-pin`, ADR 0006) y verifica con `RequierePIN`. Con PIN correcto manda el pulso y registra `CAJON_ABIERTO` en `LOG_AUDITORIA` (Dueño, autorizado por el Dueño, dispositivo «Caja PC», `detalle_json` `{"origen":"consola","envio":"ok"|"incierto"}`); si la escritura queda incierta también se audita, porque el cajón pudo abrirse. Sin PIN configurado, PIN incorrecto o lectura cancelada no se manda el pulso; el rechazo queda como `PIN_RECHAZADO`. La página de prueba sin cajón no pide PIN. `CAJON_ABIERTO` es la acción del módulo `hardware` y la reutiliza `G` cuando se implemente. No cambia el comportamiento de la caja.

## Consecuencias
- Un solo manejador por tipo se mantiene: PC-3 suma `VentaConfirmada` al repartidor (ver notas para PC-3).
- Ventana corta: si la impresora falla más de ~2 min, la venta queda cobrada y el ticket se reimprime con `P` (RF-47). El cajón puede no abrir (ver riesgos).
- Golden en `testdata/escpos/` (8 archivos `.bin` con su `.txt` de volcado): el cambio de un byte de ESC/POS obliga a regenerarlos a mano (`-actualizar`) y revisarlos.
- Sin migración, sin dependencias nuevas, sin cambios en estados (7.4).
- Cambios en `CLAUDE.md`: sí, sección Hardware (modelo TM-T20II, `POS_IMPRESORA`, ventana corta, `prueba-impresora`, `comercio.json` e `impresora.json`). Se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.
- Propuestas al documento maestro (sin editarlo): `docs/propuestas/0005` a `0008` (modelo TM-T20II, pendiente 7, ventana corta en RF-39 y RN-13, línea «REIMPRESIÓN» en 11.1).

### Riesgos aceptados
- **Ticket o medio ticket de más.** Con `ErrIncierto` el ticket reintenta, así que una escritura parcial puede salir duplicada o cortada. Se acepta: papel de más es un costo menor que un ticket perdido.
- **Pulso doble tras reinicio.** Si el servicio se cae después de enviar el pulso y antes de `PROCESADO`, al volver el evento se reenvía y el cajón puede abrir dos veces. Los ids en memoria no sobreviven al reinicio. Se acepta: el cajón abierto dos veces no mueve plata; la caja lo ve.
- **Aviso "descartado" falso.** Si la Tx2 falla después de un envío correcto y la espera del outbox pasa la ventana, `podar` borra la marca y sale un aviso "descartado" del ticket (sin efecto físico, el ticket ya salió). Se acepta: solo es un aviso de más.
- **Cajón sin reintento con `ErrIncierto`; ticket sí.** Con escritura parcial el pulso se descarta (el cajón puede no abrir). Se acepta: no hay reintento automático del pulso, porque repetirlo podría abrir dos veces. El cajero puede abrirlo con `G` cuando llegue (T-PC1-19). El ticket, en cambio, reintenta también con `ErrIncierto` (ver el riesgo de ticket de más).
- **Falla de impresora frena la caja un rato.** Un solo worker de outbox: cada envío fallido frena el worker hasta 5 s (deadline de `usblp`). Se acepta por ahora; ver notas para PC-3.
- **Datos del comercio de ejemplo.** Hasta que el Dueño cargue `/var/lib/pos/config/comercio.json`, el encabezado sale con datos de ejemplo.

### Notas para PC-3
- El repartidor se construye con `Politica{}` (sin tope). PC-3 debe pasarlo a `SinTope` o a un tope propio y decidir qué hacer con los eventos viejos, incluido `facturar_manual` (que no debe perderse por vencer).
- El worker único se frena hasta 5 s por cada falla de impresora. Si la facturación comparte worker, un ARCA lento o una impresora apagada retrasan a la otra. Revisar al armar la cola fiscal.
- Cada derivado es un evento propio del outbox con su estado: la falla de la impresora no cambia la venta ni el estado de los demás manejadores.

### Deuda registrada
- **Formato de cantidad duplicado** entre el backend (`ComponerTicket`) y el frontend. Unificar cuando T-PC1-18 o T-PC1-22 toquen el formato.
- **El drenaje de `usblp` no corta con el contexto.** Si se cancela el servicio durante el drenaje, espera el deadline de 5 s. Aceptable mientras el servicio se apaga en segundos.
- **Pesable con precio extremo** recorta la columna izquierda del ticket (la descripción se corta en vez de partirse en más líneas). Se revisa con la prueba [Persona] de ticket largo.

## Cómo se revierte
1. En `backend/`: quitar `hardware/` (salvo `doc.go`) y el cableado de `main.go` (registro del módulo, `CargarConfigImpresora`, `CargarComercio`, subcomando `prueba-impresora`). Quitar `Repartidor` y `Reimprimir` de `pos/servicio`, la ruta `POST /api/caja/ticket/reimprimir-ultimo`, `SaldoHastaVenta` en `contabilidad` y el campo `Impresora` de `shared/config` (`POS_IMPRESORA`).
2. En `config/`: quitar `impresora.json` y `comercio.json`. En `testdata/escpos/`: quitar los golden.
3. En `frontend/`: quitar `lib/impresora.ts`, `stores/impresora.svelte.ts`, `components/AvisoImpresora.svelte`; volver `P` a «Próximamente» en `teclado/caja.ts` y `acciones.ts`.
4. En `CLAUDE.md`: volver la sección Hardware a su texto anterior y regenerar con `python3 scripts/agentes/generar.py`.
5. Los eventos ya publicados en la base quedan como `PENDIENTE` o `PROCESADO`: no se borran (tablas de solo agregado).
