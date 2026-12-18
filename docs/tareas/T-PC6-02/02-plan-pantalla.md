# Plan de pantalla — T-PC6-02 (modo frontend, carril c3)

Diseño aprobado por el Dueño (2026-12-16): `diseno.md`. Mandan los dibujos de Almacén en `../pos-rediseno/almacen/project/` (ADR 0076); PNG de Mostrador en `../pos-rediseno/bocetos/T-PC6-02/render/`. Contrato: `02-plan.md` → «Contrato de la API». Sin cambios de backend ni teclas nuevas. **Fuera** (son de T-PC6-03): `PedidoRecibido/Recibir/Anular/Anulado/ConCompras409/EnviadoConCompras/EnviadoCierre/YaCerrado`, `PedidosCerrados`, `ReposicionAgenda`.

**Zona:** `pantalla-compras`. No reserva migración, ADR ni propuesta.

## Rutas (subpáginas de Compras; sin rutas nuevas en `App.svelte`)
- `#/compras/reposicion` lista sugerida · `#/compras/reposicion/pedidos` historial · `#/compras/reposicion/pedidos/<id>` pedido (`BORRADOR` se edita, `ENVIADO` es de solo lectura).

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `lib/reposicionApi.ts` (+test) | N | 7 rutas; camelCase; `ErrorApi` con el código: `reposicion({dias, proveedorId})`, `pedidos({estado, proveedorId, limite:500})`, `crear`, `pedido(id)`, `guardar(id, cuerpo)` (PUT), `descartar(id)` (204), `enviar(id)` (cuerpo `{}`). |
| `lib/reposicionVista.ts` (+test) | N | Lógica pura (abajo). |
| `lib/guardadoBorrador.ts` (+test) | N | Guardado automático sin DOM (abajo). |
| `lib/compra.ts` (+test) | M | `PestanaCompras` suma `'reposicion'`; `destinoLectura` → `'buscar_pedido'` solo con borrador abierto y sin modal; si no, `'ignorar'`. |
| `views/Compras.svelte` | M | `pestanaDe` suma `'reposicion'`; monta `<Reposicion>`; `alLeer` manda `buscar_pedido` al buscador del borrador, lo demás `audio.error()`. |
| `components/compras/ListaCompras.svelte` | M | Secundario «Reposición» entre «Proveedores» y «Leer boleta» (`ComprasReposicion`). |
| `components/compras/reposicion/Reposicion.svelte` | N | Enrutador de la subpágina (`subvista(partes)`). |
| `…/ReposicionLista.svelte`, `PedidosLista.svelte`, `PedidoBorrador.svelte`, `PedidoEnviado.svelte`, `ModalEnviarPedido.svelte`, `ModalDescartarPedido.svelte` | N | Ver mapeo. |
| `e2e/compras-reposicion.spec.ts` | N | HU-14 y CP-70. |

Se reusan: `CabeceraGestion`, `Chips`, `Desplegable`, `CampoGestion`, `Buscador`, `TablaGestion`/`FilaGestion`, `Insignia`, `AvisoGestion`, `EstadoVacio`, `MarcoModal`, `formatearPantalla`, `fechaDiaMes`, `fechaHoraAR`, `mensajeError`, `crearAudioWeb`.

## Vista pura (`reposicionVista.ts`)
- `textoCantidad(mil, tipo)`: `NORMAL` «24»; `PESABLE` <1000 en «800 g», desde 1000 en kg con coma sin ceros de sobra («4,2 kg»); enteros (`BigInt`).
- `textoBultos(mil, pack)`: «3 bultos» solo si `pack>1` y la cantidad es múltiplo exacto de `pack*1000`. `textoPack`: «—» en `PESABLE`.
- `sumarPack`/`restarPack`: de a `pack*1000` (`NORMAL`: «−» se apaga si quedaría <1000; `PESABLE`, pack 1: de a 1000, «−» se apaga si quedaría ≤0). Tope 999 999 999.
- `cuerpoDesdeGrupo` (POST: cantidad = sugerida, pack de la reposición, `incluye_costos:false`), `cuerpoDesdePedido` (PUT, reemplazo completo).
- `validarDias(texto)`: entero 1–90, si no «Elegí entre 1 y 90 días.» sin pedir al backend. `rangoTexto` «Del 10/12 al 16/12». `textoVacio(dias)` «Sin ventas en estos 7 días.» (con 1: «Sin ventas en este día.»).
- `borradorPorProveedor`, `insigniasGrupo` («Borrador» / «Sin teléfono»; botón «Editar pedido» si hay borrador, «Armar pedido» si no), `estadoDeChip` (Todos→sin filtro, Borradores→`BORRADOR`, Enviados→`ENVIADO`), `fechaFila` (`enviado_en ?? created_at`, «16/12 10:42»), `accionError(codigo)` (`pedido_no_editable`/`pedido_ya_enviado`→`recargar_enviado`; `padre_inactivo`→`aviso`; `no_existe`→`volver`; resto `aviso`), `subvista(partes)`.

