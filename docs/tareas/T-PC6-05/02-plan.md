# Plan — T-PC6-05 Vencimientos y precios desactualizados

Estado: **aprobado** (Dueño delegado, 2026-12-16, ronda 2 con los cambios aplicados)

Riesgo: **alto** (migración). Modo backend (§12.2): sin `frontend/`, la pantalla va a «Pantalla diferida».

## Resumen (lo que ve el Dueño)
Cada producto puede llevar una nota corta de vencimiento próximo («vence 20/1, 6 unidades»), que se ve en la ficha (RF-36). El Dueño consulta la lista de productos con el precio sin tocar hace más de X días (X = `precio_desactualizado_dias`, 30 por defecto), el más viejo primero (RF-45, mitad de precio de HU-15). X se cambia desde Configuración con PIN y queda auditado (RN-21). Se prueba con reloj falso por servicio y por HTTP.

## Huecos del análisis (opción conservadora)
1 la columna `precio_actualizado_en`; 2 solo activos `NORMAL` y `PESABLE` (sin `PRECIO_LIBRE`); 3 estricto: desactualizado si `ahora − precio_actualizado_en > X × 24 h`; 4 importados de StarPOS cuentan desde el alta, sin tocar el importador; 5 texto libre de 1 a 120 caracteres; 6 la nota sin PIN ni auditoría, con el mismo permiso que la edición de producto (Cajero y Dueño; cambio del Dueño delegado); X por la vía existente de Configuración (PIN + `CONFIGURACION_CAMBIADA`); 7 ruta propia en catálogo, sin tocar `salud/avisos`; 8 sin «dejar así»; 9 X entre 1 y 365.

