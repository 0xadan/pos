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
