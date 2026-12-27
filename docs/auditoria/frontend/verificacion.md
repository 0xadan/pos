# Verificación en la aplicación real (frontend)

Fecha: 2026-12-26. Árbol: rama `frontend/desde-cero`, con los cambios sin commitear.

**Cómo se hizo.** Backend propio en `127.0.0.1:7441`, compilado con `-tags e2e` desde una copia del árbol fuera del repo, con datos temporales y todo falso (Mercado Pago, ARCA, códigos, Drive, IA, impresora). Playwright de `frontend/node_modules`, a 1366×768, con los scripts fuera del repo. Lector simulado con teclas a 5 ms terminadas en Enter. No se corrieron las suites ni `make dev`. Al terminar se cerró solo el proceso propio; los puertos 7441 y 7442 quedaron libres. No se tocaron los otros `pos-server-*`.

**Resumen.** De 18 afirmaciones (12 puntos), 14 quedaron confirmadas en pantalla, 1 confirmada por lectura, 1 confirmada solo forzando una demora y 2 descartadas. Apareció un dato nuevo al comparar el punto 6: la ventana «Efectivo en el cajón» de Hoy sí manda como PIN lo que lee el lector.

Las capturas están en `docs/auditoria/frontend/capturas/verificacion/`.

## Tabla

| # | Punto | Resultado | Gravedad que le pondría |
|---|---|---|---|
| 1 | ARCA-01: el cobro muestra «Cliente: CUIT…» y la factura sale a Consumidor Final | Confirmado | Alto |
| 2 | FCOB-01: «Cobrar de nuevo» falla después de «Cobrar igual» | Confirmado | Medio |
| 3a | FARCA-01: «Todas las facturas salieron.» con «Ventas sin factura · 1» debajo | Confirmado | Medio |
| 3b | FARCA-02: «Conectado con ARCA» sin haber probado | Confirmado (en Modo prueba) | Medio |
| 4a | FGES-01: Local y equipos, Caja y teclas, Fiado pierden lo cargado sin avisar | Confirmado (las tres) | Medio |
| 4b | FGES2-05: Usuarios pierde los permisos tildados sin avisar | Confirmado | Bajo |
| 5a | PIN dos veces al guardar una sección con varios paneles | Descartado en uso normal; pasa solo con el sistema lento | Bajo |
| 5b | FUX-01: «Corregir y reenviar» pide el PIN dos veces a un Cajero | Confirmado | Medio |
| 6 | PIN armados a mano (genérico, oferta, cliente) y el lector | Descartado: la ráfaga no se escribe ni se manda | — |
| 6 bis | Dato nuevo: en Hoy › «Efectivo en el cajón» la ráfaga sí se manda como PIN | Confirmado (2 veces) | Medio |
| 7 | Nota de Crédito parcial: respuesta perdida, cerrar, reabrir y confirmar | Confirmado: salen dos NC con CAE | Medio (casi Alto) |
| 8a | FGES2-01: alta de producto, respuesta perdida y segundo «Guardar» | Confirmado: dos productos | Bajo |
| 8b | FGES-03: baja de merma repetida | Confirmado: dos bajas. El stock no se pudo ver (control apagado) | Bajo |
| 9a | FCAJA-01: la tecla `C` en el cobro no hace nada | Confirmado | Medio |
| 9b | FLU-01: venta fiada anunciada como «Venta N cobrada» | Confirmado | Medio |
| 10a | FCON-01: Enter no confirma en «Anotar un pago» ni en «Impuestos del costo» | Confirmado (las dos) | Medio |
| 10b | FCON-02: «−$5.500» y «-$500» en el mismo renglón | Confirmado | Bajo |
| 11 | FSEG-001: la ventana Tauri no abre las fichas de Carrefour y Jumbo | Confirmado por lectura (sin Tauri no se puede probar) | Medio |
| 12 | Los pedidos no tienen plazo: cobro en efectivo con respuesta a los 60 s | Confirmado: la caja queda trabada, sin salida. No hay doble cobro | Medio |

## Detalle

