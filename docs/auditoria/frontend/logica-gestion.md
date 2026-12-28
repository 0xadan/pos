# Auditoría del frontend — lógica de las pantallas de gestión (2026-12-26)

- Base: rama `frontend/desde-cero`, commit `ecad1889` más los cambios sin commitear del árbol.
- Alcance: lógica de `frontend/src/views/` Productos, Ofertas, Clientes, Compras, Etiquetas, Informes, Hoy, PanelControl, Configuracion, Conciliacion, LotesTarjeta, Asistente, Emparejar y VisorCliente, con sus componentes, stores y `frontend/src/lib/`. La caja y el cobro no.
- Método: solo lectura del código, siguiendo cada cadena de llamadas hasta la API (y el manejador de Go cuando hizo falta ver el contrato). No se levantó la aplicación ni se corrieron suites. Skills leídos: `frontend-svelte`, `dinero-centavos`.
- Resultado en una línea: no encontré ningún error crítico ni alto. La plata se calcula en enteros y casi todo lo calcula el backend; los formularios grandes tienen guarda de doble envío y de respuesta vieja. Lo que hay es un hallazgo medio y seis bajos.

| Gravedad | Cantidad |
| :--- | :--- |
| Crítico | 0 |
| Alto | 0 |
| Medio | 1 |
| Bajo | 6 |

## Hallazgos

### FGES-01 — Configuración pierde lo cargado sin avisar al cambiar de sección o de pantalla
- Gravedad: Medio
- Pantalla y archivos: Configuración › «Local y equipos», «Caja y teclas» (incluye el editor de teclas) y «Fiado, precios y stock». `frontend/src/views/Configuracion.svelte:385-463`, `components/configuracion/LocalYEquipos.svelte:56-57`, `PreciosStock.svelte:117-118`, `FlagsCaja.svelte:40-41`, `Atajos.svelte:64`; `stores/sinGuardar.svelte.ts:48-58`; `stores/ruta.svelte.ts:36`.
- Regla que rompe: guía de diseño §9 «Cambios sin guardar» (`docs/diseno/GUIA-ALMACEN.md:120`; auditoría 2026-12-20): salir con cambios tiene que preguntar.
- Pasos para reproducir: 1) Entrar como Dueño a Configuración › Local y equipos. 2) Cambiar el nombre del local, la dirección y el ancho de la impresora, sin tocar «Guardar». 3) Hacer clic en «Caja y teclas» en el menú de la izquierda (o apretar Esc, o ir a otra pantalla). 4) Volver a «Local y equipos».
- Se esperaba: la ventana «Tenés cambios sin guardar», como en la ficha de producto, de oferta, de proveedor, de grupo, de CUIT y de cuenta de cobro.
- Pasó: la sección se desmonta y lo escrito se pierde sin ningún aviso.
- Evidencia (cadena completa): cada sección guarda lo que se edita en un `$state` propio (`b`, `teclas`) y se dibuja dentro de `{#if seccion === …}` (`Configuracion.svelte:386-463`), así que cambiar el hash la desmonta. `ruta.svelte.ts:36` solo frena si `alIntentarSalir` da falso, y eso pasa únicamente si alguna ficha se anotó con `anotarSinGuardar`. En todo `components/configuracion/` solo se anotan `Cuits.svelte` y `CuentasCobro.svelte` (búsqueda de `anotarSinGuardar` en `frontend/src`: 6 archivos, ninguno de estas secciones). Busqué por qué podría ser falso: no hay otro mecanismo (`beforeunload`, borrador en un store) en esas secciones. No lo corrí en el navegador.
- Arreglo sugerido: que cada sección con `GuardarPanel` se anote con `anotarSinGuardar` usando el `cambio(...)` que ya calcula para prender el botón. El editor de teclas es el que más duele: se pueden cambiar varias teclas antes de guardar.
- Esfuerzo: S