## Caminos que mueven el precio (riesgo del analista, verificado)
Hay un solo `UPDATE` que escribe `precio_actualizado_en` (`sqlite/productos.go:301`, `ActualizarProducto`) y solo `servicio.guardar` lo mueve, y solo si cambia `precio_venta` o `precio_kg`. Pasan por `guardar`: edición manual, `CambiarPrecios`, aumento por % (`aumento.go:72`, `AUMENTO_MASIVO`), importador StarPOS al actualizar (`importador.go:203`, `IMPORTACION`), compras (`compras.go:171`, solo costo: no mueve la fecha, correcto para RF-45) y genéricos. Las altas (manual, rápida, importador, genéricos) la fijan en `ahora`. Categorización llama a `ActualizarProducto` sin cambiar precios: conserva la fecha. Las listas de IA (T-PC6-01) guardan cotizaciones y nunca cambian precios del producto (RN-17): fuera del camino. **No hace falta cambiar ninguno**; se cubre con pruebas.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0052_producto_nota_vencimiento.sql` | nuevo | `ALTER TABLE producto ADD COLUMN nota_vencimiento TEXT CHECK (nota_vencimiento IS NULL OR length(nota_vencimiento) BETWEEN 1 AND 120)` (7.2). Número provisorio reservado: 0050 |
| `backend/migrations/catalogo_test.go` | modif. | sacar `nota_vencimiento` de «futuras» y sumarla a las columnas de `producto` (como `foto_path`) |
| `backend/migrations/nota_vencimiento_test.go` | nuevo | CHECK de largo y NULL |
| `backend/internal/catalogo/dominio/producto.go` | modif. | `Producto.NotaVencimiento *string`; `ValidarNotaVencimiento` (trim, vacío = nil, ≤ 120 runas, sin caracteres de control) |
| `backend/internal/catalogo/dominio/desactualizado.go` | nuevo | puro: `DesdeParaDesactualizado(ahora, dias)` y `DiasSinCambio(actualizado, ahora)` (piso de 24 h) |
| `backend/internal/catalogo/adaptadores/sqlite/productos.go` | modif. | leer `nota_vencimiento` en `LeerProducto`/listados; `FijarNotaVencimiento`; `ListarDesactualizados` y `ContarDesactualizados` (`activo = 1 AND tipo IN ('NORMAL','PESABLE') AND precio_actualizado_en < ?`, `ORDER BY precio_actualizado_en, id`, `LIMIT/OFFSET`). `ActualizarProducto` no toca la nota |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | métodos nuevos en `Repositorio`; `FijarDiasPrecioDesactualizado(func() int)` |
| `backend/internal/catalogo/servicio/desactualizados.go` | nuevo | `PreciosDesactualizados(ctx, desde, limite)` y `CambiarNotaVencimiento(ctx, id, *string)` |
| `backend/internal/catalogo/adaptadores/http/productos.go` | modif. | `nota_vencimiento` en `productoSalida` |
| `backend/internal/catalogo/adaptadores/http/desactualizados.go` + `rutas.go` | nuevo/modif. | las dos rutas del contrato |
| `backend/internal/shared/permisos/rutas.go` | modif. | `GET /api/productos/desactualizados` en `Vedadas` (solo Dueño); `PUT /api/productos/{id}/nota-vencimiento` en `Permitidas` (como `PUT /api/productos/{id}`) |
| `backend/internal/shared/flags/catalogo.go`, `flags.go` | modif. | `precio_desactualizado_dias` editable `AplicaInstante`; `Decodificar` exige 1–365 |
| `backend/cmd/server/main.go` | modif. | `svcCatalogo.FijarDiasPrecioDesactualizado(func() int { return vigentes.Actual().PrecioDesactualizadoDias })` (como `ConPlazoFiado`) |
| `CHANGELOG.md` | modif. | entrada de la tarea |
| `docs/tareas/FRONTEND-PENDIENTE.md` | modif. | entrada de la pantalla diferida |

## Diseño
- Módulos: `catalogo` (dato, consulta, rutas) y `shared/flags` + `shared/permisos`. Sin puertos externos nuevos: todo es local y anda offline.
- Datos: una columna de 7.2 (`PRODUCTO.nota_vencimiento string`), nula. Sin índice nuevo: ~4.000 productos, recorrido completo en milisegundos (el formato de fecha fijo permite comparar texto).
- La nota va por ruta propia (no en el `PUT` completo de producto): así los clientes actuales del `PUT`, el importador, la categorización y el alta rápida no la borran sin querer. El `PUT`/`POST` de producto no la reciben.
- Estados (7.4): ninguno. Outbox: ninguno. Auditoría: solo el cambio de X, por la ruta existente de Configuración (PIN, `CONFIGURACION_CAMBIADA`).
- X se lee en cada consulta (`func() int`): el cambio aplica al instante, sin reiniciar.
- Frontend: diferido.

## Contrato de la API
Ambas exigen sesión (`pos_sesion`). `GET …/desactualizados` es **solo Dueño** (`permisos.Vedadas`: Cajero `403 {"error":{"codigo":"sin_permiso","mensaje":"Esto lo puede hacer solo el Dueño."}}`); `PUT …/nota-vencimiento` tiene el mismo permiso que `PUT /api/productos/{id}` (Cajero y Dueño, `permisos.Permitidas`). Sin PIN. Importes `*_centavos`, fechas RFC 3339 UTC. Errores comunes: `400 datos_invalidos` («Ese número no es válido.»), `500 error_interno` («Algo falló. Probá de nuevo.»).

| Ruta | Pide | Devuelve | Errores específicos |
| :--- | :--- | :--- | :--- |
| `GET /api/productos/desactualizados` | query opc.: `desde` (≥ 0, def. 0), `limite` (1–500, def. 100) | `200 {dias, actualizado_antes_de, total, productos:[{producto_id, nombre, marca\|null, referencia\|null, tipo, categoria_id, categoria_nombre, rubro_nombre, precio_venta_centavos\|null, precio_kg_centavos\|null, precio_actualizado_en, dias_sin_cambio}]}`. Orden: el más viejo primero, después `producto_id`. `total` sirve para el aviso «hay N» (pedir con `limite=1`) | `400 datos_invalidos` («Ese número no es válido.») |
| `PUT /api/productos/{id}/nota-vencimiento` | `{"nota_vencimiento": "Vence 20/1" \| null}` (`""` o espacios = borrar) | `200` con el producto completo (igual que `GET /api/productos/{id}`, con `nota_vencimiento`) | `400 datos_invalidos` («La nota de vencimiento puede tener hasta 120 letras.», «Ese número no es válido.», «Hay un dato que no es válido.»); `404 no_existe` («Eso no existe.») |
| `GET /api/productos`, `GET /api/productos/{id}` (cambio) | — | suman `nota_vencimiento: string\|null` | — (siguen permitidas al Cajero: la nota no es costo) |
| `PUT /api/configuracion/flags` (existente) | `{huella, pin, valores}` con `precio_desactualizado_dias` 1–365 | `200` como hoy; el catálogo la marca `editable: true, aplica: "instante"` | `400 datos_invalidos` («Hay un dato que no es válido.») fuera de rango; `403 pin_incorrecto`; `409 configuracion_cambiada`; `409 falta_dueno` |
- Eventos de WebSocket: ninguno nuevo (el guardado de Configuración ya avisa `configuracion_cambiada`).

## Pantalla diferida (solo en modo backend)
- Panel del Dueño «Precios desactualizados»: lista (nombre, categoría, precio, días sin cambio), acceso a editar el precio y aviso con `total` desde el tablero. Escenario `@PC-6` HU-15 «Panel del Dueño» (parte de precio) en Playwright; la parte de auditoría cierra con T-PC6-06.
- Ficha de producto: campo «Nota de vencimiento» (`PUT …/nota-vencimiento`) y su indicación visible en la ficha y el listado. Si se quiere en la búsqueda de caja, se suma al contrato de búsqueda en esa tarea.
- Configuración: `Flags.svelte` ya etiqueta la clave; al volverse editable, revisar el campo numérico 1–365.
- Ayuda `H`: sin teclas nuevas.

## Plan de pruebas
### Tanda 1 — Dominio, flags y migración
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestDesactualizado_Limite` | tabla | `RF-45` (X días exactos = no; X días + 1 ms = sí; X+1 días = sí; `DiasSinCambio` con piso; X=1 y X=365) | `catalogo/dominio/desactualizado_test.go` |
| `TestValidarNotaVencimiento` | tabla | `RF-36` (trim, vacío/espacios → nil, 120 runas con acentos ok, 121 no, control `\n`/`\x00` no) | `catalogo/dominio/producto_test.go` |
| `TestDecodificar_PrecioDesactualizadoDias` | tabla | `RF-45`, `RN-21` (0 → error con mensaje claro, 366 y negativo rechazados; 1 y 365 aceptados) | `shared/flags/flags_test.go` |
| `TestCatalogo_RNF10` (ajuste) | tabla | `precio_desactualizado_dias` editable `instante` | `shared/flags/edicion_test.go` |
| `TestCatalogo_Columnas` (ajuste), `TestMigracion_NotaVencimiento` (sin número en el nombre: el 0050 es provisorio) | migración | `RF-36`, 7.2 (columna TEXT nula; CHECK 0/121 caracteres rechazados, 120 y NULL aceptados) | `backend/migrations/` |