### 1. ARCA-01 visto desde la caja — Confirmado
- Pasos: 1) Escanear un producto de $5.000. 2) «Cobrar», Transferencia, cuenta del CUIT con certificado. 3) «Identificar cliente»: CUIT 20123456786, IVA Responsable Inscripto, «Seguir con el cobro». 4) «Cobrar». 5) `Alt+T` y elegir la venta.
- Se esperaba: que la factura salga a nombre de ese CUIT, o que la ventana no ofrezca cargarlo.
- Pasó: la ventana muestra «Se factura sola: Factura C por $5.000.» y debajo «Cliente: **CUIT 20123456786**». El pedido lleva el receptor (`doc_tipo` 80, condición 1) y el backend contesta 200. La factura salió con `tipoDocRec` 99 y `nroDocRec` 0 (se lee en el QR del comprobante). Consultar ventas dice «Venta 1 · Consumidor final · Factura C 00003-00000001 · Facturada», sin ninguna señal de que el dato se descartó.
- Capturas: `p01-d-cliente-cuit.png`, `p01-g-detalle.png`.
- Gravedad: Alto. Es un flujo normal que termina con un dato fiscal incorrecto, y la pantalla dice lo contrario.

### 2. FCOB-01 — Confirmado
- Pasos: 1) CUIT con solo el rubro Almacén y una cuenta QR de Mercado Pago (falso que nunca paga, vencimiento de 30 s). 2) Ticket con un producto de Fiambrería. 3) Cobrar, QR, esa cuenta: sale el aviso de rubro; «Cobrar igual»; «Cobrar». 4) Esperar que venza. 5) «Cobrar de nuevo con QR».
- Se esperaba: una orden nueva.
- Pasó: el primer pedido lleva `rubros_confirmados: [3]` y da 200. El reintento va sin ese dato y da 409 `rubro_no_habilitado`. En la misma ventana queda «Esa cuenta no puede facturar algún rubro del ticket. Elegí otra cuenta.» Un segundo clic da lo mismo.
- No probé: Point y transferencia (usan el mismo camino, `cobroCaja.svelte.ts:352-376`), ni si tocar «QR» en los medios de arriba deja confirmar otra vez. Lo del receptor que se pierde no se puede provocar: el receptor opcional ya se descarta antes (punto 1).
- Capturas: `p02-a-aviso-rubro.png`, `p02-d-reintento.png`.
- Gravedad: Medio.

### 3a. FARCA-01 — Confirmado
- Pasos: 1) Venta de $5.000 por transferencia con una cuenta de un CUIT sin punto de venta. 2) Ir a Facturas.
- Pasó: «Comprobantes sin terminar · **Todas las facturas salieron.** · Última revisión: hoy 16:23.» y, debajo, «Ventas sin factura · 1 · El negocio no tiene punto de venta cargado».
- Captura: `p03-farca01-facturas.png`.
- Gravedad: Medio.
- De paso: con esa misma cuenta el cobro decía «Se factura sola: Factura C por $5.000.», y el CUIT no tiene certificado ni punto de venta.

### 3b. FARCA-02 — Confirmado (en Modo prueba)
- Pasos: 1) Cargar certificado vigente y punto de venta en un CUIT, sin tocar «Probar la conexión» (`probado_en` es nulo en la API). 2) Configuración › Facturación y tope, elegir ese CUIT.
- Pasó: «Conectado con ARCA en Modo prueba. Las facturas no son reales.» Nunca se probó.
- No probé: el texto de Producción («Conectado con ARCA, en Producción. Todavía no se probó…»). El backend falso informa entorno `falso`; esa rama solo se ve por lectura (`CuitFicha.svelte:308-310`).
- Captura: `p03-farca02-real.png`.
- Gravedad: Medio.

### 4. FGES-01 y FGES2-05 — Confirmado
Operando el Dueño. En ningún caso salió la ventana «Tenés cambios sin guardar».

| Sección | Qué cambié | Cómo salí | Al volver |
|---|---|---|---|
| Local y equipos | Nombre del local y dirección | clic en «Caja y teclas» | «El Molino» (lo de antes) |
| Local y equipos | Nombre del local | clic en «Productos» del menú | «El Molino» |
| Caja y teclas | «Buscar por nombre» de `M` a `J` | clic en «Fiado, precios y stock» | `M` |
| Fiado, precios y stock | Plazo general de 30 a 99 | clic en «Local y equipos» | 30 |
| Usuarios | «Hacer descuentos» de Cajera Ana, prendido | clic en el otro cajero y volver | apagado |
| Usuarios | la misma llave | clic en otra sección | salió sin preguntar |

