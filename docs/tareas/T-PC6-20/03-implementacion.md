# Implementación — T-PC6-20 (tandas 1 a 3, backend)

## Tanda 1 — dominio
- `shared/dinero/impuestos.go`: `CostoConImpuestos` / `DesgloseCosto`. Un solo redondeo (final = neto × (10000+iva+otros) / 10000, mitad lejos de cero); IVA redondeado aparte; otros = final − neto − IVA.
- `catalogo/dominio/impuestos_costo.go`: `PreferenciaImpuestos`, `PreferenciaPorDefecto`, `ValidarIVA`, `ValidarOtrosImpuestos`, `ValidarPreferenciaImpuestos`, `CalcularCostoConImpuestos` (tope `MaxImporteCentavos`).
- `proveedor.go`: `DatosProveedor.Impuestos *PreferenciaImpuestos`, validado si viene.

## Tanda 2 — migración y repositorio
- `migrations/0057_proveedor_impuestos.sql` (número reservado): tres `ALTER TABLE ADD COLUMN` con CHECK.
- `sqlite/proveedores.go`: lee siempre la preferencia; el alta escribe la que viene o la de por defecto; `ActualizarProveedor` la escribe solo si viene; `ActualizarImpuestosProveedor`.
- Servicio: `GuardarImpuestosProveedor` (una transacción, 404 si no existe, sin auditoría), `CostosConImpuestos` (1 a 200, «Línea N: …», sin tocar la base).
- Revisión de `INSERT`/`SELECT *` sobre `proveedor`: solo escribe el repositorio de catálogo; contabilidad lee solo `nombre`; no hay semillas, importador ni restauración que inserten proveedores.

## Tanda 3 — API
- `http/impuestos.go`: `POST /api/catalogo/costo-con-impuestos` y `PUT /api/proveedores/{id}/impuestos` (los tres campos obligatorios, sin extras ni nulos).
- `http/proveedores.go`: tres campos en la salida siempre; opcionales en POST/PUT (los tres juntos o 400 «Mandá los tres datos de impuestos juntos.»).
- `shared/permisos/rutas.go`: las dos rutas nuevas quedan vedadas al Cajero, igual que `precio-sugerido` y `PUT /api/proveedores/{id}` (cambio 6 de la Parada 1; sin auditoría, como el PUT).

## Desvíos
- `migrations/catalogo_test.go` (`TestCatalogo_Columnas`): sumé las tres columnas al esquema esperado de `proveedor` (consecuencia directa de la migración; no es un aserto de qa).
- `permisos/rutas.go` no figuraba en el plan; es necesario para que las rutas nuevas queden vedadas al Cajero.
- Mensajes de línea: el servicio pasa a minúscula la primera letra del mensaje del dominio («Línea 2: el costo…»).

## Verificación
- `go test ./internal/shared/... ./internal/catalogo/... ./internal/compras_ia/... ./migrations/...` en verde (único rojo inicial: el esquema esperado, ya corregido).
- `make lint`: Go (vet, staticcheck, build) en verde; `svelte-check` falla por archivos de frontend que no son de esta tanda (`ModalCostoImpuestos.svelte`, `ModalProveedor.svelte`), trabajo de la tanda 4 en curso.

## Tanda 4a (frontend: ficha y alta de producto) — dev-frontend

Sin commit. `make test-frontend` en verde (238 archivos, 5509 pruebas; eslint y svelte-check sin avisos). Playwright no corrido (la API del backend la hace otro agente).