### Tanda 2 — Integración (SQLite temporal, reloj falso)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestDesactualizados_HU15_Arroz45Dias` | integración | `HU-15` @PC-6 parte precio, `RF-45` (alta «Arroz 1kg», reloj +45 días, X=30 → figura con `dias_sin_cambio` 45; uno cambiado hace 10 días no) | `catalogo/servicio/desactualizados_test.go` |
| `TestDesactualizados_LimiteXyXmas1` | integración | `RF-45` (reloj en X días exactos → fuera; +1 ms → dentro) | ídem |
| `TestDesactualizados_Caminos` | tabla integración | `RF-45`, `RF-40` (cambio de precio manual, aumento por %, actualización del importador y precio por kg → sale; costo manual, compra con costo nuevo y categorización → queda) | ídem |
| `TestDesactualizados_Filtros` | integración | `RF-45` (inactivo y `PRECIO_LIBRE` no aparecen; `PESABLE` sí; orden más viejo primero; `desde`/`limite`/`total`) | ídem |
| `TestDesactualizados_XAlInstante` | integración | `RF-45` (cambiar el valor de la función cambia la lista sin reconstruir el servicio) | ídem |
| `TestNotaVencimiento_GuardarYBorrar` | integración | `RF-36` (guardar, leer, borrar con `""`/null; `PUT` completo del producto, cambio de precio, categorización, actualización del importador y aumento por % no la borran; no mueve `precio_actualizado_en`) | `catalogo/servicio/desactualizados_test.go` |
| `TestHTTP_Desactualizados` | HTTP | `RF-45` (forma del JSON, 400 en `limite=0`/`501`/`desde=-1`) | `catalogo/adaptadores/http/desactualizados_test.go` |
| `TestHTTP_NotaVencimiento` | HTTP | `RF-36` (200, 400 con 121 letras y mensaje, 404, `nota_vencimiento` en `GET /api/productos/{id}`) | ídem |
| `TestHTTP_Permisos_Desactualizados` | HTTP | `RN-21` (`403 sin_permiso` al Cajero en `GET …/desactualizados`, 200 al Dueño; `PUT …/nota-vencimiento` 200 al Cajero y al Dueño) | ídem |
| `TestConfiguracion_PrecioDesactualizadoDias` | HTTP | `RN-21` (con PIN: guarda y audita `CONFIGURACION_CAMBIADA`; PIN incorrecto → `403 pin_incorrecto`; 0 y 366 → 400) | `shared/configuracion/http_test.go` |
Toda prueba cita su ID (`// RF-36`, `// RF-45`, `// HU-15`). No hay CP para RF-36 ni RF-45 en el maestro.

