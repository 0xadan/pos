# Implementación — T-AND1-02

Base en verde (2026-12-29): `make test` completo, 15 min 45 s; 7.613 pruebas de Vitest.

## Tanda 1 — base y Cierre Z destrabable
- **Rojo (qa-pruebas):** venta desde el celular sin cajón, impresión ni visor; deuda sin cajón; PIN contado aparte; cancelar desde la PC; `ticket_en_curso` con los datos del celular; migración 0134. Fallan por comportamiento, por la ruta o tabla que falta, o porque falta `CancelarTicketCelular` (no compila). Dos son resguardos que ya pasaban: `DeudaQRDelCelular` y `ElBuenoLimpiaLaCuenta`.
- **Decisiones internas:**
  - Cancelar una venta de celular ya `Confirmada` devuelve `venta_ya_cobrada`; si está `Cancelada`, no existe o es de la PC, `venta_no_encontrada`.
  - `DeudaQRDelCelular` se prueba en `contabilidad`: en la tanda 1 el celular todavía no abre esa ruta.
  - El ajuste 12 (cobro de deuda atado a su dispositivo) va en la tanda 5.

## Tanda 2 — productos, escáner y etiquetas
- **Rojo (qa-pruebas):** en Go, `celulares_{precio,alta,etiquetas,permisos}_test.go` dan 403 `no_desde_celular` y falta la CSP. En Vitest faltan los seis módulos o funciones de `celular/lib`. `e2e/celular-productos.spec.ts` está escrita, sin correr.
- **Decisión interna:** `POST` y `DELETE /api/productos/{id}/faltante` se adelantan de la tanda 5, porque la ficha los usa.
- **A consultar al Dueño (lámina y plan no coinciden):** la ficha del Dueño dibuja «Proveedor» y «Vendido en 7 días», pero el plan no abre `ventas-resumen`; la hoja del código que no existe sugiere el nombre, pero `/api/catalogo/ean/{codigo}` no está en la lista. Mientras tanto no se programan.
- **Pantalla (dev-frontend), contra el contrato y sin backend:** 138 pruebas de `src/celular` en verde, `pnpm check` y eslint de `src/celular` sin errores. `zxing-wasm` 3.1.9; el `.wasm` pesa 958.792 bytes. Falta correr `e2e/celular-productos.spec.ts` y `e2e/celular.spec.ts`, y comparar con las láminas.
- **Pendiente para el backend de la tanda 2:** abrir también `GET /api/faltantes` (la ficha lo usa para «Ya hay»); sumar `etiqueta_ids` a la respuesta del precio de un grupo; filtrar `GET /api/etiquetas` por `producto_id`; `ya_estaba` siempre presente.
- **Pendiente de pantalla:** el chip «Sugerido $» de Cambiar precio no está (ninguna ruta abierta lo calcula); la conversión de UPC-A y UPC-E no tiene prueba propia; `foto.ts` no se usa (`04d` dice sin foto en esta etapa); «Pedir etiqueta» en espera sin conexión no está.

### Cierre de la tanda 1, backend (2026-12-29)
- **Verde:** 100 partes de Go en 620 s. Fallaron 16 pruebas: 15 de la tanda 2 (todavía sin backend) y `TestAPICancelarTicketCelular`, mal planteada: abría otro QR en una cuenta que `cancelar_igual` deja ocupada. Corregida y en verde. `-race` de `CarreraConElCelular`: pasa (334 s). `go vet`, `staticcheck` y `gofmt` limpios en lo tocado.
- **Desvíos:** `CelularDeVenta(ventaID)` y `desdeCelular(ctx)` en lugar de `EsCelular(dispositivoID)`. Una venta devuelta responde `venta_ya_cobrada`; una en espera, `venta_no_encontrada`. `cancelar_igual` vale solo si Mercado Pago no contesta. El pago que entra al cancelar queda a nombre de quien vendió.
- **Riesgo a decidir por el Dueño:** si Mercado Pago informa un pago que no coincide con el cobro del celular, la PC recibe `pago_no_coincide`, no puede cancelar ni con `cancelar_igual`, y el Cierre Z queda trabado.
- **Para la tanda 5:** cobrar una deuda desde un celular con `imprimir: true` todavía imprime.
- **Falta:** la pantalla del cierre en la PC (espera el visto bueno de las láminas).

