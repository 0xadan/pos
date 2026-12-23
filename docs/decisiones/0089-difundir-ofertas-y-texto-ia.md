# 0089 — Difundir ofertas: pieza con varias, texto propuesto por la IA, diseños guardados y «Armar oferta con estos»

- Estado: aceptada (2026-12-23, el Dueño delegó la decisión; propuesta 0076)
- Tarea: T-PC6-22
- Requisitos: RF-57, RF-73, RF-83, RF-84, RN-24, RF-40
- Complementa: ADR 0058/0059 (asistente y Gemini) y 0073 (borradores)

## Decisión

1. **Motivo de la venta cruzada.** El aviso suma `motivo` con los disparadores de un juego de la oferta. Si alguno no se puede leer, no viaja.
2. **Pieza con varias.** De 1 a 6 ofertas, sin repetidas, todas vigentes y sin productos de baja. Reusa la publicación de cada una (mismos textos y precios); el texto es la unión con una línea en blanco. Las fotos extra (hasta 6, productos activos) solo se leen: no se guarda nada.
3. **Diseños.** Tabla `diseno_publicacion` (migración `0069`): nombre único entre activos, hasta 30, baja lógica. Plantilla, colores y formato son textos cortos que interpreta la pantalla. Solo Dueño, sin PIN ni auditoría (como los modelos de cartel, ADR 0078).
4. **«Proponer con IA».** Vive en el asistente: mismas llaves (`asistente_enabled` e `ia_module_enabled`), clave, «uno por vez», cancelación y cupo diario. Usa el `Conversador` sin funciones (el adaptador de Gemini ya no manda `tools` vacío), `store:false`, sin reintento. A Gemini va una lista blanca: título, productos, texto de la oferta, detalle, vigencia, precio normal y precio de oferta. El pedido se registra antes de llamar (`asistente_texto_pedido`, migración `0070`) y cuenta aunque falle.
5. **Control de números y promociones.** Se revisa una copia sin caracteres invisibles ni marcas de formato; el texto que se devuelve no cambia. Se descarta (`ia_numero_inventado`) un texto con: precios (con `$` delante o detrás, o «pesos») o porcentajes que no se mandaron; números de la vigencia que no tengan forma de fecha; números de un nombre fuera del nombre (con su medida o pegados a su palabra); cantidades fuera de «llevando N», «N unidades» o «N producto»; «2x1», «3 por 2», «gratis», «regalo» o «mitad» que no estén en los datos; dígitos de otros alfabetos y «3 mil». Se rechaza (`ia_respuesta_invalida`) un texto vacío, de más de 600 letras o con enlaces, también `algo.com`, `.ar`, `.me`, `.ly` o `.net` sin `http`.
   Cancelar (`ia_cancelada`) y vencer el plazo (`ia_tardo`) no son falta de conexión; como la tabla no tiene estado para el corte, el pedido queda en `PEDIDO`, sin resultado.
6. **«Armar oferta con estos».** Sin IA: usa `CrearBorradorAsistente` (origen `ASISTENTE`, sin paso). De 1 a 5 productos sin repetir, no pesables, con costo o margen. Un producto da una oferta de precio y varios un combo, a precio normal menos la mitad del descuento seguro (un cuarto con costo estimado), redondeado hacia arriba al múltiplo de RF-40. Si no queda descuento, no se crea. Vigencia: la de los combos sugeridos. Repetirlo da `oferta_solapada`. No pide las llaves de la IA y no cuenta en `ofertas_por_dia`, que limita al modelo.
7. **`producto_ids`.** Salen de los resultados guardados de los pasos OK (nunca del texto ni de los argumentos), sin repetir, hasta 100. Se ignoran `omitidos` y las respuestas de historial o comparación vacías.

## Límites

- El control no ve números escritos con letras, promociones dichas de otra manera, el precio de una oferta puesto en otra, ni «antes» y «ahora» invertidos. Por eso el Dueño revisa y nada se publica solo.
- Es estricto: un texto correcto escrito de una forma no prevista también se descarta, y hay que pedir otro.
- Un resultado recortado a 16 KiB no aporta `producto_ids`.
- La IA no propone plantilla ni orden de fotos: el tipo `PropuestaIA` del frontend hay que reducirlo a `texto`.
- El texto guardado en un diseño no se actualiza cuando cambian los precios.
- `CLAUDE.md` (Red y Stack) tiene que sumar que Gemini recibe los datos de las ofertas elegidas solo con «Proponer con IA».
