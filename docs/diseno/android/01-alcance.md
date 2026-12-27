# POS en el celular · Paso 1 · Mapa de alcance y propuestas

> Entregable 1 de `docs/diseno/CONTEXTO-ANDROID.md` (sección 7). Es diseño: no cambia el documento maestro ni el backend.
> Las dos direcciones estéticas están dibujadas en `01-direcciones.html` (abrir en el navegador).
> Fecha: 2026-12-26. Relevado contra el backend de la rama `frontend/desde-cero`.

## 1. Para qué sirve el celular (y para qué no)

La PC es la caja. El celular es **lo que pasa lejos de la caja**: la góndola, el depósito, el mayorista y la casa del Dueño.

| Dónde | Qué hace falta resolver | Cómo se está |
|---|---|---|
| Góndola | Ver un precio, cambiarlo, sacar la etiqueta, sacar la foto | De pie, una mano, luz fuerte |
| Depósito | Anotar un faltante, ver stock, fecha de vencimiento | De pie, manos ocupadas |
| Mayorista | ¿Me conviene este pack? ¿Qué me falta comprar? | Sin conexión al local, con el carro |
| Fuera del local | ¿Cómo va el día? ¿Entró la transferencia? Publicar una oferta | Sentado, sin apuro |
| Vereda o cola larga | Vender algo sin pasar por la PC | Apurado, con el cliente delante |

No es para: cierre Z, configuración fiscal, certificados, restaurar backups, aumentos masivos ni editar modelos de etiqueta o cartel. Eso queda en la PC; el celular a lo sumo **avisa** y dice «Esto se resuelve en la PC».

## 2. Quién lo usa

| Rol | Qué ve | Estado |
|---|---|---|
| **Dueño** | Todo lo de esta lista | Existe (rol Dueño) |
| **Cajero** | Consultar precios, vender, etiquetas, faltantes, clientes y fiado, notas del turno. Sin costos, márgenes, tablero ni asistente | Existe (rol Cajero y sus permisos) |
| **Cajero que hace las compras** | Lo del cajero, más «Compra de hoy»: el pedido que le mandó el Dueño, con último costo y sin ganancias (ver §8) | `[Backend futuro · nuevo]` N10, N11 |
| **Repositor** | Solo stock, fotos, vencimientos, etiquetas y faltantes. Sin plata | `[Backend futuro · nuevo]` N7 |

## 3. Qué existe hoy y qué falta

Leyenda: **Existe** = hay ruta y regla en el backend, es trabajo de pantalla. **`[Backend futuro · plan]`** = lo pide el plan AND-1 a AND-3 pero todavía no está programado. **`[Backend futuro · nuevo]`** = idea nueva de este diseño, fuera del plan.

### 3.1 Lo que ya se puede dibujar sobre el backend actual

| Función en el celular | Tarea del plan | Rutas que ya existen |
|---|---|---|
| Buscar y consultar un producto (precio, stock, foto, oferta) | T-AND1-02 | `GET /api/productos`, `GET /api/caja/consultor/{codigo}` |
| Alta rápida de un producto que no existe | T-AND1-02 | `POST /api/productos`, `GET /api/catalogo/ean/{codigo}` |
| Cambiar precio y costo | T-AND1-02 | `PUT /api/productos/{id}` (ver P7) |
| Etiquetas: encolar, ver la cola, imprimir en la Epson | T-AND1-02 | `GET/POST /api/etiquetas`, `POST /api/etiquetas/imprimir` |
| Vender y cobrar (el ticket es por dispositivo) | T-AND1-02 | `/api/caja/ticket/*`, `/api/caja/cobrar`, cobros QR, Point y transferencia |
| Clientes: deuda, movimientos, cobrar una deuda | — | `GET /api/clientes/deudores`, `POST /api/clientes/{id}/pagos` |
| Asistente (pregunta escrita y foto de boleta) | T-AND1-03 | `POST /api/asistente/mensajes` |
| Foto de producto y quitar fondo | T-AND3-01 | `POST /api/productos/{id}/foto`, `POST …/foto/quitar-fondo` |
| Publicar oferta: datos, diseños y texto con IA | T-AND3-02 | `GET /api/ofertas/{id}/publicacion`, `POST /api/ofertas/publicacion/texto-ia`. La imagen la arma la pantalla; Compartir es solo del celular |
| Faltantes («se acabó») | — | `GET /api/faltantes`, `POST/DELETE /api/productos/{id}/faltante` |
| Pedido sugerido y pedidos a proveedores | — | `GET /api/reposicion`, `/api/pedidos/*` |
| Leer una boleta con la cámara | — | `POST /api/compras/boleta/leer` y `/confirmar` |
| Cobros recibidos de Mercado Pago | — | `GET /api/cobros-recibidos`, `POST …/no-es-venta` |
| Avisos de salud (backup, impresora, certificado, tope) | T-AND3-03 | `GET /api/salud/avisos` |
| Notas del turno | — | `GET/POST /api/notas-turno`, `POST …/hecha` |
| Fecha de vencimiento (una por producto) | — | `PUT /api/productos/{id}/vencimiento` |
| Mermas | — | `GET/POST /api/mermas` |
| Ajuste de stock de un producto (Dueño) | — | `POST /api/productos/{id}/stock/ajuste` |