## Tandas 3 y 4 — pruebas en rojo
- Go: `celulares_{carteles,vender,vender_cobros}_test.go`, 18 pruebas, 403 `no_desde_celular`. Vitest: falta `lib/ventaPendiente.ts`. `e2e/celular-vender.spec.ts` sin correr.
- **Decisión interna:** la tarjeta está fuera de alcance en el celular, así que el servidor la rechaza al cobrar desde uno.
- **Láminas de carteles:** `04b` está aprobada desde el 2026-12-27 (`01-alcance.md`). En esta tarea van sin «Publicar» ni «cartel colgado el…» (fuera del plan).
- **Textos:** donde el plan y la lámina difieren («La caja canceló esta venta», «No sabemos si la venta quedó hecha»), van los de la lámina.
- **Listas a actualizar con cada backend:** `TestCelular_ListaDeAbiertas`, `testdata/rutas-sin-celular.txt` y el recorrido de `celulares_permisos_test.go`, con las rutas de la tabla del plan (carteles: solo Dueño, y el Cajero recibe `sin_permiso`; vender: las del plan menos `cobro-qr/{manual,entendido}` y `reimprimir-ultimo`, más `POST /api/celular/ventas/{id}/imprimir`, `GET /api/clientes` y `GET /api/clientes/{id}`). El recorrido necesita turno abierto y un cliente.

### Tanda 1, pantalla del cierre en la PC (2026-12-29)
- Láminas aprobadas y programadas: `stores/cierreCelular.svelte.ts`, `ModalCierreBloqueado.svelte`, `ModalDeclaracion.svelte`. 29 pruebas en verde; `pnpm check` sin errores. No se miró en el navegador.
- **Falta:** datos del 409 (`usuario_nombre`, `desde`, `medio`, `monto_centavos`), que el aviso se actualice solo, y revisar el pie «Si el pago entra después…» cuando el pago ya entró y no coincide.

### Pantallas de las tandas 3 y 4 (2026-12-29), contra el contrato y sin backend
- 176 pruebas de `src/celular` en verde; eslint y `pnpm check` sin errores. Sin e2e ni comparación con las láminas.
- **Carteles:** `Carteles.svelte`, `cartelesCelular.ts`. Una copia por oferta; panel «Sin imprimir» con Reintentar y Descartar (sin lámina).
- **Vender:** `Vender`, `Cobrar`, `EsperaCobro`, `CorteCobro`, `VentaHecha`, `BuscarVender`, `ventaPendiente.ts`, `cobroCelular.ts`, `venta.svelte.ts`.
- **El backend de la 4 tiene que dar:** `GET /api/celular/cuentas-cobro` con `id, nombre, alias, admite_transferencia, admite_qr, busca_transferencia, busca_qr` (la primera, sugerida); `GET /api/celular/caja` con `turno_abierto` y `fiado_habilitado`; `GET /api/celular/ventas/{id}` con 404 y código en el cuerpo, y también `DevueltaParcial` y `Anulada`.
- **Riesgo a revisar (revisor-pagos):** una transferencia que entra entre la última consulta y el cargado a mano queda en Cobros recibidos; la caja de la PC tiene la misma ventana.
- «Se cortó la conexión»: la flecha Atrás aparece recién en «no se sabe», a los 30 s, igual que en la lámina `04e`. (Se había anotado como desvío por error.)

