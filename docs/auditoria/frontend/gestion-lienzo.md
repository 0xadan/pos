# Auditoría del frontend — Interfaz gráfica (E) y fidelidad al lienzo (F) — 2026-12-26

- **Base:** rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear del árbol.
- **Alcance:** temas E (ADR 0028) y F (lienzo «POS desde cero», `../pos-rediseno/desde-cero/`) de la Fase 3. Solo código: no se levantó la aplicación ni se corrió ninguna suite.
- **Prefijo:** FDIS-.

## Cómo se hizo (y hasta dónde llega)

1. Se sacó el texto visible de las 180 láminas (`project/*.dc.html`), sin el menú, sin los íconos y sin las «Notas de diseño» violetas, y se buscó cada botón, título y frase en `frontend/src` (sin pruebas ni `MuestraBase`). Lo que no apareció se revisó a mano con búsquedas por pantalla.
2. Se releyó la comparación que ya existía (`../pos-rediseno/desde-cero/comparativa/datos/*.json`, 24/12, 236 diferencias declaradas) y se comprobó en el código una muestra de 25 de las que estaban marcadas «volver al lienzo».
3. Se cruzó con `docs/tareas/BACKEND-PENDIENTE.md` y con el backend (`backend/internal`) lo que el lienzo dibuja y no tiene dato.
4. Para el tema E: búsquedas en todo `frontend/src` (foco, `outline`, plegables, sombras, letra chica, estados por color, botones de solo ícono, elementos con clic sin teclado) y lectura de `app.css`, `base/Estado.svelte`, los menús de la caja y `config/atajos.json`.

**Límite importante:** esto compara textos, estructura y reglas; **no compara píxeles**. Medidas, espacios, colores puestos a mano y textos que se cortan solo se ven con la app levantada contra las capturas `preview/*-1920.png`. Eso queda en «No revisado».

## 1. Veredicto

La pantalla sigue al lienzo muy de cerca: de los textos de interfaz de las 180 láminas, los que no están en el código son nombres de ejemplo, importes y unas 45 frases de ayuda en gris. Las pestañas, secciones del menú, filtros, tarjetas y botones de las pantallas de gestión coinciden con las láminas. De las 25 diferencias viejas que revisé, 23 ya están corregidas (T-CERO-10). El tema E sale limpio en lo que se puede ver en el código. No encontré nada crítico ni alto.

| Gravedad | Cantidad |
|---|---|
| Crítico | 0 |
| Alto | 0 |
| Medio | 2 |
| Bajo | 6 |

## 2. Hallazgos

### FDIS-01 — «Elegir el cobro»: la marca «Factura pedida» no llega nunca del backend
- Gravedad: Medio
- Pantalla y archivos: Facturas › elegir a qué cobro corresponde. `frontend/src/lib/transferenciasAElegir.ts:40` y `:50`.
- Regla que rompe: lámina I-Facturas / contrato de `docs/tareas/BACKEND-PENDIENTE.md:955-958` («Falta el backend»).
- Cómo se comprobó: la pantalla lee `factura_pedida`; en `backend/internal` y `backend/cmd` no hay ninguna aparición del campo en código Go (solo en los archivos ya compilados de la interfaz). Busqué una validación equivalente: sí sale «Factura pedida» cuando `estado === 'AFacturar'`, pero no para un candidato con pedido sin procesar.
- Se esperaba / Pasa: un cobro con la factura ya pedida debería decir «Factura pedida»; dice «Todavía sin factura». El Dueño puede elegir creyendo que nadie la pidió.
- Arreglo sugerido: sumar el campo en `GET /api/transferencias-a-elegir` (backend). La pantalla ya está lista.
- Esfuerzo: S (backend).

### FDIS-02 — Espera de transferencia: cuando se acaba el tiempo, el mensaje no es el de la lámina
- Gravedad: Medio (diferencia visible con el lienzo, en el cobro)
- Pantalla y archivos: `frontend/src/components/EsperaTransferencia.svelte:112-116`.
- Regla que rompe: lámina K-Espera-transferencia / K-Espera-fallas («No apareció», con «Ya pagó: cargar a mano» y «Cancelar el cobro»). Estaba declarada en la comparativa del 24/12 con «volver al lienzo» y sigue igual.
- Pasa: «La ventana de búsqueda terminó. Podés revisar ahora, cancelar o cargarla a mano.» (o «…Elegí la transferencia o cargala a mano.»). «Ventana de búsqueda» es jerga; CLAUDE.md pide mensajes cortos y sin jerga.
- Arreglo sugerido: un solo mensaje corto, como la lámina.
- Esfuerzo: S.