### 3.2 `[Backend futuro · plan]` — lo pide el plan y hoy no está

| # | Qué falta | Problema que resuelve en el celular | Dónde va | Contrato mínimo sugerido |
|---|---|---|---|---|
| **P1** | Abrir el POS desde el celular | Hoy el servidor solo atiende a la propia PC: no hay forma de entrar | Antes de todo | Escuchar también en la interfaz de Tailscale con HTTPS; aceptar ese nombre en `Host`/`Origin`/CSP; servir `manifest.webmanifest` y el service worker; cookie `Secure` |
| **P2** | Emparejar el celular sin desconectar la caja | Hoy emparejar reemplaza el dispositivo «Caja PC»: el celular dejaría a la caja afuera | Pantalla «Vincular este celular» y Más › Dispositivos | `POST /api/dispositivos/codigo` (Dueño con PIN) → `{codigo, vence_en}` de un solo uso, mostrado en la PC como número y QR · `POST /api/sesion/emparejar {codigo, nombre}` → cookie de un dispositivo `PWA` · `GET /api/dispositivos` · `POST /api/dispositivos/{id}/revocar` (PIN, auditoría) |
| **P3** | Copia de productos para usar sin conexión | En el mayorista no hay conexión con el local | Franja de estado (arriba, siempre) y Más › Datos en el celular | `GET /api/sync/productos?desde=<cursor>` → `{cursor, productos[], codigos[], rubros[], categorias[], proveedores[], borrados[]}`; costos solo si el dispositivo es del Dueño |
| **P4** *(reemplazada por N11, ver §8)* | Lista de compras con tildes | Que la lista que tildo en el mayorista sea la misma que ve la PC | Compras › Lista | `GET /api/lista-compras` (armada con reposición + faltantes + lo agregado a mano) · `POST /api/lista-compras/items` · `PUT /api/lista-compras/items/{id} {tildado, cantidad, clave_solicitud}` |
| **P5** | El día en una sola llamada | El tablero hoy obliga a 5 o 6 pedidos por una conexión lenta | Inicio | `GET /api/tablero/hoy` → ventas del turno abierto por medio, cantidad, diferencia del último cierre, % de tope por CUIT, avisos, cobros a revisar, etiquetas pendientes, deudores |
| **P6** | Avisos en vivo que le sirvan al celular | El WebSocket hoy manda todo a todos (también lo del visor) y no avisa cambios de producto ni ventas | Inicio y franja de estado | Filtrar por tipo de dispositivo; eventos nuevos `producto_cambiado`, `etiquetas_cambio`, `venta_confirmada`, `turno_cambio` |
| **P7** | Cambiar solo el precio | Hoy hay que mandar el producto entero; con conexión lenta, dos personas pueden pisarse y los 3 segundos del criterio de AND-1 quedan justos | Hoja «Cambiar precio» | `POST /api/productos/{id}/precio {precio, costo?, mandar_etiqueta, imprimir_ahora, precio_visto, clave_solicitud}` → 409 si `precio_visto` ya no es el actual. Por dentro sigue pasando por `cambiarPreciosTx` |

