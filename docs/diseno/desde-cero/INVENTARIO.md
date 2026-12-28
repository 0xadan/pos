# Inventario funcional del POS — Fase 0 del rediseño desde cero

2026-12-22 · Base: maestro v3.19, `config/atajos.json`, frontend y API actuales.
Dice QUÉ hace cada pantalla, no cómo se ve. Nada de esto es diseño todavía.

**Quién:** C = Cajero, D = Dueño, C+D = los dos (el Cajero nunca ve costos ni márgenes).
**Frecuencia:** ★ constante (cada venta) · ◆ varias veces por día · ● una o dos veces por día · ○ semanal u ocasional · △ puesta en marcha o rara.
**PIN:** 🔒 pide PIN del Dueño (no aparece si el Dueño ya está verificado; por eso lo irreversible lleva además confirmación propia).

Cómo se armó: yo leí el maestro (RF, RN, sección 5, 7.4 y 11), los atajos, las llaves y los pendientes. Seis agentes de solo lectura relevaron el frontend por zona y la API. Lo que ellos marcaron como no verificado línea por línea: Configuración, Mermas, y los textos que vienen del backend.

---

## 0. Reglas que cruzan todas las pantallas

**Teclado y lector (RN-15)**
- Tres modos, prioridad Modal > Búsqueda > Escaneo, con indicador siempre visible.
- Escaneo: las letras son comandos; el campo Código acepta solo `0-9 * , .`; el foco vuelve solo a Código después de cualquier clic. Ningún control de la caja retiene el foco.
- Búsqueda (`A`, `M`, `B`): las letras escriben; `↑↓` eligen; `Esc` vuelve.
- Modal: `Enter` confirma, `Esc`/`Alt+V` cancelan. Un `Enter` de ráfaga o repetido nunca confirma ni envía un PIN.
- Lectura = ráfaga de 4+ caracteres a menos de 50 ms terminada en `Enter`. El destino se decide al inicio de la ráfaga:

| Dónde | Qué pasa |
|---|---|
| Escaneo y Búsqueda | Se agrega al ticket (en cola, de a una) |
| Modal con campo de código (alta de producto, consultor, compra, grupo, etiquetas, pedido) | Llena ese campo |
| Modal de cobro | Se ignora + sonido: «Terminá el cobro antes de escanear» |
| Pesable, PIN, menús y demás modales | Se ignora + sonido: «Cerrá esta ventana antes de escanear.» |
| Sin turno | «Abrí la caja con F antes de escanear.» |
| Pantallas de gestión sin campo de código | «En esta pantalla no se puede escanear.» |

- 44 acciones con atajo configurable (lista completa en la ayuda `H`). Sin turno funcionan `H V G U F6 Alt+P Alt+T Alt+E Alt+Z`.
- Única acción sin tecla hoy: Seña o envase.

**Estados globales**
- Conexión: nada si está bien · «Conectando…» · «Sin conexión con el sistema» (reintenta solo) · «Pantalla sin emparejar» · «Sin internet» (solo si el backend responde; no bloquea nada local).
- Impresora y cajón: llega por WebSocket (`reintentando` / `descartado` / `ok`), un aviso por objeto (ticket, cajón), no bloquea la venta.
- Errores genéricos: «Sin conexión con el sistema.» y «Algo falló. Probá de nuevo.».
- PIN: 4–8 dígitos, nunca se envía solo, «PIN incorrecto.», «Demasiados intentos. Bloqueado hasta HH:MM».
- Cambios sin guardar: «Seguir editando» (foco) / «Salir sin guardar».
- Roles: Cajero no entra a Hoy, Compras, Ofertas, Conciliación, Asistente, ni a parte de Informes y Configuración.

**Avisos de la caja, por prioridad**
1. Plata de Mercado Pago sin venta o pago que llegó tarde (flotan sobre los modales, sobreviven a reiniciar; «Entendido»).
2. Código inexistente (+ «Crear producto»).
3. Impresora o cajón.
4. Tope anual / recategorización.
5. Reimpresión, informativos, notas del turno, salud.
Fijos aparte: «Sin internet: QR, tarjeta y facturas esperan», «N sin facturar», «Cobros recibidos · N nuevos».

---