### Archivos
- `frontend/src/lib/costoImpuestos.ts` (nuevo): tipos, `OPCIONES_IVA`, `estadoInicial`, `cambiarModo`, `lineaDesdeEstado`, cliente de `POST /api/catalogo/costo-con-impuestos`, `crearCalculo` (número de pedido: una respuesta vieja se descarta; opcional `alCambiar` para el estado reactivo), `puedeConfirmar`/`costoFinalCentavos` (en «Falta sumar» nunca se cae al campo), y textos (`mensajeSinLinea`, `etiquetaIva`, `textoDesglose`). Sin aritmética de impuestos.
- `frontend/src/lib/proveedores.ts`: `costoSinImpuestos`, `ivaPb`, `otrosImpuestosPb` en `FichaProveedor` (ausentes → valores por defecto; tipo inválido → error), `DatosProveedor.impuestos?` (los tres juntos en POST/PUT; sin él, el cuerpo de hoy), `guardarImpuestos(id, pref)`. `listarActivos` y `crear` siguen devolviendo `{id, nombre, activo}` (pago `Y`).
- `frontend/src/lib/formProducto.ts`: `puedeSumarImpuestos(rol)` (solo `DUENO`) y `costoCampoDesdeFinal`.
- `frontend/src/components/costo/SelectorImpuestos.svelte` (nuevo): una sola pieza con las medidas del canon (dos tarjetas, píldoras de IVA, «Otros impuestos»); la reusa el modal de la boleta en la tanda 4b.
- `frontend/src/components/costo/ModalCostoImpuestos.svelte` (nuevo): modal «Costo de …» 960×540 (canon CostoConImpuestos / CostoYaFinal; CostoVacio, CostoPrecargadoProveedor, CostoErrorPorcentaje de Almacén). Cálculo con espera de 250 ms y `limpiar()` inmediato al tipear; «Usar $…» apagado mientras calcula, sin cálculo o con error. Enter confirma; Esc (en captura) y ✕ cierran solo este modal.
- `frontend/src/components/productos/FormProducto.svelte`: botón «Sumar impuestos» (`data-testid="sumar-impuestos"`) primero en la fila de «Calcular con el margen», solo Dueño; renglón «Costo final: $1.200 + IVA 21 % ($252) + …» hasta guardar o hasta que se toque el campo Costo; preferencia del proveedor (una lectura de `GET /api/proveedores` por formulario); reabrir sin tocar el Costo conserva lo tipeado.
- `frontend/src/app.css`: `.boton-modal-52` / `-primario` (pie de 52 de alto, 16/700, radio 12; apagado crema) por falta de un botón con esa medida.
- `frontend/src/components/compras/ModalProveedor.svelte`: solo el tipo de `CAMPOS` (`Exclude<keyof DatosProveedor, 'impuestos'>`); sin cambio visible.
- `frontend/src/lib/costoImpuestosVista.test.ts` (nuevo, 4 pruebas de los textos) y `frontend/e2e/costo-impuestos.spec.ts` (nueva; ficha: CP-75 $1.488, «Ya es el precio final» $1.200, error de 120 %, Cajero). **Falta correrla**: specs a correr, `e2e/costo-impuestos.spec.ts` (cuando esté el backend).

### Condiciones del delegado
- Mensaje «Los otros impuestos van de 0 a 100 %.» (se muestra el de la API sin «Línea N:», o ese mismo si lo tipeado no se entiende).
- «Precio de venta con N % de margen» solo con categoría de margen > 0 y tipo distinto de precio libre; el precio lo da `precio-sugerido` del backend.
- Alta rápida (`ModalProductoRapido`, `CajaPC`) sin tocar.

### Desvíos y supuestos
- Las pruebas escritas no se tocaron (ni una aserción).
- Alta desde la compra (`FormProducto` variante modal; sin artboard): «Sumar impuestos» va en su propio renglón bajo la fila de costo/precio (en pesables, primero en la fila de «Calcular»), y el desglose debajo. A revisar por el diseñador.
- Pie del modal: usa el `MarcoModal` común (pie de 89 px) en vez de los 81 px del dibujo; botones de 52 como el canon. Cuerpo 378 px contra 386 del dibujo; el panel derecho entra justo.
- El modal abre con «Ya es el precio final» para un producto existente (hueco 11) y, en el alta, con la preferencia del proveedor; el campo del precio del proveedor siempre arranca vacío en «Falta sumar». La nota «Así pasa los precios <proveedor>…» sale solo si la preferencia suma impuestos.
- `FormProducto` crea sus propios clientes (`crearClienteCostoImpuestos(api)`, `crearClienteProveedores(api)`) desde `stores/sesion`; no cambian las props.
- Falta (tanda 4b): compra, boleta, `ModalProveedor` con «Cómo pasa los precios», casilla «Recordar».
