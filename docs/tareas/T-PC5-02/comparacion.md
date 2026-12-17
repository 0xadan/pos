# Comparación lado a lado — T-PC5-02 «Publicar» (disenador, trabajo C, 2026-12-17)

Referencia: `../pos-rediseno/almacen/render/Publicar*.png` y `Pieza*.png` (copiados a `../pos-rediseno/T-PC5-02/ref/`).
App: `../pos-rediseno/T-PC5-02/app/` (1366×768 y el canvas exportado de cada pieza, 1080×1350 y 1080×1920); pares en `pares/`.
Capturas con una spec temporal (`../pos-rediseno/T-PC5-02/capturas.spec.ts.txt`, no versionada) con los mismos datos del dibujo
(yogures, combo hamburguesas, picada para dos); la foto es un cuadrado rojo de prueba. La picada usa productos normales con el
nombre «200 g de …» porque el backend no admite pesables en un combo.

No se cuentan (aceptadas por el Dueño delegado): colores de `paleta.ts`, foto real, vigencia sin punto, nombre tal cual la API,
combo/grilla sin foto, combo de 3+ en fila, estados sin dibujo. Tampoco la letra: el render del dibujo usó Adwaita Sans con
cifras tabulares y la app Inter (ADR 0076); el canvas no tiene cifras tabulares (precios 1–2 % más angostos).

**Veredicto: CAMBIOS REQUERIDOS** (3 importantes, 5 menores).

| # | Clase | Artboards | Diferencia | Dónde | Esperado |
| :- | :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | PublicarBorrador, Finalizada, SinPortapapeles, SinInternet | Con el aviso arriba la vista previa sigue de 352×440 y se sale 4 px por arriba y por abajo del panel (432 de alto). En el dibujo se achica a 304×380 y queda centrada con 26 px de aire. | `ModalPublicar.svelte:209` (`h-[27.5em]` fijo) | Alto = el menor entre 27.5em y el panel menos 3.25em (p. ej. sumar `max-h-[calc(100%-3.25em)]` y `min-h-0` en el panel de la línea 202): 440 sin aviso, 380 con aviso; Estado 248×440. |
| 2 | IMPORTANTE | los 8 con plantillas | Botones de plantilla de 59,5 px (dibujo 56): «Fin de semana» termina 14 px más abajo (503 contra 489). Relleno y separación del ícono 14,9 px (dibujo 14). | `ModalPublicar.svelte:188` (`h-[3.5em]`, `gap-[0.875em]`, `px-[0.875em]` sobre letra de 17) | `h-[3.2941em] gap-[0.8235em] px-[0.8235em] rounded-[0.7059em]` (56, 14, 14 y radio 12 a 17 px). |
| 3 | IMPORTANTE | PiezaSinFotoPosteo | Dibujo: nombre en 3 renglones de 78 px dentro del disco («2 Tregar / Yogur Bebible / 900 ml», paso 92) y **sin** título sobre el precio. App: 2 renglones de ~64 px y el título repetido abajo. | `pieza.ts:152` (ancho `2*r-120`, 2 renglones por `ajuste.ts:40`) y `pieza.ts:102-105` | Disco: hasta 3 renglones a 78 px (ancho útil ~`2*r-40`), recién después achicar; con un ítem sin foto no dibujar el título de `precioYBanda`. |
| 4 | MENOR | PiezaCombo*, PublicarCombo | El «+» es una letra (más chico y fino); en el dibujo son dos trazos de 52×12 con puntas redondas. | `pieza.ts:180` | Dos `rect` blancos de 52×12 y 12×52, radio 6, centrados en el círculo (escalados con `rm/54`). |
| 5 | MENOR | todas las piezas | El tachado de «Antes» arranca ~8 px a la izquierda del «$»: se mide con peso 800 y el precio se pinta con 700. | `pieza.ts:117` (`medir` de `lienzo.ts:19`) | Medir con el peso del texto (700) para que la raya mida lo mismo que el importe. |
| 6 | MENOR | PublicarCopiado, PublicarSinInternet | «✓ Publicada el dd/mm hh:mm» sale 9 % más angosta (191 contra 210 px): faltan las cifras tabulares (`.num` en el dibujo). | `ModalPublicar.svelte:226` (`Insignia`) | Cifras tabulares en esa insignia (`tabular-nums`). |
| 7 | MENOR | PublicarNoCarga | «Reintentar» queda a 8 px del borde derecho del aviso (dibujo 4). Es el relleno de `AvisoGestion` (`pr-[0.5em]`), compartido con otras pantallas. | `components/gestion/AvisoGestion.svelte` | Dejarlo (componente compartido) o `pr-[0.25em]` solo cuando hay acción; decide el Dueño delegado. |
| 8 | MENOR (pregunta) | PublicarCombo | Texto del dibujo: «¡Oferta! Combo hamburguesas a $6.900»; la app: «¡Oferta! Combo hamburguesas» (el título no trae el precio). | backend (`texto_propuesto`) | No se toca: decisión 3 del Dueño («¡Oferta! <título>» + vigencia). Queda como pregunta: ¿sumar «a $precio» cuando el título no lo trae? |