## Guardado automático (`guardadoBorrador.ts`)
`crearGuardado(put, {esperaMs: 400})`: `cambiar(estadoLocal)` reprograma; **un solo PUT en vuelo**, lo que cambia mientras tanto se junta (gana lo último, siempre foto completa); `vaciar()` manda lo pendiente ya y espera el PUT; `cancelar()`; `estado`: `guardado|guardando|error`. La respuesta del PUT solo pisa campos del servidor (costos, total, `texto_vista_previa`, `url_whatsapp`, ids) y solo si no hay cambios locales más nuevos; nunca pisa lo que se está escribiendo. «+», «−», ✕, cantidad/pack, «Incluir último costo» y sumar producto llaman a `cambiar`; texto «✓ Guardado» / «Guardando…». «Enviar pedido», «Volver» y «Descartar» llaman antes a `vaciar()`; al desmontar, `vaciar()` sin esperar. Si falla: `AvisoGestion` rojo; el siguiente cambio o `vaciar()` reintenta; el modal de envío no abre si `vaciar()` falló.

## Mapeo artboard → componente (textos literales de los dibujos)
- `ComprasReposicion` → secundario «Reposición» en `ListaCompras`.
- `Reposicion`, `ReposicionFiltro` → `ReposicionLista`: `h1` «Reposición», miga «Compras › Reposición», secundarios «Volver a la lista» y «Pedidos». Chips «7 días · 15 días · 30 días · Otro» («Ventas de los últimos»), rango, desplegable «Proveedor» («Todos»/uno → `proveedor_id`). Columnas «Producto» (nombre; abajo marca · rubro), «Vendido», «Pack», «Sugerido»; sin `tickets`. Fila de grupo `bg-suave`: nombre, «N productos», insignias, botón chico. «Armar pedido» = POST y abre; «Editar pedido» abre el borrador; «Sin proveedor» sin botón.
- `ReposicionVacia`, `ReposicionErrorDias` (error «✕ Elegí entre 1 y 90 días.» al lado del campo «Otro»; la tabla no salta; vale local y 400), `ReposicionNoCarga` («✕ Algo falló. Probá de nuevo.» + «Reintentar»; sin red `MENSAJE_SIN_CONEXION`), `ReposicionProveedorBaja` (409 al armar: aviso rojo «El proveedor está dado de baja.»).
- `PedidoBorrador`, `PedidoBorradorCostos` → `PedidoBorrador`: «Pedido a <proveedor>», miga «Compras › Reposición › Borrador», «Volver a Reposición», «Descartar», primario «Enviar pedido». Buscador «Escaneá o buscá el producto para sumarlo» (`productosApi.listar({texto})`, sin `PRECIO_LIBRE`; un resultado lo suma, varios lista; ya presente se marca; nuevo entra con 1 unidad/1 kg, sugerido «—»). Columnas «Producto · Sugerido · Cantidad · Unidades por pack» (+«Último costo»). Filas de 72 px, «−»/«+» de 48 px (`aria-label` «Menos»/«Más»), cantidad editable 22/800 (pesable acepta kilos con coma), «3 bultos», pack editable (pesable «—»), ✕ «Quitar» (se apaga con un solo ítem). Casilla «Incluir último costo»: columna de costo por ítem y «Total estimado $…» con los valores del backend.
- `PedidoProveedorBaja`, `PedidoProductoBaja`: 409 `padre_inactivo` en PUT/enviar → aviso rojo con el mensaje del backend, sin nombrar el producto.
- `PedidoEnviar`, `PedidoEnviarCostos`, `PedidoEnviarCopiado` → `ModalEnviarPedido` (640 px): «Para» proveedor y teléfono, recuadro `texto_vista_previa` (`whitespace-pre-line`), nota «Después de enviarlo no se puede editar.», «Copiar texto» → «✓ Copiado» 2 s (si falla el portapapeles, sonido de error), primario «Enviar por WhatsApp».
- `PedidoEnviarSinTelefono`: «Sin teléfono» deshabilitado, «Copiar texto», primario «Marcar como enviado» (llama a `enviar`, `url_whatsapp:null`, muestra el enviado).
- `PedidoDescartar`: «¿Descartar el pedido?», «No se puede deshacer.», botón de peligro «Descartar pedido» → `POST /descartar` y vuelve.
- `PedidoEnviado`, `PedidoEnviadoSinTelefono` → `PedidoEnviado`: miga «Compras › Reposición › Pedidos», «Volver a Pedidos», «Copiar texto» (`texto_enviado`), «Abrir WhatsApp» (`<a href target=_blank rel=noopener>`; sin teléfono, «Sin teléfono» deshabilitado), insignia «✓ Enviado · 16/12 10:42 · Dueño», tabla sin costos, tarjeta «Texto enviado».
- `PedidoYaEnviado`, `PedidoNoEditable`: ante 409 `pedido_ya_enviado`/`pedido_no_editable` → `GET /api/pedidos/{id}` y `PedidoEnviado` con aviso ámbar «Ese pedido ya fue enviado.» / «Ese pedido ya se envió y no se puede editar.».
- `Pedidos`, `PedidosVacia` → `PedidosLista`: `h1` «Pedidos», chips «Todos · Borradores · Enviados», desplegable «Proveedor», columnas «Fecha · Proveedor · Productos · Usuario · Estado» («✓ Enviado»/«Borrador») con «Ver»/«Editar»; vacía «Todavía no hay pedidos.». `404 no_existe`: «Eso no existe.» + «Volver a Reposición».