### FGES-02 — Oferta nueva: reintentar un alta que quedó sin respuesta puede pisar otra oferta con el mismo título
- Gravedad: Bajo (hace falta que se pierda la respuesta del alta)
- Pantalla y archivos: Ofertas › Oferta nueva. `components/ofertas/FichaOferta.svelte:501-512` y `:531`, `:517`.
- Regla que rompe: idempotencia («nunca reintentar a ciegas»); el alta de oferta no lleva clave de solicitud.
- Pasos: 1) Tener una oferta vigente «2x1 Coca» de tipo Cantidad, sin ventas todavía. 2) Crear otra oferta nueva con el mismo título y tipo y otros productos. 3) Que el primer «Guardar» falle con «Sin conexión». 4) Tocar «Guardar» de nuevo.
- Se esperaba: que se cree la oferta nueva o que avise que no sabe si quedó creada.
- Pasó (por lectura): con `altaIncierta` la ficha lista las ofertas y toma como propia la primera que tenga el mismo título y tipo y no haya terminado (`:505`), pone `idActual = hallada.id` y manda `modificar(actual, cuerpo)` (`:531`): cambia la oferta vieja con los datos de la nueva. Si el alta sí había llegado, además queda la nueva creada. No hay índice único sobre el título en `backend/migrations/` que lo impida; el backend solo frena si la vieja ya tuvo ventas (`oferta_con_ventas`).
- Arreglo sugerido: comparar también los productos y la fecha de creación (posterior al intento), o mejor una `clave_solicitud` en el alta de ofertas.
- Esfuerzo: S (pantalla) / M (con clave en el backend)

### FGES-03 — Dar de baja mercadería (merma) no lleva clave de solicitud
- Gravedad: Bajo
- Pantalla y archivos: Informes › Mermas › «Dar de baja». `components/mermas/ModalMermaBaja.svelte:239`, `lib/mermasApi.ts` (el cuerpo no lleva clave), `backend/internal/catalogo/adaptadores/http/mermas.go` (no la lee).
- Regla que rompe: idempotencia. El ajuste de stock de la ficha sí la tiene (`stores/ajusteStock.svelte.ts:38`, `lib/stockApi.ts:132`).
- Pasos: registrar una baja, que la respuesta se pierda («Sin conexión»), tocar de nuevo «Dar de baja».
- Se esperaba / Pasó: una sola baja / quedan dos, y el stock baja dos veces. El doble clic sí está cubierto (`enviando`, `:217`); lo que no está cubierto es repetir tras una respuesta perdida. También lo puede hacer un Cajero.
- Arreglo sugerido: `clave_solicitud` por formulario, como en el ajuste de stock (hace falta el backend).
- Esfuerzo: M

### FGES-04 — «Precios sin cambiar»: si falla al cambiar el plazo no avisa, y una carrera deja la tabla a medias
- Gravedad: Bajo
- Pantalla y archivos: Informes › Precios sin cambiar. `views/PanelControl.svelte:47-64`, `:66-88`, `:117`.
- Pasos (a): con la tabla cargada, elegir «Más de 90 días» y que el pedido falle. Pasó: `error = true`, pero el aviso solo se dibuja con `error && total === null` (`:117`); queda la tabla del plazo anterior sin ningún mensaje.
- Pasos (b): con «Reintentar» de una página que falló a la vista, cambiar el plazo y tocar «Reintentar» antes de que conteste. `verMas` pide un token nuevo (`:68`) e invalida a `cargar`, que entonces no apaga `cargando` (`:62`): se mezclan filas del plazo viejo con páginas del nuevo y el efecto que trae el resto (`:91`) no vuelve a correr.
- Arreglo sugerido: mostrar el error también con tabla cargada; que `verMas` no se pueda lanzar con `cargando` en curso, o usar vigencias separadas.
- Esfuerzo: S