OK sin diferencias propias: `Publicar`, `PublicarEstado`, `PublicarCopiado` (salvo 2 y 6), `PiezaUnicaPosteo/Estado`,
`PiezaFindePosteo/Estado`, `PiezaGrillaPosteo/Estado`, `PiezaComboPosteo/Estado` (salvo 4 y 5): marco 1100×700, cabecera,
segmentado, panel, campo de texto, pie, botones copiados, sello, disco, onda, precio, píldora y banda coinciden en posición y color.

## Ronda 2 (2026-12-17, sobre `3a49c1ed`)

Misma spec temporal y mismos datos; capturas en `../pos-rediseno/T-PC5-02/app-r2/`, pares en `pares-r2/` (la ronda 1 queda en `app/` y `pares/`).
Medido en píxeles contra `ref/`.

**Veredicto: APROBADO con 2 menores** (ningún importante abierto).

| # ronda 1 | Estado | Medición |
| :- | :--- | :--- |
| 1 | OK | Con aviso (Borrador, Finalizada, SinPortapapeles, SinInternet): vista previa 304×380 en y 219–599, panel 196–622, igual al dibujo. Sin aviso 352×440; Estado 248×440. |
| 2 | OK | Bordes de los cuatro botones de plantilla en las mismas filas que el dibujo (Publicar, Borrador, Combo): 56 px, «Fin de semana» termina en 489. |
| 3 | OK | Disco con 3 renglones a 78 px (filas 250–435, 450–527, 546–…; dibujo 250–436, 450–528, 545–…) y sin título sobre el precio. |
| 4 | MENOR (queda) | El «+» ya son dos barras, pero miden 52 de punta a punta; en el dibujo el trazo de 52 lleva puntas redondas y mide 64 (508–572 contra 514–566). La indicación de la ronda 1 decía 52: el error fue de la comparación. `pieza.ts:190-191` → `x: cx - 32, ancho: 64` y `y: cy - 32, alto: 64`, escalados con `Math.min(54, rm) / 54` (hoy no escalan y con 3+ productos `rm` puede bajar a 24). |
| 5 | OK | Tachado 813–1016 sobre un importe de 816–1013 (3 px por lado; dibujo 4 y 3). |
| 6 | OK | Insignia «✓ Publicada el…» 205 px (dibujo 210, antes 191); los 5 px que quedan son de la letra (Inter contra Adwaita). |
| nuevo | MENOR | La píldora «Ahorrás $…» cambió de ancho sin que se pidiera: antes 286 (única, finde), 286 (combo) y 328 (grilla), igual al dibujo (`34 + 21 × letras`); ahora 280, 284 y 312. `pieza.ts:128` (`Math.ceil(medir(rotulo, 36, 800)) + 34`). Para igualar el dibujo, volver a `34 + 21 * rotulo.length`; si el cambio fue a propósito (relleno parejo de 17 px con Inter), lo acepta el Dueño delegado. |

7 y 8 de la ronda 1 siguen como estaban (decisión del Dueño delegado; no se pidieron).

Mirada general: `Publicar`, `PublicarEstado`, `PublicarBorrador`, `PublicarCombo`, `PublicarCopiado`, `PiezaSinFotoPosteo` y `PiezaComboPosteo` sin
diferencias nuevas; entre rondas solo cambió lo corregido (plantillas, vista previa, «+», tachado, píldora, insignia). `PublicarNoCarga` quedó idéntica.
