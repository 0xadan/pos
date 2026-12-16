# Diseño — T-PC5-10 Asistente IA de consultas

Bocetos en `../pos-rediseno/bocetos/T-PC5-10/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC5-10/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-10 PANTALLAS="…"`. **Aprobado por el Dueño el 2026-12-16** (24 artboards), con las respuestas de abajo.

| Artboard | Estado |
| :--- | :--- |
| `CajaCierresAsistente` | Menú «Caja y cierres» con «Asistente» (Dueño verificado) |
| `AsistenteVacio` · `AsistenteVacioSinHistorial` · `AsistenteEscribiendo` | Consulta nueva con 4 ejemplos · sin consultas anteriores · con texto y «Enviar» activo |
| `AsistenteRespondiendo` | En curso, con «Cancelar» |
| `AsistenteRespuesta` · `AsistenteDatos` · `AsistenteDatosFilas` | Respuesta con «Usó 1 consulta» cerrada · tabla «Datos usados» abierta · con las filas de un paso |
| `AsistenteNoCambia` | «Subí 10% el aceite» |
| `AsistenteCupo` · `AsistenteOcupado` · `AsistenteDatosInvalidos` | 429 · 409 `asistente_ocupado` · 400 por documento o teléfono |
| `AsistenteDesactivado` · `AsistenteIADesactivada` · `AsistenteSinClave` · `AsistenteClaveDanada` · `AsistenteSinVerificar` | Los cinco motivos por los que no se puede usar |
| `AsistenteSinConexion` · `AsistenteClaveRechazada` · `AsistenteRespuestaInvalida` | Respuestas que no llegaron |
| `AsistenteCortadoPasos` · `AsistenteCortadoPasosDatos` · `AsistenteCortadoTiempo` · `AsistenteCancelado` | Cortes (con sus 6 pasos abiertos) y cancelación |

Base: `Ventas` (modal de 1240 en dos columnas), `Control` (marco, tabla de modal), `CajaCierresNotas` + `CajaOperadorDuenoVerificado` (menú), `CobroQR` (fila «…»), `CajaVacia` (vacío). Guía: 2.3, 3.1, 3.4, 3.5, 3.8, 3.9, 3.10, 3.11.

## Decisiones
1. **Entrada:** «Caja y cierres» → grupo «Otros» → «Asistente», sin tecla; solo lo ve el Dueño. El grupo pasa a dos filas (ahí van también los informes de T-PC4-05, T-PC5-06 y T-PC5-07).
2. **Modal de 1240×700** (el máximo). Historial en una lista fija a la izquierda (300 px): «+ Nueva consulta», «Anteriores» (primera pregunta + fecha) y «Cargar más». Más simple que un desplegable: se ve y se toca sin abrir nada. No se muestran `mensajes` ni `ultimo_estado`.
3. **Cupo** chico en la cabecera: «Quedan 26 consultas hoy». Se oculta si el asistente no se puede usar o si ya está el aviso del tope.
4. **«Datos usados» plegable y cerrada por defecto:** bajo la respuesta va solo «Usó 1 consulta» (fantasma, 44 de alto). Al abrir, una tabla con un paso por fila: N.º, nombre + función, pedido, estado y filas. «Ver datos» por fila muestra el resultado como tabla (solo con filas y estado bien). Sin pasos no aparece la línea.
5. **Nombre del paso:** uno corto por función («Más vendidos», «Buscar producto», «Comparar costos», «Compras»…) y debajo el nombre real (`productos_mas_vendidos`), que es lo que pide HU-23. Una función fuera del catálogo muestra solo su nombre. Pedido: `clave: valor` unidos con « · », fechas como «10/12».
6. **Estados del paso:** «✓ Bien» (`OK`), «✕ Rechazada», «! Mal pedida» (`ARGUMENTOS_INVALIDOS`), «✕ Falló» (`ERROR`).
7. **Pie:** campo «Consulta» + «Enviar» (apagado con el campo vacío). Mientras responde, el campo se apaga y «Enviar» pasa a «Cancelar».
8. **Si la respuesta no llega** (sin conexión, cortes, cancelada, clave rechazada, no se entendió): aviso de una línea con el texto del contrato y la pregunta vuelve al campo para reenviarla o corregirla. Ámbar para lo que se arregla solo, rojo para la clave, nota neutra para «Cancelaste la consulta.».
9. **No se puede usar** (desactivado, IA desactivada, sin clave, clave dañada): panel con el texto del contrato + «Ir a Configuración»; el historial se sigue viendo. Dueño sin verificar: solo el panel.
10. **Cupo agotado, ocupado y datos inválidos:** aviso de una línea pegado arriba del pie (ámbar, azul, rojo + borde rojo del campo).
11. La respuesta se muestra como texto plano con saltos de línea (los importes, tal cual). Burbuja de la pregunta a la derecha (`bg-fondo`), respuesta en tarjeta con borde a la izquierda. En `AsistenteNoCambia` el texto es el del falso; con Gemini lo redacta el modelo.
12. Combinaciones nuevas (no están en el lienzo): conversación pregunta/respuesta, lista de historial con fila elegida (barra azul de `Ventas`) y línea plegable «Usó N consultas».

## Decisiones del Dueño (2026-12-16)
1. «Asistente» va en «Caja y cierres» → «Otros». «Ver datos» por paso queda.
2. Nombre corto + nombre real de cada función: Ventas del período, Más vendidos, Buscar producto, Historial de precio y costo, Etiquetas pendientes, Ofertas vigentes, Cobros recibidos, Turno de caja, Rentabilidad, Compras, Comparar costos.
3. «Ir a Configuración» abre la sección de la IA.
4. Cerrar el modal no cancela la consulta; al reabrir, `ocupado` muestra «El asistente está respondiendo…».
5. Tras un fallo la pregunta vuelve al campo, sin reenviarse sola.
6. Dueño sin verificar: panel sin botón. Paso `ERROR` = «✕ Falló»; `conversacion_no_existe` = aviso rojo «No encontré esa conversación.» (sin dibujar).
7. Respuesta en texto plano, sin negritas (los bocetos ya no las tienen). El backend corrige la instrucción (sin Markdown) y el falso (frase legible): lo anota el coordinador.