### FGES-05 — Varias subidas de archivos no controlan tamaño ni tipo en la pantalla
- Gravedad: Bajo (el backend sí corta: `MaxBytesReader` en `importador.go:269`, `fotos.go:74`, `modelos_etiqueta.go:30`)
- Archivos: importador de StarPOS `components/productos/importador/Importador.svelte:143-147`; foto de producto `components/productos/FotoProducto.svelte:131-139` y `:151-156`, `ModalFotoProducto.svelte:44-60` (el archivo entero se pasa a `data:` en memoria antes de cualquier control); modelos de etiqueta y de cartel `components/etiquetas/ZonaArchivo.svelte:32` y `:48` (el arrastre acepta cualquier archivo) con `SubirModeloEtiqueta.svelte:111` y `SubirModeloCartel.svelte:76` (`await f.text()` del archivo completo); lista del primer uso `components/primeruso/PrimerUso.svelte:192`.
- Bien hechas, para copiar: boleta (`lib/boletaVista.ts:122-127`), lista de corredor (`lib/listaVista.ts:86-92`), certificado (`components/configuracion/DatosFiscalesCuit.svelte:69-75`), adjunto del asistente (`lib/asistenteVista.ts:279-283`).
- Pasó: un archivo equivocado y pesado (un video arrastrado a la zona del SVG, una foto de 40 MB) se lee entero en la PC de 4 GB antes de que el backend lo rechace con su mensaje.
- Arreglo sugerido: el mismo control de tipo y peso de `validarArchivoLista`, antes de leer.
- Esfuerzo: S

### FGES-06 — El margen negativo de un grupo se redondea distinto en la ficha que en la lista
- Gravedad: Bajo
- Archivos: `components/productos/ModalGrupoNuevo.svelte:56` y `FichaGrupoPrecio.svelte:103` usan `Math.round(pb / 10) / 10`; la lista usa `textoGanancia` (`lib/grupoPrecio.ts:90-95`, mitad lejos de cero) y la ficha de producto `unDecimal` (`BloquePrecioProducto.svelte:271`).
- Pasó: con −1,25 % la ficha del grupo dice «−1,2 %» y la lista «−1,3 %» (`Math.round` lleva la mitad negativa hacia arriba). Solo se ve cuando el precio queda bajo el costo y la segunda cifra decimal es 5. Es texto: no decide ningún importe.
- Arreglo sugerido: usar `textoGanancia` en los dos lugares.
- Esfuerzo: S

### FGES-07 — El nombre del historial de precios se pide sin descartar la respuesta vieja
- Gravedad: Bajo
- Archivo: `views/Productos.svelte:124-132` (el efecto de al lado, `:105-121`, sí usa `vigente`).
- Pasó: pasando de `#/productos/<A>/historial` a `#/productos/<B>/historial` (por dirección o historial del navegador), si contesta último el pedido de A el título queda con el nombre de A sobre los precios de B.
- Arreglo sugerido: la misma bandera `vigente` con limpieza del efecto.
- Esfuerzo: S

## Revisado y bien

1. **Cálculos de plata, márgenes, aumentos y redondeos.** `lib/dinero.ts` trabaja todo con enteros y `BigInt`, mitad lejos de cero, igual que `shared/dinero`. No hay `parseFloat` ni `toFixed` sobre importes (los únicos son tamaños en MB y medidas de dibujo). El aumento masivo solo valida y manda; el cálculo y el redondeo son del backend, con vista previa obligatoria y huella (`AumentoMasivo.svelte:204-209`). Precio sugerido y costo con impuestos se piden a la API con número de pedido para descartar respuestas viejas (`lib/precioProducto.ts:85-175`). Margen de oferta: mismo truncado que el backend (`lib/margenOferta.ts` contra `ofertas/dominio/piso.go:75`). Compras: total, unitario de pack, descuento y desglose iguales a `catalogo/dominio/compra.go:183-236`.
2. **Formularios.** Ficha de producto: guarda de doble envío (`guardando`), confirmación de grupo, guardado a medias con reintento, y todo lo que sigue al alta está atrapado (no queda una ficha «nueva» con el producto ya creado). Compra: borrador en un store que sobrevive a salir y volver, `clave_solicitud` por borrador, detección de «es otra compra» (`FormCompra.svelte:455-459`), aviso si queda un renglón sin agregar. Corrección de deuda inicial: clave que cambia solo si cambian los datos. Lote de tarjeta: ficha con `{#key}` por lote, lo tipeado no pasa al lote siguiente. Cliente: límite, plazo y deuda validados antes de mandar.
3. **Listas, filtros, búsqueda y paginación.** Lista de productos, clientes, precios, conciliación, lotes y buscador de compras llevan contador de pedido o `crearVigencia` y descartan la respuesta vieja. La cuenta del cliente se remonta por cliente (`ClientesPantalla.svelte:226`).
4. **Acciones con PIN.** `lib/pinGestion.ts`, `lib/ventanaPin.ts` y `stores/ventanaPin.svelte.ts`: el PIN viaja en el mismo pedido de la acción, nunca se guarda, el error de PIN deja la ventana abierta y cualquier otro error vuelve a la pantalla; con el Dueño verificado se manda vacío y si el backend lo pide igual, se abre la ventana. Guardar varias partes de Configuración con un PIN no repite lo ya guardado (`Configuracion.svelte:281-304`).
5. **`$effect` en bucle.** Revisé los de Productos, FichaOferta, FormCompra, PanelControl, Conciliacion, Hoy, Asistente y Configuracion: los que escriben estado lo hacen con `untrack` o cortan por condición. No encontré ninguno que se vuelva a disparar solo.
6. **Estados de error y vacío.** Presentes en las listas y fichas revisadas (salvo FGES-04).
7. **Datos del Dueño para un Cajero.** `lib/gestion.ts:205-222` veda Hoy, Compras, Ofertas, Conciliación, Lotes, Control y Asistente; Informes deja solo Ventas y Mermas; Productos saca costos, márgenes, historial, movimientos, grupos, aumento, sinónimos, fotos y balanza (también entrando por la dirección, `Productos.svelte:56-79`); Clientes no muestra el resumen; Configuración no pide CUIT ni usuarios. El backend valida igual.