### 3.3 `[Backend futuro · nuevo]` — ideas de este diseño

Ordenadas por cuánto resuelven. Las tres primeras son las que recomiendo aprobar; el resto puede esperar.

| # | Idea | Problema que resuelve | Dónde va | Dato o ruta mínima | ¿Hay versión sin backend? |
|---|---|---|---|---|---|
| **N1** | **Costo visto en el mayorista** | La calculadora de pack hace la cuenta y la tira. Guardada, el Dueño llega al local y ya sabe qué le conviene comprar dónde | Escáner modo Mayorista › «Guardar este costo» y Compras › Costos vistos | `POST /api/cotizaciones {producto_id, proveedor_id?, costo_unitario, unidades_pack, visto_el, clave_solicitud}`; entra en la comparación de `GET /api/compras/listas/comparar` como cotización (nunca como costo real, RN-17) | Sí: queda guardado solo en el celular |
| **N2** | **Cola de cambios sin conexión** | Tildar, anotar un faltante, guardar un costo o sacar una foto sin señal y que suba solo al volver | Franja de estado «2 cambios por subir» › hoja con la lista y «Reintentar» | `POST /api/sync/cambios [{clave_solicitud, tipo, datos, hecho_el}]` → por cada uno `aplicado`, `repetido` o `rechazado` con motivo. Solo tipos sin plata: tilde, faltante, cotización, foto, nota, vencimiento | No |
| **N3** | **Control de góndola** | Recorrer un pasillo y dejar los precios bien: escanear, comparar el cartel con el POS, y si está mal, etiqueta en un toque | Escáner modo Control | `POST /api/control-gondola {producto_id, coincide, clave_solicitud}` y `GET /api/control-gondola/pendientes?dias=` (lo que hace mucho no se controla) | Sí: escanear + «Imprimir etiqueta» ya funciona; solo no queda registro de qué se controló |
| **N4** | Avisos aunque la app esté cerrada | Enterarse de que entró una transferencia, que falló el backup o que la caja quedó abierta | Más › Avisos (qué quiero que me avise) | Web Push: `POST /api/push/suscripciones`, `PUT /api/push/preferencias`; el backend manda por el servicio push del navegador (sale a internet: necesita decisión de red) | No |
| **N5** | Vencimientos por lote | Un producto tiene mercadería con fechas distintas; hoy hay una sola fecha | Escáner modo Control › «Anotar vencimiento» e Inicio › «Por vencer» | `POST /api/productos/{id}/vencimientos {vence_el, cantidad}`, `GET /api/vencimientos?dias=`, `POST …/{id}/retirado` | Sí: una fecha por producto ya existe |
| **N6** | Conteo de stock por pasillo | Contar muchos productos seguidos sin entrar a cada ficha y aplicar todo junto | Más › Contar stock | `POST /api/conteos`, `POST /api/conteos/{id}/items {producto_id, contado}`, `POST /api/conteos/{id}/aplicar` (PIN; genera los ajustes) | Sí, lento: ajuste de a un producto |
| **N7** | Rol Repositor | Darle el celular a quien repone sin mostrarle costos ni ventas | Vincular el celular › «¿Quién lo va a usar?» | Rol nuevo en `usuario` con lista blanca de rutas (stock, fotos, vencimientos, etiquetas, faltantes) | Parcial: un Cajero ya no ve costos |
| **N8** | Recepción de mercadería | Controlar lo que baja del camión contra el pedido, renglón por renglón, con foto del remito | Compras › Pedidos › «Recibir» | `POST /api/pedidos/{id}/recepcion {items[{producto_id, cantidad}], foto?}` | Sí: «Recibido» entero + leer la boleta con la cámara |
| **N9** | No abrir el cajón al vender desde el celular | Si vendo en la vereda, que no salte el cajón de la PC | Vender › cobro | Bandera por dispositivo `abre_cajon` (apagada en los `PWA`) | No |