## Tanda 5 — clientes, cobros recibidos, avisos, Faltantes e Inicio
- **Rojo:** Go, `celulares_{clientes,clientes_espera,mas}_test.go`, 403 `no_desde_celular`. Vitest, seis archivos por módulos que faltan.
- **Decisiones internas:**
  - Tras un corte al cobrar una deuda se consulta `GET /api/celular/pagos-cuenta/{clave_solicitud}` (solo ese celular); nunca se reenvía a ciegas. Ruta nueva respecto del plan: la pide la lámina («comprueba antes de dejar reintentar»).
  - Cobrar en efectivo desde otro celular a un cliente con una transferencia en espera da `cobro_en_curso` y no la cancela (ajuste 12).
  - `espera_transferencia_cc` no guarda el dispositivo: hace falta una columna, en una migración nueva (0135). Va en el ADR 0144 y hay que proponerla para 7.2.
  - «Sin ver» y «Vistos» de los avisos se guardan en el celular.

### Cierre de la tanda 2, backend (2026-12-29)
- Verde: `catalogo`, `hardware`, `shared` y las pruebas de la tanda en `cmd/server`. `go vet`, `staticcheck` y `gofmt` limpios.
- Prueba corregida: `CajeroSinPlata` llamaba al consultor sin `?origen=`, que es obligatorio.
- Suma: los cuatro datos aprobados (`proveedor_nombre` y `vendido_7_dias_milesimas`, solo Dueño), `etiqueta_ids`, filtro `producto_id` en etiquetas.
- **A revisar:** en un pedido repetido sobre un grupo, `etiqueta_ids` y `productos_cambiados` se calculan con el estado actual. Si el precio ya está debajo del costo, al Cajero se le rechaza también una suba que no llegue al costo.

### «Cancelar igual» con un pago que no coincide (2026-12-29)
- **Otro monto (menor o mayor):** se cancela la venta y el pago queda en el aviso «sin venta» de la PC, auditado (`PAGO_QR_SIN_VENTA`). No entra en Cobros recibidos ni se factura solo. `TestCancelarCelular_PagoConOtroMonto`.
- **Pago ya usado en otra venta: sin cambiar, espera al Dueño.** Si se cancelara, no quedaría ningún aviso. El mismo hueco existe si se cancela sin internet y ese pago llega después. Recomendado: cancelar y avisar «El pago que informó Mercado Pago ya está en otra venta. Revisalo.»
- El 409 suma `usuario_nombre`, `desde`, `medio` y `monto_centavos`. Para que el aviso se actualice solo, ruta nueva de solo lectura en la PC: `GET /api/caja/tickets-celular` (la previa no sirve: cada llamada deja una fila de auditoría).

### Tanda 2, pantalla completa (2026-12-29)
- Los cuatro datos aprobados, `etiqueta_ids`, pruebas de UPC-A y UPC-E (una con el lector real sobre una imagen) y el rótulo de `PRECIO_BAJO_RECHAZADO`. 293 pruebas en verde; solo fallan los seis archivos de la tanda 5, por módulos que faltan. Sin e2e ni comparación visual.
- Diferencia con la lámina: «Proveedor» muestra solo el nombre, sin «bulto de 10» (el backend no lo da).

### Tanda 5, pantallas (2026-12-29), contra el contrato
- 222 pruebas de `src/celular` en verde. Sin backend, navegador ni comparación con las láminas.
- **El backend de la 5 tiene que dar:** `pagos-cuenta/{clave}` también para pagos salidos de QR y transferencia; repetir la clave en `/transferencia` y `/cobro-integrado` devuelve el mismo cobro; `cobro-previa` con `medio=QR` y `TRANSFERENCIA`; `/pagos` sin cajón ni impresión y con `pin`; el nombre del producto en `/api/faltantes`.
- **Riesgo a cerrar:** un efectivo que «no quedó» y entra tarde, seguido de un cobro de la misma deuda por QR o transferencia, dejaría dos pagos. La misma clave tiene que servir para una sola forma de cobro, sea cual sea el medio.
- **Diferencias con las láminas:** avisos sin fecha ni hora (la ruta no las manda); «Cuenta que cobra» en la deuda por transferencia y QR; no se cobra más de lo que debe.

