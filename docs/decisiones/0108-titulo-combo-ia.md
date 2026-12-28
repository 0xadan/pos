# 0108 — Título de la IA para una idea de combo: qué recibe Gemini

- Estado: aceptada (2026-12-23, el Dueño delegó las decisiones)
- Tarea: T-NUE-34
- Requisitos: RF-85, RN-24, RF-57; complementa ADR 0089 (texto propuesto por la IA) y 0071 (`asistente_texto_pedido`)

## Contexto
La propuesta 0097 (RF-85) dice que, al aceptar una idea de combo o de venta cruzada, la IA solo redacta el título. No fijaba qué datos salen de la PC hacia Gemini, y esa salida tiene que estar escrita porque la lista de envíos de `CLAUDE.md` (Red) la nombra. El código ya lo hace así: `ofertas/servicio/combos.go` llama a `redactar` en `AceptarSugerencia`, y `compras_ia/servicio/texto_combo.go` arma el pedido.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Sin IA: el título es «A + B → C» | Nada sale a la red | El título queda genérico |
| B. IA con solo los nombres de los productos (elegida) | Título natural; los números no pasan por el modelo | Una llamada más por sugerencia aceptada |
| C. IA con precios, márgenes o costos | Frases con cifras | Mezcla datos de costo con el modelo (RN-24) y el texto necesita control de números |

## Decisión
La opción **B**.

1. **Cuándo.** Solo al aceptar una sugerencia (`AceptarSugerencia`), una vez por aceptación, y solo con `ia_module_enabled` y `asistente_enabled` prendidas y con clave cargada. Ver la lista de ideas no llama a Gemini: la frase que se muestra (`A + B: llevá los dos y ahorrá`) se arma sin IA.
2. **Qué sale.** Un JSON `{"combo": [...]}` con los nombres de los productos de la sugerencia (disparadores y complemento) y una instrucción fija. No sale ningún precio, costo, margen, descuento, fecha, ID ni cantidad.
3. **Cómo.** El mismo pedido de texto que «Proponer con IA» (ADR 0089): `store:false`, clave solo en `x-goog-api-key`, sin reintento, un pedido por vez (candado del asistente), plazo del asistente y cupo diario compartido con el asistente (`CupoDiario`). El pedido queda en `asistente_texto_pedido` (ADR 0071) con los nombres y la respuesta.
4. **Qué vuelve.** Una línea de hasta 80 letras, en texto plano, sin caracteres de control ni enlaces, y sin números que no estén en los nombres de los productos. Si no cumple, se descarta.
5. **Si algo falla** (IA o asistente apagados, sin clave, cupo agotado, pedido en curso, plazo vencido o respuesta inválida), el título es el de siempre, «A + B → C» (desde el ADR 0140, la frase de la idea: «A + B: llevá los dos y ahorrá»). La oferta se crea igual, en borrador (origen `SUGERIDA`). Nunca se bloquea la aceptación por la IA.
6. **Revisión.** El título es editable. Nada se publica ni se activa solo: el Dueño revisa el borrador.

## Consecuencias
- Gemini recibe nombres de productos al aceptar una sugerencia de combo o venta cruzada. Nada de costos ni de cifras del cálculo (RN-24).
- Cambios en `CLAUDE.md`: sí, un renglón en la lista de envíos a Gemini (Red), en el paquete de cambios de CLAUDE.md de la tanda 2 (cambio 5).
- Las pruebas usan `POS_LLM=falso` o `httptest`; nunca Gemini real.

## Cómo se revierte
Dejar de llamar a `redactar` en `AceptarSugerencia` (`ofertas/servicio/combos.go`) y usar el título «A + B → C» directamente. No hay migración que deshacer.