## A. Caja — vender

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| A1 | **Caja con turno** | C+D | ★ | Campo Código, multiplicador «N×», ticket (cantidad, descripción, detalle «0,250 kg × $/kg», «Pack de N», importe; ajustes pegados a su línea; SEÑA/ENVASE), último ítem destacado, total, «N artículos · kg», cliente asignado con deuda, marca «Factura», operador, modo, conexión | Escanear, teclear código, `N*`, `↑↓`, `Supr` (resta una), − / + en la línea, quitar línea entera, Cobrar | Ticket vacío (3 variantes: «Vuelto $X · cobrado…», «Última venta», «Escaneá un producto…»); código inexistente; «Esta venta tiene un cobro en curso.»; «Falta cobrar $X» (pago parcial); envío en curso; todos los avisos de arriba |
| A2 | **Caja sin turno** | C+D | ● | «Sin turno abierto»; pendientes: notas, facturas sin CAE, pagos a proveedores por vencer (D), cobros recibidos | Abrir turno; lo que anda sin turno | «Cargando…»; «No se pudo saber si la caja está abierta.» + Reintentar |
| A3 | **Panel de productos** (RF-63) | C+D | ★ | Pestañas: Más usados (16) + hasta 4 categorías de pesables/genéricos. Cada botón: nombre, PLU o código, precio / $/kg / «Importe libre», foto | Elegir producto (`Alt+1…5` cambian pestaña) | Cargando; error + Reintentar; pestaña vacía; «Dado de baja» |
| A4 | **Recuadro de pesable** | C+D | ★ | Nombre, $/kg, gramos ↔ importe con vista previa del otro | Por peso / por importe, atajos 100 g · 250 g · 500 g · 1 kg, Agregar | Sin precio por kilo; peso fuera de rango; «Ese importe da menos de 1 gramo.» |
| A5 | **Importe libre (genérico)** | C+D | ★ | Nombre o «Genérico NN», ×N, importe | Atajos $500 · $1.000 · $2.000, Agregar | «Ingresá un importe mayor a $0.» |
| A6 | **Búsqueda de artículos** | C+D | ◆ | Resultados: nombre · marca, precio / $/kg / pack / «Sin precio»; stock con `Alt+S` | Elegir (agrega, o abre pesable o importe) | Sin resultados; «Hay más resultados: escribí más»; error |
| A7 | **Producto nuevo desde la caja** | C+D | ○ | Código, nombre, categoría, precio; el Dueño además costo, impuestos, margen, «Ganás $ (N %)»; fuente del dato EAN | Crear y agregar al ticket (conserva ×N) | Buscando datos; «No encontramos datos…»; «Ese código ya existe.»; validaciones |
| A8 | **Descuento o recargo** | C+D | ○ | Tipo, % o $, alcance (todo o la línea), «Nuevo total» | Aplicar (descuento 🔒, recargo no) | Validaciones |
| A9 | **Cancelar ticket** (`F11`) | C+D | ○ | «Se borran los N artículos ($X)» | Motivo obligatorio (3 opciones, teclas 1-2-3) | Sin ticket; ticket vacío (directo); con pago parcial (rechaza) |
| A10 | **Tickets en espera** (`F3`, `Q`) | C+D | ◆ | Hora · cliente, «N artículos · A, B y N más», total | Guardar el actual, Retomar (el abierto pasa a espera) | Vacío; cargando; error |
| A11 | **Cliente de la venta** (`W`) | C+D | ◆ | Buscador; fila con límite, «Debe $ · $ vencido» o «Al día» | Asignar, vender sin cliente, + Nuevo cliente (nombre y teléfono) | Vacío; sin coincidencias; aviso de deuda vencida o límite pasado (no bloquea) |
| A12 | **Consultor de precios** (`V`) | C+D | ◆ | Nombre, precio / $/kg y $/100 g / pack; stock; (grupo y oferta: pendientes de backend) | Consultar por código o nombre, Agregar al ticket | «No encontramos ese producto.»; varios resultados |
| A13 | **Consultar ventas** (`Alt+T`) | C+D | ◆ | Lista (Nº, hora, medio, total, estado de factura) + detalle: ítems, cliente, devoluciones, comprobantes con estado y entrega | Buscar por número o importe, período, reimprimir ticket y factura, imprimir factura, WhatsApp, «No la quiere», nota de crédito, devolver, anular | Tope de 200; sin ventas; factura en trámite / con error / rechazada; sin teléfono |
| A14 | **Devolución / anulación** | C+D | ○ | Líneas con − / + y tope, reparto por medio, qué factura anula, resumen («Devolvele $X en efectivo», «Sale la Nota de Crédito C por $») | Motivo obligatorio, confirmar 🔒 | Bloqueada por factura esperando CAE, rechazada o NC pendiente |
| A15 | **Seña o envase** | C+D | ○ | Agregar o devolver; importe, cantidad, descripción | Agregar al ticket; devolver con motivo 🔒 (abre el cajón) | Validaciones |
| A16 | **Venta cruzada** (RF-84) | C+D | ◆ | Tarjeta no bloqueante: «Llevando X: $300 menos» | Agregar, «No, gracias» | Una a la vez; no suena; oculta durante el cobro |
| A17 | **Cambiar operador** (`U`) | C+D | ● | Usuarios, «Operando ahora», «Bloqueado hasta» | Elegir + su PIN, Salir | PIN incorrecto, bloqueado |
| A18 | **Notas del turno** | C+D | ● | Pendientes y hechas (texto, quién, cuándo) | Nueva nota (200), marcar hecha | Vacíos; errores de carga |
| A19 | **Cobros recibidos en la caja** | C+D | ◆ | Últimos cobros sin venta: monto, hora, cuenta, tipo; nunca el pagador | Facturar (confirma), No es venta, filtro por cuenta, abrir pantalla completa | «Sin conexión · Última consulta HH:MM»; nuevo resaltado 15 s + sonido |
| A20 | **Ayuda de teclas** (`H`) | C+D | ○ | Atajos en 4 temas; apagadas las no disponibles | — | — |
| A21 | **Factura en efectivo** (`C`) | C+D | ○ | Marca «Factura» en el ticket | Alternar antes de cobrar | «Escaneá algo antes de marcar la factura.» |
| A22 | **Reimprimir último** (`Alt+P`), **Abrir cajón** (`G` 🔒) | C+D | ○ | — | — | «Reimprimiendo ticket Nº N»; «Cajón abierto.» |
| A23 | **Visor del cliente** (segunda pantalla) | cliente | ★ | Ítems y total; «Escaneá el QR de la caja» con monto; «¡Gracias!» | Solo lectura | Bienvenida; apagado; reconectando |