## Verificación
- `make test`, `make lint`. `make test-e2e` no aplica (no toca la caja).
- Criterio manual para el Dueño: ninguno en esta tarea (backend); la prueba visible queda con la pantalla.

## Decisiones
- ADR: ninguno (columna de 7.2, sin dependencias, sin estados). Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.
- Zonas calientes (§11): ninguna (no toca `frontend/`, cobro ni atajos). Toca `shared/permisos/rutas.go` y `flags/catalogo.go`, que se mergean por líneas.

## Revisores previstos
revisor-alcance, verificador, revisor-datos (migración, repositorio), revisor-seguridad (permisos, flag con PIN y auditoría, `cmd/server`), revisor-pruebas (riesgo alto por migración).

## Fuera de alcance
- Anulación en el tablero de auditoría y la otra mitad de HU-15 → T-PC6-06 (RF-46).
- Fechas de vencimiento por lote, descuentos o bloqueos por vencimiento: no están en el maestro (RF-36 es una nota); a `docs/ideas.md` si el Dueño quiere.
- «Dejar así» / posponer un producto de la lista; aviso en `salud/avisos`; fecha del CSV de StarPOS.
- IA de ofertas con vencimiento (RF-14, RF-85), stock (T-PC6-04).

## Riesgos
- HU-15 queda parcial hasta T-PC6-06 y la pantalla: anotarlo en `FRONTEND-PENDIENTE.md` sin marcarlo cumplido.
- Un `features.json` de producción con `precio_desactualizado_dias` fuera de 1–365 cortaría el arranque: el de `config/` trae 30 y la clave no era editable; se menciona en el `CHANGELOG`.
- Un camino futuro que escriba precios sin `guardar` dejaría la fecha mal: lo atrapa `TestDesactualizados_Caminos`.
- Descartado: contar desde `HISTORIAL_PRECIO` (duplica la columna que ya sigue al precio); nota dentro del `PUT` completo (la borrarían los clientes actuales).

## Plan de pantalla (modo frontend, diseño aprobado por el Dueño el 2026-12-16)
Se compara contra los 14 dibujos del mismo nombre en `../pos-rediseno/almacen/project/` (`ControlPrecios`, `…Vacia`, `…Error`, `ProductoNota{Vacia,Escribiendo,"",Borrar,Error}`, `ProductosNota`, `ConfigOpcionesPrecio{"",Editando,Error,Pin,Guardado}`) con `make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="…"`. Diferencia conocida: los dibujos traen la pestaña «Auditoría» (la agrega T-PC6-06; acá no se dibuja pestaña muerta). Sin teclas nuevas; ayuda `H` no cambia. Nombre `PanelControl` (zona `pantalla-panel-control`) porque `components/control/` es del informe de control de caja.

