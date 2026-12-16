# Diseño — T-PC5-05 Visor cliente (`/visor-cliente`)

Bocetos en `../pos-rediseno/bocetos/T-PC5-05/project/` (generados con `gen/gen.py`), PNG en `render/`. **Para aprobar.**
Render: `make lienzo FRONTEND=<repo>/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-05 PANTALLAS="…"`.

## Artboards (10)
| Artboard | Estado | Resolución |
|---|---|---|
| `VisorVacio`, `VisorVacio1920` | `vacio` | 1366×768, 1920×1080 |
| `VisorEnCurso`, `VisorEnCurso1920` | `en_curso`, pocos ítems | las dos |
| `VisorListaLarga` | `en_curso`, 14 líneas (se ven las últimas 9) | 1366×768 |
| `VisorQR`, `VisorQR1920` | `esperando_pago` con `cobro_qr` (monto = total) | las dos |
| `VisorQRParte` | igual, QR por una parte (pago mixto) | 1366×768 |
| `VisorPagado` | `cobro_visor` con estado `Aprobado` | 1366×768 |
| `VisorSinConexion` | WebSocket caído | 1366×768 |

## Base y patrones
- Base: `Main` / `Caja1920` (tarjeta del ticket, filas, último ítem `destacado`, escala en `em`: base 16 px y 20 px desde 1600 de ancho), `CobroQR` (círculo «…» y título de espera), `CajaVacia` (recuadro de éxito), `CajaSinRed` (ámbar «!»).
- Guía: §1.1 colores (`fondo`, `superficie`, `suave`, `borde`, `destacado`, `info-*`, `exito-*`, `aviso`), §2.2 ticket de la caja, §3 avisos y estado de espera, §4 «Menos texto». Sin sombras, sin botones, sin teclas.
- Combinación nueva (no está en el lienzo): panel «Total» de 34em a la derecha, 96 px / 800 en `tinta` sobre blanco. No es verde porque no es un botón de cobrar (§5). Filas del ticket a 24 px (la caja usa 17) para leer a 1–2 m.

## Decisiones
- Dos columnas fijas en todos los estados con ticket: la lista no se mueve cuando aparece el aviso del QR.
- Lista: hasta 9 filas (11 en 1920) se llena de arriba hacia abajo, como decidió el Dueño para la caja; con más, solo las últimas, enteras y estiradas hasta llenar; sin barra. La cabecera dice el total de artículos.
- Detalle de fila derivado del contrato: cantidad entera > 1 → «3×» y «$1.100 c/u»; cantidad con fracción → «0,250 kg × $12.000/kg».
- QR: el aviso lleva monto solo si `cobro_qr.monto_centavos` ≠ `total_centavos` (no repite el total).
- `Vencido`, `Cancelado` y `Rechazado` no tienen pantalla: se quita el aviso y queda el estado que diga `ticket_visor`. `Creado` y `Timeout` se ven igual que esperando.
- Pagado dura unos segundos (propuesta: 5 s o hasta el próximo `ticket_visor` con ítems) y pasa a vacío.
- Sin conexión reemplaza todo: no se dejan importes viejos a la vista del cliente. Propuesta: mostrarla recién a los 5 s sin WebSocket.

## Textos
- Del maestro (RF-52, HU-13, CP-16), tal cual: «Escaneá el QR de la caja». De la entrada: «¡Bienvenido!».
- Propios del boceto: «Total», «Importe», «N artículos», «¡Gracias!», «Pagaste $12.300», «Sin conexión», «Reconectando…».

## Preguntas para el Dueño
1. ¿Qué monitor tiene el visor (tamaño y resolución)? Con eso se ajusta la letra; hoy escala como la caja.
2. ¿Va el nombre del comercio en el vacío? Hoy ninguna ruta que el visor pueda leer lo entrega: sería un dato nuevo del contrato.
3. Descuentos, recargos y ofertas: el contrato solo trae ítems y total. Con un descuento, la suma de las filas no da el total. ¿Se agrega una línea al contrato o alcanza el total?
4. El contrato no dice si un ítem es pesable: se deduce por la fracción (1,000 kg justo se vería como 1 unidad). ¿Alcanza?
5. Pagado y sin conexión: ¿van los 5 s propuestos?