---

## B. Cobro

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| B1 | **Cobro: marco** | C+D | ★ | Total, medios (Efectivo, Transferencia, QR, Tarjeta, Fiado), línea de factura («Se factura sola», «Con factura», «Se factura la parte digital», «Sin factura»), avisos de tope anual por CUIT | Elegir medio (`Alt+1…5`, `↑↓`), confirmar (`Enter`), confirmar e imprimir (`P`) | Medio sin cuenta o apagado (avisa al tocarlo); «Registrando el cobro…» (no se puede cerrar); lector ignorado |
| B2 | **Efectivo** | C+D | ★ | Recibido, vuelto | Billetes `F5…F8` (acumulan), Justo `J`, Borrar | «Falta $X» + «¿Con qué paga el resto?» |
| B3 | **Transferencia** | C+D | ★ | Cuenta que recibe, alias o CVU, monto exacto | Esperar transferencia (integrada) o confirmar a mano | Ver B8 |
| B4 | **QR** | C+D | ★ | Cuenta que cobra | Cobrar con QR (integrado) o confirmar a mano | Ver B7 |
| B5 | **Tarjeta Point / Manual** | C+D | ◆ | Terminal o cuenta; cuotas, recargo %, «Total tarjeta»; en Manual además marca, lote, cupón, últimos 4 | Cobrar | Cupón repetido; validaciones; ver B9 |
| B6 | **Fiado** | C+D | ◆ | Cliente, límite, «Debe hoy», «Esta compra», «Va a deber» | Anotar en su cuenta, Cambiar cliente | Sin cliente; sobre el límite → 🔒 |
| B7 | **Espera QR** | C+D | ★ | «Que escanee el QR de la caja», «Vence en m:ss», partes ya cobradas | Cancelar, Revisar ahora, cargar a mano (solo si MP no responde) | Vencido; rechazado; MP no responde; MP pide esperar (429); reintentar = orden nueva |
| B8 | **Espera transferencia** | C+D | ★ | «Buscamos hasta HH:MM», transferencias encontradas (monto, hora, operación) | Confirmar una, Revisar ahora, cargar a mano, Cancelar | 0, 1 o 2+ candidatas (nunca se elige sola); ya usada en otra venta; ventana terminada |
| B9 | **Espera Point** | C+D | ◆ | «Pasá la tarjeta por el Point», terminal, cuotas, vence | Cancelar, Revisar, cargar a mano (si no responde o pide acción) | Cancelando; vencido; rechazado; terminal ocupada; sin respuesta |
| B10 | **Pago mixto** | C+D | ◆ | Hasta 5 partes con monto; «Falta $X» / «Esperando $X» / «✓ Completo»; ✓ cobrada, ● a la vista, … esperando MP | Agregar parte, quitar parte, editar monto | Suma distinta del total; medio repetido; parte integrada de a una; reabre solo por el resto |
| B11 | **Datos del cliente para la factura** | C+D | ○ | DNI / CUIT / CUIL, número, condición IVA | Obligatorio desde el tope (RN-09), opcional con «Identificar cliente» | Documento inválido; ya identificado (no editable) |
| B12 | **Rubro no habilitado** (RN-16) | C+D | ○ | «Este CUIT no puede facturar {rubros}.» | Cobrar igual (queda auditado, sin PIN), Elegir otra cuenta | Bloquea el botón principal hasta elegir |
| B13 | **¿Qué negocio factura?** (con `C`) | C+D | ○ | Un CUIT por opción | Elegir | «Elegí con qué CUIT se factura.» |
| B14 | **PIN en el cobro** | C | ○ | «Cobro a mano de $X», «El fiado supera el límite de …» | 🔒 | «El ticket cambió mientras autorizabas…» |
| B15 | **Después de cobrar** | C+D | ★ | Vuelto grande, «Cobrado $X · recibió $Y», hora | Vuelve a Escaneo | Ticket no impreso (120 s); cajón no abrió (60 s); «Comprobante en trámite» va en el papel |
| B16 | **Cobrar deuda** (`Alt+W`) | C+D | ◆ | Cliente y deuda, «Paga ahora», medio (siempre a mano), recibido y vuelto, cuenta, datos de tarjeta, receptor, nota | Cobrar (digital con Cajero 🔒), WhatsApp del comprobante | «Queda al día / debiendo»; **«No sabemos si se registró — Reintentá. No se cobra dos veces.»**; ya registrado; registrado con otros datos |

