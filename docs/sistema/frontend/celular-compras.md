# Compras en la app del celular

Leelo si tocás la compra encargada, el pedido sugerido o los faltantes del celular. El resto de la app, en
[celular.md](celular.md); qué guarda la PC, en [catálogo: proveedores](../modulos/catalogo-proveedores.md).

## Compra encargada (T-AND2-03, ADR 0152)

Lo que ve quien va a comprar: la lista mandada, cuánto lleva, qué respondió y la rendición (RF-78). La PC guarda las
respuestas pero no mueve caja, stock, costos ni precios.

- **La ve** quien trae `operador.compras` en la sesión: el Dueño («Voy yo») y un Cajero con «Hace las compras».
- **La lista** (`celular/stores/compras.svelte.ts`) se guarda en la base `pos-compras` (`celular/lib/comprasIDB.ts`) y se
  actualiza al entrar y cada minuto con la app a la vista. Lo que se ve es la última bajada más lo que falta subir (`combinar` en
  `celular/lib/compra.ts`): vale la respuesta más nueva.
- **Cada respuesta va primero a la cola** (`COMPRA_RESPUESTA`, `COMPRA_TERMINADA`, `COMPRA_FOTO`) y la sube solo la misma
  persona (`leToca` en `celular/lib/anotaciones.ts`), porque la PC la anota a su nombre. Las fotos suben al final, de a una,
  achicadas a 2200 px.
- **Sin conexión y sin nadie adentro**, la compra sigue a la vista hasta que entre otra persona. Al entrar otra se borra del
  celular; lo respondido queda en la cola hasta que vuelva quien la hizo.
- **Lo pesable** se anota con el peso real («Otro peso»): menos que lo pedido queda como `MENOS`; igual o más, `LLEVADO`.
- **La cuenta** (total, aumento, vuelto) es en centavos y usa los mismos casos que Go: `testdata/compras/encargo.json`.
- **«Avisarle» y «Vi una oferta»** abren WhatsApp con el texto armado y sin número. No aparecen cuando la hace el Dueño.
- Sin costos, el último costo no llega al celular: no hay aviso de aumento y el precio es obligatorio.

## El Dueño arma y manda la compra (T-AND2-03)

- **La lista sugerida** sale de `GET /api/reposicion?proveedor_id=` y se arma en `celular/lib/pedidoSugerido.ts`. Con un pedido
  guardado mandan sus cantidades; lo sugerido que no lleva queda en cero, a la vista. Suma igual que `TotalPedido` en Go.
- **Se guarda** como un borrador común, con el motivo y lo sugerido de cada renglón, al mandarlo o al salir con cambios.
- **Mandar al celular** (`encargar` en `celular/lib/pedidosCelular.ts`) repite la clave mientras no se sepa si entró. Antes de
  repetir no se vuelve a guardar el pedido: mandado ya no se edita.
- **Por WhatsApp** (RF-90): primero queda como enviado, sin costos, y después se abre el enlace. `GET /api/pedidos/{id}` y
  `POST /api/pedidos/{id}/enviar` están abiertas al celular solo para el Dueño.
- **«Queda poco»** (RF-18): la ficha y Faltantes muestran el nivel (`nivel` en `frontend/src/lib/faltantesApi.ts`). Sin
  conexión va por la cola; vale el último anotado (`nivelAnotado`).

## Recibir un pedido (T-AND3-06, RF-98)

- «Para recibir» en `ListaPedidos` y `#/pedidos/<id>/recibir` (`celular/vistas/RecibirPedido.svelte`,
  `celular/componentes/HojaRecibir.svelte`, `celular/lib/recepcion.ts`) son solo del Dueño y con conexión. La compra se carga en la PC.
- **Lo que queda sin tildar cuenta como que no llegó.** Lo tildado vive en memoria: sigue al navegar, no al cerrar la app.
- **«Terminar» repite la clave** mientras los datos sean los mismos: si se perdió la respuesta, no queda anotado dos veces.
