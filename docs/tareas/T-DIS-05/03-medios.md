# T-DIS-05 — Tanda 5 «cobro-medios» (transferencia, QR, tarjeta y esperas)

Rama `t-dis-05-medios` (worktree aparte). Lado a lado en `pos-rediseno/t-dis-05/t5/lado-<Pantalla>.png` (6 pantallas).

## Qué cambió
- **Esperas dentro del marco del cobro** (11.1, 12.2, 17.3): `EsperaQR`, `EsperaTransferencia` y `EsperaPoint` siguen siendo las mismas ventanas, con el mismo momento de apertura y las mismas llamadas (excepción c), pero se dibujan con `cobro/MarcoEspera.svelte` (nuevo): diálogo «Cobrar» 65 × 43 em, `cobro/MediosEspera.svelte` (nuevo, lista bloqueada con el medio marcado con `aria-current`) y pie «Cobrar e imprimir» + gris «Esperando $X…» / «No cobrado» (`espera-pie`; `qr-monto`/`transf-monto`/`point-monto` quedan dentro del pie).
- `EstadoEspera`: recuadro gris que llena la columna, ícono de 64 px (antes ~112 px: 11.7, 12.6, 13.3), título 24 px, texto 16 px `#3A3D40` (también en el rechazo: 17.4), botones en una fila (14.3, 18.2). Cuenta regresiva («Vence en m:ss» / «Buscamos hasta HH:MM») como línea chica y «Revisar ahora» como botón secundario al lado (decisión 9).
- `lib/estadoVisualEspera.ts`: títulos, textos y botones del lienzo (`textoBotonEspera`, `botonesEspera`, `pieEspera`); sin red (`sinConexion` sin `revisarPago`: con pago a revisar Mercado Pago sí contestó) el título es «Mercado Pago no responde» y «Revisar ahora» pasa a «Reintentar» en la fila. Sin «La factura se hace sola» ni «Sin internet». Vitest reescrito (25 casos).
- Mensaje de Mercado Pago (`*-mensaje`, `role=status`): si repite el título, o en vencido/rechazado de Point y vencido de QR, queda `sr-only` (sigue para el lector de pantalla y las specs).
- **Cuenta en chips** (12.1, 14.1): `CampoCuentaCobro` con `role="radiogroup"`/`radio`, `aria-checked`, «✓», 52 px, rótulo «Cuenta que recibe» / «Cuenta que cobra» / «Terminal»; ← → cambian de chip; > 4 cuentas: `<select>` con el mismo rótulo. Cada chip es `<button value=id>`: `alElegirCuenta` de `ModalCobro` lee `ev.currentTarget.value` igual que con el select (sin tocar `ModalCobro`). En la espera de QR y Point los chips se ven bloqueados con la cuenta del intento.
- Paneles previos (`PanelQR`, `PanelTransferencia`, `PanelTarjeta`): `cobro/ResumenMedio.svelte` (nuevo) con el recuadro gris y el nombre del medio (integrado o Manual); transferencia «Por el monto exacto, al alias …»; tarjeta con cuotas/recargo o datos del cupón dentro. `CabeceraMedio` solo en mixto (por «Quitar»). `CampoMontoMedio` a 56 px.
- **«Elegir otro medio»** (13.2, 17.2) = el `volver` de siempre + abrir el cobro de nuevo (`onOtroMedio`), para que el texto del lienzo no prometa algo falso. Esc sigue volviendo a la caja.

## Fuera de mis archivos (mínimo, anotado)
- `views/CajaPC.svelte`: a las tres esperas se les pasa `cuentas={cobro.cuentas}` (chips bloqueados) y `onOtroMedio={() => void cobro.abrirModalCobro()}`. Nada más.

## Cierre tras el merge de main (segunda sesión)
- `elegirCuenta` (chips o select) y `cuentaElegida` pasaron a `e2e/ayudas.ts`; `e2e/ayudas-medios.ts` queda solo con lo de crear y limpiar cuentas. Usos arreglados en `validacion-cobro` (con `cuentaElegida` en vez de `toHaveValue`) y en las specs propias.
- `cobro-diseno`: el caso de paneles a 3 tamaños pasa a chips (≥ 52 px); el de Point sin conexión, a «Mercado Pago no responde» y «Cargar a mano». Se borraron «espera QR (tanda 3)» y «Point rechazado (tanda 5)»: los cubre `cobro-medios-diseno` (ícono, tono, `aria-hidden`, ≥ 44 px, vencido, rechazo). `cobro-qr`: texto «Que escanee el QR de la caja».
- `caracterizacion-cobro-errores`: un chip no se desmarca, así que «sin cuenta» se llega como en CP-28 (ninguna cuenta apta → nada preseleccionado, tocando solo `apta` en la respuesta de aptitud). Mensajes, foco y «sin POST» verificados igual que antes.
- Foco de los chips: el grupo ya no dibuja un recuadro alrededor de la fila (`sin-aro`); el foco se ve como halo en el chip elegido (prueba en `cobro-medios-diseno`).
- `cobro-medios-diseno` filtra en la página el listado de cuentas a las de cada prueba (el backend compartido trae cuentas de otras specs); así el caso de chips ya no se saltea.
- Lado a lado regenerados con el marco de la pasada 4b: coinciden salvo las excepciones de abajo. Mixto con un tramo QR o transferencia: chips y pie sin desbordes.

## Diferencias que quedan (excepciones)
- Fondo detrás del diálogo: el lienzo pinta un marco opaco; la app usa el velo de `MarcoCobro` (otro carril).
- QR y Point esperando: el lienzo muestra siempre «Ya pagó: cargar a mano» / «Cargar a mano»; la app lo muestra solo cuando lo habilita RN-14/RF-77 (sin conexión, acción pendiente, 429 de 60 s). Regla.
- Point: línea «Terminal TERM-1 · 1 cuota» (RF-53) bajo el texto. Regla (g).
- Sin respuesta: el pie sigue «Esperando $X…» (el cobro no terminó; «No cobrado» sería falso) y hay «Cancelar el QR» además de «Reintentar» y cargar a mano. «Sin internet» → «Mercado Pago no responde» (decisión 4 / 18.1). El lienzo dibuja transferencia caída; el falso no la tiene y se comparó con QR caído (18.3).
- Datos: nombres de cuenta, total ($1.500 vs $23.200).

## Pruebas
- Vitest: `lib/estadoVisualEspera.test.ts` reescrito; suite completa en verde.
- e2e nuevo `e2e/cobro-medios-diseno.spec.ts` (chips/select, las cuatro esperas, vencido con «Elegir otro medio» que vuelve al cobro, sin red) + ayuda `e2e/ayudas-medios.ts`.
- Specs propias actualizadas solo en textos de botones y en `elegirCuenta` (nada de lo que verifican): `cobro-qr`, `cobro-qr-serie`, `cobro-point`, `transferencia-automatica`, `caracterizacion-dedupe-qr`.
- Cierre: vitest 3253, `make lint` en verde; e2e de las 31 specs que abren el cobro en 3 corridas (86 + 115 + 196 pasadas; las fallas de las dos primeras, arregladas y vueltas a correr en la tercera).