## Sospechas sin comprobar

- **Alta de producto duplicada.** `POST` de producto no lleva clave (`lib/altaProducto.ts:29`). Si la respuesta se pierde, la ficha sigue como «nueva» y un segundo «Guardar» crearía otro producto igual (el código daría 409 y avisaría). No miré si el backend lo frena por nombre.
- **Aumento masivo con respuesta perdida.** Sin clave: si el aumento se aplicó y la respuesta no llegó, el reintento da «Los precios cambiaron mientras tanto» y la vista previa nueva muestra un segundo aumento sobre el ya aplicado. El mensaje no dice que el primero pudo haber entrado.
- **Ficha de oferta, respuesta tardía.** Si se sale de la ficha con «Salir sin guardar» mientras un guardado está en vuelo, `aplicar` (`FichaOferta.svelte:470-494`) vuelve a esa oferta y la carga de la otra no se invalida. Necesita dos clics en milisegundos; no lo probé.
- **Configuración para el Cajero.** La ruta sigue abierta para él (`lib/gestion.ts:209`) y ve Copias de seguridad y Asistente e IA. Las acciones piden PIN, pero no revisé pantalla por pantalla qué datos se le muestran.

## Para otros

- **Backend / dinero:** el total de una compra por pack es `unitario redondeado × unidades`, no `packs × costo del pack` (`catalogo/dominio/compra.go:183` y `:228`): 3 packs de 12 a $1.000 dan $2.999,88. La pantalla hace lo mismo, así que coinciden entre sí, pero no con la boleta ni con lo que se le debe al proveedor.
- **Backend / seguridad:** `POST /api/catalogo/aumento` no recibe PIN (`catalogo/adaptadores/http/aumento.go:99-111`). Ver contra RN-21 si el aumento masivo lo pide.
- **Backend:** mermas y alta de oferta sin `clave_solicitud` (FGES-02 y FGES-03).
- **Caja:** `components/ModalDevolucion.svelte:395` y `:463` muestran la cantidad con `cant / 1000`: un pesable sale «0.25» con punto, no «0,250 kg».

## No revisado

- Etiquetas y carteles (cola, modelos, rasterizado), VisorCliente y Emparejar más allá de una lectura rápida de Emparejar.
- Compras: Leer boleta, Subir lista, Reposición, agenda y ficha de proveedor (solo vi sus validaciones de archivo).
- Configuración: cuentas de cobro y Mercado Pago, CUIT y ARCA, usuarios, backup y Drive, diagnóstico (solo el guardado común y el PIN).
- Hoy e Informes de ventas, rentabilidad y mapa: solo el armado de la pantalla, no cada cifra.
- Asistente: solo la vista, no `lib/asistente.ts` entero.
- Rubros y categorías, sinónimos, genéricos, importador (solo la subida) y grupos de precio (solo el margen).
- Nada se probó en el navegador: FGES-01 está comprobado por la cadena de código, no por reproducción.
