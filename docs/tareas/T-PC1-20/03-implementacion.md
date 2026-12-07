# Implementación — T-PC1-20

## Pruebas en rojo (antes de implementar)
- **A** (migración 0010 + EAN), `go test ./...`: compilación (símbolos/paquetes inexistentes) y aserción (`TestMigracion0010`, `TestSinEANReal`). Con stubs temporales (borrados), solo aserciones.
- **B** (aumento + cola + etiqueta), `go test ./...`: compilación en `catalogo/{dominio,servicio,adaptadores/http}` y `hardware/{dominio,servicio}`; con stubs, 37 fallan por aserción; goldens previos intactos. Los `.txt` de `testdata/escpos/etiqueta-*` son la especificación; `-actualizar` solo escribe el `.bin` si coincide.
- **C** (frontend `lib/`), `pnpm exec vitest run`: `lib/{ean,aumento,productosApi,etiquetasApi}.test.ts` fallan solo por `Cannot find module`.
- **D** (Alt+E, EAN en la caja, e2e):
  - Vitest: `teclado/mapa.test.ts` suma `Alt+E` por modo (escaneo → `etiquetas`; búsqueda y cobro → null) y "Alt+E (etiquetas) habilitada en H": **falla** `expected false to be true` (`ACCIONES_IMPLEMENTADAS` sin `etiquetas`). Se quitó `etiquetas` de la lista "Próximamente" de la prueba de T-PC1-19 (cambio a propósito). `modos.test.ts` suma la guardia del modal de etiquetas como `campo_codigo` (verde: el destino ya existe; el cableado va al e2e). Suite: 1 roja, 1293 verdes.
  - ModalProductoRapido: sin lógica pura nueva (`rellenarDesdeEAN` ya probada en C); queda al e2e.
  - Playwright `e2e/productos-etiquetas.spec.ts` (7 pruebas, sin `serial` para que una falla no oculte las demás): **rojas por funcionalidad faltante** — caja CP-13 (Nombre vacío: el modal no consulta el EAN), `Alt+E` (no hay diálogo "Etiquetas"), enlace "Productos" (no existe). **Verdes** (ya cubiertas por C, o guardia): CP-13 en `#/productos`, EAN sin conexión, aumento +10% Bebidas (vista previa, aplicar, historial, cola) y "cobro abierto: Alt+E no abre".
  - Errores de la prueba corregidos antes de cerrar: el alta en `#/productos` exige elegir categoría ("Elegí una"); la atribución OFF no se verifica (el falso responde fuente `falso`).

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| A1/A2 | qa: pruebas A · dev-backend: 0010, EAN (dominio, servicio, sqlite, OFF, falso, http), `POS_EAN`, cableado | A en verde; `go test` 805, Vitest 1200, lint limpio |
| B1/B2 | qa: pruebas B · dev-backend: aumento, cola, etiqueta ESC/POS, impresión, rutas, `.bin` | B en verde (+`precio_sugerido_test`, `impresora/etiquetas_test`); `go test` 840 |
| C1/C2 | qa: Vitest C · dev-frontend: `lib/*`, `views/Productos.svelte`, `components/productos/*`, ruta | C en verde (+`formProducto.test.ts`); Vitest 1288; `make test`/`make lint` verdes |
| D1 | qa: Vitest y e2e de la tanda D | rojo por las razones de arriba |
| D2 | dev-frontend: `etiquetas` en `ACCIONES_IMPLEMENTADAS`; `accionCaja` → `abrir_etiquetas`/`descartar_etiqueta`; `ModalEtiquetas.svelte` (`campo_codigo`); EAN en `ModalProductoRapido`; enlace «Productos» | D en verde: e2e 7/7 (`make test-e2e` 108); Vitest 1296; `go test` 844; `make test`/`make lint` verdes |

