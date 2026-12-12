---
name: teclado-lector
description: Modos de teclado de la caja (Escaneo, Búsqueda, Modal), mapa de atajos de config/atajos.json basado en StarPOS, ayuda H con teclas de etapas posteriores deshabilitadas, detección del lector de códigos por velocidad de ráfaga, destino de cada lectura según RN-15, orden de búsqueda de códigos RN-20 y captura de teclas sin que el navegador las robe (RNF-16). Usala en todo lo que toque frontend/src/teclado, la caja o atajos.
---

# Teclado y lector

Fuentes: sección 5 del documento maestro, RN-15, RN-20, RF-27, RNF-16, CP-25, CP-37, CP-38, CP-46.

## Modos
| Modo | Se entra | Letras | Lectura del lector |
| :--- | :--- | :--- | :--- |
| **Escaneo** (por defecto) | `Esc`, `Alt+V` | **comandos**; el campo acepta solo dígitos, `*`, `,`, `.` | se agrega al ticket |
| **Búsqueda** | `A`, `M`, `B` | escriben | se agrega al ticket (la búsqueda queda abierta) |
| **Modal con campo de código** (alta/edición de producto, "Crear producto ahora", consultor `V`, compra) | — | escriben | **llena el campo**; no toca el ticket |
| **Modal de cobro, recuadro de pesable y demás modales** | — | teclas del modal | **se ignora** + sonido de error + "Terminá el cobro antes de escanear" |

Indicador de modo siempre visible. Las mismas teclas significan otra cosa en un modal (`F6` = billete $2.000 en efectivo; `P` = confirmar e imprimir en el cobro).

## Detección del lector
Una lectura = ráfaga de teclas con intervalos `< lector_umbral_ms` (50 ms, `config/features.json`) **terminada en `Enter`**.

Algoritmo sugerido (`frontend/src/teclado/lector.ts`), puro y con reloj inyectable:
1. Cada `keydown` imprimible se agrega a un búfer con su marca de tiempo.
2. Si el intervalo con la tecla anterior supera el umbral, el búfer previo se considera tecleo humano.
3. Al llegar `Enter`: si el búfer tiene ≥ N caracteres (configurable; propuesta 4) y todos los intervalos fueron < umbral → **lectura**; si no → tecleo + `Enter`.
4. **Letras en Escaneo:** una letra no se ejecuta como comando al instante; se espera `umbral` ms. Si llega otra tecla dentro del umbral, era el comienzo de una ráfaga. Si no, se ejecuta el comando. (Costo: 50 ms por comando de letra, invisible para el cajero.)
5. Las teclas de una ráfaga no deben llegar como texto al campo enfocado antes de clasificarse (en Búsqueda, la lectura no debe quedar escrita en el buscador).
Pruebas Vitest con relojes falsos: ráfaga a 10 ms, tecleo a 120 ms, ráfaga con letras en Escaneo, ráfaga sin `Enter`, `Enter` solo.

## Orden de búsqueda de códigos (RN-20)
1. Lectura del lector: EAN-13 con prefijo de balanza (`balanza_ean.prefijos`, desde PC-4) → si el código existe exacto en `CODIGO_BARRA` de un producto activo, gana el producto (decisión del Dueño, ADR 0050; propuesta 0035 pendiente de aprobar). Si no existe: dígito verificador inválido → rechazo con aviso; válido → etiqueta de balanza (PLU 100–399, importe o peso). Si el código no tiene prefijo de balanza → `CODIGO_BARRA`.
2. Tecleado + `Enter`: exactamente 2 dígitos `01`–`09` → genérico; 3 dígitos `100`–`399` → PLU; otro → `CODIGO_BARRA` y luego `PRODUCTO.referencia`.
3. Sin coincidencia → sonido de error y "Crear producto ahora" **sin limpiar el ticket**.
Esta lógica vive en el **backend** (el frontend envía "lectura" o "tecleado"); el frontend solo enruta según el modo.

## `config/atajos.json`
Propuesta de esquema (fijarlo en T-PC1-11):
```json
{
  "version": 1,
  "modos": {
    "escaneo": {
      "Space": { "accion": "cobrar", "etapa": "PC-1" },
      "KeyA":  { "accion": "buscar_articulo", "etapa": "PC-1" },
      "KeyC":  { "accion": "alternar_factura", "etapa": "PC-3" },
      "KeyU":  { "accion": "cambiar_usuario", "etapa": "PC-4" },
      "F3":    { "accion": "enviar_a_espera", "etapa": "PC-1" },
      "Alt+KeyW": { "accion": "cobro_cuenta_corriente", "etapa": "PC-1" }
    },
    "cobro": { "Digit1": { "accion": "medio_efectivo" }, "F5": { "accion": "billete_1000" }, "KeyJ": { "accion": "justo" } }
  }
}
```
- Usar `KeyboardEvent.code` (independiente del layout) y documentar la conversión para mostrar la tecla.
- Cada acción tiene `etapa`; la ayuda `H` muestra las de etapas posteriores **deshabilitadas** y no las ejecuta.
- La lista completa sale de la sección 5 del documento maestro; una prueba verifica que todas sus teclas estén en el JSON.

## Captura de teclas (RNF-16)
- `keydown` en `window` con `capture: true`, `preventDefault()` para todas las teclas del mapa en el modo actual.
- Bloquear siempre `F5`, `Ctrl+R`, `F12` y atajos del navegador (como acciones del navegador; `F5` sigue siendo billete en el cobro).
- Riesgos conocidos en kiosco: `F7` (navegación con cursor), `F11` (pantalla completa), `F3`/`F6`, `Alt` (menú). Se verifican en T-PC1-08 (CP-46) y la decisión queda en `docs/decisiones/0001-interfaz-pc.md`.

## Texto y sonidos
Mensajes cortos en rioplatense. Dos sonidos distintos: error/código inexistente y pago aprobado (RF-31), con archivos locales (offline).