### FDIS-03 — Frases de ayuda en gris de las láminas que no están en la pantalla
- Gravedad: Bajo
- Regla: PROMPT-FRONTEND del lienzo: «todo lo que se lee en una lámina y no es nota violeta es interfaz real».
- Cómo se comprobó: cada frase se buscó literal y por partes en el componente de su pantalla; en el HTML de la lámina van en gris `#4A5766`, no en violeta.
- Duda honesta: varias parecen aclaraciones del diseñador escritas antes de que existiera la nota violeta (el propio código lo dice en `components/compras/reposicion/PedidoBorrador.svelte:284`). Por eso va como Bajo: hay que decidir frase por frase.
- Faltan (lámina → frase):
  - C-Busqueda y resto de la caja → «El número gris es el código del producto: escribilo y apretá Enter.»
  - C-En-espera → «Al retomar uno, el ticket que tenés abierto pasa a espera solo.» (`ModalEspera.svelte`)
  - C-Pesable → «Si elegís por importe, escribís la plata y te mostramos los gramos.» (`ModalPesable.svelte`)
  - Z-Contar → «Tab pasa de un billete al otro.» · Z-Cierre-X → «Acá no se muestra cuánto efectivo debería haber ni la diferencia…»
  - H-* (todas las de Configuración) → «Guardar cualquier cambio pide el PIN del Dueño y queda registrado.» al pie de la lista de secciones (`views/Configuracion.svelte`). Ojo: con ADR 0133 el PIN se pide una vez; la frase habría que adaptarla.
  - H-Asistente-e-IA → «Los topes cuidan el gasto. Vuelven a cero a la medianoche.» (`AsistenteIA.svelte:124`)
  - H-Caja-y-teclas → «En la caja las letras son comandos solo mientras no estás escribiendo en un campo.», «Se eligen solos al abrir el turno…», «El lector se prueba y se ajusta en Diagnóstico.»
  - H-Cuentas-de-cobro → «La clave de Mercado Pago se guarda cifrada y nunca se muestra.», «Cada cobro sin venta sale como Factura C a Consumidor Final.», «Una cuenta con cobros no se borra: deja de usarse y su historial queda.»
  - H-Fiado-precios-y-stock → «El stock nunca frena una venta…», «Con las dos apagadas…», «Son los renglones que aparecen al cargar una compra…»
  - H-Local-y-equipos → «Así sale el encabezado con lo que cargaste. Un dato vacío no imprime su línea.»
  - I-Cobros-recibidos → el párrafo «El nombre aparece cuando Mercado Pago lo informa…» · I-Mermas → «Resta el stock y queda registrado con tu usuario.» · I-Movimientos-de-caja → «“Cajón” son las veces que se abrió sin venta…»
  - P-Stock-y-baja → «Queda registrado con tu usuario.» · P-Foto → «JPG o PNG desde esta PC.» / «De Open Food Facts, con su atribución.» · P-Genericos → «El margen estimado sirve para calcular…»
  - Q-Pedido-borrador, Q-Pedido-enviado, Q-Reposicion → los párrafos que explican el guardado solo, «Llegó: cargar la compra» y cómo se arma el sugerido.
- Arreglo sugerido: que el Dueño marque cuáles son interfaz; las que sí, agregarlas tal cual.
- Esfuerzo: S.

### FDIS-04 — Cambiar de usuario: no dice cuántos intentos de PIN quedan
- Gravedad: Bajo (dibujado en el lienzo y sin dato del backend)
- Archivos: `frontend/src/components/caja/ModalOperador.svelte:42` y `:136` (solo «Demasiados intentos.»).
- Lámina: C-Usuario, «PIN incorrecto. Te quedan 2 intentos.»
- Cómo se comprobó: `intentos_restantes` existe solo en `backend/internal/shared/sesion/http.go:222` (emparejar) y la pantalla lo usa solo en `views/Emparejar.svelte:46`.
- Arreglo: que `POST /api/operador` devuelva los intentos que quedan y mostrarlos.
- Esfuerzo: S.

