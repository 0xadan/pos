# Plan — T-DIS-23 Ficha de producto a la vista y grupos de precio

Estado: **aprobado** (Dueño, 2026-12-19)

## Resumen (lo que ve el Dueño)
- Ficha y alta de producto como los bocetos v2 (01, 02, 05, 06, 13): todo a la vista en 1366×768, precio grande con el grupo al lado y el cálculo costo → impuestos → otros → margen siempre abierto; stock en tarjeta a la derecha.
- Productos tiene las pestañas «Productos | Grupos de precio» (10, 10b), la ficha del grupo (11, 12) y los modales para elegir o crear un grupo (07, 07b), el aviso de precio distinto (08) y la confirmación del cambio de precio (09).
- Cambiar el precio o el costo de un producto agrupado (en la ficha, una compra, una boleta IA, el aumento masivo o el importador) cambia todo el grupo en la misma transacción, con historial y etiqueta por producto.
- Se prueba con CP-77, CP-78, CP-79 y CP-32 (backend y e2e) y comparando lado a lado con los bocetos.

## Defaults del análisis
Se toman los de los huecos 1–9 y 11–13. **Cambio en el 10:** dar de baja un producto lo **saca del grupo** (opción a) y queda auditado. Con la opción b quedaban miembros inactivos con precio viejo, que además no dejarían borrar el grupo «vacío», y al reactivarlos habría que resincronizar el precio con un aviso que ningún boceto dibuja. Hueco 6: auditoría sin PIN. Hueco 7: nombre de 1 a 60 caracteres, único sin distinguir mayúsculas ni tildes.

## Diseño
- **Módulos:** `catalogo` (dominio, servicio, sqlite, http), `shared/dinero` (margen implícito), `shared/permisos` (rutas vedadas). Sin puertos ni adaptadores nuevos: no hay sistema externo.
- **Datos:** migración `0061_grupo_precio.sql` (número provisorio; el definitivo lo pone `carril.sh integrar`). Tabla `grupo_precio` STRICT con los nombres de 7.2: `id`; `nombre` (1–60, sin espacios a los costados); `costo_centavos` y `precio_venta_centavos` NULL (nulos con el grupo vacío; ≥ 0); `costo_real` 0/1; `margen_pb` NULL (margen implícito sobre el costo, ≥ −10000; nulo sin costo); `created_at` y `updated_at` (GLOB UTC como 0060). Índice único `grupo_precio_nombre` con `lower(replace(…tildes…))`, igual que `modelo_cartel_nombre_activo`. `ALTER TABLE producto ADD COLUMN grupo_precio_id INTEGER REFERENCES grupo_precio(id)`, índice parcial `producto_grupo_precio` y triggers `producto_grupo_solo_normal_ins` y `_upd` (ABORT si `grupo_precio_id` no es nulo y `tipo <> 'NORMAL'`): son el respaldo de la regla. `grupo_precio` no es tabla de registro: se renombra y se borra vacía.
- **Invariante (ADR 0081):** con grupo, el precio, el costo y `costo_real` del producto son una **copia** de los del grupo. Caja, búsqueda, ofertas, etiquetas e informes siguen leyendo el producto, sin cambios.
- **Único camino:** `cambiarPreciosTx` lee el producto. Sin grupo, sigue como hoy. Con grupo llama a `cambiarPreciosGrupoTx(ctx, tx, grupoID, pedido, origen, lote)`, que:
  1. rechaza `PrecioKgCentavos`;
  2. aplica `grupo.Precios().Con(pedido)`;
  3. por cada producto **activo** del grupo (`ORDER BY id`) hace `ValidarProducto` y `guardar` (historial, `PRECIO_CAMBIADO` y `COSTO_CAMBIADO` con `grupo_precio_id` en `detalleCambio`, y la etiqueta según `motivoPorOrigen`: MANUAL y AUMENTO_MASIVO encolan; COMPRA, BOLETA_IA e IMPORTACION no, hueco 3a);
  4. escribe el grupo con `margen_pb = dinero.MargenSobreCosto(costo, precio)` (nulo si el costo es 0 o hay desborde) y `costo_real = costo > 0` (como `guardar`).

  Cualquier error deshace todo. La balanza no cambia: solo se agrupan productos NORMAL, así que no hay PLU.