- Capturas: `p04-local-1-cambiado.png`, `p04-local-3-volvio.png`, `p04-teclas-1-cambiado.png`, `p04-usuarios-1-cambiado.png`, `p04-usuarios-2-volvio.png`.
- Gravedad: Medio para las tres secciones (el editor de teclas es el que más duele). Bajo para Usuarios.

### 5a. PIN dos veces al guardar una sección — Descartado en uso normal
- Pasos: 1) Reiniciar el backend para que el Dueño quede sin verificar (`dueno_verificado: false`). 2) En «Fiado, precios y stock» cambiar el plazo, los días de «precio sin cambiar» y el control de stock (tres paneles). 3) «Guardar».
- Se esperaba (según la sospecha): una ventana de PIN por panel.
- Pasó: **una** ventana de PIN y tres `PUT /api/configuracion/flags`. En «Caja y teclas» (una tecla y «Más usados»: `PUT atajos` y `PUT flags`) también una sola. Con el Dueño ya verificado, ninguna.
- Lo que sí existe: demorando 3 s la respuesta de `GET /api/operador`, el mismo guardado pidió el PIN **dos** veces. El segundo panel pregunta antes de que la pantalla sepa que el Dueño quedó verificado (`operador.svelte.ts:122-124` lo averigua sin esperar).
- Capturas: `p05-fiado-sin-verificar-pin1.png`, `p05-fiado-operador-lento-pin2.png`.
- Gravedad: Bajo. En la PC del local, con el backend en la misma máquina, no debería verse.

### 5b. FUX-01 — Confirmado
- Pasos: 1) Factura rechazada (venta de $10.000.000 con DNI 11111111, que el ARCA falso rechaza). 2) Pasar a operar «Cajera Ana». 3) Facturas › «Corregir y reenviar».
- Pasó: primero la ventana «PIN del Dueño · Para ver los datos del cliente». Al ponerlo se abre «Corregir y reenviar», que abajo trae otro campo de PIN vacío y «Corregir una factura rechazada pide el PIN del Dueño.»
- Capturas: `p05-fux01-1-primer-pin.png`, `p05-fux01-2-segundo-pin.png`.
- Gravedad: Medio.

### 6. PIN armados a mano y el lector — Descartado
Misma ráfaga (13 dígitos a 5 ms y Enter) con el foco en el campo de PIN.

| Campo | Quién opera | Quedó escrito | Se mandó | Sonido de error |
|---|---|---|---|---|
| `generico-pin` (`FichaGenerico.svelte:186`) | Dueño sin verificar | no | no | sí |
| `oferta-pin` (`FichaOferta.svelte:799`), oferta bajo el margen | Dueño sin verificar | no | no (la oferta no se guardó) | sí |
| `cli-pin` (`ModalCliente.svelte:237`), cliente nuevo con límite | Cajero | no | no (el cliente no se creó) | sí |
| Ventana general «PIN del Dueño» (`G` en la caja) | Dueño sin verificar | no | no | sí |
| `PinEnVentana` en Hoy › «Efectivo en el cajón» › «Ver» | Dueño sin verificar | no | **sí** | no |

- Los tres campos armados a mano se portan bien: la lectura se ignora con sonido.
- Capturas: `p06-generico.png`, `p06-oferta.png`, `p06-cliente.png`, `p06-referencia-VentanaPin.png`.
- Aclaración: `cli-pin` solo aparece de entrada con un Cajero. Con el Dueño sin verificar, el alta de un cliente con límite se guardó sin pedir PIN.

### 6 bis. Dato nuevo: Hoy › «Efectivo en el cajón» manda la lectura como PIN — Confirmado
- Salió de la comparación que pedía el punto 6. Archivos: `views/Hoy.svelte:492` (`PinEnVentana` con `onEnter={confirmarPin}`), `components/base/PinEnVentana.svelte:66-73`.
- Pasos: 1) Dueño sin verificar. 2) Hoy, tarjeta «Efectivo en el cajón», «Ver». 3) Con el foco en el PIN, leer un código con el lector.
- Se esperaba: que se ignore con sonido, como en los demás.
- Pasó: `POST /api/caja/turno/efectivo-en-cajon` con los primeros 8 dígitos del código como PIN, respuesta 403 `pin_incorrecto`, «PIN incorrecto.» en la ventana y sin sonido. Dos veces de dos. La guarda borra el campo, pero el Enter de la ráfaga igual confirma.
- Riesgo: cada lectura cuenta como un PIN malo; a las 5 el PIN queda bloqueado 5 minutos. No revisé las otras ventanas que usan `PinEnVentana` con `onEnter`.
- Captura: `p06-referencia-PinEnVentana.png`.
- Gravedad: Medio.