Ideas que **no** recomiendo ahora: usar el celular como segundo lector de la caja de la PC (complica la regla de un ticket por dispositivo) y notas por voz con transcripción propia (el teclado de Android ya dicta; alcanza con un campo de texto).

## 4. Pantallas (inventario)

`E` existe el backend · `P` falta backend del plan · `N` idea nueva.

| Zona | Pantalla | Qué resuelve | Rol | Backend |
|---|---|---|---|---|
| Entrada | Vincular este celular | Código de la PC y nombre del celular | — | P1, P2 |
| Entrada | ¿Quién sos? + PIN | Elegir operador | Todos | E |
| **Inicio** | Hoy | Vendido hoy, caja, «Para resolver» | Dueño | E (lento) / P5 |
| Inicio | Hoy del cajero | Notas del turno, etiquetas pendientes, faltantes | Cajero | E |
| Inicio | Asistente | Preguntar por escrito, ver los datos usados | Dueño | E |
| **Escáner** | Cámara con modos: Consultar · Mayorista · Foto · Vender · Control | Una sola cámara para todo; el resultado sube en una hoja sobre el visor | Todos | E; Control = N3 |
| **Productos** | Buscar | Por nombre o código, filtros por rubro | Todos | E |
| Productos | Ficha | Precio, costo y ganancia (Dueño), stock, etiqueta, oferta, foto | Todos | E |
| Productos | Hoja «Cambiar precio» | Precio nuevo, etiqueta sí/no | Dueño (Cajero según permiso) | E / P7 |
| Productos | Alta rápida | Código escaneado, nombre sugerido, precio | Todos | E |
| Productos | Etiquetas | Cola, imprimir, descartar | Todos | E |
| Productos | Foto rápida | Escanear → foto → quitar fondo → siguiente | Dueño | E |
| **Compras** | Lista de compras | Tildes que quedan guardadas sin conexión | Dueño | P4, N2 |
| Compras | Calculadora de pack | Costo por unidad contra el último costo y precio sugerido | Dueño | E (cuenta local) |
| Compras | Costos vistos | Lo guardado en el mayorista, por proveedor | Dueño | N1 |
| Compras | Faltantes | «Se acabó» | Todos | E |
| Compras | Leer boleta | Foto → renglones → confirmar | Dueño | E |
| Compras | Pedidos y Recibir | Ver, marcar recibido | Dueño | E; por renglón = N8 |
| **Vender** | Ticket | Escanear con la cámara, cantidades, cliente | Todos | E |
| Vender | Cobro | Efectivo, transferencia, QR, fiado | Todos | E; cajón = N9 |
| **Más** | Ofertas › Publicar | Elegir ofertas, diseño, texto con IA, **Compartir** | Dueño | E |
| Más | Clientes | Deudores, cuenta, cobrar deuda, mandar el saldo por WhatsApp | Todos | E |
| Más | Cobros recibidos | Lista, «No es venta» | Todos | E |
| Más | Avisos | Salud del sistema, dicho con qué hacer | Dueño | E; push = N4 |
| Más | Por vencer | Lista por fecha | Todos | E; lotes = N5 |
| Más | Contar stock | Conteo por pasillo | Dueño | N6 |
| Más | Datos en el celular | Última copia, cambios por subir, «Actualizar ahora» | Todos | P3, N2 |
| Más | Dispositivos | Celulares vinculados, desvincular | Dueño | P2 |
| Más | Tema y sonidos | Claro, oscuro o el del sistema; sonido y vibración | Todos | Solo celular |

## 5. Dos direcciones estéticas (ver `01-direcciones.html`)

El mundo visual ya existe: el lienzo «POS desde cero» aprobado el 2026-12-23 (azul `#13315C`, amarillo `#FFC627`, Inter). No se inventa otro; se elige **cómo se traduce** a Android. En las dos, navegación, controles y gestos son los de Android.