- **Llamadores:** compras y boletas IA (`compras.go`) y el importador pasan solos por `cambiarPreciosTx`. Con dos hermanos en la misma compra gana el último ítem, cada uno con su historial (hueco 11). Aumento: en `calcularLote`, después del filtro y la marca, se suman los hermanos activos de cada grupo alcanzado (repo `ListarActivosDeGrupos`); `FilaAumento` lleva `GrupoPrecioID` y `GrupoNombre`, y la huella los incluye. `AplicarAumento` llama una sola vez por grupo (a la primera fila) y saltea a los hermanos.
- **`ModificarProducto` (PUT)** de un producto agrupado:
  - si cambia el tipo, `ErrProductoEnGrupo` (409);
  - si es el Cajero y cambian el precio o el costo, `ErrGrupoSoloDueno` (`sin_permiso`, 403; operador desde `operador.De`);
  - si cambian y no viene `confirmar_grupo`, `ErrConfirmarGrupo` (409, con la cantidad en el mensaje).

  Si pasa todo eso, primero llama a `guardar` con los precios actuales (resto de los datos, sin historial) y después a `cambiarPreciosGrupoTx(…, OrigenManual, "")`.
- **Pertenencia** (servicio `grupos_precio.go`; nunca por `ActualizarProducto`, que no escribe la columna): `SumarAGrupo(ctx, grupoID, productoID, confirmarDiferencia)`. Rechaza un producto que no sea NORMAL o que ya esté en otro grupo. Con el grupo vacío, el grupo toma precio, costo y `costo_real` del producto, sin historial (hueco 5). Si el precio o el costo son distintos y no se confirmó, `ErrPrecioDistinto`. Confirmado, `guardar(…, OrigenManual)` con los valores del grupo (historial, más etiqueta si cambió el precio; hueco 4a), `FijarGrupoProducto` y `costo_real` del grupo. `SacarDeGrupo` deja el precio; si el grupo queda vacío, precio, costo y margen pasan a NULL. `BajaProducto` saca del grupo. `CrearGrupo(nombre, productoID opcional)` hace el 07b en una transacción. `ModificarGrupo(nombre, precio y costo opcionales, confirmar)`: con el grupo vacío no acepta precio. `BorrarGrupo` solo si está vacío. `CrearProductoConGrupo(d, grupoID)`: el alta toma los valores del grupo (o el grupo toma los del alta si está vacío) y encola `PRODUCTO_NUEVO` como hoy.
- **Auditoría** (sin PIN, entidad `grupo_precio`, en `Acciones()`): `GRUPO_PRECIO_CREADO`, `_RENOMBRADO`, `_BORRADO`, `_PRODUCTO_SUMADO` y `_PRODUCTO_SACADO` (detalle `{nombre, producto_id, motivo}`; el motivo es `baja` cuando sale por `BajaProducto`).
- **Estados (7.4) y outbox:** no aplican.
- **Frontend** (estilo Almacén; capa visual separada de la lógica, que va en `lib/` sin DOM). `FormProducto` se parte: queda como orquestador (estado, carga y guardado, ≤ 350 líneas) y se suman `CamposFichaProducto` y `ColumnaFichaProducto`. La variante `modal` (alta desde Compras) sigue igual y sin grupo. Pesable y precio libre: sin fila de grupo. PLU en el lugar de «Contenido neto». Precio libre: genérico y margen estimado en el bloque de precio (sin lienzo: imita el bloque de 01). Sin teclas nuevas ni cambios en la ayuda `H`. Todo con botones visibles (ADR 0028).
- **Lienzo:** `../pos-rediseno/bocetos/T-DIS-23` (01, 02, 05, 06, 07, 07b, 08, 09, 10, 10b, 11, 12, 13). Lo que no tiene lienzo:
  - «Sumar producto» desde la ficha del grupo: imita 07;
  - alta con grupo elegido: fila de grupo de 02, con precio y costo de solo lectura;
  - insignia en el aumento masivo: la de 10b.

  **En 11** el cálculo desde el costo va siempre abierto, no detrás de «Cambiar costo» (regla «sin plegables» del 2026-12-19). Se avisa en la Parada 1.