### FDIS-05 — Listas de precios: siempre «Pack de N», nunca «Caja de N»
- Gravedad: Bajo (sin backend, declarado)
- Archivos: `frontend/src/components/compras/FormCompra.svelte:746`, `CompraDeBoleta.svelte:222`, `reposicion/PedidoBorrador.svelte:320`.
- Lámina: Q-Lista-revisar y Q-Listas-de-precios («Caja de 12»). `BACKEND-PENDIENTE.md:549-551`: falta `presentacion` en las líneas de lista; en Go no existe ese campo para compras.
- Esfuerzo: M (backend + lectura de la lista).

### FDIS-06 — Carteles: el aviso de impresora dice otra cosa que la lámina
- Gravedad: Bajo
- Archivo: `frontend/src/components/etiquetas/PestanaCarteles.svelte:282` («La impresora no respondió: reintentá cuando vuelva.»).
- Lámina: P-Carteles, «La impresora no respondió: sale cuando vuelva.» La lámina promete que sale solo; la pantalla pide reintentar. Si los carteles no quedan en cola, el texto de la pantalla es el honesto y habría que corregir la lámina; si quedan, corregir la pantalla. No lo pude determinar sin mirar el backend de carteles: decide el Dueño.
- Esfuerzo: S.

### FDIS-07 — «Tamaño de las cosas» sin ningún control en pantalla
- Gravedad: Bajo (ADR 0028: toda función con control visible)
- Archivos: `frontend/src/lib/densidad.ts:56` (`guardarDensidad`) no la llama ningún componente; `app.css:169-179` sigue leyendo `data-densidad`.
- Pasa: el tamaño «compacto» y «grande» existen y no se pueden elegir. Estaba declarado el 24/12 como «sacado para seguir el lienzo».
- Arreglo: o se borra la función, o se pone el selector en Configuración › Caja y teclas.
- Esfuerzo: S.

### FDIS-08 — Prueba de teclas y prueba de memoria: solo escribiendo la dirección
- Gravedad: Bajo
- Archivos: `frontend/src/App.svelte:151-153`; ningún componente enlaza `#/prueba-teclas` ni `#/prueba-ram`.
- Pasa: sirven al instalar la PC del local y no hay botón que lleve. Declarado el 24/12.
- Arreglo: dos enlaces en Configuración › Diagnóstico.
- Esfuerzo: S.

## 3. Fidelidad al lienzo, pantalla por pantalla

«Bien» = pestañas, filtros, tarjetas, títulos y botones de la lámina están en el código con el mismo texto. No incluye la comparación visual.

