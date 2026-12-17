# Comparación lado a lado — T-PC5-05 Visor del cliente (F4, disenador, 2026-12-17)

Referencia: `../pos-rediseno/almacen/project/Visor*.dc.html` (10). App: `#/visor-cliente` con Vite y `/api` + `/ws` simulados por Playwright (sin backend), mismo estado, datos y resolución. Pares en `../pos-rediseno/T-PC5-05/comparacion/{referencia,app}/`. Además de mirar los PNG se compararon caja por caja posición, tamaño, color, peso y letra de cada elemento.

**Veredicto: CAMBIOS REQUERIDOS** (una sola causa, un bloqueante).

## Por artboard
| Artboard | Resultado |
|---|---|
| VisorVacio, VisorVacio1920 | OK (idénticos al píxel salvo la letra, ver M3) |
| VisorEnCurso, VisorEnCurso1920 | Diferencia (B1) |
| VisorListaLarga | Diferencia (B1): 9 filas, bien; cabecera y renglones corridos |
| VisorQR, VisorQR1920, VisorQRParte | Diferencia (B1) en lista y «Total»; el aviso azul, idéntico |
| VisorPagado | Diferencia (B1, M2) |
| VisorSinConexion | Diferencia (B1) |

Colores, radios, bordes, anchos (panel 34em), tamaños y pesos de letra, textos y orden: iguales en los 10.

## Bloqueante
**B1 — Interlineado.** `frontend/src/views/VisorCliente.svelte`, contenedor raíz: hereda `line-height: 1.5` (base de Tailwind); el dibujo usa `line-height: normal` (≈1,21). Corrección: `leading-[normal]` en la raíz (no `leading-normal`, que en Tailwind es 1,5). Efectos medidos (app → esperado):
- Cabecera «N artículos / Importe»: 47,4 → 43,4 px (59 → 53 en 1920); la lista arranca 4 px (6 px) más abajo.
- Fila de dos líneas: 76 → 72 px (94,8 → 90 en 1920); el detalle chico queda 6,5 px más lejos del nombre (interlínea 36/27 → 29/21 px).
- **1920×1080 con lista larga: entran 10 filas y el plan fija 11** (alto útil 989 → 995 px; `capacidadFilas` da 10).
- «Total»: 48 → 39 px de alto; rótulo 4,5 px más arriba e importe 4,5 px más abajo (5,5 px en 1920).
- Pagado: «Pagaste $12.300» 60 → 49 px; recuadro verde 392 → 381 px de alto.
- Sin conexión: «Reconectando…» 48 → 39 px; el bloque sube 4,5 px.
Después de corregir: revisar que `ALTO_FILA_EM = 4.5` siga dando 9 y 11 filas (con el interlineado del dibujo da 9,7 y 11,05).

## Menores
- **M1** `frontend/src/components/visor/FilaVisor.svelte`: `border-[#ede6d8]` (hex suelto) → `border-superficie-2` (mismo color, token de `@theme`). No cambia la imagen.
- **M2** Pagado: el «✓» del círculo sale más fino que en el dibujo (Inter latin no lo trae y cae en la letra del sistema; en el dibujo lo pone Adwaita Sans). Igual pasa con cualquier «✓» de texto; si la caja ya tiene un ícono propio para el éxito, usar ese.
- **M3** Letra: el dibujo se renderiza con Adwaita Sans (instalada en esta PC) y la app con Inter (guía §letra, ADR 0076). Diferencias de ≤ 1,5 px de ancho en textos; no se corrige.

## Diferencias deliberadas (sin artboard, no son defectos)
- Renglones «Descuento −$1.000» / «Recargo $500» arriba de «Total» (1,5em, 600, `tinta-2`): acordes al panel (`app/ExtraDescuento.png`).
- «El visor del cliente está apagado.» en el molde de Sin conexión (`app/ExtraApagado.png`).
- Extra sin artboard: 1280×720 con QR por una parte entra completo, 8 filas (`app/Extra1280.png`).

## Ronda 2 (2026-12-17, commit fb79af40)
Mismo montaje, 10 pares recapturados (los PNG de `comparacion/app/` son los nuevos). **Veredicto: OK.**
- **B1 corregido:** posiciones verticales y altos iguales al dibujo en los 10 (cabecera 43,4 / 53 px; fila 72 / 90 px; «Total» 39 / 49 px; recuadro de Pagado 381 px; «Reconectando…» 39 px).
- **Lista larga:** 9 filas en 1366×768 (77,6 px cada una, igual al dibujo) y 11 en 1920×1080 (90,5 px). En 1280×720 entran 9.
- **M1 corregido** (`border-superficie-2`), sin cambio visible.
- Queda solo lo ya listado como menor: anchos de texto por Inter vs. Adwaita Sans (M3; hasta 2,9 px en «$12.300» a 120 px y «¡Gracias!») y el «✓» más fino (M2).