## Contrato de la API
Errores `{"error":{"codigo","mensaje"}}`. Todas las rutas `/api/grupos-precio*` van en `permisos.Vedadas` (403 para el Cajero). `G` es el grupo: `{id, nombre, costo_centavos|null, costo_real, margen_pb|null, precio_venta_centavos|null, cantidad_productos, created_at, updated_at}`.
| Ruta | Pide | Devuelve | Errores |
| :--- | :--- | :--- | :--- |
| `GET /api/grupos-precio?buscar=` | — | `{grupos:[G + productos_muestra:[nombre…] (4)]}` por nombre | 400 «El texto a buscar es muy largo (hasta 100 letras).» |
| `POST /api/grupos-precio` | `{nombre, producto_id?}` | 201 `G` | 400 «Escribí el nombre del grupo (hasta 60 letras).»; 409 `grupo_repetido` «Ya hay un grupo con ese nombre.»; los de «sumar» |
| `GET /api/grupos-precio/{id}` | — | `G + productos:[{id,nombre,codigo_principal,precio_venta_centavos,costo_centavos,stock_milesimas|null}]` | 404 «Ese grupo no existe.» |
| `PUT /api/grupos-precio/{id}` | `{nombre, precio_venta_centavos?, costo_centavos?, confirmar_grupo}` | `G` | 409 `grupo_vacio` «El grupo no tiene productos: toma el precio del primero que sumes.»; 409 `confirmar_grupo`; 400, 404 y 409 de nombre |
| `DELETE /api/grupos-precio/{id}` | — | 204 | 409 `grupo_con_productos` «Sacá los productos antes de borrar el grupo.» |
| `POST /api/grupos-precio/{id}/productos` | `{producto_id, confirmar_diferencia}` | `G` y el producto | 409 `precio_distinto` «Este producto tiene otro precio o costo que el grupo: confirmá para que tome el del grupo.»; 409 `solo_normales` «Los pesables y los de precio libre no van en grupos.»; 409 `ya_en_grupo` «Este producto ya está en el grupo «X». Sacalo primero.»; 409 `padre_inactivo` (producto de baja) |
| `DELETE /api/grupos-precio/{id}/productos/{producto_id}` | — | `G` | 409 `no_esta_en_grupo` «Ese producto no está en este grupo.» |

Cambios en rutas que ya existen:
- `GET /api/productos` y `GET /api/productos/{id}` suman `grupo_precio: {id, nombre, cantidad_productos} | null`. El Cajero también lo recibe: no lleva claves de costo.
- `POST /api/productos` acepta `grupo_precio_id?`.
- `PUT /api/productos/{id}` acepta `confirmar_grupo` (bool), `409 confirmar_grupo` «Este precio es del grupo «X»: confirmá el cambio de los N productos.», `409 producto_en_grupo` «Sacalo del grupo de precio antes de cambiarle el tipo.» y `403 sin_permiso` «El precio del grupo lo cambia solo el Dueño.»; `grupo_precio_id` en el PUT da 400.
- Las filas de `POST /api/catalogo/aumento/previsualizar` suman `grupo_precio_nombre|null`.
- Sin eventos de WebSocket nuevos.