| Pantalla (láminas) | Falta | Sobra | Distinto |
|---|---|---|---|
| **Hoy** (I-Hoy, I-Hoy-bloque-sin-cargar) | Nada | Bloque «Productos por vencer» y «No facturé nada afuera» (funciones posteriores al lienzo) | Si falla «Lo más vendido» también quedan en raya «Vendido hoy» y «Cobrado sin efectivo» (misma consulta; declarado) |
| **Productos** (P-Productos, P-Producto-nuevo, P-Foto, P-Stock-y-baja, P-Vista-del-cajero, P-Guardado-parcial, P-Salir-sin-guardar) | Frases de FDIS-03 | «Buscar fotos que faltan» (ADR 0135), «Movimientos» de stock | Filtro y dato «Nota de vencimiento» pasaron a **fecha** de vencimiento (propuesta 0149, posterior); «Se controla el stock · Cambiar» es una ventana «Control de stock» con tres opciones |
| **Productos › Grupos, Aumento, Categorías, Genéricos, Sinónimos, Balanza e importar** (P-Grupos…, F-Importar-*) | Frase de P-Genericos | — | Aumento: «Redondear al más cercano, de a» en vez de «Redondear hacia arriba a» (regla nueva, propuesta 0115: gana la regla). Importador: las frases de «Qué se hizo» las arma el backend |
| **Ofertas** (P-Ofertas, P-Oferta*, P-Ideas, P-WhatsApp) | Cartel «Fiestas» (afuera a propósito) | Ofertas de grupo y por kilo (propuestas 0130 y 0144/0145, con lámina propia en `propuestas-2026-12-25`) | Nada nuevo |
| **Etiquetas** (P-Etiquetas, P-Etiquetas-falla, P-Carteles, P-Modelos, P-Modelo-subir) | — | — | FDIS-06 |
| **Clientes** (L-*) | — | — | QR y Point de un cobro de cuenta siguen las láminas nuevas `0131-*`, no las L- |
| **Compras** (Q-*) | Frases de FDIS-03; piezas en fiambres («2 piezas · 9 kg», sin backend) | Paso intermedio «Pasar a la compra» con casillas (declarado) | FDIS-05; vista de la página del PDF reemplazada por un dibujo (sin backend); «Sugerencias de la IA» lleva al Asistente |
| **Cobros recibidos** (I-Cobros-recibidos, I-Facturar-o-no-es-venta, I-Nota-de-credito-y-pausa, I-Sin-conexion-MP) | Párrafo de ayuda (FDIS-03) | Pestaña «Lotes de tarjeta» | — |
| **Conciliación** (I-Conciliacion) | — | — | Bien, incluida la tabla por medio de pago (N10) |
| **Lotes de tarjeta** | **No tiene lámina** (ADR 0130/0132, posterior al lienzo) | — | No se puede comparar: falta dibujarla |
| **Facturas** (I-Facturas-pendientes, I-Corregir-y-reenviar, I-Conflicto-de-numero, I-Facturas-todo-en-orden) | FDIS-01 | — | — |
| **Informes** (I-Ventas, I-Ganancia, I-Mapa, I-Mermas, I-Movimientos, I-Auditoria, I-Precios-sin-cambiar) | Frases de FDIS-03 | — | Las siete pestañas coinciden. Auditoría ya arranca en «Todos»; el rojo de «Precios sin cambiar» ya empieza pasados 120 días (`TablaPrecios.svelte:26`) |
| **Panel de control** (`views/PanelControl.svelte`) | — | — | Ya no es pantalla propia: es Movimientos, Auditoría y Precios dentro de Informes (`#/control` redirige), como el lienzo |
| **Configuración** (H-Local…, H-Diagnostico) | Frases de FDIS-03 | — | Las nueve secciones y sus grupos coinciden. FDIS-07 y FDIS-08 |
| **Asistente** (H-Asistente, -estados, H-Boleta-y-respondiendo) | — | — | Las preguntas de ejemplo son otras (son datos) |
| **Caja** (C-*) | FDIS-04; frases de FDIS-03 | — | Sin diferencias nuevas. Los «−» y «+» del renglón están (`CajaTicket.svelte:251-256`) |
| **Cobro** (K-*) | — | — | FDIS-02. Ojo: el cobro actual sigue `propuestas-2026-12-26/cobro-una-sola-pantalla` (T-NUE-146), que reemplaza a varias K-; varias frases de las K- viejas ya no aplican |
| **Turnos y cierre** (Z-*) | Dos frases de FDIS-03 | — | — |

### Dibujado en el lienzo y sin backend

| Qué | Lámina | Estado |
|---|---|---|
| «Factura pedida» en los candidatos | Facturas | Falta el campo (FDIS-01) |
| Intentos de PIN que quedan al cambiar de usuario | C-Usuario | Falta (FDIS-04) |
| «Caja de N» en listas y compras | Q-Lista-revisar | Falta (FDIS-05) |
| Vista de las páginas del PDF de una lista | Q-Lista-revisar | Falta; se muestra un dibujo |
| Piezas en pedidos de fiambres | Q-Pedido-enviado | Falta |
| Sugerencias de la IA dentro de Reposición | Q-Reposicion | Falta; lleva al Asistente |
| «El Point no responde» como falla aparte | K-Espera-fallas | No se puede saber: solo vence el cobro |
| Cuántos precios cambiaron mientras mirabas | P-Aumento-confirmar | El backend avisa que cambiaron, no cuántos |
| Precio por litro en la etiqueta de góndola | P-Etiquetas | Parece hecho en T-CERO-10 (`textos_etiqueta.go`); no lo comprobé en la pantalla |
| Cartel «Fiestas», diseños guardados de WhatsApp, color por rubro | — | Afuera a propósito (PROMPT-FRONTEND) |
| `saldo_centavos` de la factura y `refacturable_centavos` de la venta | L-, C-Ventas | `BACKEND-PENDIENTE.md:371-377` dice que faltan; en el código hay rastros de los dos. Ver «Sospechas» |

## 4. Revisado y bien

