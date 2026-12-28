# Funciones nuevas propuestas (marca «NUEVO» en el lienzo)

Nada de esto está programado ni entró al documento maestro. Si se aprueban, pasan a `docs/tareas/BACKEND-PENDIENTE.md`.

## Tanda 3a · Caja

## Estado contra el backend (verificado en el código el 2026-12-23)

| Función | Estado |
|---|---|
| N1 Descartar un ticket en espera | No existe. Hoy hay que retomarlo y cancelarlo. |
| N2 Buscar ventas por medio y cliente | Parcial: la lista ya trae medios y cliente; el filtro lo puede hacer la pantalla, pero solo sobre las 200 ventas que recibe. |
| N3 Nota en el ticket | No existe. |
| N4 Oferta y grupo en el consultor | **Ya existe** (`GET /api/caja/consultor/{codigo}/extra`). |
| N5 Deshacer el último renglón quitado | No existe. El renglón queda guardado en cantidad 0, pero ninguna ruta lo restaura. |
| N6 Conteo billete por billete | No existe: se guarda solo el total. |
| N7 Ventas del producto en la ficha | **Ya existe** (`GET /api/productos/{id}/resumen-ventas`: vendido en el mes y última compra). |
| N8 Importador de StarPOS por pantalla | No existe como StarPOS; sí existe subir un CSV simple (`POST /api/productos/importar`). |
| N9 Pagos que se repiten | No existe. |
| N10 Conciliación por medio de pago | No existe: los totales son por CUIT. |
| N11 Cuánto subió el costo | No existe. |
| N12 Mensaje al pie del ticket | No existe. |
| N13 Diagnóstico en pantalla | No existe el informe completo; hay piezas (impresora, copias, avisos de salud). RAM y reloj no salen por ninguna ruta. |
| N14 Uso del día de la IA | Parcial: el asistente sí; boletas y listas solo lo informan al leer; quitar fondo no lo informa. |
| N15 Primer PIN del Dueño en pantalla | **Ya existe** (`POST /api/dueno/pin`). La lámina volvió al lienzo. |
| N16 Traer desde la base de StarPOS | Descartada. |
| N17 Deshacer un pago marcado pagado | No existe, y un candado de la base lo impide: necesita migración. |

### N1 · Descartar un ticket en espera
- **Qué hace:** borra un ticket guardado en espera sin tener que retomarlo y cancelarlo.
- **Por qué:** hoy un ticket en espera que el cliente abandonó solo se saca retomándolo (lo que manda el ticket abierto a espera) y cancelándolo.
- **Endpoint:** `POST /api/ventas/{id}/descartar` · cuerpo `{"motivo": "no_lo_lleva" | "error_carga" | "otro"}` · respuesta `204`. Solo ventas en estado «en espera»; `409` si tiene un cobro abierto o un pago.
- **Toca:** RF de tickets en espera y RN-21 (queda en auditoría como una cancelación, con motivo).

### N2 · Buscar ventas por medio de pago y por cliente
- **Qué hace:** dos filtros más en «Ventas», además de número, importe y período.
- **Por qué:** «¿me cobraste la transferencia de las 10?» o «¿qué llevó Marta ayer?» hoy obligan a recorrer la lista.
- **Endpoint:** el listado actual de ventas con dos parámetros más: `?medio=efectivo|transferencia|qr|tarjeta|fiado&cliente_id=N`. Misma respuesta.
- **Toca:** RF de consulta de ventas (`Alt+T`). No cambia reglas.

### N3 · Nota en el ticket
- **Qué hace:** un texto corto en la venta («retira a las 18», «para la vecina del 3.º B») que se ve en la venta y sale impreso al pie.
- **Por qué:** hoy se anota en un papel aparte.
- **Endpoint:** `PUT /api/ventas/{id}/nota` · cuerpo `{"nota": "texto de hasta 120 letras"}` · respuesta: la venta. Solo con la venta abierta.
- **Toca:** modelo de venta (un campo), ticket impreso. No cambia reglas.

### N4 · Oferta vigente y grupo de precio en el consultor
- **Qué hace:** al consultar un precio muestra si el producto tiene una oferta y a qué grupo de precio pertenece.
- **Por qué:** es lo que pregunta el cliente («¿está en oferta?»).
- **Endpoint:** ya figura como pendiente en `BACKEND-PENDIENTE.md`; la respuesta del consultor suma `oferta: {texto} | null` y `grupo: {id, nombre} | null`.
- **Toca:** RF-84 (ofertas), RF-93 (grupos). No cambia reglas.