---

## C. Cierres y movimientos de caja

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| C1 | **Abrir turno** (`F`) | C+D | ● | «¿Con cuánto efectivo arranca el cajón?», último cierre | Abrir (atajos $10.000 · $20.000 · $30.000) | Ya hay turno; notas pendientes al abrir |
| C2 | **Retiro** (`R`) / **Ingreso** (`Alt+I`) | C+D | ◆ | Importe, motivo (opciones + Otro) | Registrar (abre el cajón, ticket interno) | Motivo obligatorio en ingreso |
| C3 | **Pago a proveedor** (`Y`) | C+D | ◆ | Proveedor (buscar o alta rápida), importe, factura; el Dueño ve «¿Es por uno de estos pagos?» | Registrar | «El pago se registró, pero no se pudo marcar en la agenda…» (no se repite) |
| C4 | **Cómo va el turno** (Cierre X) | C+D | ● | Ventas por medio y por cuenta, lotes, movimientos; sin esperado ni diferencia | Imprimir | — |
| C5 | **Contar el efectivo** (`F2`) | C+D | ● | Conteo por billete + monedas; resultado «Sin diferencia / Faltan / Sobran» | Declarar (no cierra) | Arqueo ciego |
| C6 | **Cerrar el turno** (Cierre Z) | C+D | ● | Conteo → resumen, esperado, contado, diferencia, salud, tickets en espera, lotes de tarjeta → «Turno cerrado», estado de la copia | Cerrar (solo con el botón, nunca `Enter`), imprimir sin cerrar, Enviar resumen | Ticket con ítems (no abre); esperado cambió; copia sin contraseña o fallida (no bloquea) |
| C7 | **Cierres anteriores** (`F6`) | C+D | ○ | Últimos 10: turno, apertura, cierre, diferencia | Reimprimir, Enviar resumen (copiar / WhatsApp) | Vacío |
| C8 | **Resumen diario** (RF-58) | D | ● | Ventas por medio, diferencia, % de tope por CUIT, copia | Copiar, Abrir WhatsApp | Armando; error |
| C9 | **Avisos de salud** (RF-75) | C+D | ○ | «Hay que resolver» y «Para tener en cuenta» | Ir a donde se resuelve | — |