### 7. Nota de Crédito parcial con la respuesta perdida — Confirmado
- Pasos: 1) Venta de $5.000 por transferencia, facturada. 2) `Alt+T`, la venta, «Deshacer esta venta…», «La plata está bien, hay que corregir la factura». 3) «Una parte», $1.000, motivo, confirmar; la respuesta se corta después de que el backend la procesa. 4) La ventana dice «Sin conexión con el sistema.» 5) `Esc`, volver a abrir la misma ventana, mismos datos, confirmar.
- Se esperaba: una sola NC de $1.000.
- Pasó: **dos NC de $1.000, las dos con CAE**. La factura quedó «Con NC parcial», saldo $3.000. Cada apertura mandó una clave distinta.
- Agravante: al volver a Ventas después del corte, el detalle seguía mostrando «NC con CAE: $0 · Saldo: $5.000 · Facturada». Nada le dice al Dueño que la primera ya salió.
- Lo que anda bien: reintentar **sin cerrar** la ventana repite la clave y queda una sola NC (probado en otra venta).
- Capturas: `p07-cerrar-y-reabrir-2-sin-respuesta.png`, `p07-cerrar-y-reabrir-3-de-vuelta-en-ventas.png`, `p07-cerrar-y-reabrir-4-final.png`.
- Gravedad: Medio, casi Alto. El camino es raro en la PC (el backend está en la misma máquina), pero deja un comprobante fiscal de más que no se puede borrar.

### 8a. FGES2-01 — Confirmado
- Pasos: 1) Productos › Producto nuevo: nombre, categoría, precio $1.500, código 7791111000994. 2) «Guardar» con la respuesta del alta cortada: «Sin conexión con el sistema.» 3) «Guardar» otra vez.
- Pasó: dos `POST /api/productos` y dos productos con el mismo nombre (ids 11 y 12). El código de barras quedó solo en el segundo; el primero queda suelto, sin código.
- Capturas: `p08-prod-2-sin-respuesta.png`, `p08-prod-4-lista.png`.
- Gravedad: Bajo.

### 8b. FGES-03 — Confirmado (el stock no se pudo ver)
- Pasos: 1) Informes › Mermas, «Dar de baja mercadería»: producto, 2 unidades, «Vencido». 2) «Dar de baja» con la respuesta cortada: «No se pudo dar de baja.» 3) «Dar de baja» otra vez.
- Pasó: dos pedidos iguales, sin clave, y dos bajas de 2 unidades en el informe.
- No se pudo: ver el stock bajar dos veces. El control de stock viene apagado y el producto no lo lleva; no se registró ningún movimiento de stock. Lo que se duplica seguro es la merma y su pérdida en plata.
- Capturas: `p08-merma-1-sin-respuesta.png`, `p08-merma-2-segunda.png`.
- Gravedad: Bajo.

### 9a. FCAJA-01 — Confirmado
- Pasos: 1) Ticket, `Espacio`, `Alt+1`. 2) Mantener `Alt`: al lado de «Hacer factura por esta venta» aparece la tecla `C`. 3) Soltar y apretar `C` (y `Shift+C`).
- Pasó: la casilla sigue sin marcar, no sale ningún pedido y no suena nada. Con el mouse sí se marca (`PUT /api/caja/ticket/factura`).
- Capturas: `p09-fcaja01-1-con-alt.png`, `p09-fcaja01-2-tras-c.png`.
- Gravedad: Medio.

### 9b. FLU-01 — Confirmado
- Pasos: 1) Ticket de $5.000. 2) `W`, elegir un cliente. 3) `Espacio`, Fiado, «Cobrar».
- Pasó: «**Venta 8 cobrada** · $5.000 · Total $5.000 · 16:36». No nombra el fiado ni al cliente.
- Captura: `p09-flu01-2-aviso.png`.
- Gravedad: Medio.

### 10a. FCON-01 — Confirmado
- «Anotar un pago» (Compras › Pagos): con proveedor, concepto, importe y vencimiento cargados, Enter en cada uno de los tres campos no hace nada (ningún pedido, la ventana sigue). Con el botón «Anotar» sí (`POST /api/pagos-pendientes`).
- «Impuestos del costo» (ficha de producto): el foco arranca en el costo y el botón está habilitado; Enter no hace nada. Con «Usar este costo» sí.
- Capturas: `p10-fcon01-pago-enter.png`, `p10-fcon01-impuestos-enter.png`.
- Gravedad: Medio.