| | **A · Mostrador de bolsillo** | **B · Cartel de góndola** |
|---|---|---|
| Idea | El mismo POS de la PC, en la mano | El celular como el cartel de precio del local |
| Color | Azul en la barra; paneles blancos con línea; amarillo solo en la placa del precio | Amarillo de lado a lado arriba y en el botón de escanear; tinta azul muy oscura; barra de abajo azul |
| Densidad | Renglones de 56 px, 6 a 7 por pantalla | Renglones de 68 px, botones de 56 px, 4 por pantalla |
| Gesto propio | **La placa amarilla del precio**: igual en la ficha, flotando sobre la cámara y en la etiqueta | **El cartel**: franja amarilla que cuelga de arriba con el número del momento |
| Oscuro | Azul noche; la placa sigue amarilla | Casi negro; el amarillo pasa a ser el color de acción |
| A favor | Nada que reaprender; los estados nunca se confunden con la marca | Se lee de lejos y al sol; más carácter |
| Riesgo | Más sobrio; pide algo más de puntería | Rompe «el amarillo nunca va en botones»; amarillo cerca del ámbar de atención; más desplazamiento |

**Recomendación: A, con dos préstamos de B** — botones de 56 px en las acciones principales y la placa del precio más grande cuando la pantalla tiene un solo producto. Motivo: el Dueño usa la PC y el celular el mismo día; que el amarillo signifique una sola cosa en los dos lados vale más que el carácter extra.

## 6. Lo que este paso deja para decidir

1. Dirección A o B (o A con préstamos).
2. El quinto lugar de la barra de abajo: **Vender** u **Ofertas**. Propongo Vender (se usa apurado; Ofertas se usa sentado y entra bien en «Más» y en Inicio).
3. Quién va a usar el celular: solo el Dueño, o también cajero o repositor. Cambia cuánto se dibuja de N7.
4. Cuáles `[Backend futuro · nuevo]` se aprueban para dibujar. Propongo N1, N2 y N3.
5. Vender desde el celular: ¿abre el cajón de la PC y saca ticket en la Epson, o no? (N9)

## 7. Notas de contexto para quien siga

- `CONTEXTO-ANDROID.md` (sección 2) manda a mirar `GUIA-MOSTRADOR.md` y `GUIA-ALMACEN.md`. Esos estilos quedaron reemplazados por el lienzo «POS desde cero» (`../pos-rediseno/desde-cero/SISTEMA.md`); la referencia visual es esa.
- Reglas del Dueño que siguen valiendo en el celular: fichas con todo a la vista, sin «Ver más»; mensajes cortos en rioplatense; ningún estado solo con color.
- «Diseño para mouse y teclado» es una regla de la PC. En el celular vale lo contrario: 48 px como mínimo y todo con el pulgar.
- `PRODUCT.md` dice «Solo tema claro. Android queda fuera por ahora». Cuando se apruebe la dirección conviene sumarle una sección Android (claro y oscuro) en vez de contradecirlo.
- `frontend/index.html` tiene `user-scalable=no`: hay que sacarlo al programar la PWA.

## 8. El empleado que compra en el mayorista (pedido del Dueño, 2026-12-26)

El Dueño avisó que el celular también lo va a usar **el empleado que hace las compras en el mayorista**, y pidió un análisis de cómo armarle el pedido y qué tiene que ver.

### 8.1 Qué ya hace el sistema (y casi nadie ve desde el celular)

- **Lista sugerida** (`GET /api/reposicion`): por proveedor, junta tres cosas: lo que **se vendió** en los últimos días, lo que quedó en o debajo de **«Avisar con»** (stock mínimo) y lo que alguien anotó como **«Se acabó»**. Ya pasa la cantidad a **bultos enteros** y trae el **último costo**.
- **Pedido** (`/api/pedidos`): el Dueño parte de esa lista, ajusta cantidades y lo deja en borrador o lo envía. Tiene una opción «con costos / sin costos».
- **«Se acabó»** lo puede anotar cualquiera, también el cajero.
- **Leer la boleta** con IA y **comparar** lo pedido con lo que llegó (`/api/pedidos/{id}/comparacion`).

Hoy todo eso (menos «Se acabó») es solo del Dueño: el empleado no puede ver un pedido.

### 8.2 Recomendaciones