---

## D. Productos, grupos, ofertas, etiquetas y carteles

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| D1 | **Lista de productos** | C+D (C solo lee) | ◆ | Foto, nombre, rubro, marca, grupo o nota de vencimiento, precio, «cambió hace N días» | Buscar o escanear, filtros (categoría, rubro, marca, proveedor), tipo (Todos, Pesables, Genéricos, De baja), Mostrar más | Vacío; «Ese código no está cargado.» + Crear |
| D2 | **Ficha de producto** | D (C: nota y etiqueta) | ◆ | Códigos y packs, tipo, nombre, marca, contenido neto, PLU, categoría → rubro, grupo, proveedor, referencia, precio, costo + impuestos + margen → «Costo final · Ganás $ (N %)», historial de precio, foto, stock, nota de vencimiento | Guardar, imprimir etiqueta, foto (subir, webcam, quitar fondo con IA, sugerida), ajustar stock, dar de baja | Buscando datos EAN; redondeo hacia arriba; guardado por pasos con aviso si uno falla; confirmar cambio de grupo |
| D3 | **Genéricos** (01–09) | D | △ | Código, nombre en la caja, categoría, margen estimado | Crear, guardar, baja (todo 🔒) | «Ya usaste los 9 códigos» |
| D4 | **Grupos de precio** (RF-93) | D | ○ | Lista: nombre, «3 productos · A, B y C», precio, «ganás 35 %». Ficha: nombre, precio, costo, integrantes | Crear, sumar (escaneando), sacar, imprimir etiquetas, borrar (vacío) | «El precio es distinto» al sumar; «¿Cambiar el precio del grupo?» con antes → después |
| D5 | **Aumento masivo** | D | ○ | Filtros, % o $, vista previa Antes / Después (un grupo = una fila) | Ver vista previa, aplicar (confirma) | Packs con precio propio; «Cambiaste los datos…»; precios cambiaron mientras tanto |
| D6 | **Categorías y rubros** | D (C lee) | △ | Rubros con sus categorías, margen, control de stock | Alta y edición | Nombre repetido |
| D7 | **Sinónimos de búsqueda** | D | △ | Palabra → palabra o categoría, activo | Agregar, prender, apagar | Búsqueda tolerante apagada |
| D8 | **Exportar a la balanza** | C+D | ○ | Resultado: N exportados, sin precio | Exportar | Ya estaba al día |
| D9 | **Importador StarPOS** (RF-49, RF-62) | D | △ | Archivo, mapeo, vista previa, duplicados, categorización con IA | **Hoy no tiene pantalla** (solo API) | — |
| D10 | **Lista de ofertas + resumen** | D | ○ | Título, estado, fechas, «gana X %», costo estimado; tarjetas Vigentes / Vencen pronto / Bajo tu margen | Filtros, imprimir carteles de las vigentes, WhatsApp | Vacíos; error |
| D11 | **Ficha de oferta + simulador** | D | ○ | Tipo (Precio, Por cantidad, Combo, Venta cruzada), productos, importe ↔ margen, fechas, margen mínimo; «¿Conviene?»; «Cómo le fue» | Guardar borrador, activar, terminar, cartel, WhatsApp | Bajo el piso → 🔒; ya tuvo ventas (solo título y fin); solapada con otra |
| D12 | **Ideas: se llevan juntos** (RF-85) | D | ○ | Pares, «35 de 120», «Aguanta hasta $X» | Armar oferta (borrador) | Sin ventas suficientes |
| D13 | **Publicar en WhatsApp** (RF-57, RF-73) | D | ○ | Formato posteo o estado, plantilla, imagen, texto | Copiar imagen, copiar texto, abrir WhatsApp Web | Sin internet |
| D14 | **Etiquetas de góndola** (`Alt+E`) | C+D | ◆ | Cola pendiente (motivo, antes → ahora), productos por filtro, modelo, vista previa | Sumar (escaneando), quitar, elegir modelo, imprimir | Sin precio; «La impresora no respondió. Se imprimieron N…»; modelo que no se pudo armar |
| D15 | **Carteles de oferta** (RF-16) | D | ○ | Pendientes y ofertas vigentes; dónde va (góndola, mostrador, estante, vidriera A4), modelo, copias, vista previa | Imprimir (Epson o PDF), lote de hasta 20, «Lista de todas» | «! En cola»; oferta cambió; cola llena |
| D16 | **Mis modelos** | D | △ | Modelos de etiqueta y de cartel, de fábrica y subidos | Subir SVG (valida y muestra con un producto real), probar, usar siempre, eliminar, restaurar | Rechazo de la lista blanca; tope de 20 |

