# Análisis — T-PC1-17 Impresora TM-T20 y cajón

## Tarea (del plan)
> Puerto `Impresora`, adaptador ESC/POS sobre `/dev/epson-pos`, `FakeImpresora` con golden files, ticket no fiscal con el contenido de 11.1, corte, PC858, pulso de cajón solo con efectivo, reimpresión `P` (RF-04, RF-39, RF-47). [Persona]: imprimir un ticket de prueba en la impresora real.
> *Acepta:* golden tests en verde y un ticket real impreso con acentos y ñ correctos.

Pendiente 7 resuelto: **Epson TM-T20II** (Dueño, 2026-12-05).

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-04 | Solo el ticket no fiscal. Factura y QR son de PC-3 |
| RF-39 | Total: pulso solo si el cobro incluye efectivo |
| RF-47 | Impresión física y `P` en Escaneo (la resolución del modo ya existe) |
| 11.1 | Ticket no fiscal: datos del comercio, fecha y hora, n.º, operador, ítems, ajustes, total, pagos y vuelto, cliente y saldo si es fiado, "Documento no válido como factura". "Comprobante en trámite" es PC-3 |
| RN-13, RN-21 | Imprimir opcional; reimpresión sin PIN y con auditoría |
| RNF-05, RNF-08, RF-05 | ESC/POS crudo por `usblp`; manejador de outbox idempotente; offline |

Escenarios `@PC-1`: HU-04 "Venta en efectivo offline sin imprimir" (CP-04). De HU-16 queda acá la regla de `abrir_cajon` por medio (los escenarios son de T-PC1-23).

Golden en `testdata/escpos/`: efectivo con vuelto, pesable, fiado con cliente y saldo, mixto efectivo + fiado, acentos y ñ, reimpresión, solo pulso.

## Reglas de CLAUDE.md
Centavos (`dinero.FormatearImpreso`), outbox al menos una vez, nunca la impresora dentro de la transacción de la venta, PC858, puerto con adaptador real y falso, rutas configurables, nunca la impresora real en pruebas, fechas en America/Argentina/Buenos_Aires, ayuda `H` (`reimprimir_ultimo` habilitada; `abrir_cajon` y `reimprimir_cierres` no), CHANGELOG.

## Código existente
- `pos/servicio/cobro.go` publica `VentaConfirmada` en la transacción (`venta_id`, `numero_ticket`, `turno_id`, `dispositivo_id`, `imprimir`, `abrir_cajon`, `facturar_manual`); sin manejador (ADR 0017 §3).
- `dominio.ResolverImpresion` y el modal (`Enter` no imprime, `P` imprime) ya están.
- `reimprimir_ultimo: P` y `abrir_cajon: G` definidos en atajos, sin implementar en el frontend.
- `hardware/` solo tiene `doc.go`. Sin ruta de impresora en `shared/config`. Sin datos del comercio.
- El outbox admite un solo manejador por tipo de evento.

## Fuera de alcance
`G` (T-PC1-19); tickets internos y `F6` (T-PC1-18); ajustes E/D (T-PC1-19, acá solo se imprimen si existen); etiquetas (T-PC1-20); reimprimir desde `Alt+T` (T-PC1-22); tarjeta/transferencia/QR (T-PC1-23); pantalla de configuración (T-PC1-24); udev, CUPS y primer arranque (T-PC1-26); factura, QR y "Comprobante en trámite" (PC-3).

## Huecos
### Se preguntan al Dueño
1. Datos del encabezado (pendiente 11) y dónde se guardan hasta T-PC1-24.
2. Qué pasa si la impresora está apagada, sin papel o desconectada (pulso y ticket).

### Valores por defecto (se confirman con el plan)
- Eventos viejos pendientes: no producen efectos físicos fuera de la ventana de reintento.
- "Último ticket": la última venta Confirmada del dispositivo, de cualquier turno. Sin ticket: "No hay ticket para reimprimir." con sonido de error.
- `P` con ticket en curso reimprime el anterior sin tocarlo; en modo "nunca" también reimprime.
- Reimpresión con línea "REIMPRESIÓN" y fecha original; se audita `TICKET_REIMPRESO` sin PIN. La primera impresión no se audita.
- Primero el pulso, después el ticket.
- 48 columnas fuente A (configurable), descripción en hasta dos líneas, corte parcial.
- `3 x $1.000,00`; `0,350 kg x $8.000,00/kg`; solo ítems activos; `dd/mm/aaaa hh:mm`; `Ticket Nº 123`; `Operador: Dueño`.
- Fiado: saldo después de la venta. Cualquier pago con efectivo abre el cajón.
- `POS_IMPRESORA` = ruta (por defecto `/dev/epson-pos`) o `falso` (archivo en la carpeta de datos); `make dev` usa `falso`.
- Prueba [Persona]: subcomando `pos-server prueba-impresora` (áéíóúüñÑ¿¡º$, corte, sin pulso) más una venta real y `P`.
- Caracteres fuera de PC858: se reemplazan por `?`.

## Riesgos
- Un solo manejador por tipo: PC-3 también consume `VentaConfirmada`; que una falla de impresora no frene la facturación ni al revés.
- Reintento tras escritura parcial puede duplicar ticket o pulso.
- Permisos de `/dev/epson-pos` o CUPS: error claro sin trabar la caja.

## Investigación ESC/POS y usblp (2026-12-05)
Confirmado en guía de Epson o código fuente: `ESC t 19` = PC858 (repetir tras cada `ESC @`); 48 columnas fuente A de fábrica (42 según memory switch); corte solo parcial; cajón por pin 2 o 5 según el cajón, sin buzzer, pausa > 4× el pulso entre pulsos; QR nativo soportado; usblp admite un solo abridor (`EBUSY`) y una escritura bloqueante espera sin límite con la impresora offline; en modo no bloqueante `close` cancela lo no enviado, así que hay que esperar el drenaje (escritura de largo cero por `SyscallConn`) con `SetWriteDeadline`; udev sobre `usbmisc`, `04b8:0e15` en clase impresora (en clase vendor no aparece `/dev/usb/lp0`).
No confirmado (probar en la real): bytes exactos de los comandos básicos, tiempos del pulso, pulso sin imprimir, pulso encolado con la impresora offline, que `write` exitoso implique impreso, `DLE EOT` por usblp.

Fuentes: TM-T20II Technical Reference Guide rev. C (files.support.epson.com/pdf/pos/bulk/tm-t20ii_trg_en_revc.pdf); referencia ESC/POS de Epson (download4.epson.biz, vía buscador); `drivers/usb/class/usblp.c` del kernel; `os/file_unix.go` de Go 1.27.4.
