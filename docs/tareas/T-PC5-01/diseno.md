# Diseño — T-PC5-01 Ofertas en caja

23 bocetos en `../pos-rediseno/bocetos/T-PC5-01/project/<Nombre>.dc.html`; PNG en `…/render/<Nombre>.png` (1366×768; `CajaOferta1920` y `CajaCruzada1920` en 1920×1080). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-01 PANTALLAS="Ofertas OfertasBajoPiso OfertasVacia OfertasError OfertaCantidad OfertaConVentas OfertaCruzada OfertaBajoPiso OfertaPrecioAlerta OfertaSolapada OfertaTerminada OfertaTerminar OfertaPin CajaCruzadaPesable DevolucionOferta CajaOferta CajaOferta1920 CajaCruzada CajaCruzada1920 CajaCruzadaConCliente CajaCruzadaAplicada CajaOfertaNetoCero CajaOfertaSupr"`. **Aprobado por el Dueño el 2026-12-15** con los cambios de abajo, ya aplicados.

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `Ofertas` | Lista con marcas y aviso de piso (CP-60) | `Clientes` + `Deudores` (T-PC4-07) | 2.1, 3.2, 3.4, 3.8, 3.9 |
| `OfertasBajoPiso` | Filtro «Bajo el piso» (lo que abre «Ver») | ídem | 3.2 |
| `OfertasVacia`, `OfertasError` | Sin ofertas / no cargó | `DeudoresVacia`, `DeudoresError` | 3.10, 3.9 |
| `OfertaCantidad`, `OfertaCruzada` | Alta por tipo con simulador | `ProductoFicha` + `ProductoAlta` (T-DIS-06) | 2.1 ficha, 3.2 segmentado, 3.5 |
| `OfertaBajoPiso`, `OfertaPin` | 409 `bajo_piso` + «Guardar igual · PIN»; PIN | ídem; `BackupPin` | 3.9, 3.7 |
| `OfertaPrecioAlerta` | Activa que quedó bajo el piso (tipo Precio) | `ProductoFicha` | 3.4 resumen ámbar |
| `OfertaConVentas`, `OfertaTerminada` | Solo título y fin / solo lectura (Combo, costo estimado) | ídem | 3.1 deshabilitado, 3.9 nota |
| `OfertaSolapada`, `OfertaTerminar` | 409 `oferta_solapada` / confirmación de «Terminar oferta» | ídem + `UsuariosError`; `Cancelar` (640×460) | 3.9, 2.3 |
| `CajaOferta`, `…1920`, `CajaCruzadaAplicada` | Línea de oferta y su ajuste | `Main`, `Caja1920` (base T-PC4-02) | 2.2 |
| `CajaCruzada`, `…1920`, `CajaCruzadaConCliente` | Tarjeta de venta cruzada (con nota / con cliente) | ídem + bandas de T-PC4-07 y 08 | 2.2, 3.9 |
| `CajaCruzadaPesable` | «Agregar» de un pesable: 100 g ya puestos | `Pesable` | 2.3, 3.6 |
| `CajaOfertaNetoCero`, `CajaOfertaSupr` | Rechazos en la caja | `CajaError` | 3.9 una línea |
| `DevolucionOferta` | 409 `oferta_incompleta` | `Devolucion` | 3.9 dos líneas |

## Decisiones
1. **Lista:** ítem «Ofertas» en Gestión, debajo de Productos, con contador ámbar si hay ofertas bajo el piso (solo Dueño). Tabla con Oferta (título + «tipo · vigencia»), Margen, marca («! Bajo el piso» ámbar, «Costo estimado» neutra), Estado y botones («Publicar» solo en las vigentes, abre el modal de T-PC5-02; «Editar» o «Ver»). Estados: «✓ Vigente», «Empieza el 19/12», «Borrador», «Vencida», «Terminada». Chips «Todas · Activas · Borradores · Terminadas» («Terminadas» incluye vencidas) y «Bajo el piso · N» solo si hay. Sin buscador ni tarjetas de resumen.
2. **Alerta de piso (CP-60):** aviso ámbar fijo arriba de la lista, con «Ver» que aplica el filtro. No se cierra: se va cuando la oferta se corrige o se termina.
3. **Ficha en página**, no modal: formulario a la izquierda y simulador en vivo a la derecha (donde `ProductoFicha` tiene el historial). Tipo con segmentado de 4. Los roles se llaman «Si lleva» y «Se le ofrece». Descuento en dos campos («en $», «en %»), como el mensaje del backend.
4. **Botones:** nueva o borrador = «Guardar borrador» + «Guardar y activar»; activa = «Publicar» + «Terminar oferta» (contorno rojo, pide confirmación sin PIN: «¿Terminar la oferta?» / «No se puede deshacer.») + «Guardar»; terminada = solo «Volver a la lista».
5. **Simulador:** margen en $ y % arriba; debajo precio normal, con la oferta, «Costo real» o «Costo estimado» (el rótulo lo dice), margen sin oferta, margen mínimo en $ y descuento máximo o precio mínimo seguro; al pie «Para ganar lo mismo: N ventas más cada 100». Bajo el piso, la tarjeta del margen pasa a ámbar con «! Bajo el piso».
6. **409 `bajo_piso`:** el mensaje va tal cual dentro del simulador, con «Guardar igual · PIN». El PIN dice «Oferta bajo el margen mínimo» (§3.7).
7. **Con ventas:** nota fija «Ya tuvo ventas: solo cambian el título y el fin.» y el resto apagado. Terminada: todo apagado y la nota es el mensaje del backend.
8. **Tarjeta de venta cruzada: en el panel de productos, fija arriba de «Cobros recibidos sin venta».** No usa la banda de arriba del ticket ni la del cliente: el ticket no pierde filas con nota, aviso de salud o cliente. Va abajo para que los botones de productos no se muevan. Azul (familia info), texto de la API, «Agregar» de 56 y ✕. En «Más usados» entra sin tapar nada; con una categoría llena, la grilla se desplaza.
9. **Ajuste de oferta:** fila propia pegada debajo de su línea (por `item_ajustado_id`), más baja, sin ✕. Una oferta de precio no lleva ajuste: su línea dice «Precio de oferta». **Pesable:** el recuadro de siempre con la cantidad ya puesta, sin textos nuevos.
10. Combinaciones nuevas: fila de producto con cantidad y ✕ en un formulario; segmentado de 4; aviso de error con botón dentro de una tarjeta; aviso en el panel de productos.

## Decisiones del Dueño (2026-12-15)
1. Sin tecla de acceso, como Productos y Clientes.
2. La tarjeta de venta cruzada va en el panel de productos, con el texto del backend.
3. La marca dice «! Bajo el piso» y el simulador «Para ganar lo mismo: N ventas más cada 100». `pin_requerido` abre el PIN directo; los mensajes largos del contrato van tal cual.
4. «Terminar oferta» pide confirmación (`OfertaTerminar`); la alerta de piso no va a la caja.
5. «Publicar» en las filas vigentes y en la ficha de una oferta activa.
6. Sin bocetos del buscador ni de la ficha en 1920: se usa el buscador de productos existente. «Margen mínimo» editable por oferta (RN-25).
7. En la banda del cliente la insignia es «! Tiene $3.000 vencidos» (HU-07, T-PC4-07).