---

## E. Compras, proveedores, IA y reposición (todo del Dueño)

| # | Pantalla | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|
| E1 | **Lista de compras** | ◆ | Tarjetas: Comprado este mes, Por pagar, Para reponer. Tabla: fecha, proveedor, factura, pago, total | Período, buscar, cargar compra | Vacíos por filtro |
| E2 | **Cargar compra a mano** (RF-65, RF-92) | ◆ | Proveedor, factura, fecha, pedido; impuestos de la boleta; líneas (unidad o pack, costo); alertas «Subió 15 %», «Margen bajo», sugerido; pago («Ya la pagué» / «Queda a pagar») | Escanear o buscar, crear producto, guardar | Borrador que persiste; número repetido; «ya guardada con otros datos»; calculando impuestos |
| E3 | **Detalle de compra** | ◆ | Líneas, pago, total; precios para revisar; pedido contra recibido | Aplicar N precios (todos o ninguno), corregir, anular | Anulada; ofertas bajo el piso |
| E4 | **Leer boleta con IA** (RF-41) | ○ | Foto; revisión por renglón: lo leído, producto, cantidad, costo, motivo de duda | Subir o webcam, elegir producto, editar línea, guardar | «Leyendo… 45 s»; tope diario; IA apagada o sin clave → Cargar a mano; foto repetida; lectura vencida (24 h) |
| E5 | **Listas de corredores** (RF-17) | ○ | Comparación por producto: proveedor, presentación, por unidad, vigencia, diferencia, «✓ Mejor» | Subir lista (PDF o foto), revisar, guardar cotizaciones, «+ Pedido» | Lista vieja (> 30 días); «≈» costo estimado; mismos bloqueos de IA |
| E6 | **Proveedores** (RF-66) | ○ | Lista con deuda; ficha: datos, IVA de sus precios, pedido mínimo, «Lo que le comprás», últimas compras | Alta, edición, baja, cargar compra, armar pedido | Vacíos |
| E7 | **Reposición** (RF-18) | ● | Por proveedor: vendido, quedan, pack, sugerido; pedido mínimo | Período, armar pedido, asignar proveedor | Sin ventas |
| E8 | **Pedidos** (RF-90) | ○ | Borrador (cantidades, bultos, último costo, total estimado), enviado, recibido, anulado; pedido contra recibido | Enviar por WhatsApp o copiar, «Llegó: cargar compra», marcar recibido, anular | Sin teléfono; guardado automático; no se edita después de enviar |
| E9 | **Agenda de pagos** (RF-43) | ● | Vencidos, hoy, 7 días, más adelante; pedidos por llegar; pagos cerrados | Anotar pago, marcar pagado (no mueve la caja), anular | Pago repetido; ya lo cerró otro |

---

## F. Clientes y cuenta corriente

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| F1 | **Lista de clientes + resumen** | C+D | ◆ | Nombre, teléfono, «Debe $X», «A favor», «Al día», límite pasado, vencido; «Te deben en total», «Para hacer hoy» | Buscar, filtros (Todos, Con deuda, De baja), nuevo | Fiado apagado; vacíos |
| F2 | **Deudores** (RF-71, RF-86) | D | ○ | Tramos 0–30, 31–60, +60; vencido; pasó el límite | Enviar saldo por WhatsApp (uno o todos) | Sin teléfono |
| F3 | **Cuenta del cliente** | C+D | ◆ | Saldo, límite, «Le quedan»; movimientos con saldo corrido | Cobrar (B16), editar, WhatsApp, baja / reactivar | «Abrí el turno para cobrar.»; dado de baja |
| F4 | **Alta y edición** | C+D | ○ | Nombre, teléfono, DNI/CUIT, límite, saldo inicial, plazo | Guardar (Cajero cambiando el límite 🔒) | Baja con saldo (rechaza) |