1. **No hacer una «lista de compras» aparte: que la lista del empleado sea el pedido.** El mayorista se carga como un proveedor más. El Dueño arma el pedido como ya sabe y toca «Mandar al celular de Marta». Un solo concepto, una sola pantalla que aprender, y lo comprado queda atado a lo pedido. (Reemplaza a P4.)
2. **Cada renglón dice por qué está**, con palabra e ícono: «Se acabó» · «Queda poco» · «Se vende mucho». Si la plata no alcanza, el empleado sabe qué no puede faltar y qué puede esperar. El sistema ya tiene los tres datos; hoy no los muestra como motivo.
3. **Ordenado como se camina el mayorista**, por rubro (Almacén, Bebidas, Limpieza, Fiambres…), no por importancia. Lo imprescindible se filtra con una ficha «Solo lo que se acabó».
4. **Cantidades en bultos, como se compra:** «2 bultos de 12» y, en chico, «24 unidades».
5. **Un tope de precio en cada renglón.** El empleado ve el último costo y, al cargar lo que sale hoy, la app le dice «Igual que la última vez», «5 % más caro» o «18 % más caro · consultá antes de llevar». El Dueño fija una sola vez desde cuánto hay que consultar (por ejemplo, 10 %). Es la calculadora de pack puesta al servicio del pedido.
6. **Cuatro respuestas por renglón, de un toque:** «Lo llevé» · «Llevé menos» (cuánto) · «No había» · «Estaba caro, no lo llevé». Más «Llevé otro» escaneando el reemplazo. Nada de escribir explicaciones.
7. **La cuenta corriendo, arriba y fija:** «Llevás $184.300,00 de $250.000,00». Si el Dueño le dio efectivo, al terminar la app dice cuánto tiene que volver.
8. **Al terminar: foto de la boleta y «Terminé la compra».** El sistema lee la boleta, la compara con lo que el empleado marcó y le deja al Dueño, en la PC, la compra lista para revisar con las diferencias señaladas. **El empleado nunca cambia costos ni precios de venta:** eso lo confirma el Dueño.
9. **Que vea costos, pero no ganancias.** Para comprar bien necesita el último costo. No necesita el precio de venta, el margen, las ventas en plata ni el tablero. La opción «con costos / sin costos» del pedido ya existe y decide esto pedido por pedido.
10. **Todo sin conexión.** El pedido se baja al celular al mandarlo; las respuestas se guardan y suben solas al volver (N2). La foto de la boleta también espera.
11. **«Vi una oferta»:** si encuentra algo que no estaba en el pedido, lo escanea, carga el precio y toca «Avisarle al Dueño»: se abre WhatsApp con el texto armado («Aceite Natura 900 ml, bulto de 12 a $26.400,00, sale $2.200,00 c/u, 9 % menos que la última vez. ¿Llevo?»). Queda guardado como costo visto (N1).
12. **Antes del día de compra, una recorrida de 5 minutos.** La lista sugerida es tan buena como los datos: el stock de un almacén rara vez está al día. Lo confiable es lo **vendido** y lo que la gente **anota**. Conviene que el cajero o el mismo empleado recorra las góndolas con el celular y toque «Se acabó» o «Queda poco» escaneando. La app lo ofrece desde Inicio: «Mañana hay compra. Recorré lo que falta».
13. **Cuántos días mirar:** hoy la lista pide un número de días. Lo natural es «lo vendido desde la última compra a ese mayorista»; conviene que sea el valor que aparece puesto.

Lo que **no** recomiendo: que el empleado arme el pedido solo (pierde el control del gasto), que el sistema mande el pedido sin que el Dueño lo mire, ni mostrarle una lista de «lo más vendido» suelta: sin stock ni motivo, termina comprando de más lo que ya hay.

### 8.3 Cómo queda para cada uno

| Momento | Dueño | Empleado que compra |
|---|---|---|
| Durante la semana | — | Toca «Se acabó» cuando ve un hueco |
| El día anterior | Abre la lista sugerida del mayorista, ajusta, pone el tope de gasto y toca «Mandar al celular de…» | Le aparece en Inicio: «Compra en Maxiconsumo · 38 productos · hasta $250.000,00» |
| En el mayorista | Recibe por WhatsApp solo las consultas | Recorre por rubro, responde cada renglón, ve la cuenta |
| Al terminar | — | Foto de la boleta, «Terminé la compra», ve cuánto vuelto devolver |
| De vuelta en el local | Revisa en la PC la compra ya armada, confirma costos y precios | Al entregar la mercadería, nada más |