### N5 · Deshacer el último renglón quitado
- **Qué hace:** después de quitar un renglón del ticket, un aviso ofrece «Deshacer» hasta que se agregue el próximo producto.
- **Por qué:** quitar por error un renglón obliga a buscar y cargar de nuevo el producto (y el peso, si era pesable).
- **Endpoint:** `POST /api/ventas/{id}/items/{item_id}/restaurar` · sin cuerpo · respuesta: la venta. `409` si ya se agregó otro ítem o hay un cobro abierto. Alternativa sin backend: la pantalla vuelve a agregar el mismo producto con la misma cantidad (pierde los ajustes del renglón).
- **Toca:** RF de edición del ticket. No cambia reglas.

## Tanda 3c · Cierres y movimientos

### N6 · Guardar el conteo billete por billete
- **Qué hace:** el arqueo guarda cuántos billetes de cada valor se contaron, no solo el total.
- **Por qué:** cuando falta plata, ver el detalle del conteo ayuda a encontrar el error; hoy se pierde al cerrar la ventana.
- **Endpoint:** la declaración de caja actual suma un campo opcional `detalle: [{"valor_centavos": 2000000, "cantidad": 6}, …, {"monedas_centavos": 30000}]`; la respuesta y el cierre impreso no cambian.
- **Toca:** RF de declaración de caja (`F2`) y Cierre Z. No cambia reglas.

## Tanda 3d · Productos, ofertas, etiquetas y carteles

### N7 · Ventas del producto en la ficha
- **Qué hace:** la ficha muestra cuánto se vendió del producto en los últimos 30 días (unidades e importe) y cuándo fue la última venta.
- **Por qué:** para decidir un precio o una oferta hace falta saber si el producto se mueve, sin ir a Informes.
- **Endpoint:** `GET /api/productos/{id}/ventas?dias=30` → `{"unidades_milesimas": 142000, "importe_centavos": 56090000, "ultima_venta": "2026-12-22T14:42:00Z"}`.
- **Toca:** RF de ficha de producto e informes. Solo lectura; no cambia reglas.

### N8 · Pantalla del importador de StarPOS
- **Qué hace:** pasos Archivo → Columnas → Revisar → Importar, con vista previa, duplicados que se saltean, filas con problemas y categoría sugerida con IA.
- **Por qué:** hoy el importador (RF-49, RF-62) existe solo por API y línea de comandos; el Dueño no lo puede usar solo.
- **Endpoint:** los que ya existen del importador. Falta confirmar que la vista previa devuelva, por fila, el estado (`nuevo`, `existe`, `error` + motivo) y la categoría sugerida; si no, sumar `POST /api/importador/starpos/vista-previa` (archivo + mapeo) → `{"nuevos": 3874, "existentes": 121, "errores": 17, "filas": [...]}`.
- **Toca:** RF-49, RF-62. No cambia reglas.

## Tanda 3e · Compras

### N9 · Pagos que se repiten
- **Qué hace:** al anotar un pago en la agenda se puede elegir «Se repite: todos los meses»; al marcarlo pagado, se anota solo el del mes siguiente.
- **Por qué:** alquiler, luz, contador e internet son siempre los mismos; hoy hay que anotarlos a mano cada mes.
- **Endpoint:** el alta de pago pendiente suma el campo opcional `repite: "mensual" | null`; marcar pagado devuelve además `siguiente: {id, vence}` cuando lo crea.
- **Toca:** RF-43. No cambia reglas (el pago sigue sin mover la caja).

## Tanda 3g · Cobros, conciliación e informes

### N10 · Conciliación por medio de pago
- **Qué hace:** en la conciliación del mes, una tabla con cobrado, facturado y sin facturar separados por Transferencia, QR, Tarjeta con Point y Tarjeta a mano.
- **Por qué:** hoy los totales vienen juntos por CUIT (`cobrado_digital`); cuando no cierra, no se ve en qué medio está la diferencia.
- **Endpoint:** `GET /api/fiscal/conciliacion` suma `medios: [{"medio": "TRANSFERENCIA", "cobros": 412, "cobrado_centavos": 289015000, "facturado_centavos": 287765000}]`.
- **Toca:** RF-89. Solo lectura.

### N11 · Cuánto subió el costo en «Precios sin cambiar»
- **Qué hace:** cada producto con precio viejo muestra si el costo subió desde el último cambio de precio y cuánto («Subió 12 %», «Igual», «Sin compras»).
- **Por qué:** ordena qué precio conviene actualizar primero.
- **Endpoint:** `GET /api/productos/desactualizados` suma `costo_variacion_pb` (o `null` sin compras) por producto. Solo para el Dueño (RN-24).
- **Toca:** RF-45. Solo lectura.