**E. Interfaz gráfica (ADR 0028)**
- **Control visible para cada acción:** las acciones de caja de `config/atajos.json` que revisé (33 de 49; no miré una por una las de pestañas del panel y medios del cobro) tienen botón o ítem de menú: barra del ticket y «Más» (`CajaAccionesTicket.svelte:86-106`), «Caja y turno» (`CajaPC.svelte:1086-1121`), cobrar, buscar, consultar, restar, sumar y quitar renglón. Mandar a espera: «Guardar este ticket en espera» (`ModalEspera.svelte:243`).
- **Nada depende solo del color:** `base/Estado.svelte` lleva siempre ícono y palabra; los textos en rojo o ámbar condicionales que encontré (vencimientos, diferencias de stock, deuda pasada, días sin cambiar precio) llevan palabra o signo.
- **Foco visible:** regla única en `app.css:143-156` (anillo azul, amarillo sobre azul, por dentro en filas). Los usos de `sin-aro` son campos cuyo recuadro dibuja el foco (`focus-within`) o contenedores con `tabindex="-1"`. No hay `outline: none` suelto.
- **Sin plegables:** ningún `<details>`/`<summary>` en `frontend/src`.
- **Sin sombras ni desenfoques:** los `shadow-[inset…]` son la barra azul de la fila elegida, como pide SISTEMA.md.
- **Letra:** piso de 12 px lógicos (`--text-minimo`); las únicas letras más chicas son las miniaturas de etiquetas y carteles, que el sistema exceptúa.
- **Botones de solo ícono:** llevan `aria-label` y `title` (ejemplo: `CajaTicket.svelte:263-266`).
- **Teclas no escritas en los botones:** `kbd.tecla-alt` oculto salvo con Alt o «Teclas» (`app.css:158-161`, `:209-226`).
- **Contraste:** los colores de `app.css:37-81` son los de SISTEMA.md, que ya los declara AA. No los volví a medir.

**F. Fidelidad**
- Menú: 12 secciones en 5 grupos y menú corto del Cajero, como S4 y SISTEMA.md (`lib/gestion.ts:36-46`, `:213-217`).
- Corregidas desde la comparativa del 24/12 (comprobadas): «Importe libre» en la búsqueda, casilla «Imprimir la etiqueta al guardar» marcada, motivo por el que un rubro no se borra, orden de Ofertas y de «Lo que le comprás», Auditoría en «Todos», umbral rojo de precios, «Subiendo…» en gris, «Todavía no se probó», doble «Sin internet», «Dar de baja el cliente», «Para confirmar, escribí VOLVER», «En enero toca revisar la categoría», «PIN de X. Enter confirma.», entre otras.

## 5. Sospechas sin comprobar

- **Gestión a 1366×768:** a ese ancho la raíz vale 16 px (`app.css:32-34`) y la pantalla tiene 85 rem de ancho; las láminas de gestión solo existen a 1920 (96 rem). Hay 201 `truncate` sin `title`: es probable que en tablas anchas (Compras, Facturas, Cobros) haya textos cortados sin forma de leerlos enteros. Hay que mirarlo con la app.
- **`BACKEND-PENDIENTE.md` desactualizado:** las líneas 362-377 dicen «resuelto» y debajo listan como faltante cosas que ya existen («Qué se paga», «Imprimir la lista»), y marcan «Falta el backend» en `saldo_centavos` y `refacturable_centavos`, que aparecen en `contabilidad/adaptadores/http/clientes.go:22` y `sqlite/imputaciones.go:38`. No verifiqué si llegan a la pantalla.
- **Motivos de ARCA y de Drive que se cortan** (I-Facturas-pendientes, H-Copias): declarados el 24/12; no los pude ver sin la app.

## 6. Para otros

- **Backend:** FDIS-01 (`factura_pedida`), FDIS-04 (intentos en `/api/operador`), FDIS-05 (`presentacion`).
- **Documentación:** limpiar `docs/tareas/BACKEND-PENDIENTE.md` (secciones resueltas que siguen listando faltantes; línea 848 pide borrar una declaración de `clientesApi.ts` que ya no está).
- **Teclado (tema D):** `buscar_referencia` (B) está en el mapa y en `teclado/caja.ts:237` como una búsqueda más; no tiene botón propio, comparte «Buscar».
- **Lienzo:** falta la lámina de «Lotes de tarjeta»; varias K- quedaron viejas frente a `cobro-una-sola-pantalla`.

## 7. No revisado

- Comparación visual lámina por lámina (medidas, espacios, colores, cortes de texto): pide la app levantada. Es lo más grande que queda.
- Las 211 diferencias restantes de la comparativa del 24/12 (solo comprobé 25).
- `Emparejar`, `VisorCliente`, primer uso (`H-Primer-PIN`, `H-Primeros-pasos`): solo por la búsqueda de textos, sin lectura.
- Contraste medido y lectores de pantalla.
- El «sobra» completo: solo miré pestañas, secciones y bloques grandes; puede haber botones o estados sueltos que el lienzo no dibuja.
