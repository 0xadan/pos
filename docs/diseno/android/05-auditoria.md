# Paso 5 · Auditoría final (2026-12-27)

Alcance: `sistema.css`, `04-pantallas.html`, `04b-pantallas.html`. Método: revisión de las capturas en claro y oscuro, 360×800 y 390×844; detector de impeccable (`npx impeccable detect`); reglas de `web-design-guidelines` buscadas en el código; 10 heurísticas. **No se probó** en un Android real ni con lector de pantalla: las láminas son HTML estático.

## Corregido en esta ronda

| Dónde | Qué | Arreglo |
|---|---|---|
| `sistema.css:122` | Con mucho contenido, los paneles del cuerpo se aplastaban y cortaban renglones | `.cuerpo > * { flex-shrink: 0 }` |
| `sistema.css:248` | Botón del aviso («Deshacer») de 40 px | 48 px |
| `04b-pantallas.html` (4 botones de texto) | 40 px de alto | 48 px |
| `04b-pantallas.html` lista sugerida | Nombre y motivo cortados al lado del contador | El contador baja a una segunda línea |
| `04b-pantallas.html` pies de pantalla | Dos botones no entraban en 360 px | Textos más cortos; WhatsApp pasa a botón de ícono con nombre |
| `04b-pantallas.html` calculadora de pack | El segundo campo se salía de la hoja | Columnas con `minmax(0, …)` |
| `04b-pantallas.html` boleta | El rótulo decía 4 costos y mostraba 3 | Números iguales |
| `04b-pantallas.html` conteo | La diferencia se marcaba solo con fondo | Sello «Faltan 2» con ícono |

## Reglas web revisadas (archivo:línea)

- `sistema.css:79-80` — `touch-action: manipulation` y resaltado de toque definido. Cumple.
- `sistema.css:87` — foco visible con `:focus-visible`. Cumple.
- `sistema.css:205` y `04b-pantallas.html:50` — `outline: 0` en el campo: lo reemplaza el foco del contenedor (`sistema.css:204`, `:focus-within`). Cumple.
- `sistema.css:264` — respeta «reducir movimiento». Pendiente: la rueda de «Guardando…» queda quieta; falta un reemplazo (texto que cambia).
- `sistema.css:78` — números tabulares. Cumple.
- Botones de ícono: todos con `aria-label` (0 sin nombre en las dos láminas).
- Campos: con `label`, `name`, `inputmode` y `autocomplete="off"`; los textos de ejemplo terminan en «…». El PIN usa `autocomplete="off"` a propósito (celular compartido); permite pegar.
- `04b-pantallas.html` barra y riel — los enlaces son `href="#"` porque es una lámina: al programar van como enlaces reales con su ruta.
- `04b-pantallas.html` pantalla ancha — hay dos `main` en la misma vista: al programar, uno solo.
- Detector de impeccable: sin hallazgos (Inter está registrada como decisión de marca, ADR 0076).

## Las 10 heurísticas

1. **Estado visible** — franja de estado en todas; cuenta fija en compra, conteo y recepción. Bien.
2. **Idioma del local** — «Se acabó», «Queda poco», «Pasar a la caja». Bien. Revisar «Vincular» contra «Emparejar» de la PC.
3. **Control y libertad** — «Deshacer» al cambiar precio; cancelar la consulta al asistente. Falta decidir qué pasa con la etiqueta ya impresa al deshacer.
4. **Consistencia** — mismas piezas en las 40 pantallas; botón principal siempre abajo a la derecha.
5. **Prevenir errores** — la boleta no se carga con renglones sin revisar; el conteo no cambia nada hasta aplicar; el pago sin sistema avisa que hay que mirarlo.
6. **Reconocer, no recordar** — motivos en cada renglón, último costo al lado, valores de la última vez al mandar la compra.
7. **Atajos** — porcentajes de un toque, «Llegó todo», preguntas sugeridas, modo Etiqueta.
8. **Poco y claro** — una pregunta por hoja. A vigilar: «Mandar la compra» tiene cuatro campos y una llave; entra en 360×800 sin teclado, hay que probarlo con el teclado abierto.
9. **Errores que ayudan** — PIN: qué pasó y cuántos intentos quedan; cambio rechazado: por qué y qué hacer.
10. **Ayuda** — no hay ayuda dentro de la app. Pendiente: una línea de ayuda en la primera vez de cada modo de la cámara.

## Queda abierto

- Probar en un celular real: teclado abierto sobre las hojas, sol directo (sellos de 12 px), una mano.
- Las fichas para elegir muestran 32 px de alto con zona de toque ampliada: confirmar en el dedo.
- Las filas de fichas que se deslizan no muestran barra; se nota porque la última queda cortada. Ver si alcanza.
- `PRODUCT.md` sigue diciendo «solo tema claro, Android fuera»: falta su sección Android (necesita aprobación).
