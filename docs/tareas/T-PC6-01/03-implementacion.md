# Implementación — T-PC6-01 (tanda 2)

Tanda 1: commit b8045ce (migración 0049, dominio, repositorio y servicio de listas en `catalogo`).

## Tanda 2 — lectura con IA, confirmación, comparación y API
- Puerto `LLM.LeerLista` + `gemini/lista.go` (PDF como `document`, JPG/PNG como `image`, sin reintento) + `falso/lista.go` (`ResponderLista`; lectura fija: variante A si el último byte del archivo es par, B si es impar).
- `boletas.NuevoListas` generaliza `Disco` (carpeta `listas/`, jpg/png/pdf). `listas/` no entra al backup: el paquete copia solo un `VACUUM INTO` de `pos.db`, `config/` y secretos, nunca `POS_DIR_DATOS`.
- `compras_ia/servicio/lista.go`: `LeerLista`, `ConfirmarLista`, `PurgarListas`; `adaptadores/catalogo/lista.go`, `adaptadores/sqlite` (`LecturasLista`), `adaptadores/http/lista.go`; `GET /api/compras/listas/comparar` en `catalogo/adaptadores/http/listas.go`. Las 3 rutas en `permisos.Vedadas`.
- Config `lista_confianza_minima` y `lista_lecturas_por_dia` (`config/ia.json`).

## Desvíos del plan
- `catalogo`: se agregó `Servicio.CargaListaPorToken` y `LeerCargaListaPorToken` en el repositorio (el plan no lo listaba; hace falta para `ya_cargada`, `lista_repetida` y la purga).
- `ia_clave_danada` (409) se devuelve con ese código para las listas, como pide el contrato; las boletas siguen con `ia_sin_clave`.
- `ConfirmarLista` también marca `lista_vencida` si el pendiente tiene más de 24 h aunque la purga todavía no lo haya borrado.
- Un costo por unidad menor a un centavo en la lectura marca la línea `pack_invalido` (no tildable); el rechazo duro `400` queda en la confirmación (catálogo).
- `gemini/boleta.go`: se extrajo `postearInteraction` y `filasModelo` (compartidos con listas); sin cambio de comportamiento.
- `RevisarCostos` se llama en tandas de 200 (tope del catálogo) y la mejor otra cotización se busca por producto.
- `config_test.go` (existente): se agregaron los dos campos nuevos a los valores esperados por defecto.

## Correcciones de la revisión (ronda 1)
- Hash de la solicitud: ya incluía todos los campos; se agregó `TestCatalogoListas_HashCubreCadaCampo` (un campo por vez = `ErrClaveRepetida`; otro orden de ítems = carga original).
- `ListarUltimasCotizaciones`: reescrita (productos elegidos con `LIMIT` en SQL + una fila por (producto, proveedor) por el índice `lista_proveedor_item_ultima`); acepta lote de ids; `CompararListasPagina` devuelve `hayMas` y la API `hay_mas` (plan, punto 11). Pruebas: `EXPLAIN QUERY PLAN` sin `SCAN` de cotizaciones, y tope 500/501.
- `mejorOtra` pasó a `mejoresOtras`: una consulta por tanda de 400 productos en vez de una por producto.
- `ConfirmarLista`: si la lectura ya tiene carga guardada, no corre el chequeo de vencida ni de archivo repetido; el reintento con la misma clave devuelve la original (otros datos: `clave_repetida`).
- `responderErrorLista` ya caía en un 500 genérico sin texto; se agregó la prueba (el detalle va al log) y la de `ErrTopeLecturasLista` a `429 tope_lecturas`.

## Pantalla (tanda 5: e2e y comparación visual)
- `frontend/e2e/compras-listas.spec.ts`: 25 pruebas + 1 de capturas (`POS_CAPTURAS_LISTAS=<carpeta>`). Cubre CP-17 con backend real (`POS_LLM=falso`, dos proveedores, packs x12 y x10, dudosa sin tildar, vigencia, costos sin cambios), CP-54 (lista hostil y comparación hostil como texto, `descartadas`), comparación sin clave de IA, errores de leer/guardar con `page.route`, doble clic en guardar (un pedido) y reintento con la misma `clave_solicitud`, `lista_repetida` con «Guardar igual», RN-15 (lector ignorado con sonido de error) y Cajero (sin entrada, ruta vedada y 403).
- Se corrieron `compras-listas.spec.ts` y `compras-boleta.spec.ts` (ModalElegirProducto generalizado): verdes.
- Comparación contra los dibujos Almacén (Listas, ListaSubir, ListaRevision, ListaGuardar, ListaRepetida). Corregido: columnas y texto leído sin cortar en la revisión, «Elegir producto» con su motivo al lado, pie de la revisión como texto suelto, modal Guardar (proveedor en pastilla, fecha angosta, frase en recuadro).
- Diferencias abiertas: (1) el título de la revisión es «Revisar lista» y el dibujo dice «Lista de <proveedor>»; (2) «Lista repetida» muestra el texto de la API y no el fijo del dibujo (decisión del plan: texto de la API); (3) el modal Guardar tiene «Volver» además de «×» (el dibujo solo tiene «×»); (4) las fechas de la comparación salen 18/12/2026 y la diferencia con coma decimal (datos de la prueba, no del dibujo).
