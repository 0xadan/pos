# Plan — T-DIS-03 Aplicar el diseño Mostrador al cobro y sus medios

Estado: **borrador (a aprobar por el Dueño)**. **Supuesto:** el Dueño acepta las 6 recomendaciones de `01-analisis.md` §4 (1a lista fija sin medio elegido al abrir; 2a esperas como ventana aparte tras confirmar; 3a atajos con Alt y textos de hoy; 4a sin teclado numérico, a `docs/ideas.md`; 5a fiado con tres cifras, sin «Cambiar»; 6a cobro de cuenta solo marco y estilo). Se confirma en la parada; la tanda 0 no depende de ninguna.

## Resumen (lo que ve el Dueño)
El cobro pasa al estilo «Mostrador»: ventana grande en dos columnas (medios a la izquierda, siempre visibles; detalle del medio a la derecha), botón verde con el monto, vuelto enorme, billetes grandes, esperas de QR/transferencia/Point con ícono de estado, y los atajos ocultos hasta mantener Alt. Nada cambia en qué se cobra, cuándo se llama a Mercado Pago o ARCA, ni en las validaciones. 7 tandas, un commit cada una.

## Reglas de todas las tandas
- **Solo presentación.** No se tocan backend, API, `config/atajos.json`, `stores/cobroCaja*`, `lib/tramosCobro`, `lib/fiscalCobro`, `teclado/`, ni `alTeclearModal`, `crearGuardaRafaga`, `enfocar()`, `data-campo`/`data-tramo`/`data-texto-libre` ni `ErrorCobro.selector`. Mismo orden audio → mensaje → foco.
- **Testids conservados todos** (lista de `01-analisis.md` §7); textos de hoy conservados («Cobrar venta», «Efectivo recibido», «Pasar a Manual», «Cancelar cobro», «Volver», «Mercado Pago no responde»). Los atajos pasan a `<kbd>` ocultos: el único cambio de las specs es el nombre accesible sin «(Enter)», «(Esc)», «(P)», «F5 ·», «1 ·» (~25 usos, ~10 specs), preferentemente vía constantes en `e2e/ayudas.ts` / `caracterizacion-ayudas.ts`.
- **CSP** (`default-src 'self'`): nada de `style=`/`style:`; estilos del lienzo → clases Tailwind arbitrarias en `em` (px ÷ 16) y mapas de clases por estado.
- Botones y opciones nuevas: `tabindex="-1"` + `onmousedown` con `preventDefault` (el foco no sale de «Efectivo recibido», RN-15). Controles ≥ 44 px (56 en lista y billetes, 60 en el pie).
- Cuenta de cobro y terminal siguen siendo `<select>` (con estilo de 52 px): las píldoras rompen `selectOption` y el `data-campo`; van a `docs/ideas.md`.
- Paneles nuevos = componentes de presentación con props + callbacks (tipos en `cobro/propsCobro.ts`); nunca mutan props. **`ModalCobro.svelte` no pasa de 574 líneas de `<script>`** (hoy 574) y el marcado baja de ~700 a < 250.
- Sin `backdrop-blur`, transiciones ≤ 150 ms, sin dependencias nuevas.