---

## G. Facturas, cobros recibidos, conciliación, informes y Hoy

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| G1 | **Facturas pendientes** | C+D | ○ | Comprobantes sin CAE con su frase (en trámite, reintentando, +24 h, rechazada, trabada, vencida), avisos, ventas sin factura | Reintentar; corregir y reenviar 🔒; descartar con motivo 🔒; destrabar con motivo 🔒 | «Consultando a ARCA…» (bloquea); conflicto de número (tabla ARCA / la tuya); vacío = todo bien |
| G2 | **Cobros recibidos** (RF-80, RF-81) | C+D | ● | Fecha, cuenta, qué es, monto, estado, qué hacer | Facturar (confirma), No es venta, Volver a revisar, Nota de crédito 🔒, Pausar / Reanudar 🔒, Actualizar | «Factura pedida…»; sin conexión con MP; conexión rechazada; motivos de «Para revisar» |
| G3 | **Conciliación del mes** (RF-89) | D | ○ mensual | Por CUIT: facturado, cobrado digital, tope; pestañas Para revisar, Facturado en otro mes, Anuladas, Devoluciones, Última consulta | Mes, CUIT, descargar paquete y planilla; cada fila lleva a donde se resuelve | Solo lectura; vacíos |
| G4 | **Hoy** | D | ● | Vendido hoy (vs. semana pasada), ganancia (≈ si es estimada), cobrado digital; Hay que resolver; Para tener en cuenta; más vendido; para reponer; pagos de la semana | Solo enlaces | Cada bloque carga y falla por separado |
| G5 | **Informe de ventas** (`Alt+Z`) | C+D | ● | Por día, medio, producto, rubro; total, ticket promedio, comparación | Período, descargar planilla, imprimir | Sin ventas |
| G6 | **Ganancia** (RF-22) | D | ○ | Ganancia neta, vendido, margen, comisiones; por producto o rubro | Período | «≈» estimado; falta cargar comisión |
| G7 | **Mapa de productos** | D | ○ | Estrella, Gancho, Inmovilizado, A revisar; capital parado | 30 o 60 días | Grupo vacío |
| G8 | **Mermas** (RF-51) | D | ○ | Por producto y período | Dar de baja (escaneando) con motivo | — |
| G9 | **Movimientos de caja** (RF-76) | D | ○ | Cajón sin venta, anulaciones, descuentos; por evento o por usuario | Período, planilla | Vacío |
| G10 | **Auditoría** (RF-46) | D | ○ | Fecha, acción, usuario, autorizó, dónde, detalle | Filtros, ver más | Vacíos |
| G11 | **Precios sin cambiar** (RF-45) | D | ○ | Producto, rubro, precio, días | Cambiar precio | Vacío |

---

## H. Asistente, configuración y sistema