## Archivos (por tanda)
| Tanda | Archivo | N/M | Para qué |
| :--- | :--- | :--- | :--- |
| 1 | `backend/internal/catalogo/dominio/grupo_precio.go` (+`_test`) | N | `GrupoPrecio`, `GrupoDeProducto`, `ValidarNombreGrupo`, `PuedeAgruparse(tipo)`, `DifiereDelGrupo` |
| 1 | `catalogo/dominio/errores.go`, `producto.go` | M | errores nuevos del contrato; `Producto.GrupoPrecio` (solo lectura) |
| 1 | `backend/internal/shared/dinero/dinero.go` (+`_test`) | M | `MargenSobreCosto(costo, precio)`, mitad lejos de cero, como `margenImplicitoPb` |
| 2 | `backend/migrations/0061_grupo_precio.sql`, `grupo_precio_test.go`, `esquema_test.go` | N/M | tabla, columna, índices, triggers |
| 2 | `catalogo/adaptadores/sqlite/grupos_precio.go` (N), `productos.go`, `aumento.go` (M) | | CRUD del grupo y `FijarGrupoProducto`; `columnasProducto` con grupo; `ListarActivosDeGrupos` |
| 2 | `catalogo/servicio/grupos_precio.go` (N), `productos.go`, `aumento.go`, `servicio.go` (M) | | propagación, pertenencia, `Repositorio`, `Acciones()` |
| 2 | `catalogo/adaptadores/http/grupos_precio.go` (N), `rutas.go`, `productos.go`, `aumento.go` (M) | | contrato; `estadoDe` |
| 2 | `backend/internal/shared/permisos/rutas.go` | M | 7 rutas nuevas en `Vedadas` |
| 3 | `frontend/src/lib/gruposPrecioApi.ts`, `grupoPrecio.ts` (+`.test.ts`) | N | cliente; lógica pura: `necesitaConfirmarGrupo`, `diferenciaConGrupo`, `textoConfirmacion`, `textoMuestra` («Original, Zero y Light», «y 2 más») |
| 3 | `frontend/src/lib/productosApi.ts`, `formProducto.ts` | M | `grupoPrecio`, `grupoPrecioId`, `confirmarGrupo`, filas de aumento |
| 3 | `components/productos/FormProducto.svelte` (M); `CamposFichaProducto.svelte`, `ColumnaFichaProducto.svelte` (N) | | ficha y alta de 01, 02, 05, 06 y 13 |
| 3 | `BloquePrecioProducto.svelte`, `FilaStock.svelte`, `CodigosProducto.svelte`, `NotaVencimiento.svelte` (M) | | snippet de grupo a la derecha del precio y aviso ámbar; solo lectura del Cajero; tarjeta de stock; códigos en chips; nota junto a «Dar de baja» |
| 3 | `GrupoEnFicha.svelte`, `ModalElegirGrupo.svelte`, `ModalPrecioDistinto.svelte`, `ModalConfirmarGrupo.svelte`, `ModalSumarProducto.svelte`, `InsigniaGrupo.svelte` (N) | | 02/13, 07/07b, 08, 09, «Sumar producto», 10b |
| 3 | `ListaGruposPrecio.svelte`, `FichaGrupoPrecio.svelte` (N); `ListaProductos.svelte`, `AumentoMasivo.svelte`, `views/Productos.svelte` (M) | | 10, 11/12; insignia; pestañas con `Segmentado` y rutas `#/productos/grupos`, `#/productos/grupos/<id>` y `#/productos/grupos/nuevo` (12 con nombre editable) |
| 3 | `frontend/e2e/productos-grupos.spec.ts` (N) y specs de productos y capturas (M) | | flujo de punta a punta |
| F6 | `docs/decisiones/0081-grupos-de-precio.md`, `CHANGELOG.md`, `CLAUDE.md` (una línea en «Reglas»: propagación por `cambiarPreciosTx`) | N/M | |

## Plan de pruebas
Se escriben en F3 y se corren **una sola vez en F5** (decisión del Dueño 2026-12-19). Cada prueba cita sus IDs en un comentario (`// RF-93 CP-77 …`). Datos del maestro: «Coca-Cola 1,5 L» ($2.500 → $2.800), «Yogur Ser 190 g» (4 sabores), producto $2.400 contra grupo $2.500.

**Tanda 1 — dominio (tablas)**
| Archivo | Prueba | Cita | Comprueba |
| :--- | :--- | :--- | :--- |
| `dominio/grupo_precio_test.go` | `TestValidarNombreGrupo` | RF-93 | «» y 61 letras → error; 1 y 60 → ok; espacios a los costados se recortan |
| idem | `TestPuedeAgruparse` | RF-93 | NORMAL sí; PESABLE y PRECIO_LIBRE no |
| idem | `TestDifiereDelGrupo` | RF-93, CP-79 | $2.400 vs $2.500 difiere; igual precio y costo distinto difiere; ambos iguales no; grupo vacío nunca difiere |
| `shared/dinero/dinero_test.go` | `TestMargenSobreCosto` | RF-93, RF-40 | costo 1.000 y precio 1.500 → 5000 pb; mitad lejos de cero (también negativo); costo 0 → sin margen; desborde → sin margen; precio < costo → negativo |

