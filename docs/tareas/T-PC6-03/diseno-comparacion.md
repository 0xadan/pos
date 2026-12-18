# Comparación con el diseño — T-PC6-03 (pantalla)

## disenador (trabajo C) — T-PC6-03
Veredicto: CAMBIOS REQUERIDOS (ronda 1) → ronda 2: los de `components/compras/` corregidos; quedan MENORES de piezas compartidas y deliberadas.

27 pares a 1366×768, 2026-12-18. Dibujos de Almacén: `../pos-rediseno/T-PC6-03/dibujo/<Nombre>.png` (`make lienzo LIENZO=../pos-rediseno/almacen`, 33 renderizados). App: `../pos-rediseno/T-PC6-03/app/<Nombre>.png` (después de corregir) y `app-antes/` (antes); pares lado a lado en `pares/`.
- Las capturas salen de una spec fuera del repositorio, `../pos-rediseno/T-PC6-03/capturas/agenda.spec.ts` (backend e2e del worktree, con el candado e2e). Conviene pasarla a `frontend/e2e/`.
- Datos: backend e2e (fechas de hoy, comercio «El Molino», sin ventas ni insignias en la barra, lista de Compras vacía). No cuentan como diferencia.
- Diferencia de píxeles (fuzz 8 %) antes → después: Agenda 2,4 → 2,3 %; PagosCerrados 1,8 → 1,5 %; PedidoEnviadoConCompras 1,7 → 1,3 %; PedidoRecibido 1,8 → 1,2 %; CompraGuardadaPedido 1,4 → 1,3 %; PagoNuevo 11,2 → 7,7 % (el dibujo no pinta la página detrás del velo).
- Sin par: `CompraNuevaPedidoLista` (lista nativa abierta, no se captura), `BoletaRevisionPedido`, `BoletaGuardadaPedido`, `CompraGuardadaPedidoDeMas`, `PedidoConCompras409`, `PedidoYaCerrado`, `PedidosCerrados` (por muestreo: mismos componentes que los pares vistos).

## Bugs corregidos (cambio mínimo, ya en el árbol)
| Pantalla | Diferencia | Archivo |
| :--- | :--- | :--- |
| PagoNuevo | Modal de 860×660; dibujo 820×640. «Para» era rótulo + nombre apilados; dibujo: recuadro beige «Para **Distribuidora Sur**» (15 / 20 px). «Vence» mostraba el ícono nativo del calendario | `agenda/ModalPagoNuevo.svelte` |
| PagoNuevoRepetido | El aviso ámbar iba dentro de la columna izquierda (texto en dos renglones); dibujo: arriba, a todo el ancho. «Cargar igual» neutro; dibujo: borde y texto ámbar, negrita | ídem |
| PagoNuevoError | El campo con error no se ponía rojo (corregido sin recaptura) | ídem |
| PagoPagado, PagoAnular | Modal de 540 de alto; dibujo 460. Proveedor 16 px (dibujo 20), monto 20/700 (dibujo 28/800). «Si fue un error…» separado del título (dibujo: a 4 px). «No saca plata de la caja…» era texto suelto; dibujo: recuadro beige al pie del cuerpo | `agenda/ModalConfirmarPago.svelte` |
| Agenda | Columnas 80/128/152/208; dibujo 90/130/150/190 («Vence» 8 px y «Monto»/«Estado» 20 px corridos) | `agenda/Agenda.svelte` |
| AgendaNoCarga, AgendaSinConexion, PagosCerrados (error) | «Reintentar» neutro; dibujo: borde y texto rojo | `agenda/Agenda.svelte`, `agenda/PagosCerrados.svelte` |
| PagosCerrados | Columnas 136/1fr/1fr/128/128/128; dibujo 120/1fr/1,1fr/120/120/110. Proveedor 16 px (dibujo 17), monto 16/700 (dibujo 18/800) | `agenda/PagosCerrados.svelte` |
| ComprasAvisoPagos | Avisos separados por 16 (como secciones); dibujo: grupo con 8. «Ver agenda» con borde y texto negros; dibujo: del color del aviso | `agenda/AvisosPagos.svelte` |
| PedidoEnviadoConCompras, PedidoRecibido | «Compras» y «Texto enviado» en una sola tarjeta; dibujo: dos tarjetas, renglones de compra de 44 con línea | `reposicion/PedidoEnviado.svelte` |
| PedidoEnviadoCierre, ConCompras, Recibido, Anulado | Botones de estado de 48 (`boton-gestion`); dibujo 44. «Anular pedido» activo neutro; dibujo: peligro (rojo). Línea de estado sin alto mínimo (la tabla subía 18 px en Recibido/Anulado); fecha 17 px (dibujo 16) | ídem |
| Comparación (pedido y compra) | Columnas 90/100/144; dibujo 110/110/170 | `reposicion/ComparacionPedido.svelte` |
| PedidoRecibir | «Quedan 2 productos…» 17 px negro con margen; dibujo 16 px tinta suave | `reposicion/ModalCerrarPedido.svelte` |
| CompraGuardadaPedido | Título «Pedido del … contra lo recibido» 18/700; dibujo: rótulo 13 en mayúsculas. Botones de 48 (dibujo 44); separación 12 (dibujo 10) | `DetalleCompra.svelte` |
| CompraGuardadaPedidoRecibido | Fecha de cierre al lado de «✓ Recibido»; el dibujo no la trae (se sacó) | ídem |
| CompraGuardadaPedidoNoCarga | Texto suelto + botón; dibujo: aviso rojo «Algo falló. Probá de nuevo.» con «Reintentar» | ídem |
| CompraNuevaPedido, BoletaRevisionPedido | Fila de campos 1,4/1/1/1,2: «Pedido del 18/12 · 2 produc…» salía cortado; dibujo 1,25/1/0,75/1,4 | `FormCompra.svelte`, `RevisionBoleta.svelte` |
| CompraNuevaPedido | Nota «Después de guardar…» 13 px tinta suave; dibujo 14 px tinta-2 | `SelectorPedido.svelte` |