## WhatsApp
En el mismo clic, antes de cualquier `await`, `window.open('about:blank','_blank')` (patrón `abrirVentanaPdf`); tras `enviar(id)` con `url_whatsapp`, `ventana.location.href = url`; con `null` o error, se cierra la ventana. Si el navegador no abre (o Tauri), queda «Abrir WhatsApp». La pantalla nunca arma el enlace.

## Solo Dueño
`compras` ya está en `VEDADAS_AL_CAJERO` (`lib/gestion.ts`) y el backend da 403: solo una aserción e2e.

## Pruebas
- Vitest: `reposicionApi`, `reposicionVista` (24, «4,2 kg», «800 g», «3 bultos», 24→36 pack 12, «−» apagado, `validarDias` 0/91/«a»/1/90, `accionError`, `subvista`), `guardadoBorrador` (400 ms, un PUT, gana lo último, `vaciar`, no pisa lo editado, error y reintento), `compra.test.ts`.
- e2e `compras-reposicion.spec.ts` (`@PC-6`, datos por `page.request`, nombres únicos): (a) HU-14 rotación 24 y 12 en orden; (b) armar, «+» en yerba = 36 y «3 bultos», «✓ Guardado», vista previa «Yerba 1kg x 36»/«Azúcar 1kg x 12» sin `$`, enlace `https://wa.me/5491112345678?text=` y «✓ Enviado»; (c) con costos, «Total estimado»; (d) CP-70 sin teléfono: «Sin teléfono» apagado, «Copiar texto», «Marcar como enviado» sin enlace; (e) 409 con dos pestañas; (f) descartar; (g) «Otro» 91; (h) historial con chips; (i) lector en el borrador suma y en la lista suena error; (j) Cajero sin Compras (`operador-cajero.spec.ts`).
- Specs afectadas: `scripts/agentes/specs_afectadas.py <base> T-PC6-02`. `make test-frontend` por tanda; `make test`, `make lint` y e2e afectadas al cierre. Comparación lado a lado contra Almacén 1366×768 (rol `disenador`).

## Riesgo y revisores
Riesgo normal (solo pantalla, sin PIN ni secretos). Revisores: alcance, caja (lector RN-15 en Compras), disenador.

## Decisiones mínimas no dibujadas (a confirmar por el Dueño delegado)
Pesables «+/−» de a 1 kg; producto sumado entra con 1 unidad/1 kg; ✕ apagado con un solo ítem; fecha del historial `enviado_en ?? created_at`; con `dias=1` el vacío dice «Sin ventas en este día.»; fallo de guardado = aviso rojo arriba; historial máx. 500 sin paginar.

## Cambios del Dueño delegado (vuelta 1, aplicados)
1. e2e (b): la insignia del enviado se afirma completa («✓ Enviado · dd/mm hh:mm · <usuario que envió>»): HU-14 pide fecha y usuario.
2. e2e (c): con «Incluir último costo» la vista previa **y** el `text=` del enlace `wa.me` traen `$`; sin costos no hay `$` ni en el enlace.
3. e2e (b)/(e): un pedido `ENVIADO` no muestra «+», «−», ✕ ni campos editables (CP-70 «no se puede editar»), además del 409 con dos pestañas.
4. «Armar pedido»: el backend no garantiza un solo borrador por proveedor. El botón se apaga mientras el POST está en vuelo y, antes de crear, se vuelve a pedir `GET /api/pedidos?estado=BORRADOR` (`borradorPorProveedor` con datos frescos); si ya hay, abre ese. Prueba (Vitest o e2e) de doble toque.
5. 409 `padre_inactivo` al armar, guardar o enviar: se muestra el mensaje que trae el backend (proveedor o producto), no un texto fijo.
6. Cantidades: lo tecleado pasa a milésimas con enteros, sin `float`. `NORMAL` solo enteros ≥ 1; `PESABLE` kilos con coma y hasta 3 decimales, > 0; tope 999 999 999; pack 1–9999. Lo inválido no llama a `cambiar()` y marca el campo. Vitest: «1,5»→1500, «0», «1,2345», «abc», pack 0 y 10000.
Decisiones mínimas no dibujadas: aprobadas las siete.