| # | Pantalla | Quién | Frec. | Datos | Acciones | Estados |
|---|---|---|---|---|---|---|
| H1 | **Asistente** (RF-82, RF-83) | D verificado | ○ | Conversación, «Usó N consultas» con los datos, borradores (etiquetas, oferta, compra a revisar, pedido), historial, cupo | Preguntar, adjuntar boleta (con proveedor), cancelar, abrir cada borrador | Apagado; sin clave; cupo agotado; sin internet; respondiendo |
| H2 | **Local y equipos** | D 🔒 | △ | Nombre, dirección, teléfono; ticket al cobrar; ancho de letra; conexión del cajón; archivo de la balanza | Guardar | «Se aplica al reiniciar el programa.» |
| H3 | **Caja y teclas** | D 🔒 | △ | Editor de atajos, más usados, búsqueda, juntar escaneos | Capturar tecla, restaurar | — |
| H4 | **Fiado** · **Precios y stock** | D 🔒 | △ | Permitir fiado, plazo; redondeo, días de precio viejo, control de stock, fuentes de códigos, impuestos de compra | Guardar | — |
| H5 | **Cuentas de cobro** (RF-07) | D 🔒 | △ | Lista con estado de conexión; datos, medios, Mercado Pago (token, caja del QR, terminal Point), cobros recibidos, facturación automática, comisiones | Alta, edición, conectar, probar, baja | «! Revisar conexión»; el CUIT de MP no coincide; sin caja elegida |
| H6 | **Facturación y tope** (RF-09, RF-11, RF-54, RF-70) | D 🔒 | △ | CUITs con su marca más urgente; ficha: certificado, conexión con ARCA (Producción / Modo prueba), tope y proyección, datos de la factura, rubros; topes por categoría | Cargar certificado, probar conexión, guardar | Sin certificado; vencido; vence en N días |
| H7 | **Usuarios y PIN** (RF-26) | D | △ | Dueño y cajeros, bloqueados | Alta, cambiar PIN, baja | PIN no coincide |
| H8 | **Copias de seguridad** (RF-25) | D 🔒 | △ | Google Drive (código para autorizar), contraseña de las copias, últimas 10 con estado | Conectar, desconectar, cargar contraseña, reintentar | Pendiente, subiendo, subido, no se guardó; código vencido |
| H9 | **Asistente e IA** | D 🔒 | △ | Interruptor, estado de la clave | Cargar, cambiar, borrar clave | Clave ilegible |
| H10 | **Diagnóstico** | D | △ | Velocidad del lector; prueba de teclas; prueba de memoria | — | — |
| H11 | **Primeros pasos** | D | △ una vez | Tu local, Cobros, Usuarios, Productos | Seguir, saltar | — |
| H12 | **Emparejar esta pantalla** | D 🔒 | △ | PIN | Emparejar | Error |

---

## Uso constante contra uso ocasional

**Constante (el 90 % del tiempo de pantalla):** A1 caja, A3 panel, A4 pesable, A5 genérico, B1–B4 cobro, B7–B8 esperas, B15 vuelto. Acá manda la velocidad: teclado, lector, foco y legibilidad a distancia.

**Varias veces por día:** A6 búsqueda, A10 espera, A11 cliente, A12 consultor, A13 consultar ventas, B5–B6, B10 mixto, B16 cobrar deuda, C2–C3 movimientos, A19 cobros recibidos, D1–D2 productos, D14 etiquetas, E1–E3 compras, F1–F3 clientes.

**Una o dos veces por día:** apertura y cierres (C1, C4–C6), G4 Hoy, G5 ventas, E7 reposición, E9 agenda, G2 cobros recibidos.

**Ocasional o de puesta en marcha:** todo lo demás, y casi todo H.

---

## Lo que encontré y conviene saber antes de dibujar

1. **Requisitos del maestro sin pantalla hoy** (los dibujo, no son «NUEVO»): importador StarPOS y categorización con IA (RF-49, RF-62); baja de rubros y categorías.
2. **Existe solo por terminal** (sería backend nuevo si lo llevamos a pantalla): restaurar una copia, actualizar el sistema y volver atrás, diagnóstico de la PC, prueba de impresora, PIN inicial del Dueño, lista de dispositivos emparejados.
3. **Sin estado consultable:** la impresora y el cajón solo avisan cuando fallan (por WebSocket); «sin internet» lo deduce la pantalla. No hay un indicador «impresora lista» confiable.
4. **No existe en el backend** y un cajero lo esperaría: deshacer el último ítem, fijar una cantidad en la línea (hoy solo +1 / −1), descartar un ticket en espera, nota en la venta, favoritos fijos en el panel (hoy solo «más usados» calculados), buscar ventas por cliente o medio, informe por cajero o por hora, arqueo guardado por billete, bandeja de avisos con leído / no leído, búsqueda global.
5. **Ya propuesto para el lienzo anterior** (`BACKEND-PENDIENTE.md`, 30 funciones sin backend): consultor con stock, grupo y oferta; juntar productos en un grupo; grupos sugeridos; «Para revisar» en Productos; stock inicial y stock mínimo; permisos por cajero; «Hacer copia ahora» y «Recuperar una copia»; imprimir prueba; hora pico; etc.
6. **El maestro fija disposición en algunos puntos:** RF-63 dice «panel lateral derecho con pestañas» y `Alt+1…5`; la sección 11 dice Configuración «en cuatro grupos», Etiquetas «con tres pestañas», Informes «con pestañas».
7. **Dos caminos para lo mismo:** Informe de ventas y Asistente existen como pantalla y como ventana en la caja; cobrar deuda se abre desde la caja y desde la ficha.