### Archivos
- `lib/gestion.ts`: `'control'` en `PantallaGestion` y `NAV_GESTION` («Control», `#/control`, antes de Configuración, sin contador); en `VEDADAS_AL_CAJERO`; `hashAlVolver` como `conciliacion`. `stores/ruta.svelte.ts` y `App.svelte`: ruta y `<PanelControl />`.
- Nuevos: `lib/panelControl.ts` (pestañas por datos, hoy solo `precios`; `nombrePestana(total)`, `textoDias`, `textoPrecioFila`, mensajes de vacío/error, `hayMas`), `lib/preciosDesactualizadosApi.ts`, `views/PanelControl.svelte` (reusa `PestanasConciliacion`; estados tabla/vacío/error con «Reintentar»), `components/panelcontrol/TablaPrecios.svelte` («Más de {dias} días sin cambio», «Cambiar días» → `#/configuracion/opciones`; columnas Producto · Categoría · Precio · Sin cambio · «Cambiar precio ›» → ficha; «Ver más» con `desde`), `lib/notaVencimiento.ts`, `components/productos/NotaVencimiento.svelte` (contador «n / 120», «Guardar nota»/«Borrar nota»/«✓ Guardada», sin `maxlength`, mensaje del 400).
- Modificados: `lib/productosApi.ts` (`notaVencimiento`, `cambiarNotaVencimiento`), `FormProducto.svelte` (nota en la última fila, editable por el Cajero, solo en la ficha; insignia ámbar junto a la miga), `ListaProductos.svelte` (segunda línea ámbar), `Flags.svelte` + `configuracionVista.ts` (campo 1–365, «Se aplica al instante.», PIN existente), `CHANGELOG.md`, `FRONTEND-PENDIENTE.md`.

### Pruebas
Vitest: `panelControl`, `preciosDesactualizadosApi`, `notaVencimiento`, `productosApi`, `gestion` (Cajero no ve Control), `Flags`. Playwright: `panel-control.spec.ts` (HU-15 @PC-6 parte precio: lista simulada con `page.route` —Arroz 45 días sí, 10 días no—, total en la pestaña, «Ver más», error/reintento, Cajero sin Control; cambio real de X con PIN), `productos-nota-vencimiento.spec.ts` (RF-36 con backend real: guardar, insignia, listado, borrar, 121 letras, Cajero), `panel-control-diseno.spec.ts` (capturas de los 14 estados). El backend de e2e no tiene reloj falso: la prueba con 45/10 días reales ya está en Go (`TestDesactualizados_HU15_Arroz45Dias`); no se agrega gancho de reloj (sería alcance nuevo).

### Tandas
1. Panel Control. 2. Nota de vencimiento. 3. Opciones (X). `make test-frontend` por tanda; `make test`, `make lint` y e2e (specs_afectadas, probablemente TODAS) al cierre.
### Zonas y revisores
Zonas `pantalla-panel-control`, `pantalla-productos`, `pantalla-configuracion`; no toca caja, cobro ni atajos; sin migración ni ADR. Revisores: alcance, caja (estilo), disenador (lado a lado), verificador.
### Riesgos
Esc desde la ficha vuelve a Productos y no a Control (aceptado). Diferencias del encabezado de la ficha con el dibujo (preexistentes): se listan para el Dueño.

### Precisiones del Dueño delegado (plan de pantalla: APROBADO)
1. La spec `panel-control.spec.ts` afirma que tras guardar X con PIN, Control muestra el X nuevo («Más de 7 días sin cambio» o el vacío con 7); el cambio del número de la pestaña se afirma con la lista simulada.
2. El rótulo del campo en `Flags.svelte` pasa de «Días para precio desactualizado» a «Precio desactualizado (días, de 1 a 365)», fijado con Vitest; fuera de rango, el mensaje ya aprobado en T-PC5-11.
3. Al cierre: listar para el Dueño las diferencias (sin pestaña «Auditoría» hasta T-PC6-06; Esc desde la ficha vuelve a Productos; encabezado de la ficha preexistente). No tildar HU-15 entera.