### 8.4 Qué hay que sumar al sistema — `[Backend futuro · nuevo]`

| # | Qué | Problema que resuelve | Dónde va | Contrato mínimo sugerido |
|---|---|---|---|---|
| **N10** | Permiso «Hace las compras» para un cajero | Hoy los pedidos son solo del Dueño | PC: Configuración › Usuarios › permisos (ya existe la pantalla de permisos por cajero) | Permiso nuevo `compras`: deja leer los pedidos que le mandaron y responder renglones; nada más |
| **N11** | Mandar un pedido a una persona y responder cada renglón (reemplaza a P4) | La lista del empleado es el pedido, con lo que pasó en cada renglón | Compras › «Compra de hoy» | `POST /api/pedidos/{id}/encargar {usuario_id, tope_gasto?, efectivo_entregado?, consultar_desde_pb}` · `GET /api/pedidos/encargados` (los míos) · `PUT /api/pedidos/{id}/items/{item}/compra {resultado: LLEVADO\|MENOS\|NO_HABIA\|CARO\|REEMPLAZO, cantidad?, costo_unitario?, reemplazo_producto_id?, clave_solicitud}` · `POST /api/pedidos/{id}/compra-terminada {boleta_lectura_id?, clave_solicitud}` |
| **N12** | Motivo de cada renglón | Saber qué es imprescindible | El mismo renglón | Campo `motivo` (`SE_ACABO`, `QUEDA_POCO`, `SE_VENDE`) en el renglón del pedido, copiado de la lista sugerida al armarlo |
| **N13** | Tope de gasto y rendición | Controlar la plata que se lleva | Cabecera de «Compra de hoy» y pantalla final | Campos `tope_gasto`, `efectivo_entregado` en el pedido; al terminar, `gastado` y `vuelto`. No toca la caja: el retiro de plata se sigue anotando en la PC |
| **N14** | «Queda poco» | Hoy solo existe «Se acabó» | Escáner modo Consultar y Control | `POST /api/productos/{id}/faltante {nivel: ACABADO\|POCO}` |

N1 (costo visto) y N2 (cola sin conexión), ya aprobadas, son parte de este flujo. La comparación con la boleta ya existe.

**Versión posible sin tocar el backend:** el Dueño envía el pedido «con costos» por WhatsApp (ya existe el texto armado) y el empleado lo usa como lista de papel. Sirve para arrancar, pero no hay tildes, cuenta, tope ni comparación con lo marcado.

## 9. Segunda respuesta del Dueño (2026-12-26)

- **Aprobadas las recomendaciones del empleado que compra** (§8): la lista del empleado es el pedido, con motivo por renglón, tope de precio y de gasto, rendición y foto de la boleta. Se dibujan N10 a N14.
- **Vender desde el celular va a ser raro** («por si se me va la luz»). Sale de la barra de abajo y pasa a «Más». Ojo: sin luz la PC se apaga y Vender no anda; se propone **«Sumar precios»**, una calculadora con los precios guardados que no registra la venta (sin backend). Ver `02-app-flow.md` §15.
- **Lo que más quiere es imprimir desde el celular:** al cargar un producto, al ver uno en la góndola sin precio, y el cartel de una oferta. El quinto lugar de la barra pasa a ser **Imprimir** (etiquetas y carteles) y la cámara suma el modo **Etiqueta** para recorrer una góndola. Todo con rutas que ya existen. Ver `02-app-flow.md` §14.
- Vender desde el celular no abre el cajón ni imprime ticket solo; queda el botón «Imprimir ticket» (N9 sigue como propuesta).

Barra de abajo vigente: **Inicio · Productos · Compras · Imprimir · Más**.

## 10. Sin luz o sin sistema: cómo seguir vendiendo solo con el celular (pedido del Dueño, 2026-12-27)

El Dueño propuso usar el backup de Drive para vender desde el celular y pasar las ventas cuando vuelva el sistema. Análisis y recomendación (reemplaza lo dicho en `02-app-flow.md` §15 sobre no guardar ventas):