**Tanda 2 — integración (SQLite en `t.TempDir()`, adaptadores falsos)**
| Archivo | Prueba | Cita | Comprueba |
| :--- | :--- | :--- | :--- |
| `migrations/grupo_precio_test.go` + `esquema_test.go` | `TestMigracionGrupoPrecio_*` | 7.2 | tabla y columna creadas con `grupo_precio_id` nulo en lo existente; nombre único igual con «Yogur», «yogur» y «YÓGUR»; triggers ins y upd abortan con PESABLE y PRECIO_LIBRE; FK a grupo inexistente falla; costo/precio negativos fallan; nulos válidos |
| `servicio/grupos_precio_test.go` | `TestGrupo_CP77` | CP-77, RF-93 | 3 a $2.500 → uno a $2.800 con `confirmar_grupo`: los 3 a $2.800 en la misma transacción, 3 filas de historial MANUAL, 3 etiquetas `PRECIO_MANUAL`, 3 `PRECIO_CAMBIADO` con `grupo_precio_id`; sin confirmar → `ErrConfirmarGrupo` y nada cambia; solo costo también pide confirmar |
| idem | `TestGrupo_CP78_Compra` y `_BoletaIA` | CP-78, RF-93 | compra solo de frutilla: costo de los 4 cambia, `costo_real`=1 en los 4 y en el grupo, 4 historiales COMPRA/BOLETA_IA, 0 etiquetas, precio sin tocar |
| idem | `TestGrupo_CP79_SumarPrecioDistinto` | CP-79, RF-93 | $2.400 contra $2.500 → `ErrPrecioDistinto`; confirmado queda $2.500 con historial MANUAL y 1 etiqueta; solo difiere el costo también avisa; pesable y precio libre → `solo_normales` |
| idem | `TestGrupo_Vacio`, `_Sacar`, `_Borrar`, `_BajaSaca` | RF-93 | vacío: sumar toma precio, costo y `costo_real` sin historial ni etiqueta, y no acepta precio propio (`grupo_vacio`); sacar deja el precio y, al quedar vacío, precio/costo/margen NULL; borrar vacío 204 y con productos `grupo_con_productos`; `BajaProducto` saca del grupo y audita motivo `baja` |
| idem | `TestGrupo_Nombre`, `_YaEnOtroGrupo`, `_CambioDeTipo` | RF-93 | nombre repetido sin mayúsculas ni tildes → `grupo_repetido`; producto en otro grupo → `ya_en_grupo`; PUT con otro tipo → `producto_en_grupo`; inactivo → `padre_inactivo` |
| idem | `TestGrupo_ErrorEnHermanoDeshaceTodo` | RF-93 | falla la validación del 3.º: los 3 productos, el grupo, historial, etiquetas y auditoría quedan como estaban |
| idem | `TestGrupo_Auditoria` | RF-93, RN-21 | `GRUPO_PRECIO_CREADO/_RENOMBRADO/_BORRADO/_PRODUCTO_SUMADO/_SACADO` sin PIN, con `{nombre, producto_id, motivo}` |
| idem | `TestGrupo_Cajero403` | RN-21, RF-93 | Cajero cambia precio o costo de un agrupado → `ErrGrupoSoloDueno`; sin grupo sigue igual; margen implícito del grupo = `MargenSobreCosto` |
| `servicio/aumento_test.go` | `TestAumento_Grupo` | RF-13, RF-93 | el filtro de marca alcanza a un hermano de otra marca; la vista previa lista a todos con `GrupoPrecioID` y nombre; la huella cambia con el grupo; `AplicarAumento` calcula **una vez por grupo** (dos hermanos en el lote = un solo aumento, no $2.500 × 1,1 × 1,1) y deja una etiqueta `AUMENTO_MASIVO` por producto |
| `importador_test.go`, `compras_test.go` | `TestImportador_PropagaGrupo`, `TestCompra_CP32_SinGrupo` | RF-93, CP-32 | importación propaga sin etiqueta; dos hermanos en una compra con costos distintos: gana el último ítem, 2 historiales; CP-32 sin grupo: costo $0 → actualizado, historial, costo real (sin cambios) |
| `http/grupos_precio_test.go`, `shared/permisos/permisos_test.go` | `TestHTTP_GruposPrecio_*` | RF-93, RN-21 | códigos y mensajes del contrato (400, 404, 409, 201, 204); `GET /api/productos/{id}` trae `grupo_precio`; el Cajero lo recibe sin claves de costo y recibe 403 en las 7 rutas `/api/grupos-precio*`; `grupo_precio_id` en el PUT → 400; el aumento previsualizado trae `grupo_precio_nombre` |

**Tanda 3 — pantalla**
| Archivo | Prueba | Cita | Comprueba |
| :--- | :--- | :--- | :--- |
| `lib/grupoPrecio.test.ts` | `necesitaConfirmarGrupo`, `diferenciaConGrupo`, `textoConfirmacion`, `textoMuestra` | RF-93, CP-77, CP-79 | confirma solo si cambia precio o costo de un agrupado; «los 3 productos»; «Original, Zero y Light», «y 2 más»; sin grupo no pide nada |
| `lib/gruposPrecioApi.test.ts` | cliente | RF-93 | rutas, cuerpos (`confirmar_diferencia`, `confirmar_grupo`) y mapeo de los 409 a mensajes |
| `components/productos/BloquePrecioProducto.test.ts`, `FormProducto.test.ts` | fila de grupo | RF-93, RN-21 | visible en NORMAL; oculta en pesable y precio libre; Cajero: solo nombre, sin costo ni margen ni Guardar; la variante `modal` de Compras sin grupo |
| `e2e/productos-grupos.spec.ts` (N) | crear y sumar (07b); aviso (08); confirmar (09); ficha del grupo; Cajero | CP-77, CP-79, RN-21 | crear «Coca 1,5 L» y sumar dos; aviso con $2.400 vs $2.500; confirmar muestra «3 productos» y «Etiquetas · 3»; sacar y borrar vacío; pesable sin fila; Cajero (13) sin costo; insignia 10b en el aumento |
| idem | `ficha 1366×768` | RF-93 | sin scroll vertical en ficha y alta (01, 02, 05, 06, 13); modales 07, 07b, 08, 09 dentro de la ventana |
| afectadas (M) | `productos-*`, `costo-impuestos`, `stock`, `operador-cajero`, `compras*`, `sinonimos`, `gestion-*`, `auditoria-diseno`, `etiquetas-y-carteles` | CP-32 | ajustar selectores de la ficha partida; `compras*` confirma que el alta `modal` no cambió |

