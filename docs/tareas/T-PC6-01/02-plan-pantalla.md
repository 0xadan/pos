# Plan de pantalla — T-PC6-01 «Listas de corredores» (modo frontend)

Rama `tarea/T-PC6-01-pantalla`. Zona `pantalla-listas`. Contrato de la API: `02-plan.md` («Contrato de la API» y «Cambios de la Parada 1»); no cambia. Diseño aprobado (Dueño, 2026-12-16): 29 artboards en `../pos-rediseno/bocetos/T-PC6-01/` y, donde existan, su versión Almacén en `../pos-rediseno/almacen/project/` (mismo nombre; manda Almacén, ADR 0076). Tabla de estados: `diseno.md`. Textos y avisos: `FRONTEND-PENDIENTE.md` → T-PC6-01.

## Alcance
Ruta `#/compras/listas` (pestaña `listas` en `views/Compras.svelte`), solo Dueño, con tres vistas y sin historial de cargas:
1. **Comparación** (abre ahí; funciona sin internet y sin IA): `GET /api/compras/listas/comparar?q=` con búsqueda por nombre; una fila por producto con una línea por cotización (mejor primero, «✓ Mejor», «Desde» = `vigencia_desde`), diferencia máxima en % (`—` si `diferencia_max_pb` es nulo o hay un solo proveedor), «≈» si `costo_actual_real` es falso; aviso azul si `hay_mas`; estados vacío, sin resultados y error al cargar con reintento.
2. **Subir** (subpágina, miga «Compras › Listas de corredores › Subir lista»): proveedor + «Elegir archivo» (PDF, JPG o PNG ≤ 10 MB, validado en el cliente), nombre y peso; «Leer lista» (un solo pedido, sin reintento automático: cuenta para el tope), «Leyendo…»; avisos por código (400, 413, 429, 409 de IA, 502, 503) con el texto de la API; tope, IA desactivada y sin clave bloquean «Leer lista».
3. **Revisión y guardar**: tabla como `RevisionBoleta` sin cantidad ni total; dudosas en amarillo sin tildar; `tildable:false` bloqueadas; texto leído literal junto al número convertido; «Actual $…» y «Otro proveedor» (`mejor_otra_cotizacion`); los nueve motivos (`pack_invalido` fuera de 1–9999 dice «El pack no es válido.»); descartadas; `ya_cargada` («Esta lista ya se guardó.», sin botón); «Editar línea» (producto, pack, costo) y «Elegir producto» reutilizan los modales de boleta; «Guardar lista» abre el modal con «Vigente desde» (hoy por defecto, no futura) y la frase «es una cotización: no cambia costos ni precios»; botón «Guardar N cotizaciones»; `clave_solicitud` fija por lectura; `lista_repetida` con «Guardar igual» (`aceptar_lista_repetida`); 410, 409 `lista_ya_cargada`, 400 fecha y 400 costo menor a un centavo con su texto; al guardar vuelve a la comparación con aviso (y `aviso_archivo` si viene).
4. Entrada: botón secundario «Listas de corredores» en Compras › Proveedores.

Sin teclas nuevas (`config/atajos.json` y ayuda `H` no cambian). El lector de códigos se ignora con sonido de error salvo en «Elegir producto» (RN-15), como en boletas.

## Archivos (nuevos salvo indicación)
- `frontend/src/lib/listasApi.ts` (+ test): cliente estricto (`leer`, `confirmar`, `comparar`) mapeado a camelCase; dato hostil (RN-24); importes enteros.
- `frontend/src/lib/lista.ts` (+ test): estado de la revisión (tildado, edición, armado del pedido de confirmar), reutilizando lo posible de `lib/boleta.ts`.
- `frontend/src/lib/listaVista.ts` (+ test): textos de motivos, clases de error, validación de archivo, porcentaje de diferencia.
- `frontend/src/stores/lista.svelte.ts` (+ test): un solo pedido en vuelo, clave por lectura, como `stores/boleta.svelte.ts`.
- `frontend/src/components/compras/`: `ListasCorredores.svelte` (comparación), `SubirLista.svelte`, `RevisionLista.svelte`, `ModalGuardarLista.svelte`, `ModalListaRepetida.svelte`; `ModalEditarLineaBoleta`/`ModalElegirProducto` se reutilizan o se generalizan sin romper boletas.
- Modifica `views/Compras.svelte`, `lib/comprasVista.ts` y `Proveedores.svelte` (ruta y entrada).
- `frontend/e2e/compras-listas.spec.ts` (Playwright, `POS_LLM=falso`; clave de IA falsa cargada y borrada como en `compras-boleta.spec.ts`; nunca Gemini real).
- `CHANGELOG.md`; tilde de la tarea en el plan y salida de la entrada de `FRONTEND-PENDIENTE.md` al cerrar.

## Pruebas
Vitest por cada módulo de `lib` y store. Playwright: leer dos listas de dos proveedores con packs distintos, ver la grilla con la dudosa sin tildar, confirmar, comparar (CP-17) y comprobar que el costo del producto no cambió; lista hostil (CP-54: lo del archivo no cambia nada); estados de error con `page.route`; Cajero no ve la entrada. Comparación lado a lado contra los dibujos Almacén (skill `diseno-mostrador`), diferencias corregidas o listadas.

## Tandas y cierre
T1 lib + store + cliente (Vitest); T2 comparación y entrada; T3 subir y leer; T4 revisión, modales y guardar; T5 e2e y comparación visual. Entre tandas `make test-frontend`; al cierre `make test`, `make lint` y las specs de `specs_afectadas.py`. Revisores F4: alcance, caja, rendimiento, pruebas, seguridad (archivo del Dueño al exterior y texto hostil). Sin migraciones ni ADR nuevo.

## Fuera de alcance
Historial de cargas, webcam, cambios al backend, teclas, otros bocetos.

## Parada 1 — Dueño delegado: APROBADO (2026-12-18)
Precisiones obligatorias: (1) errores sin artboard (404 `lista_no_existe`, 409 `clave_repetida`, `padre_inactivo`, `leyendo_lista`, `ia_desactivada` al confirmar, 400 «Esa lista se leyó para otro proveedor.») con el texto de la API en el aviso rojo existente y un caso de Vitest por código; (2) el reintento manual reusa la misma `clave_solicitud` y un doble clic manda un solo pedido (e2e); (3) caso e2e de comparación con IA desactivada o sin clave; (4) CP-54 cubre también la comparación (`descripcion`, `proveedor_nombre`, `codigo_proveedor` como texto), muestra `descartadas`, y los componentes nuevos entran en `sinHtml.test.ts`; (5) el % sale de `diferencia_max_pb` entero, sin float; (6) las pruebas citan RF-17, CP-17, CP-54, RN-15, RN-24; (7) si se generaliza un modal de boleta, `compras-boleta.spec.ts` entra en las specs del cierre.
