# T-DIS-03: implementación

## Tanda 0
- `frontend/src/app.css`: tokens `--color-foco-halo` (#c9d8f2), `--color-velo`, `--radius-modal` (16 px), `--shadow-modal` (del lienzo).
- `frontend/src/components/cobro/MarcoCobro.svelte` (nuevo, sin uso): velo + diálogo, cabecera 4,5 em, ✕ 3 em, cuerpo con scroll, pie fijo 5,5 em, `crearTeclasVisibles()` propio.
- Desvío: el lienzo no define velo; `--color-velo` = `rgb(15 23 42 / 0.5)` (igual al `bg-slate-900/50` de hoy).

## Tanda 1 — pruebas (rojas, escritas antes del código)
| Archivo | Qué prueba | Rojo hoy porque |
| :--- | :--- | :--- |
| `frontend/src/lib/listaMedios.test.ts` (Vitest, 22 casos) | `listaMedios({paso, medios, enviando, fiadoEnabled, cliente, cuentas})` → 5 ítems `{medio, testid, etiqueta, atajo, elegido, deshabilitado, nota}`; `accionAlTocarMedio(paso)` → `'elegir'` (selector) o `'cambiar'`. Casos: sin elegido al abrir, elegido por paso/mixto/PIN, «Sin cuenta», «(Deshabilitado)», «(Sin cliente asignado)», nombre del cliente, `enviando` | el módulo `lib/listaMedios.ts` no existe |
| `frontend/e2e/cobro-diseno.spec.ts` (11 tests, 1 `fixme`) | lista visible al abrir y en el detalle (`aria-pressed`), botón verde con `cobro-total` adentro, pie sin scroll a 1366×768 y 1920×1080, alturas (lista ≥ 56, pie ≥ 60, resto ≥ 44), `kbd` con Alt, lector ignorado, tocar otro medio, ✕ | 8 fallan: no hay `aria-pressed`, la lista desaparece en el detalle, `cobro-total` está en la cabecera, el botón mide 50 px, `kbd` siempre visible, no existe `marco-cobro-cerrar` |
| mismo archivo | «sin cuenta deshabilitado con nota» y «lector ignorado, foco en Efectivo recibido» | pasan hoy: son guardas de regresión (RN-15, ADR 0028) |
| mismo archivo, `test.fixme` | billetes/Justo/Borrar ≥ 56 px y foco intacto | tanda 2 (`PanelEfectivo`) |

- Specs existentes (caja-cobro, validacion-cobro, caracterizacion-cobro-errores): ninguna busca por nombre accesible un botón con atajo («Confirmar (Enter)», «Cancelar (Esc)», «e imprimir (P)»); usan `data-testid`. No hizo falta cambiar lógica; solo se actualizó el comentario del contrato de `caja-cobro.spec.ts`. En `ayudas.ts` quedaron constantes (`TESTID_CONFIRMAR_COBRO`, `TESTID_CERRAR_COBRO`, `NOMBRE_CANCELAR_COBRO`, `NOMBRE_CONFIRMAR_IMPRIMIR`) para las specs de las tandas siguientes.
- Supuestos a confirmar al implementar: ✕ del marco = `data-testid="marco-cobro-cerrar"`; en el selector el botón de confirmar no se exige (solo en el detalle); «Cambiar medio» y `sumar-medio-*` quedan fuera de la regla de 44 px (tandas 4–5); el test de ≥ 60 del botón «e imprimir» solo corre si ese botón existe (depende de `impresion_modo`).

## Tanda 1 — implementación
**Archivos:** `frontend/src/lib/listaMedios.ts` (nuevo, puro); `components/cobro/CobroSelector.svelte` (lista fija de 16,25 em, `aria-pressed`, nota y `<kbd>`, `onmousedown` con `preventDefault`); `components/cobro/CobroPie.svelte` (botón verde con `cobro-total` adentro, `cobro-total-con-recargo` a la izquierda, «Confirmar e imprimir» solo en el detalle, `<kbd>` ocultos); `components/cobro/MarcoCobro.svelte` (props nuevas: `dialogo` enlazable, `tamano`, `idTitulo`, `cuerpoLibre`, `cerrarDeshabilitado`, `onkeydown/onfocusin/onfocusout`; `<kbd>Esc</kbd>` junto a la ✕); `components/ModalCobro.svelte` sobre `MarcoCobro` (65×43 em), `itemsMedios` + `tocarMedio` (detalle: `volverASelector()` + elegir; tocar el medio ya elegido no hace nada).
**Script de `ModalCobro.svelte`:** 574 líneas (igual que la línea base; se compactaron 4 `import {…}` multilínea para hacer lugar).
**Resultados:** Vitest 90 archivos / 3107 en verde; `make lint` limpio; e2e `cobro-diseno` 10 + 1 `fixme` (tanda 2), `caja-cobro`, `validacion-cobro`, `caracterizacion-cobro-errores` verdes; grupo 1 (11 specs, 132 tests) verde; grupo 2 (12 specs, 63 tests) verde; `make lint` y Vitest se corrieron antes de los últimos retoques de specs (sin cambios de código desde entonces salvo `idTitulo`).
**Desvíos:**
- Sin pie propio de «Cancelar»: la ✕ del marco (`marco-cobro-cerrar`, aria-label «Cerrar») es Cancelar; se deshabilita con `enviando`. `CobroPin` conserva su «Cancelar (Esc)».
- El pie se ve también en el selector y en el PIN (con Confirmar deshabilitado) para que `cobro-total` esté siempre a la vista.
- Los botones del pie NO llevan `preventDefault` en `mousedown`: `caracterizacion-cobro-errores` exige que el clic en Confirmar deje el foco en el botón. Los de la lista sí.
- Billetes/Justo/Borrar: `min-h-11` (la spec nueva pide ≥ 44 px a todo botón visible; el rediseño a 56 px sigue en la tanda 2).
- `MarcoCobro` recibe `idTitulo="titulo-modal-cobro"`: `caracterizacion-atajos` observa `dialogo:titulo-modal-cobro`.
- Specs existentes ajustadas (solo nombre accesible, sin atajo): `cobro-qr`, `cobro-qr-serie`, `cobro-point`, `transferencia-automatica`, `caracterizacion-dedupe-qr` («Cobrar con QR/Point (Enter)», «Esperar transferencia (Enter)», «Confirmar (Enter)» → `getByTestId('boton-confirmar-cobro')`) y `configuracion` («Confirmar e imprimir (P)» → regex sin atajo). `caja-cobro.spec.ts` (ya tocada antes) sigue igual.
- Sin medir todavía: capturas, latencia y `gzip` (criterio de cierre de la tanda).

## Tanda 2 — efectivo
- `components/cobro/PanelEfectivo.svelte` (nuevo): campo «Efectivo recibido» 4,5 em con cifra 2,5 em y foco 2,5 px + halo `--color-foco-halo`, billetes 2×3 de 3,5 em con `<kbd>` (F5–F8, J) y Borrar, vuelto verde 3 em (`cobro-efectivo`, `cobro-vuelto`), monto y «Quitar» en mixto. Botones con `tabindex=-1` + `onmousedown` con `preventDefault`. Solo presentación: el vuelto sigue saliendo de `tramosCobro` vía `vueltoTextoDe`.
- `ModalCobro.svelte`: el bloque de efectivo (~110 líneas de marcado) se reemplaza por `<PanelEfectivo>`; script igual que la base (576 líneas con etiquetas, el import va en la línea de `CobroPie`).
- `e2e/cobro-diseno.spec.ts`: el `test.fixme` de billetes pasa a test (billetes ≥ 56 px, campo ≥ 60 px, vuelto visible, foco). Falló antes (44 px) y pasa ahora.
- Sin cambios en otras specs: los nombres accesibles ya no llevan «F5 ·» pero las specs usan regex por monto.
- Pendiente (no es de esta tanda): teclado numérico del lienzo (función nueva, descartado en el plan); columnas lado a lado quedan para el rediseño de columnas.

## Tanda 3 — transferencia, QR, tarjeta y sus esperas
**Pruebas primero (rojas):** `lib/estadoVisualEspera.test.ts` (12 casos: QR, Point y transferencia por estado → tono, ícono, título; rojo porque el módulo no existía); en `e2e/cobro-diseno.spec.ts`, 2 casos de paneles (1366×768 y 1920×1080: select de cuenta ≥ 52 px, todo control ≥ 44 px, campos de tarjeta Manual) y 1 de espera QR (ícono con `data-tono`, título, texto, cuenta regresiva, botones ≥ 44 px; al vencer, ícono «!» y «El QR venció», con vencimiento `PT30S`). Fallaban por altura y por no existir `estado-espera-*`.
**Archivos:** `lib/estadoVisualEspera.ts` (puro; `…` espera, `!` aviso = vencido / sin conexión / 429 / pago a revisar / ventana de transferencia terminada, `✕` error = rechazado; títulos de hoy); `components/cobro/` nuevos: `PanelTransferencia`, `PanelQR`, `PanelTarjeta` (con `MARCAS_SUGERIDAS`, que salió del script de `ModalCobro`), `CabeceraMedio`, `CampoMontoMedio`, `CampoCuentaCobro` (select 52 px, alias/CVU o terminal), `EstadoEspera` (círculo 4 em con ícono + título + monto + resto + texto + mensaje + error + botones de 48 px, `tabindex=-1` y `mousedown` sin foco). `EsperaQR`, `EsperaTransferencia` y `EsperaPoint` quedan sobre `MarcoCobro` (40–44 em, alto automático) conservando cuenta regresiva, «Verificar/Revisar ahora», lista con ↑↓ + Enter, `espera-resto`, mensajes de MP y todos los testids. `ModalCobro.svelte`: el marcado de los tres medios pasa a los paneles; script 574 líneas.
**Desvíos:**
- `MarcoCobro` suma la prop `testid` (para conservar `esperando-qr|point|transferencia` en el diálogo, que es quien toma el foco).
- Cabecera del marco de las esperas: «Cobro con QR» / «Cobro por transferencia» / «Cobro con tarjeta»; el título del estado es un `h3` del cuerpo (así el `heading` «Esperando el pago» de `cobro-qr` sigue siendo uno solo). La ✕ de las esperas hace lo mismo que Esc (`cancelar`, o `volver` en estado final); con `enviando` queda deshabilitada.
- Los paneles ya no tienen un color por medio (celeste, verde, índigo): una sola superficie, como el lienzo. Los colores del estado de la espera salen de `estadoVisualEspera` (tono), siempre con ícono y título.
- Sin cambios en specs existentes (los selectores por testid y texto siguen valiendo).
- Sin medir todavía: capturas, latencia y `gzip`.

## Tanda 4 — fiado y lo fiscal del cobro
- `lib/cifrasFiado.ts` (+ `.test.ts`, 8 casos): Debe hoy, Esta compra, Va a deber y Le quedan en centavos enteros; el «supera» sale de `superaLimiteFiado` (prueba de grilla contra ella). Límite 0 = Sin tope; justo en el límite no supera (Le quedan $0).
- `cobro/PanelFiado.svelte`: tarjeta con iniciales, tres cifras, banda «Dentro del límite. Le quedan…», `cobro-alerta-limite` (PIN), «Sin tope». Sin botón «Cambiar» (decisión 5). Monto fiado en mixto con `CampoMontoMedio` (mismo label «Monto fiado»). Testids nuevos: `cobro-fiado-cliente|debe-hoy|esta-compra|va-a-deber|dentro|sin-tope`.
- `cobro/CobroReceptor.svelte`: `bloque-receptor`, `receptor-fijado` y el botón «Identificar cliente»; el estado sigue en ModalCobro. Los labels pasaron a `<span>` dentro de `<label>` (el `em` de los campos salía del texto chico y medían 41 px).
- Restyle de `selector-cuit-factura`, `CobroAvisosTope` (`aviso-rubro`, `aviso-tope-cuit`) y `CobroPin` (botones ≥ 44 px, sin robar foco: `tabindex=-1` + `onmousedown` preventDefault).
- ModalCobro: se sacó el derivado `superaLimite` y el import de `superaLimiteFiado`; script 573 líneas (≤ 574).
- Spec nueva en `cobro-diseno.spec.ts` (fiado: cifras, banda, alerta, Sin tope, ≥ 44 px). Único ajuste propio: `getByRole('button', { name: 'Cambiar', exact: true })` porque «Cambiar medio» coincidía. Specs existentes sin cambios.
- Verificado: vitest 3127 en verde, `make lint` limpio, e2e (cobro-diseno, validacion-cobro, caja-cobro: 32 en verde; caja-modos, caracterizacion-cobro-errores/rafaga, cobro-cc-receptor, facturacion, cobros-recibidos-facturacion: 57 en verde).

## Tanda 5 — mixto y estados vencido / rechazado / sin conexión
**Pruebas primero:** en `e2e/cobro-diseno.spec.ts`, mixto a 1366×768 y 1920×1080 (botón punteado «+ Pagar una parte con otro medio» con `aria-expanded`, `sumar-medio-*` solo desplegado, dos `tramo-cobro` con «Quitar», todos los controles ≥ 44 px, el foco sigue en «Efectivo recibido») y dos esperas Point (token `TEST-point-caido-*` = ícono «!» ámbar con «Mercado Pago no responde»; `TEST-point-rechaza-*` = «✕» rojo con «Cobro rechazado en terminal»). El mixto falló antes (los `sumar-medio-*` estaban siempre a la vista). Las dos esperas ya pasaban: el ícono por estado (vencido, MP no responde, rechazado) salió en la tanda 3 con `EstadoEspera` + `estadoVisualEspera` (sus Vitest ya cubren cada estado); acá solo se agrega la prueba de punta a punta. Vencido ya estaba en la spec de espera QR.
**Cambios:** `CobroSumar.svelte` → botón punteado de 3 em que despliega los medios (3 em cada uno, `sumar-medio-*` conservados; se pliega al elegir), sin robar foco. `CobroSelector.svelte` recibe `pagado` (recuadro «Ya pagado» con `cobro-ya-cobrado` y «Falta» con `cobro-restante`) y un snippet `sumar`, abajo de la lista (columna izquierda, como el lienzo). `ModalCobro.svelte`: se saca el recuadro verde de la columna derecha y el `CobroSumar` de los tramos; se pasan a `CobroSelector`. Script ≤ 574 líneas (bajó).
**Desvíos de specs (selector legítimo):** `sumar-medio-*` ahora exige abrir el botón punteado: constante `NOMBRE_SUMAR_MEDIO` en `e2e/ayudas.ts`, usada en `caja-cobro`, `cobro-mixto-digital`, `caracterizacion-rafaga` y `caracterizacion-cobro-errores`. `cobro-mixto-digital.esperarReapertura` suma la aserción de que `cobro-ya-cobrado`/`cobro-restante` están dentro de `cobro-selector`. Textos «Ya cobrado»/«Falta cobrar» del recuadro viejo: ninguna spec los usaba; el recuadro nuevo dice «Ya pagado», «✓ Ya cobrado», «Falta» (lienzo). Sin «Sin internet» ni «La factura se hace sola» (decisión 3).

## Tanda 6 — cobro de cuenta (`ModalCobroCC.svelte`)
- `ModalCobroCC.svelte` pasa a `MarcoCobro` (56×39 em, ✕ del marco, Esc en `<kbd>`, `cerrarDeshabilitado` con `enviando`). Solo marco, colores y tamaños (decisión 6): se conservan todos los campos y desplegables (`cc-cliente`, `cc-medio`, `cc-cuenta` como `<select>`, marca/cuotas/lote/cupón, recibido, `cobro-cc-vuelto`, receptor, nota) y `cobro-cc-resultado` con WhatsApp.
- Tarjeta del cliente (`cc-cliente-tarjeta`: iniciales, nombre, `cc-cliente-debe` «Debe $…») con el `<select>` Cliente adentro; «Monto a cobrar» grande (2,5 em); pie con botón verde `cobro-cc-confirmar` («Cobrar deuda» + `<kbd>Enter</kbd>` + `cobro-cc-total`). Tras el cobro, el pie muestra «Cerrar (Esc)». Botones con `tabindex=-1` y `onmousedown` preventDefault.
- Desvío menor: se quitó el párrafo «Saldo pendiente: $…» (lo cubre «Debe $…» de la tarjeta; ninguna spec lo usaba).
- Pruebas: `e2e/cobro-cc-diseno.spec.ts` nueva (3 casos, fallaban antes). Ninguna spec existente cambió de selector.
- Verde: vitest (3127), `make lint`, e2e `cobro-cc-diseno`+`cobro-cc-receptor` (7), `caja-clientes`, `caja-cobro`, `facturacion`, `caja-diseno`, `cobro-diseno` (51).

## Corrección ronda 1
- `lib/listaMedios.ts`: la lista queda deshabilitada con ≥ 2 tramos y en el paso PIN (con 1 tramo sigue «Cambiar medio»). Casos nuevos en `listaMedios.test.ts` (incluida la guarda del selector) y en `estadoVisualEspera.test.ts` (transferencia Rechazado). e2e en `cobro-diseno.spec.ts` (mixto y PIN con «Volver»).
- `cobro-cc-diseno.spec.ts`: valores exactos ($1.234,50, vuelto $765,50, resultado). `ModalCobroCC`: restituido «Saldo pendiente».
- Nota de la lista a 0,8125 em; `setInterval` de las tres esperas a 1000 ms (la cuenta regresiva muestra segundos enteros).
- `test.skip` de `cobro-diseno.spec.ts` reemplazado por un `page.route` que devuelve cero cuentas.
- Desvío: los imports de `ModalCobro.svelte` no se reformatearon; el script pasaría de 574 líneas (573 hoy, 622 reformateado).