## Desvíos del plan (todos sin aprobar, salvo indicación)
| Desvío | Motivo | ¿Visible? |
| :--- | :--- | :--- |
| EAN del fixture de `01b` corregidos (`…0010`, `…0997`) y `…0508` para "sin conexión" | dígito verificador inválido en `01b` | no |
| `ConsultorEAN.Fuente()`; errores EAN en `catalogo/dominio` | caché de "no encontrado"; sin dependencia del servicio | no |
| `POS_EAN=falso` en `e2e/servidor.sh` (no en `playwright.config.ts`) | junto a `POS_IMPRESORA=falso` | no |
| Pruebas previas corregidas por error evidente (`config_test`, `esquema_test`, referencia `"Y-1"`→`"4001"`) | no cambian lo verificado | no |
| `cola_etiqueta`: trigger que impide cambiar `id`/`producto_id`/`created_at` | como `caja_turno_inmutable` | no |
| Caché que no entra (> 16 KiB): se loguea y se responde sin cachear | la caché no corta el alta | no |
| Etiqueta: primer EAN válido **de unidad** | un EAN de pack sumaría el pack | no |
| `ImprimirEtiquetas` corta la tanda si el producto quedó `PRECIO_LIBRE`; `guardar` no encola bajas ni `PRECIO_LIBRE` | no hay etiqueta imprimible | no |
| `GET /api/etiquetas` sin `estado` = PENDIENTE; `precio-sugerido` exige costo > 0 y categoría (400) | defectos razonables | no |
| `guardar`/`cambiarPreciosTx` suman `lote` (importador pasa "") | hueco 15 | no |
| Backend para C: `GET /api/productos/{id}/codigos` y filtros `texto`/`rubro_id`/`marca`/`proveedor_id` | faltaban; `texto` = contiene en nombre/ref/marca o código exacto | no |
| "Sin distinguir mayúsculas" en SQL solo ASCII | SQLite sin función propia | no |
| `lib/formProducto.ts` y CRUD de rubros/categorías en `productosApi` | formulario y margen objetivo | no |
| Textos: sin conexión "No pudimos buscar los datos del código. Cargalos a mano."; no encontrado; "Ese código ya es de un producto." + "Abrirlo" | el plan no los fijaba | sí |
| Lector en `#/productos` según pestaña (alta, edición, lista → "Crear producto con ese código", Etiquetas → cola) | el plan solo fijaba el alta | sí |
| Tras crear, el formulario pasa a edición; aumento con textos propios para 409 y `confirm` al aplicar | conservar el aviso; vista previa obligatoria | sí |
| `ColaEtiquetas` exporta `recargar`, `enfocarCampo`, `agregarCodigo`, `imprimirTildadas`, `descartar(EnFoco)`, `alCambiar` | reuso en `Alt+E` | no |
| D (contrato e2e): en el modal `Alt+E` la lectura **agrega** el producto a la cola (no solo llena el campo); Enter/Supr actúan con "Agregar producto" vacío | el `Enter` final de la lectura no debe imprimir; mismo comportamiento que `#/productos` | sí |
| D: `Alt+E` abre con o sin turno (como `G`/`Alt+T`); Supr descarta solo con «Agregar producto» vacío (con texto, edita el campo) | imprimir etiquetas no toca el ticket ni el turno | sí |
| D: `caja.test.ts` corregido (error evidente): `Alt+E` salió de las listas `no_disponible` (se usa `Alt+Z`) y se sumó a la lista exacta; bloque nuevo de `Alt+E` | la prueba previa fijaba el estado de T-PC1-19 | no |
| D: `ModalProductoRapido` muestra aviso suave (`role=status`) sin conexión/no encontrado y la atribución OFF si corresponde; foco a Costo solo si encontró | como `FormProducto` | sí |
| D: el alta en `#/productos` no preselecciona categoría (la e2e elige "General") | así quedó en C; a confirmar con el Dueño | sí |
| F4 r1 (3, 4): OFF limpia cada campo (UTF-8 inválido y U+FFFD fuera, `\t\n\r\v\f`/U+0085 → espacio, otros C0/DEL/C1 fuera) y recorta a 100 runas (`MaxRunasCampo`); `TestClienteOFF_CuerpoCortado` ajustada (200 KiB → 100 runas) | la fila de CACHE_EAN siempre entra en 16 KiB | no |
| F4 r1 (5): `calcularLote` saca de `Filas` (y de `PacksConPrecio`) los productos con antes = después; la huella usa todo el lote seleccionado | no contar ni escribir lo que no cambia | no |
| F4 r1 (8, 9): `$` del aumento con tope `MaxImporteCentavos` ("El importe del aumento puede ser hasta $100.000.000."); `CheckRedirect` de OFF solo https al mismo host (máx. 2 saltos), si no → sin conexión | revisión | sí (8) |
| F4 r1 (1): `crearClienteEAN` corta a 4 s (`TIEMPO_MAX_EAN_MS`, AbortController + carrera) → `sin_conexion`; `Api.pedir` acepta `{ signal }` opcional; el modal pasa el foco a Costo solo si sigue en Nombre/Marca (`puedeMoverFocoACosto`) | revisión | no |
| F4 r1 (2, 6, 7): modal avisa "Ese código ya existe." (`existe_producto`) y `AVISO_EAN_SIN_CONEXION` en el catch; `textoSugerencia` omite ", redondeado a …" con múltiplo 0; e2e nueva de foco en Precio + código existente | revisión | sí |
| Seguridad (14, 15): prueba interna de tabla `TestSoloHTTPSMismoHost` (otro host/puerto, http, sin via, límite 3 saltos); `limpiar` descarta formato Unicode (Cf: bidi, ancho cero, BOM, U+00AD) y pasa U+2028/U+2029 a espacio, con casos en `TestClienteOFF_LimpiaControlesYUTF8Invalido` | revisión | no |