### 10b. FCON-02 — Confirmado
- Pasos: 1) Cliente con una compra fiada de $5.000. 2) Cobro de cuenta de $5.500 con «a favor». 3) Clientes › ese cliente.
- Pasó: en el renglón del pago, Importe «−$5.500» (signo menos) y Saldo «-$500» (guion). Arriba, la tarjeta dice «A favor $500».
- Captura: `p10-fcon02-cuenta.png`.
- Gravedad: Bajo.
- De paso: en esa tabla la fecha se corta («26/12 16…») a 1366 de ancho.

### 11. FSEG-001 — Confirmado por lectura
- No se puede probar sin la ventana Tauri.
- `frontend/src-tauri/src/enlaces.rs:14-21`: la lista `HOSTS` tiene `wa.me`, `web.whatsapp.com` y las cuatro bases de Open Food Facts. `permitido()` (`:44-50`) exige que el host esté ahí. `www.carrefour.com.ar` y `www.jumbo.com.ar` (`supermercados/cliente.go:41-44`) no están. `FotoProducto.svelte:286` muestra la fuente como enlace con `target="_blank"`, y `AvisoEnlace.svelte` contesta «No se pudo abrir el enlace. Fijate que la PC tenga un navegador.»
- Gravedad: Medio (camino poco usado y un mensaje que culpa a otra cosa).

### 12. Pedidos sin plazo: cobro en efectivo con la respuesta a los 60 s — Confirmado
- Pasos: 1) Ticket de $5.000, `Espacio`, `Alt+1`, `Enter`. 2) El backend cobra enseguida; la respuesta se retiene 60 s.
- Qué ve el cajero: «Registrando el cobro… Suele tardar menos de 5 segundos. No apagues la PC: la ventana se cierra sola. Lleva N segundos», con el contador subiendo. A los 45 s decía lo mismo.
- ¿Puede salir? No. `Esc` no cierra, la X está apagada, «Cobrar» no está y el menú de la izquierda no se puede tocar.
- ¿Y si reintenta? No puede: `Enter` y los clics no mandan nada. Hubo **un solo** pedido de cobro y **una sola** venta. No hay doble cobro.
- Al llegar la respuesta: la ventana se cierra y sale «Venta 9 cobrada · Vuelto $0».
- Si la respuesta no llegara nunca: la caja queda en esa ventana sin límite (`lib/api.ts:148` no pone plazo). La única salida es recargar. Lo probé: tras recargar, la venta existe, el ticket está en $0 y **no** aparece el cartel de la última venta; el cajero no sabe si cobró hasta abrir `Alt+T`.
- No probé: la variante en que el pedido no llega al backend.
- Capturas: `p12-1-a-los-2s.png`, `p12-3-a-los-30s.png`, `p12-4-final.png`, `p12-5-tras-recargar.png`.
- Gravedad: Medio. No pierde plata ni cobra dos veces, pero deja la caja trabada sin salida visible.

## Avisos sobre el entorno de prueba

- Reinicié mi backend cuatro veces para dejar al Dueño sin verificar. Después de cada reinicio el ARCA falso olvida el último número autorizado, vuelve a pedir el 1 y choca con el que ya está en la base: las facturas nuevas del CUIT 20300000011 quedaron en «serie ocupada», sin avanzar. Es del falso, no de la aplicación. Por eso los puntos 5b y 7 usan el otro CUIT con certificado (27300000024).
- Los puntos 7 y 8 cortan la respuesta con Playwright después de que el backend la procesa. En la PC del local eso es raro; en la fase Android va a ser más fácil.
- En la base temporal quedaron dos productos repetidos, dos mermas y dos NC: se borró con la carpeta.

## Para otros

- Backend/fiscal: una venta con una cuenta de un CUIT sin certificado ni punto de venta muestra «Se factura sola» en el cobro (punto 3a).
- UX: en la cuenta del cliente la columna Fecha se corta a 1366 px (punto 10b).
- Seguridad: revisar las demás ventanas con `PinEnVentana` y `onEnter` por lo del punto 6 bis.

## No revisado

- Point y transferencia en el punto 2.
- El texto de Producción del punto 3b.
- El stock con el control prendido en el punto 8b.
- La ventana Tauri (punto 11).