**Qué se apaga con la luz:** la PC (el sistema entero), la impresora, el cajón, el router y casi seguro la balanza. Quedan: el celular con datos móviles, el QR impreso de Mercado Pago, las transferencias y el Point si tiene batería y chip.

**Por qué no el backup de Drive en el celular**
- El backup es la base entera cifrada con la frase: trae certificados de ARCA, tokens de Mercado Pago, clientes y deudas. No conviene que viva en un celular que se puede perder.
- Se hace con el Cierre Z: a media tarde tiene los precios de ayer.
- El celular es una PWA: no puede correr el servidor ni abrir esa base. Habría que montar un segundo sistema, y dos sistemas que venden por separado después hay que unirlos (números de factura, stock, caja). Es la parte cara y riesgosa.

**Qué alcanza: productos y precios al día + un cuaderno de ventas**
- El celular ya iba a guardar una copia de productos, precios y ofertas (P3). Se actualiza sola cada vez que el celular tiene conexión con el local y cuando un precio cambia; pesa menos de 1 MB. La pantalla dice siempre de cuándo son los precios y avisa si tienen más de un día.
- **N15 · Ventas de contingencia** `[Backend futuro · nuevo]`:
  1. *Problema:* con la PC apagada no se puede registrar ninguna venta; hoy se anota en papel y se pierde el stock y la facturación.
  2. *Dónde:* Más › Vender, cuando no hay sistema («Vender sin sistema»); y al volver, «Pasar a la caja» (aviso en Inicio y en la franja de estado).
  3. *Datos mínimos:* el celular guarda cada venta con su clave única, hora, quién vendió, renglones (producto, cantidad, precio cobrado), medio (efectivo, transferencia, QR o fiado), cuenta de cobro o cliente. `POST /api/contingencia/ventas` las recibe en lote; repetir una clave no la duplica. Entran como ventas reales con origen «contingencia», con la hora y **el precio que se cobró** (no se recalculan), en el turno abierto. Con cajero, pide PIN. Queda en auditoría.
- **Facturación al volver:** efectivo y fiado no se facturan (RN-04), igual que siempre. Un pago por transferencia o QR hecho durante el corte ya le llega a Mercado Pago, y al volver el sistema lo ve como «cobro recibido sin venta». Para no facturar dos veces, «Pasar a la caja» **une cada venta con su cobro** (la regla que ya existe para pagos anotados a mano, ADR 0114). Si el cobro no aparece, la venta entra pero no se factura hasta que el Dueño decida.

**Límites que hay que aceptar**
- Sin ticket impreso ni cajón automático. Sin tarjeta por el sistema (el Point se puede usar suelto y anotar la venta como tarjeta a mano: a definir).
- El celular no puede comprobar un pago: hay que mirar la app de Mercado Pago.
- Pesables: se escribe el peso. Si la balanza anda, se lee la etiqueta.
- Stock: se descuenta recién al pasar las ventas. Un precio cambiado en la PC después de la última copia se cobra al precio viejo; al pasar, se avisa.
- Requiere cambiar el documento maestro (venta con origen nuevo): va como propuesta, con aprobación.

**Recomendación en tres escalones**
1. **UPS para la PC, el router y la impresora** (el diagnóstico ya la revisa). Cubre los cortes cortos sin cambiar nada.
2. **«Sumar precios»**: sin backend, sirve desde el primer día para saber cuánto cobrar. No registra.
3. **«Vender sin sistema» (N15)**: lo que pidió el Dueño, sin Drive. Va después de P1, P2 y P3. Pantallas en `04b-pantallas.html` › «Sin luz o sin sistema».

Si la PC se rompe (no es un corte), vale lo mismo por varios días; el backup de Drive se usa para lo que está: restaurar en otra PC, y después pasar las ventas guardadas.

**Decisión del Dueño (2026-12-27):** aprobado **N15 «Vender sin sistema»** como está acá, e **Imprimir** en el quinto lugar de la barra. Aprobadas las pantallas de las dos tandas. Falta la propuesta de cambio al documento maestro.