### Cierre de las tandas 3 y 4, backend (2026-12-29)
- Verde en `pos`, `pagos`, `ofertas` y `shared`. En `cmd/server` quedan 13 pruebas de la tanda 5 y `DosCobrarALaVez`, que miraba el descuento de stock con el control de stock apagado (se corrige la prueba).
- La tarjeta desde un celular da 409 `tarjeta_en_la_caja`. Falta de `venta_id` o total: 400.
- **Desvío:** `GET /api/caja/ticket/aptitud-cobro` queda cerrada: devuelve CUIT, razón social y topes, y la pantalla no la usa.
- **A contar al Dueño (ya pasa en la PC, no es de esta tarea):** una transferencia ya cargada a mano que todavía no se unió puede ofrecerse en otra espera del mismo monto y cuenta. Quedarían dos ventas y dos facturas por una sola plata.
- **Para la revisión:** «ya se pidió el ticket» recorre el outbox sin índice; si la impresora estaba caída, el segundo pedido sale con «REIMPRESIÓN».

### Cierre Z: aviso que se actualiza solo y pago ya usado (2026-12-29)
- `GET /api/caja/tickets-celular` (solo la PC, sin auditoría ni escrituras). La previa volvió a su forma de antes.
- Pago ya usado en otra venta o en un cobro de cuenta: con «Cancelar igual» se cancela y la PC avisa una sola vez; también si aparece después de cancelar sin internet. Auditoría `PAGO_QR_NO_COINCIDE`, motivo `pago_en_otra_venta`. La caja de la PC sigue igual, con prueba.
- `pos/servicio` completo en verde (507 s) y los paquetes http de `pos` y `contabilidad`.
- Pantalla: el aviso se consulta cada 3 s con la ventana abierta. 832 pruebas de Vitest en verde (`src/celular`, `components/cierre`, `stores`), eslint y `pnpm check` limpios.
- Deuda desde el celular: una sola clave por cliente, para cualquier medio, hasta saber cómo terminó.
- **Texto de la lámina que no se cumple:** «Si el pago entra después, queda en Cobros recibidos para revisar.» Un QR tardío sale como aviso en la caja. Propuesto al Dueño: «Si el pago entra después, la caja te avisa.»

### Cierre de la tanda 5, backend (2026-12-29)
- Verde: `contabilidad`, `migrations` y `cmd/server` (27 partes, 329 s); `catalogo` y `shared` en la corrida anterior. Vet, staticcheck y gofmt limpios.
- Migración 0135: `espera_transferencia_cc.dispositivo_id` y tabla `pago_celular` (`pago` no guarda el dispositivo). Van al ADR 0144 y a una propuesta para 7.2.
- Repetir una clave con otro medio da 409 `clave_repetida`; dos pedidos a la vez dejan un solo cobro.
- **Para la revisión de pagos:** un QR de deuda con pago tardío sin resolver no figura como pago ni como cobro en espera, así que la pantalla del celular permitiría cobrar de nuevo. El aviso solo está en la PC.

## Agregado en la ronda 1 de revisión (detalle en `04-revision.md`)
- Rutas: `POST /api/celular/productos/{id}/precio-subido` (calcula +5, +10 y +15 % en el servidor, no guarda) y se abre `POST /api/clientes/{id}/transferencia/{eid}/revisar`. Por decisión del Dueño ya estaban abiertas `POST /api/catalogo/precio-sugerido`, `GET /api/productos/{id}/ventas-resumen` y `GET /api/catalogo/ean/{codigo}`.
- Se cierran para el celular: foto del producto, `aptitud-cobro-cc` e `impresora/avisos` (nadie las usa).
- Migración 0136: índice parcial del outbox para «ya se pidió el ticket».
- Errores nuevos: `pago_sin_anotar` y, en deudas, `tarjeta_en_la_caja`.
- El celular no recibe documento, teléfono ni datos fiscales de los clientes.
- Guía [Persona]: imprimir una etiqueta desde el celular con un modelo predeterminado propio (los e2e no lo cubren).