`make test-frontend` en verde (Vitest 5660, eslint, svelte-check 0). Los cambios entraron en el commit `76561375` (lo hizo el orquestador junto con sus specs) salvo el borde rojo del campo con error, que queda sin commit.

## Pendientes (no corregidos: fuera de `components/compras/`)
- [MENOR] `components/gestion/EstadoVacio.svelte` — `AgendaVacia` y `PagosCerradosVacia` dibujan el ícono de caja (archivo); la app usa «lista». El componente no tiene ese ícono (mismo hallazgo que T-PC6-02).
- [MENOR] `components/gestion/Insignia.svelte` — «✓ Enviado», «✓ Pagado», «✓ Recibido»: tilde pegado al texto; el dibujo usa ícono con separación (insignia ~6 px más ancha). Ya anotado en T-PC6-02.
- [MENOR] `components/gestion/AvisoGestion.svelte` — aviso de un renglón de 52 px; dibujo 54 (lo de abajo queda 2 px más arriba por aviso). Ya anotado en T-PC6-02.
- [MENOR] `components/gestion/Desplegable.svelte` — `CompraNuevaSinPedidos`: deshabilitado conserva la flecha; el dibujo no la muestra.
- [MENOR] `app.css` (`.campo-chico`) — campos del modal de 58 px y letra 20; `PagoNuevo` dibuja 56 px y letra 17.
- [MENOR] `FormCompra.svelte` (previo a la tarea) — pie «Al guardar se actualiza el costo de los productos.» y «✕» por renglón; `CompraNueva*` dibuja la casilla «Actualizar el costo de los productos» y no la «✕». Es de la pantalla de Compras, no de esta tarea: para el Dueño.
- [MENOR] `views/Compras.svelte` (previo) — `ComprasAvisoPagos` dibuja la tarjeta «A pagar» y la columna «Estado»; la app tiene «Compras del mes» y el chip «Otro rango». Convive por decisión del Dueño (2026-12-16); no es de esta tarea.

## Diferencias deliberadas
1. **«Usuario» de Pagos cerrados = quien lo anotó, no quien lo cerró.** El dibujo no aclara; el contrato (`GET /api/pagos-pendientes`) trae `usuario_nombre` (quien anotó) y solo el id de quien cerró (`cerrado_por_usuario_id`). Mostrar quien cerró pide cambiar el contrato: idea anotada en `docs/ideas.md` (T-PC6-03, «Pagos cerrados»). Decisión 5 del plan de pantalla.
2. Punto final en los avisos de pago («…(Factura A-0003-00012345).»): el dibujo no lo trae; lo pidió el Dueño (2026-12-16).
3. `CompraGuardadaPedidoNoCarga`: el rótulo dice «Pedido contra lo recibido» sin la fecha; sin la comparación no hay fecha de envío que mostrar.
4. «Vence» y «Fecha» son campos nativos de fecha (se abre el calendario al tocar); el dibujo los pinta como texto. Mismo criterio que `FormCompra`.
5. `PedidoEnviadoCierre`: la columna «Sugerido» muestra «—» cuando el pedido no nació de una sugerencia (dato, no diseño).
6. Barra lateral: «Cobros recibidos» en un renglón y sin insignias en Ofertas/Cobros/Facturación: son datos del backend e2e.

## Verificado sin hallazgos
Cabeceras y migas de las 6 pantallas; fila de grupo de la agenda (nombre 18/700, teléfono y días, «Sin teléfono», «Anotar pago» y «Armar pedido» de 44); insignias «✕ Vencido», «! Vence hoy», «! Vence mañana», «Pendiente», «! Faltan 6», «✕ Faltan 12», «No pedido», «Anulado»; «Pagado» neutro y «Anular» peligro; «Sin pedidos ni pagos.»; aviso ámbar «Ese pago ya está cerrado.» con ✕; chips y desplegable de Pagos cerrados; teclado numérico y primario «Anotar $150.000» de 60; modales `PedidoRecibir` y `PedidoAnular` (marco 640×460, pie, peligro); contador ámbar en «Compras»; textos iguales al dibujo en todos los pares.