## Tandas
**Tanda 0 — tokens y raíz del modal (sin cambio visible).**
| Archivo | Cambio |
| :--- | :--- |
| `frontend/src/app.css` | `--color-foco-halo` (#c9d8f2), `--color-velo`, `--radius-modal` (16), `--shadow-modal` (doble); `.caja` y `.aro-foco` ya sirven como raíz |
| `components/cobro/MarcoCobro.svelte` (nuevo) | Velo + diálogo (`role="dialog"`, nombre por `aria-labelledby`), raíz `caja aro-foco sin-teclas/con-teclas`, cabecera 4,5 em con título y ✕ 3 em, cuerpo con scroll interno, ranura de pie fijo 5,5 em; instancia propia `crearTeclasVisibles()` (sin tocar el store global: se engancha Alt/blur en la raíz, no consume eventos). Nadie lo usa todavía |
Línea base: `make capturas-diseno` ×2 (`../pos-rediseno/t-dis-03/antes-1`, `antes-2`), `caracterizacion-latencia`, `gzip` del JS. Criterio: `comparar-capturas` sin diferencias.

**Tanda 1 — marco y dos columnas.** `ModalCobro.svelte` usa `MarcoCobro` (65×43 em, panel desplazable, pie siempre visible a 1366×768). `CobroSelector.svelte` → lista fija de 260 px (`cobro-selector`, `medio-*`, nota «Sin cuenta» / «(Deshabilitado)» / «(Sin cliente asignado)» como texto, `aria-pressed`); con `paso === 'selector'` el panel muestra el mensaje de hoy; tocar otro medio en el detalle = `volverASelector()` + elegir (mismo efecto que «Cambiar medio», que queda). Lógica de la lista en `lib/listaMedios.ts` (nuevo, puro: elegido/deshabilitado/nota por medio según paso, tramos, `enviando`). `CobroPie.svelte`: botón verde «Confirmar» + monto (`boton-confirmar-cobro`, `cobro-total` adentro, `cobro-total-con-recargo` debajo), «Confirmar e imprimir» solo con impresión «preguntar», «Confirmar a mano», ✕ = Cancelar con `<kbd>Esc</kbd>`. Specs: `caja-cobro`, `validacion-cobro`, `caracterizacion-cobro-errores`, `ayudas.ts` (nombres sin atajo).

**Tanda 2 — efectivo.** `cobro/PanelEfectivo.svelte` (nuevo): campo de 4,5 em con cifra 2,5 em, foco 2,5 px + halo, billetes 2×3 de 3,5 em (`<kbd>F5</kbd>`…, Justo, Borrar), vuelto verde 3 em (`cobro-efectivo`, `cobro-vuelto`). El vuelto sigue saliendo de `tramosCobro` (no se mueve). Specs: `caja-cobro`, `caracterizacion-rafaga` (solo si cambia el nombre del billete).

**Tanda 3 — transferencia, QR, tarjeta y sus esperas.** `cobro/PanelTransferencia.svelte`, `PanelQR.svelte`, `PanelTarjeta.svelte` (nuevos; alias/CVU, select de cuenta, marca/cuotas/recargo/lote/cupón/últimos 4, `cobro-tarjeta-recargo|total`, avisos `aviso-*-manual`, `aviso-transferencia-candidata`). `cobro/EstadoEspera.svelte` (nuevo: círculo de estado con ícono + título + texto + 2 botones) usado por `EsperaQR.svelte`, `EsperaTransferencia.svelte`, `EsperaPoint.svelte` sobre `MarcoCobro`; conservan cuenta regresiva, «Verificar/Revisar ahora», lista de transferencias con ↑↓, `espera-resto`, mensajes de MP. Tono/ícono por estado en `lib/estadoVisualEspera.ts` (nuevo, puro). Specs: `cobro-qr`, `cobro-qr-serie`, `cobro-point`, `transferencia-automatica`, `caracterizacion-dedupe-qr` (solo nombres de botón sin atajo).

**Tanda 4 — fiado y lo fiscal del cobro.** `cobro/PanelFiado.svelte` (nuevo): tarjeta del cliente con iniciales, «Debe hoy / Esta compra / Va a deber», banda «Dentro del límite. Le quedan…» o `cobro-alerta-limite` (PIN), «Sin tope»; cifras desde `lib/cifrasFiado.ts` (nuevo, centavos enteros con `formatearPantalla`, coherente con `superaLimiteFiado`). `cobro/CobroReceptor.svelte` (nuevo: `bloque-receptor`, `receptor-fijado`), restyle de `selector-cuit-factura`, `aviso-rubro`, `CobroAvisosTope`, `CobroPin`. Specs: `validacion-cobro`, `caja-cobro` (nombres).

**Tanda 5 — mixto y estados vencido / rechazado / sin conexión.** Tramos (`tramos-cobro`, `tramo-cobro`, «Quitar») restyle; `CobroSumar` → botón punteado «+ Pagar una parte con otro medio» que despliega `sumar-medio-*`; recuadro «Ya pagado / Falta» en la columna izquierda con `cobro-ya-cobrado`, `cobro-restante`. Estados de las esperas con ícono ámbar «!» (vencido, MP no responde) y rojo «✕» (rechazado), textos de hoy. Specs: `cobro-mixto-digital`, `ajustes-devoluciones` (nombres).

**Tanda 6 — cobro de cuenta (`ModalCobroCC.svelte`).** Sobre `MarcoCobro` (56×39 em), tarjeta del cliente, «Monto a cobrar» grande, pie con botón verde con monto; conserva todos los campos, `cc-medio`/`cc-cuenta` como `<select>`, `cobro-cc-vuelto`, receptor y `cobro-cc-resultado` con WhatsApp. Specs: `cobro-cc-receptor` (nombres).

**Estimación:** 3,5 a 4,5 sesiones; cada tanda deja el cobro usable.

## Criterio por tanda
`make test`, `make lint`, `make test-e2e SPEC="e2e/<specs de la tanda>"` + `caracterizacion-*.spec.ts` en verde (en la tanda 6, `make test-e2e` completo); `make capturas-diseno` + `comparar-capturas`: **idénticas salvo cobro, esperas y cobro de cuenta**; latencia de `Espacio` → modal pintado ≤ línea base; `gzip` del JS ≤ +5 % sobre la línea base de T-DIS-03; `wc` del script de `ModalCobro.svelte` ≤ 574.

## Plan de pruebas
- **Vitest nuevos:** `lib/listaMedios.test.ts` (sin medio al abrir, elegido, deshabilitado con nota, bloqueada con `enviando`/PIN/mixto), `lib/cifrasFiado.test.ts` (Va a deber, Le quedan, límite 0 = Sin tope, igual al límite, supera; coincide con `superaLimiteFiado`; centavos grandes), `lib/estadoVisualEspera.test.ts` (cada estado de QR/Point/transferencia → tono, ícono y texto, nunca solo color). `tramosCobro`/`fiscalCobro` no cambian: sus pruebas siguen igual.
- **Playwright nuevo `e2e/cobro-diseno.spec.ts`** (1366×768 y 1920×1080): todos los controles del cobro ≥ 44 px; lista de medios visible en todos los pasos; botón Confirmar con el monto formateado; pie visible sin scroll con receptor + aviso de rubro + mixto; atajos ocultos sin Alt, visibles con Alt y ocultos al soltar, sin romper `F5`, `J`, `Enter`, `Esc`; ráfaga del lector en el cobro ignorada con sonido de error y valores sin cambio (RN-15); foco en «Efectivo recibido» tras tocar billete, Justo, Borrar o medio; ✕ cancela y vuelve a la caja.
- Specs existentes: solo selectores/nombres, cada cambio justificado en `03-implementacion.md`; ningún valor de negocio esperado cambia.

## Riesgos
- Nombre accesible de botones con `<kbd>` oculto: cambia el nombre → specs por constante, no por lógica.
- Escala: el modal vive fuera de `.caja` de `CajaPC`; `MarcoCobro` trae su propia raíz o todo `em` sale mal.
- Alt dentro del modal: instancia local, sin `preventDefault`; si choca con algún atajo, se apaga y se anota.
- 688 de 768 px de alto: scroll interno del panel; probado en la spec nueva.
- Mover marcado puede reordenar efectos (foco tras error): las 8 `caracterizacion-*` lo vigilan.
- Descartado: espera dentro del modal (cambia ciclo de vida y llamadas), píldoras de cuenta (rompe `select`), teclado numérico (función nueva).

## Revisores previstos (F4)
`revisor-caja` (foco, lector, Alt, flujos), `revisor-alcance` (solo visual, textos y testids), `revisor-rendimiento` (latencia del modal y `gzip`), `revisor-pruebas` (se extraen `listaMedios` y `cifrasFiado`, que tocan dinero).