## Tanda 3h · Configuración y primer arranque

### N12 · Mensaje al pie del ticket
- **Qué hace:** un renglón libre al final del ticket («¡Gracias por su compra!»).
- **Por qué:** hoy el pie es fijo.
- **Endpoint:** `comercio.json` acepta `mensaje_pie` (hasta 42 letras); `PUT /api/configuracion/comercio` lo guarda. La leyenda «Documento no válido como factura» se mantiene.
- **Toca:** RF del ticket impreso. No cambia reglas.

### N13 · Diagnóstico en pantalla
- **Qué hace:** la tabla «Cómo está todo»: impresora, cajón, internet, Mercado Pago, ARCA, Google Drive, reloj, última copia, batería y versión, con «Revisar todo de nuevo» e «Imprimir».
- **Por qué:** hoy el diagnóstico completo solo sale por terminal (`pos-server diagnostico`), que el Dueño no usa.
- **Endpoint:** `GET /api/diagnostico` → `{"renglones": [{"que": "impresora", "estado": "OK|FALLA|AVISO", "detalle": "Conectada"}]}`; `POST /api/diagnostico/imprimir`. Solo Dueño. Sin carga sintética sobre la base del local.
- **Toca:** ADR 0070. No cambia reglas.

### N14 · Uso del día de las funciones con IA
- **Qué hace:** una tabla con lo usado y el tope de hoy: consultas al asistente, boletas, listas y fotos sin fondo.
- **Por qué:** hoy solo se ve el cupo del asistente; los otros topes aparecen recién como error al llegar.
- **Endpoint:** `GET /api/ia/estado` suma `uso: {"boletas": {"usadas": 1, "tope": 30}, "listas": {...}, "fondos": {...}}`.
- **Toca:** RF-41, RF-17, RF-56, RF-82. Solo lectura.

### N15 · Primer PIN del Dueño en pantalla — YA EXISTE (2026-12-23)
- **Decisión:** el primer PIN sigue cargándose por terminal al instalar (ADR 0006). Se quitó la lámina.
- **Qué hace:** en el primer arranque, si no hay Dueño, la pantalla pide el nombre y el PIN (dos veces) antes de «Primeros pasos».
- **Por qué:** hoy el primer PIN se carga solo por terminal (`pos-server dueno-pin`).
- **Endpoint:** `POST /api/configuracion/primer-dueno` `{"nombre": "Carlos", "pin": "…"}`; solo responde si no existe ningún Dueño y solo desde `127.0.0.1`; después devuelve 409.
- **Toca:** ADR 0006 (secretos y primer arranque): **cambia una decisión, necesita propuesta** antes de programarse.

## Tanda 4 · Faltantes

### N16 · Traer todo desde la base de StarPOS, por pantalla — DESCARTADA (2026-12-22)
- **Decisión:** RF-61 queda como paso de instalación por terminal; no se abre una salida de red nueva. Se quitó la lámina.
- **Qué hace:** una pantalla para quien instala: conexión a la base de StarPOS (solo lectura), qué traer (productos, clientes con saldo como «Saldo inicial», ventas de 90 días) y el resultado.
- **Por qué:** RF-61 es «Could» y no encontré pantalla ni endpoint; hoy sería por terminal.
- **Endpoint:** `POST /api/importador/starpos-db/probar` `{host, puerto, base, usuario, clave}` → `{ok, version}`; `POST /api/importador/starpos-db` `{…, traer: ["productos","clientes","ventas"]}` → `{productos, clientes, saldo_inicial_centavos, ventas, errores: [...]}`. La clave no se guarda. Solo Dueño, solo `127.0.0.1`.
- **Toca:** RF-61. **A confirmar:** si conviene pantalla o queda como comando de instalación; suma una salida de red a la PC de StarPOS que hoy no está en la lista de CLAUDE.md.

### N17 · Deshacer un pago marcado como pagado
- **Qué hace:** en Compras › Pagos, vuelve a «pendiente» un pago que se marcó pagado por error.
- **Por qué:** hoy un clic equivocado en «Marcar pagado» no tiene vuelta (hallazgo F75 de la crítica).
- **Endpoint:** `POST /api/compras/pagos/{id}/reabrir` → el pago en estado pendiente. Queda en auditoría.
- **Toca:** RF-43.
