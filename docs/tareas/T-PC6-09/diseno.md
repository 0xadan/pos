# Diseño — T-PC6-09 Asistente IA: borradores

Bocetos en `../pos-rediseno/bocetos/T-PC6-09/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-09/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py` (carga las piezas de `T-PC5-10/gen/gen.py`, no las copia). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-09 PANTALLAS="…"`. **Para aprobar: solo el Dueño** (25 artboards; nada aprobado todavía).

| Artboard | Estado |
| :--- | :--- |
| `AsistenteVacioAdjuntar` · `AsistenteAdjuntoLista` | Vacío con «Adjuntar boleta» · foto y proveedor listos para enviar |
| `AsistenteAdjuntoErrorProveedor` · `…ErrorImagen` · `…ErrorPesada` · `…ErrorProveedorBaja` | Los cuatro errores del contrato al adjuntar |
| `AsistenteAdjuntoRespondiendo` | En curso, con la boleta en la pregunta |
| `AsistenteBorradorCompra` · `…CompraVencida` · `…CompraYaCargada` | Tarjeta `COMPRA_A_REVISAR` (vence en…) · 410 · 409 con «Ver compra» |
| `AsistenteBorradoresEtiquetasPedido` · `AsistenteBorradorPedidoYaHabia` | Tarjetas `ETIQUETAS` (con `ya_estaban`) y `PEDIDO` · `ya_habia` |
| `AsistenteBorradorOferta` | Tarjeta `OFERTA`: imagen 1080×1350, «Ver imagen», «Cartel», «Revisar oferta» |
| `AsistenteTopePedido` · `AsistenteTopeDia` · `AsistenteSinFoto` | Topes como paso «✕ Falló» con su motivo · «cargá la boleta» sin foto |
| `AsistenteAdjuntoSinConexion` · `AsistenteAdjuntoReintento` · `AsistenteCortadoConBorrador` · `AsistenteCupoAdjuntar` | Sin red · no se entendió · cortada con un borrador ya hecho · cupo agotado |
| `BoletaRevisionAsistente` | Revisión abierta desde la tarjeta: «Vence en…» y el texto hostil como renglón leído (CP-54) |
| `OfertaBorradorAsistente` · `OfertaAsistenteBajoPiso` | Editor del borrador con la marca y «Cartel» · activar bajo el piso pide PIN |
| `EtiquetasAsistente` · `OfertasAsistente` | Marca «La armó el asistente» en `Alt+E` y en la lista de ofertas |

Base: `Asistente*` (T-PC5-10), `BoletaRevision` / `BoletaVencida` / `BoletaErrorYaCargada` (T-PC5-09), `OfertaGuardada` (T-PC5-03), `OfertaBajoPiso`, `OfertasCombos`, `PublicarBorrador`, `Etiquetas` (lienzo), `Pedidos` (T-PC6-02, destino de «Ver pedido»). Guía: 2.3, 3.1, 3.3, 3.4, 3.5, 3.8, 3.9, §4 «Menos texto». Combinaciones nuevas: tira de adjunto en el pie, tarjeta con miniatura, motivo debajo de un paso.

## Decisiones
1. **Pie:** «Adjuntar boleta» (secundario de 56, con clip) a la izquierda del campo; abre el selector de archivos. Con foto, arriba del campo aparece una tira: miniatura, nombre y peso, «Proveedor» y «Quitar»; el botón pasa a «Cambiar foto». Una foto por pedido.
2. **Errores al adjuntar:** aviso rojo de una línea pegado arriba del pie (como `AsistenteDatosInvalidos`) y borde rojo en lo que falló (foto o proveedor). «Enviar» no se apaga sin proveedor: muestra «Elegí el proveedor.».
3. **La pregunta con adjunto** lleva debajo «Boleta · Distribuidora Sur» con ícono de papel (sin miniatura: la respuesta no trae la foto).
4. **Tarjetas de borrador:** lista de tarjetas de la guía 3.3 (versión de modal, `bg-suave`, 80 de alto), una por borrador, entre la respuesta y «Usó N consultas». Título 18/700, una línea de dato, insignia («Borrador», «A revisar») y un botón chico. La de oferta es más alta: miniatura de la imagen y tres botones.
5. **Compra a revisar:** «Revisar compra» consulta la lectura; con 410 o 409 no se sale del asistente: la tarjeta queda con «✕ Vencida» o «✓ Cargada», el botón apagado y el aviso del contrato debajo con «Leer boleta» o «Ver compra». En la revisión, «Vence en 23 h 58 min.» reemplaza a «Quedan 27 lecturas hoy.» (esa ruta no trae el cupo). Un leído largo va en dos renglones.
6. **Topes:** el paso sale «✕ Falló» en la tabla «Datos usados» con el motivo debajo del nombre; no hay aviso aparte (la respuesta ya lo dice).
7. **Si la respuesta no llega y había adjunto**, vuelven al pie la pregunta y la foto con su proveedor. Si el pedido cortado ya dejó un borrador (`AsistenteCortadoConBorrador`), se muestra la tarjeta y no vuelve nada al campo.
8. **Marca «La armó el asistente»:** texto en la segunda línea de la fila (etiquetas y ofertas) e insignia neutra junto a «Borrador» en el editor. Las etiquetas del asistente no tienen precio anterior: sale solo el precio.
9. **«Ver imagen»** abre `PublicarBorrador`; **«Cartel»** abre el cartel de T-PC5-03; **«Revisar oferta»** abre el editor; **«Ver en etiquetas»** abre `Alt+E`; **«Ver pedido»** abre `PedidoBorrador`. El Cajero no ve nada de esto (sin botón «Asistente»; 403).

## Preguntas
1. Nombres cortos de las funciones nuevas: «Poner etiquetas», «Armar oferta», «Cartel», «Leer boleta», «Armar pedido». ¿Van? Sugerencia: sí.
2. ¿Solo subir archivo, o también «Sacar con la webcam» (modal de T-PC5-04)? Sugerencia: solo archivo por ahora.
3. «Ver imagen» en un borrador (la lista de ofertas no ofrece «Publicar» a los borradores). Sugerencia: dejarlo; es lo que pide RF-83.
4. 409 «Esa boleta ya se cargó como compra.» en rojo, como `BoletaErrorYaCargada`. ¿O en azul, que no es un error? Sugerencia: rojo, igual al aprobado.
5. Ejemplos del vacío: ¿cambio dos por pedidos de borrador («Armá el pedido de…», «Poné las etiquetas de…»)? Sugerencia: sí; dibujé los cuatro aprobados.
6. «Usó N consultas» también cuenta los borradores. Sugerencia: dejar el texto aprobado.
7. **Backend:** `GET /api/asistente/conversaciones/{id}` no trae `adjunto` ni `borradores`; al reabrir una conversación las tarjetas habría que armarlas desde `pasos[].resultado`. Sugerencia: que el historial los traiga (corrección antes de programar). El plan nombra un estado `ERROR` de la respuesta que el dominio no tiene: no lo dibujé.
8. «Productos con precio nuevo. Elegí cuáles imprimir…» (`Etiquetas`) ya no vale para las del asistente. Sugerencia: sacar la línea (§4).
