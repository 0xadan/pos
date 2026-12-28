---
name: teclado-lector
description: Modos de teclado de la caja (Escaneo, Búsqueda, Modal), mapa de atajos de config/atajos.json basado en StarPOS, ayuda H con teclas de etapas posteriores deshabilitadas, detección del lector de códigos por velocidad de ráfaga, destino de cada lectura según RN-15, orden de búsqueda de códigos RN-20 y captura de teclas sin que el navegador las robe (RNF-16). Usala en todo lo que toque frontend/src/teclado, la caja o atajos.
---

# Teclado y lector

Fuentes: sección 5 del documento maestro, RN-15, RN-20, RF-27, RNF-16, CP-25, CP-37, CP-38, CP-46, ADR 0013 y ADR 0116.

## Modos
| Modo | Se entra | Letras | Lectura del lector |
| :--- | :--- | :--- | :--- |
| **Escaneo** (por defecto) | `Esc`, `Alt+V` | **comandos**; el campo acepta solo dígitos, `*`, `,`, `.` | se agrega al ticket |
| **Búsqueda** | `A`, `M`, `B` | escriben | se agrega al ticket (la búsqueda queda abierta) |
| **Modal con campo de código** (alta/edición de producto, "Producto nuevo" de la caja, consultor `V`, etiquetas, compra) | — | escriben | **llena el campo**; no toca el ticket |
| **Modal de cobro** | — | teclas del modal | **se ignora** + sonido de error + "Terminá el cobro antes de escanear" |
| **Recuadro de pesable, demás modales y menús abiertos** | — | teclas del modal | **se ignora** + sonido de error + "Cerrá esta ventana antes de escanear." |
| **Sin turno abierto** (Escaneo o Búsqueda) | — | comandos o texto | **se ignora** + sonido de error + "Abrí la caja con F antes de escanear." |

Indicador de modo siempre visible. Las mismas teclas significan otra cosa en un modal (`F6` = billete $2.000 en efectivo; `P` = confirmar e imprimir en el cobro).

## Detección del lector
Una lectura = ráfaga de teclas con intervalos `< lector_umbral_ms` (50 ms, `config/features.json`) **terminada en `Enter`**.

Cómo funciona (`frontend/src/teclado/lector.ts`, puro, con los tiempos de `event.timeStamp`; `lectorDom.ts` lo conecta al DOM):
1. Cada `keydown` imprimible se agrega a un búfer con su marca de tiempo.
2. Si el intervalo con la tecla anterior es igual o mayor al umbral, el búfer previo se considera tecleo humano.
3. Al llegar `Enter`: si el búfer tiene ≥ N caracteres (N = 4, `LARGO_MINIMO_LECTURA`) y todos los intervalos, también el del `Enter`, fueron < umbral → **lectura**; si no → tecleo + `Enter`.
4. **Letras en Escaneo:** ninguna tecla se demora. La primera letra se ejecuta como comando en el momento; las que llegan a menos del umbral salen como "ráfaga" y no se ejecutan. Si la lectura empieza con letra, llega entera al destino que dejó ese comando (ADR 0013, "Límites conocidos").
5. Las teclas de la ráfaga sí se escriben en el campo con foco, pero al confirmarse la lectura `lectorDom.ts` corta el `Enter` y deja cada campo como estaba (en Búsqueda, la lectura no queda en el buscador).
Pruebas Vitest con relojes falsos: ráfaga a 10 ms, tecleo a 120 ms, ráfaga con letras en Escaneo, ráfaga sin `Enter`, `Enter` solo.

## Orden de búsqueda de códigos (RN-20)
1. Lectura del lector: EAN-13 con prefijo de balanza (`balanza_ean.prefijos`, desde PC-4) → si el código existe exacto en `CODIGO_BARRA` de un producto activo, gana el producto (RN-20, ADR 0050). Si no existe: dígito verificador inválido → rechazo con aviso; válido → etiqueta de balanza (PLU 100–399, importe o peso). Si el código no tiene prefijo de balanza → `CODIGO_BARRA`.
2. Tecleado + `Enter`: exactamente 2 dígitos `01`–`09` → genérico; 3 dígitos `100`–`399` → PLU; otro → `CODIGO_BARRA` y luego `PRODUCTO.referencia`.
3. Sin coincidencia → sonido de error y "Crear producto ahora" **sin limpiar el ticket**.
Esta lógica vive en el **backend** (el frontend envía "lectura" o "tecleado"); el frontend solo enruta según el modo.

## `config/atajos.json`
El archivo solo dice qué tecla dispara cada acción:
```json
{ "version": 1, "teclas": { "cobrar": "Espacio", "buscar_articulo": "A", "enviar_espera": "F3", "cobro_cuenta_corriente": "Alt+W", "billete_1000": "F5", "medio_efectivo": "Alt+1" } }
```
- El modo, la etapa y los textos de cada acción viven en `backend/internal/shared/atajos/catalogo.go`, y la pantalla los recibe por `GET /api/caja/teclado`.
- Una acción nueva se suma en cuatro lugares: ese catálogo, `testdata/teclado/catalogo.json`, `config/atajos.json` y `ACCIONES_IMPLEMENTADAS` (`teclado/acciones.ts`).
- Si al archivo le falta una acción, el arranque la completa (ADR 0116).
- La tecla sale de `KeyboardEvent.key` con `idDeEvento` (`teclado/mapa.ts`): `R`, `F3`, `Alt+W`, `Espacio`, `Supr`, `↑`. Mayúscula y minúscula son la misma.
- Cada acción tiene `etapa` en el catálogo de Go; la ayuda `H` muestra las de etapas posteriores **deshabilitadas** y no las ejecuta.
- La lista completa sale de la sección 5 del documento maestro; `teclasVerificar.test.ts` compara `config/atajos.json` con el vector `testdata/teclado/catalogo.json`, que también usa Go.

## Captura de teclas (RNF-16)
- `keydown` en `window` con `capture: true`, `preventDefault()` según `teclado/bloqueo.ts`: `F1`–`F12`, todo lo que lleve `Alt` o `Meta`, y `Ctrl` salvo lo que usan los campos de texto. Bloquear no corta la propagación: la tecla igual llega a la caja.
- Bloquear siempre `F5`, `Ctrl+R`, `F12` y atajos del navegador (como acciones del navegador; `F5` sigue siendo billete en el cobro).
- Riesgos conocidos en la ventana Tauri: `F3`, `F6`, `F7`, `F11` y `Alt`. Se prueban en la PC del local con `#/prueba-teclas` (CP-46); la tabla de resultados de `docs/decisiones/0001-interfaz-pc.md` todavía está vacía.

## Texto y sonidos
Mensajes cortos en rioplatense. Dos sonidos distintos: error/código inexistente y pago aprobado (RF-31), sintetizados en `lib/audio.ts` (sin archivos ni red).