## Verificación
- **Decisión del Dueño (2026-12-19):** en F3 las pruebas se **escriben pero no se corren**, en ninguna tanda (tampoco la comprobación de rojo). Como mucho `go build ./...` y `pnpm exec svelte-check` para que la tanda siguiente arranque compilando. En F5, una sola vez y con todo implementado: `make test` y `make lint` (a la vez) y después `make test-e2e SPEC="<lo que imprime specs_afectadas.py ae485f13 T-DIS-23>"` (toca backend: si imprime `TODAS`, la suite entera), más `guardarrailes.py` y `trazabilidad.py`.
- **Tandas en cadena:** 1 → 2 (backend) y 3 (pantalla) en paralelo con este contrato.
- **E2E afectadas previstas:** `productos-*.spec.ts`, `costo-impuestos`, `stock`, `operador-cajero`, `compras`, `compras-boleta`, `compras-alertas`, `sinonimos`, `gestion-diseno-a…d`, `gestion-revision`, `auditoria-diseno` y `etiquetas-y-carteles`.
- **Criterio manual:** crear «Coca 1,5 L» desde una ficha, sumar otras dos (con aviso si difieren), cambiar el precio en una, confirmar y ver los 3 precios y las 3 etiquetas; probar con una compra y con un aumento por marca; entrar como Cajero y ver solo el nombre del grupo.

## Decisiones
- **ADR 0081** (se reserva al aprobar): copia del precio en el producto, propagación en `cambiarPreciosTx`, la baja saca del grupo, `margen_pb` implícito y nulo, `confirmar_grupo` como respaldo del servidor, y el Cajero no cambia el precio de un agrupado.
- **Desvío de nombre:** se usa `precio_venta_centavos` (maestro 7.2) y no `precio_centavos` (plan y propuesta). Solo se avisa; no hace falta otra propuesta.
- **Dependencias nuevas:** ninguna.
- **Carriles:** migración 0061 provisoria; zona `pantalla-productos`.

## Revisores previstos
`revisor-alcance`, `verificador`, `disenador` (lado a lado), `revisor-datos` (migración y transacción), `revisor-dinero` (`shared/dinero` y margen), `revisor-caja` (`.svelte`), `revisor-pruebas` y `revisor-seguridad` (auditoría y `permisos`). **Riesgo: alto** por la migración y por tocar `shared/dinero` (§6). Corrige el «medio» de `ESTADO.md`.

## Fuera de alcance
Ofertas por grupo; agrupar pesables o productos de precio libre; mostrar el grupo en la vista previa de compras y boletas (RF-93 se cumple con la que ya tienen); grupo en el alta desde Compras (variante `modal`); opción de no encolar las etiquetas; editar el maestro.

## Riesgos
- Regresión en el camino único de precios. Mitigación: CP-32 y las pruebas existentes de compras, aumento e importador quedan sin tocar, y los hermanos pasan por `guardar`.
- Grupo grande: N filas de historial, auditoría y etiquetas en una transacción. Aceptable para decenas; sin tope.
- `columnasProducto` con subconsultas por fila (nombre y cantidad del grupo). Mitigación: índice parcial; la revisa `revisor-rendimiento` al cierre de etapa.
- Partir `FormProducto` puede romper la variante modal de Compras. Por eso `compras*.spec.ts` está entre las afectadas.
- Alternativa descartada: precio leído del grupo con JOIN en caja, búsqueda e informes. Tocaba todo el sistema.
- Alternativa descartada: baja que deja el producto en el grupo (ver «Defaults»).
