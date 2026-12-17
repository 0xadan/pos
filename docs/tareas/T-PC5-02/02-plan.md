# Plan — T-PC5-02 Diseñador de imagen

Estado: **borrador**

## Resumen (lo que ve el Dueño)
El backend entrega todo lo que la pantalla necesita para dibujar la imagen de una oferta (posteo 1080×1350 y Estado 1080×1920): productos con su foto (o sin foto), precio en centavos, vigencia ya escrita en hora argentina y un **texto propuesto** armado por plantilla fija (sin IA), que el Dueño edita. Al copiar o abrir WhatsApp Web la pantalla avisa «publicada» y queda la fecha en `oferta.publicada_en`. Sin migración, sin red nueva, funciona offline. La imagen, el portapapeles y WhatsApp Web son de la pantalla (diferida).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/ofertas/dominio/publicacion.go` | nuevo | `TextoPropuesto(o Oferta, loc) string` y `TextoVigencia(desde, hasta, loc) string`: funciones puras (RF-57). Formato de cantidad y porcentaje propio (no se toca `servicio/ofertas.go`). |
| `backend/internal/ofertas/dominio/publicacion_test.go` | nuevo | Tabla de textos. |
| `backend/internal/ofertas/servicio/publicacion.go` | nuevo | Puertos `RepositorioPublicacion` y `FotosProductos`; `ConPublicacion(repo, fotos) *Servicio`; casos `Publicacion(ctx, id)` y `MarcarPublicada(ctx, id)`; zona `America/Argentina/Buenos_Aires` (con `FixedZone(-3)` de respaldo, como `catalogo/servicio/compras.go`). |
| `backend/internal/ofertas/servicio/publicacion_test.go` | nuevo | Integración con SQLite temporal y `FotosProductos` falso. |
| `backend/internal/ofertas/adaptadores/sqlite/publicacion.go` | nuevo | `LeerPublicada(id) (*time.Time, ok, err)` y `MarcarPublicada(id, ahora)`; no toca `columnas` ni `leer()`. |
| `backend/internal/ofertas/adaptadores/catalogo/fotos.go` | nuevo | `FotosDe(ctx, q, ids) (map[int64]string, error)` con `BuscarActivoPorID` + `catdominio.URLFoto`; sin foto o dado de baja = ausente. |
| `backend/internal/ofertas/adaptadores/http/publicacion.go` | nuevo | Manejadores `publicacion` y `publicada` (reusa `m.id`, `m.fallo`). |
| `backend/internal/ofertas/adaptadores/http/rutas.go` | modif. | Solo dos líneas `mux.HandleFunc` (antes de `GET /api/ofertas/{id}`). |
| `backend/internal/shared/permisos/rutas.go` | modif. | Dos entradas en `Vedadas` (son del Dueño). |
| `backend/internal/shared/permisos/publicacion_test.go` | nuevo | Cajero 403 / Dueño 200 en las dos rutas. |
| `backend/cmd/server/main.go` | modif. | Una línea: `svcOfertas.ConPublicacion(ofertassqlite.NuevoRepositorio(base), ofertascatalogo.Nuevo(svcCatalogo))`. |
| `backend/cmd/server/ofertas_publicacion_test.go` | nuevo | Rutas por HTTP contra el servidor real (usa `arrancarOfertas`, `pedirBinario`). |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md` | modif. | F6/F7. |

Archivos nuevos y cambios de una línea para no chocar con T-PC5-03 (carteles), que corre en paralelo y también lee ofertas.

## Diseño
- Módulo: `ofertas` (dominio puro, servicio, adaptadores sqlite/catalogo/http). Sin dependencias nuevas.
- Puertos: `RepositorioPublicacion` (real: sqlite; en pruebas, el real sobre base temporal) y `FotosProductos` (real: adaptador catálogo; falso: mapa fijo en la prueba de servicio). Sin `ConPublicacion` cableado, `Publicacion` devuelve todo sin fotos y `MarcarPublicada` es error interno (se prueba que main lo cablea).
- Datos: **sin migración**. Usa `oferta.publicada_en` de 0039. `imagen_path` queda NULL (hueco 2: la imagen la dibuja el frontend y no se sube).
  - `MarcarPublicada`: en `EnTransaccion`, lee la oferta (`deleted_at IS NULL`); no existe → 404; `FINALIZADA` → 409 sin intentar el UPDATE (el trigger `oferta_estados` de 0039 abortaría cualquier UPDATE). Si no, `UPDATE oferta SET publicada_en = ? WHERE id = ? AND deleted_at IS NULL`. Guarda **la última** fecha (UTC, `db.Fecha`); repetir no falla.
  - **No toca `updated_at`**: publicar no cambia los términos de la oferta. Revisado: en T-PC5-01/12 `updated_at` solo se expone en la salida; ninguna lógica (solape, resultado, caja) lo usa. Tampoco toca estado ni ningún otro campo.
  - BORRADOR y ACTIVA se pueden marcar (hueco 4: ninguna regla lo impide); la respuesta trae `estado` y `vigente` para que la pantalla avise.
- Texto propuesto (hueco 1, determinístico; la IA es T-PC6-09). Tres líneas separadas por `\n`:
  1. `¡Oferta! {titulo}`
  2. por tipo — PRECIO: `{producto} a {precio}.`; CANTIDAD: `{N} {producto} por {precio}.`; COMBO: `{ítem} + {ítem}… por {precio}.`; CRUZADA: `Llevando {disparadores con " + "}, {complemento} con {$X | P %} menos.`
  3. vigencia: `Válido del dd/mm al dd/mm.` o `Válido solo el dd/mm.` si empieza y termina el mismo día.
  - Ítem: unidades = `{nombre}` si es 1, si no `{cant} {nombre}` (decimal con coma si no es entera); pesable = `{g} g de {nombre}` bajo 1 kg, `{kg} kg de {nombre}` desde 1 kg (coma, sin ceros finales).
  - Precio con `dinero.FormatearPantalla` (`$3.500`, `$1.250,50`); porcentaje `15 %`, `12,5 %` (mismo estilo que el piso).
  - Fechas en America/Argentina/Buenos_Aires; el último día es el de `vigencia_hasta − 1 ms` (una vigencia que termina justo a las 00:00 no muestra el día siguiente).
- Logo y comercio (hueco 6): `config/comercio.json` no tiene logo; la pantalla usa `nombre_fantasia` de `GET /api/configuracion` (sección `comercio.valores`, ya existe, del Dueño). No se agrega puerto ni ruta.
- Estados (7.4): no aplica (la oferta no es una de las cuatro máquinas; no cambia su estado). Outbox: no. PIN/auditoría: no (no es acción RN-21). Red: ninguna.
- Frontend: diferido (ver «Pantalla diferida»).

## Contrato de la API
Bajo `sesion.Exigir` (401 `sin_sesion`) y `ProtegerOrigen` en los POST (encabezado `Origin` como el resto). Ambas del Dueño: Cajero → 403 `sin_permiso` «Esto lo puede hacer solo el Dueño.». Errores `{"error":{"codigo","mensaje"}}`. Fechas UTC `2006-01-02T15:04:05.000Z`.

| Ruta | Pide | Devuelve | Errores | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/ofertas/{id}/publicacion` | — | 200 `Publicacion` (abajo), en **cualquier** estado | 400 `datos_invalidos` «El identificador de la oferta no es válido.»; 404 `no_existe` «Esa oferta no existe.»; 500 `error_interno` «Algo falló. Probá de nuevo.» | no |
| `POST /api/ofertas/{id}/publicada` | sin cuerpo (se ignora) | 200 `{"oferta_id": 7, "publicada_en": "2026-12-15T13:20:00.000Z"}` | 400 y 404 como arriba; 409 `oferta_finalizada` «Esa oferta ya terminó: no se puede marcar como publicada.»; 500 | no |

`Publicacion`:
```json
{ "oferta_id": 7, "titulo": "2 Yogures Tregar 900ml a $3.500", "tipo": "CANTIDAD", "estado": "ACTIVA", "vigente": true,
  "precio_centavos": 350000, "cantidad_minima": 2, "descuento_centavos": null, "descuento_pb": null,
  "precio_normal_centavos": 420000, "precio_oferta_centavos": 350000,
  "vigencia_desde": "2026-12-18T03:00:00.000Z", "vigencia_hasta": "2026-12-21T02:59:59.999Z",
  "vigencia_texto": "Válido del 18/12 al 20/12.", "publicada_en": null,
  "items": [{ "producto_id": 3, "nombre": "Tregar Yogur Bebible 900ml", "tipo_producto": "NORMAL",
              "cantidad_milesimas": 1000, "rol": "ITEM", "foto_url": "/api/productos/3/foto?v=ab12cd34" }],
  "texto_propuesto": "¡Oferta! 2 Yogures Tregar 900ml a $3.500\n2 Tregar Yogur Bebible 900ml por $3.500.\nVálido del 18/12 al 20/12." }
```
- `precio_*`, `cantidad_minima`, `descuento_*`: `null` cuando no aplican al tipo (igual que `GET /api/ofertas/{id}`). `precio_normal_centavos`/`precio_oferta_centavos` salen de la evaluación ya existente (por juego).
- `foto_url`: `null` sin foto o producto dado de baja (nombre «Producto dado de baja»). La foto se pide con la ruta existente `GET /api/productos/{id}/foto`.
- `publicada_en`: `null` o la última vez marcada. Eventos de WebSocket: ninguno.

## Pantalla diferida
- «Publicar» dentro de Ofertas (Dueño): selector de formato **Posteo 1080×1350** / **Estado 1080×1920** (RF-73) y de plantilla (oferta única, combo, grilla, fin de semana; hueco 5: variantes de dibujo a definir en el diseño), vista previa en canvas con nombre del comercio, foto sin fondo o plantilla sin foto, precio y `vigencia_texto`; texto editable con `texto_propuesto`; botones «Copiar imagen», «Copiar texto», «Abrir WhatsApp Web» (`https://web.whatsapp.com`, lo abre el navegador/Tauri, nunca el backend). Al copiar o abrir WhatsApp Web, llama a `POST …/publicada`; muestra «Publicada el dd/mm hh:mm» (Buenos Aires).
- Avisos: oferta en BORRADOR o no vigente («Esta oferta todavía no se aplica en caja»); FINALIZADA: se puede redibujar pero no marcar (409); sin portapapeles; sin internet solo falla WhatsApp Web (dibujar y copiar andan offline). Mouse/táctil (ADR 0028); teclas: ninguna.
- Falta probar en pantalla: HU-11 `@PC-5` «Publicar una oferta desde la PC» (imagen y texto al portapapeles en ese orden y WhatsApp Web abierto) y HU-22 `@PC-5` «Oferta en formato Estado» (imagen 1080×1920 con foto, precio y vigencia). Sin CP de PC-5 (CP-27 es AND-3).

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestTextoPropuesto` | tabla: PRECIO; CANTIDAD (ejemplo HU-11); COMBO 2 y 3 ítems con cantidad >1; CRUZADA en pesos y en % (12,5 %) con complemento pesable 100 g y 1,5 kg; precio con centavos `$1.250,50`; producto dado de baja | RF-57, RF-73, HU-11, HU-22 (texto) | `dominio/publicacion_test.go` |
| `TestTextoVigencia` | tabla: varios días; mismo día → «solo el»; fin 23:59:59.999 BA y fin 00:00 BA → mismo último día; inicio 23:00 BA del día anterior en UTC → día BA (no UTC); cruce de año | RF-57 | `dominio/publicacion_test.go` |
| `TestPublicacion_DatosEnCadaEstado` | integración SQLite: BORRADOR, ACTIVA y FINALIZADA se leen; ítems con `foto_url` del falso y `nil` sin foto | RF-57, RF-73 | `servicio/publicacion_test.go` |
| `TestMarcarPublicada` | integración: guarda la última fecha (reloj fijo, dos llamadas); no cambia `updated_at`, `estado` ni otro campo; FINALIZADA → `oferta_finalizada` y `publicada_en` intacta; inexistente → `no_existe` | RF-57 (CU-04 p.5) | `servicio/publicacion_test.go` |
| `TestRun_PublicacionOferta` | HTTP real: crea la oferta de HU-11, sube foto PNG, GET 200 con el JSON del contrato (centavos, `texto_propuesto`, `foto_url`), POST 200 dos veces, finalizar → POST 409 y GET 200; 404 y 400 con sus mensajes | RF-57, RF-73, @PC-5 HU-11/HU-22 (parte backend) | `cmd/server/ofertas_publicacion_test.go` |
| `TestPermisos_RutasPublicacion` | permisos: Cajero 403 `sin_permiso`, Dueño 200; `TestPermisos_TodosLosPatronesClasificados` sigue verde | RN-21 (rol) | `shared/permisos/publicacion_test.go` |

Todas citan `// RF-57` y `// RF-73` y fallan antes de implementar.

## Verificación
- `make test` y `make lint`. e2e: no aplica (modo backend; rutas nuevas, sin cambios en rutas ni respuestas existentes).
- Criterio para el Dueño: con `make dev`, `GET /api/ofertas/{id}/publicacion` devuelve el texto y la vigencia en hora argentina. [Persona]: no aplica.

## Decisiones
- ADR: no hace falta (sin dependencias, sin migración, sin red). Propuestas al maestro: ninguna.
- Huecos 1–7 con la opción conservadora: texto por plantilla; `imagen_path` NULL; POST explícito, última fecha, sin PIN; cualquier estado salvo FINALIZADA para marcar; plantillas grilla y fin de semana = diseño; sin logo (nombre del comercio); fechas `dd/mm`.

## Revisores previstos
revisor-alcance, verificador, revisor-datos (UPDATE sobre `oferta`, repositorio), revisor-dinero (formato de importes y descuento en el texto), revisor-seguridad (`shared/permisos`, `cmd/server`). Riesgo: **normal** (sin dinero calculado, estados, outbox ni migración).

## Fuera de alcance
- Dibujo, portapapeles y WhatsApp Web (pantalla); texto con IA (T-PC6-09); Web Share y CP-27 (AND-3); fotos y quitar fondo (T-PC5-04; acá solo se leen `foto_path` y la ruta de foto, que ya existen); carteles A4 (T-PC5-03); exponer `publicada_en` en `GET /api/ofertas` (cambiaría una respuesta existente; puede sumarse con la pantalla).

## Riesgos
- Carrera publicar/finalizar: se serializa en la transacción de escritura; si igual llegara el ABORT del trigger, sale 500 (no se oculta).
- Conflicto con T-PC5-03 en `rutas.go`/`permisos/rutas.go`/`main.go`: cambios de una línea, merge trivial.
- Descartado: agregar `publicada_en` a `columnas`/`leer()` (toca código compartido con T-PC5-03); migración nueva o trigger editado (prohibido y no necesario); puerto de comercio (la ruta de configuración ya lo da).

## Plan de pantalla (modo frontend)
Estado: **aprobado** (Dueño delegado, 2026-12-17; modal adelantado a la tanda A en `components/publicar/`). Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`, renders en `almacen/render/`), con las decisiones de `diseno.md`. Sin dependencias nuevas ni teclas (ayuda `H` sin cambios). Dinero en centavos enteros, formateado solo con `formatearPantalla` (`lib/dinero`). Todo con mouse y táctil (ADR 0028). La propuesta 0051 (v3.14) no cambia nada de RF-57/RF-73.

### Estados → dibujo
| Estado | Dibujo |
| :--- | :--- |
| Un producto, Posteo (inicial; «Oferta única» elegida, Combo y Grilla deshabilitadas) | `Publicar` + pieza `PiezaUnicaPosteo` |
| Estado 1080×1920 (HU-22) | `PublicarEstado` + `PiezaUnicaEstado` |
| Dos o más productos («Combo» elegida, «Oferta única» deshabilitada) | `PublicarCombo` + `PiezaComboPosteo` / `PiezaComboEstado` |
| Grilla (hasta 4, de a 2) | `PiezaGrillaPosteo` / `PiezaGrillaEstado` |
| Fin de semana (siempre disponible) | `PiezaFindePosteo` / `PiezaFindeEstado` |
| Sin foto (o la foto no carga) | `PiezaSinFotoPosteo` (en Estado, la misma regla sobre `PiezaUnicaEstado`) |
| Copiado + «✓ Publicada el dd/mm hh:mm» | `PublicarCopiado` |
| BORRADOR o `vigente: false`: «Esta oferta no está vigente.» | `PublicarBorrador` |
| FINALIZADA (al abrir o 409 al marcar): «Esta oferta ya terminó.», sin «Publicada» | `PublicarFinalizada` |
| Falla el portapapeles: «No se pudo copiar la imagen.» | `PublicarSinPortapapeles` |
| Sin internet: «WhatsApp Web no abre sin internet.», botón deshabilitado, copiar anda | `PublicarSinInternet` |
| Falla `GET …/publicacion`: «No se pudo cargar la oferta.» + «Reintentar», pie deshabilitado | `PublicarNoCarga` |
| Botón «Publicar» en filas Vigente y en la cabecera de la ficha | `Ofertas`, `OfertaGuardada` (los dibuja T-PC5-01) |

### Tanda A — sin la zona `pantalla-ofertas`
| Archivo | Cambio |
| :--- | :--- |
| `backend/internal/ofertas/dominio/publicacion.go` | `TextoPropuesto` = `"¡Oferta! " + titulo + "\n" + TextoVigencia(...)` (decisión 3 del Dueño). Se borran `nombreItem`, `textosItems` y `textoItem` (quedan sin uso: staticcheck U1000); `decimal`, `textoPesable` y `FormatearPorcentaje` siguen (los usan `cartel.go`, `presentacion.go` y `servicio/ofertas.go`). |
| `backend/internal/ofertas/dominio/publicacion_test.go` | `TestTextoPropuesto`: cada caso esperado pasa a dos líneas (los 9 casos quedan: prueban que el tipo ya no cambia el texto). |
| `backend/internal/ofertas/servicio/publicacion_test.go` | `textoYogures` (l. 49) y el prefijo de CRUZADA (l. 105) al texto nuevo. |
| `backend/cmd/server/ofertas_publicacion_test.go` | `TestRun_PublicacionOferta` (l. 118): `"¡Oferta! 2 Yogures Tregar 900ml a $3.500\nVálido del 18/12 al 20/12."`. El ejemplo del «Contrato de la API» de arriba queda reemplazado por este texto. |
| `frontend/src/lib/publicacionApi.ts` | `crearClientePublicacion(api)`: `obtener(id)` → `Publicacion` en camelCase (todos los campos del contrato, ítems con `fotoUrl`) y `marcarPublicada(id)` → `{ ofertaId, publicadaEn }`. Errores con `ErrorApi` (el 409 conserva `codigo` `oferta_finalizada`). Nunca reintenta. Nombre del comercio: se reusa `crearClienteConfiguracion(api).obtener()` → `comercio.valores.nombre_fantasia`. |
| `frontend/src/lib/fixtures/publicacion.json` | Salida copiada de lo que afirma `TestRun_PublicacionOferta` (cita la prueba Go). |
| `frontend/src/lib/publicar/plantillas.ts` | `plantillasDisponibles(nItems)` (1 → Oferta única y Fin de semana; ≥ 2 → Combo, Grilla y Fin de semana; las otras deshabilitadas, no ocultas) y `plantillaInicial(nItems)`. |
| `frontend/src/lib/publicar/textos.ts` | `tituloPieza(p)` (decisión 6: un ítem → cantidad + producto: CANTIDAD `"{cantidad_minima} {nombre}"`, PRECIO nombre o «250 g de X» / «1,5 kg de X»; varios → `titulo`). `rotuloItem(it)` (`"Hamburguesas x4"`, «200 g de Salame Milán», cantidad 1 → nombre, como `PiezaCombo`/`PiezaGrilla`). `vigenciaPieza(t)` (sin el punto final, como la banda del dibujo). `ahorro(p)` = `precioNormal − precioOferta` entero, `null` si ≤ 0 (sin «Antes» ni «Ahorrás»). `textoPublicada(iso)` → «Publicada el 15/12 10:20» con `Intl` en America/Argentina/Buenos_Aires. `avisoEstado(p)` → «Esta oferta ya terminó.» / «Esta oferta no está vigente.» / null. |
| `frontend/src/lib/publicar/ajuste.ts` | `ajustarTexto(texto, anchoMax, tamMax, tamMin, medir)` → `{ tam, lineas }`: achica la letra hasta que entre en ≤ 2 líneas (decisión 7); al mínimo corta con «…». `medir` se inyecta (en Vitest, uno falso). |
| `frontend/src/lib/publicar/pieza.ts` | `armarPieza(datos, formato, plantilla, medir)` → lista pura de operaciones (`rect`, `circulo`, `curva`, `texto`, `foto`, `tachado`) en coordenadas 1080×1350 o 1080×1920, con las medidas de los `.dc.html`. `ZONAS_ESTADO` = 230 arriba y 270 abajo (decisión 8). Combo: ítems en fila con «+»; Grilla: hasta 4 tarjetas de a 2; Fin de semana: la misma pieza (única o combo) con su paleta y el rótulo «FIN DE SEMANA»; sin foto: el nombre grande en el círculo. |
| `frontend/src/lib/publicar/paleta.ts` | Colores de las piezas sacados de los dibujos (`#123F33`, `#FFD34D`, `#FFF8E8`, `#D8412F`, bordó `#6E1B34`, `#F08A4B`…). Excepción a «solo tokens»: es la imagen exportada, no la interfaz (anotar en ESTADO). |
| `frontend/src/lib/publicar/lienzo.ts` | Ejecutor fino: pinta las operaciones en un `CanvasRenderingContext2D`, espera `document.fonts.load` de Inter (incluida, ADR 0076) y carga las fotos de `fotoUrl` (mismo origen; CSP `img-src 'self'` alcanza). Foto que falla → se redibuja sin foto. `aPng(canvas)` con `toBlob('image/png')`. Sin lógica: se prueba en Playwright. |
| `frontend/src/lib/publicar/portapapeles.ts` | `copiarImagen(blob)` (`ClipboardItem` `image/png`) y `copiarTexto(t)`; sin `navigator.clipboard`/`ClipboardItem` o con rechazo → `false`. `hayInternet()` + suscripción a `online`/`offline` (inyectables). |

**Vitest (tanda A, fallan primero):** `publicacionApi.test.ts` (forma exacta del fixture, `null` en `precio_*`/`foto_url`/`publicada_en`, ruta y método de los dos pedidos, 409 con su código); `publicar/plantillas.test.ts` (1, 2, 4 y 5 ítems); `publicar/textos.test.ts` (HU-11: «2 Tregar Yogur Bebible 900ml», combo con título, pesable 250 g y 1,5 kg, rótulos «x4», vigencia «Válido solo el 20/12», ahorro $700 = 70000 y `null` con normal ≤ oferta, `$1.250,50`, «Publicada el 15/12 10:20» y cruce de medianoche `2026-12-16T02:30Z` → «15/12 23:30», los tres avisos por estado); `publicar/ajuste.test.ts` (entra en 1 línea, baja a 2, llega al mínimo y corta); `publicar/pieza.test.ts` (HU-22: Estado mide 1080×1920 y trae `foto`, el precio «$3.500» y la vigencia, todo fuera de las zonas 230/270; Posteo 1080×1350; sin foto → sin operación `foto` y nombre grande; Grilla con 5 ítems → 4 tarjetas; Fin de semana → rótulo y paleta bordó); `publicar/portapapeles.test.ts` (sin API → `false`, rechazo → `false`, eventos de red). Go: las tres pruebas de arriba, con `// RF-57 RF-73`.

### Tanda B — con la zona `pantalla-ofertas` (cuando T-PC5-01 la suelte)
| Archivo | Cambio |
| :--- | :--- |
| `frontend/src/components/publicar/ModalPublicar.svelte` (carpeta propia, no `components/ofertas/`) | `MarcoModal` 1100×700 (guía §2.3), título «Publicar · <título>» («Publicar» si no cargó). Izquierda: «FORMATO» con `Segmentado` (Posteo / Estado) y «PLANTILLA» con los 4 botones de opción de `CartelImprimir` (ícono + nombre, 56 px). Centro: panel `superficie-2` con el `<canvas>` 1080×N escalado por CSS. Derecha: «TEXTO», `textarea` que arranca con `textoPropuesto`. Arriba del cuerpo, `AvisoGestion` (aviso / error; NoCarga con «Reintentar»). Pie: `Insignia` éxito «✓ Publicada el …» a la izquierda; «Copiar imagen», «Copiar texto» (pasan a «✓ Imagen copiada» / «✓ Texto copiado») y «Abrir WhatsApp Web» (`<a href="https://web.whatsapp.com" target="_blank" rel="noopener noreferrer">` con forma de botón primario `marca`, como los enlaces `wa.me` de Clientes; nunca el backend). |
| (lógica del modal) | Al copiar o abrir WhatsApp Web con éxito, y si no es FINALIZADA: `marcarPublicada` (uno en vuelo); su `publicadaEn` actualiza la insignia. 409 `oferta_finalizada` → aviso «Esta oferta ya terminó.», sin insignia y sin el mensaje del 409. Al abrir, `publicadaEn` previo ya muestra la insignia (salvo FINALIZADA). Cambiar formato o plantilla vuelve «Copiar imagen»; editar el texto vuelve «Copiar texto». Sin internet: el enlace queda como botón deshabilitado. |
| `frontend/src/views/Ofertas*.svelte` / `components/ofertas/…` (de T-PC5-01) | Solo abrir el modal: «Publicar» en cada fila Vigente y en la cabecera de la ficha (decisión 1 del Dueño); recibe `ofertaId` y `onCerrar`. |
| `frontend/e2e/publicar.spec.ts` (nuevo) | Ver abajo. Crea por API un producto con foto PNG (`POST /api/productos/{id}/foto`) y la oferta de HU-11 activa; `context.route('https://web.whatsapp.com/**')` responde un stub (ningún pedido sale a internet). |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md` | F6: entrada visible; se saca T-PC5-02 de pendientes. |

**Playwright (`e2e/publicar.spec.ts`, `@PC-5`):**
1. **HU-11 «Publicar una oferta desde la PC».** Espía (`addInitScript`) sobre `clipboard.write`/`writeText` que registra el orden: clic en «Copiar imagen», «Copiar texto» y «Abrir WhatsApp Web» → registro `['image/png', 'text/plain']`, el PNG leído con `clipboard.read()` mide 1080×1350, el texto pegado es el del `textarea`, se abre una página `https://web.whatsapp.com/`, sale `POST …/publicada` y se ve «✓ Publicada el …»; `GET …/publicacion` trae `publicada_en`. Captura `PublicarCopiado`.
2. **HU-22 «Oferta en formato Estado».** «Estado» → canvas 1080×1920, se pidió la foto del producto y «Copiar imagen» deja un PNG 1080×1920. Captura `PublicarEstado`.
3. Combo de 2 productos (uno sin foto): «Combo» elegida y «Oferta única» deshabilitada; Grilla y Fin de semana dibujan (`PublicarCombo`).
4. Avisos: oferta finalizada por API antes de abrir → «Esta oferta ya terminó.», copiar anda y no sale insignia (`PublicarFinalizada`); finalizarla con el modal abierto → el POST da 409 y se ve el mismo aviso; `page.route` con `vigente: false` → «Esta oferta no está vigente.» (`PublicarBorrador`); `clipboard.write` que rechaza → «No se pudo copiar la imagen.» y no sale POST (`PublicarSinPortapapeles`); `navigator.onLine = false` + evento `offline` → aviso y botón deshabilitado, copiar sigue (`PublicarSinInternet`); 500 en el GET → «No se pudo cargar la oferta.», «Reintentar» lo carga (`PublicarNoCarga`).
5. Cajero: sin «Publicar» (la ruta da 403, ya probado en Go).

**Comparación de diseño:** capturas 1366×768 de los 9 `Publicar*` y PNG exportados de las 9 `Pieza*` (Posteo y Estado de cada plantilla, sin foto), al lado de su dibujo en `../pos-rediseno/almacen/project/` (renders en `almacen/render/`); comparador `disenador` (trabajo C).

### Diferencias dibujo ↔ contrato, para decidir
1. Las piezas dibujan ilustraciones; la app pone la foto real (o la pieza sin foto). Recomiendo aceptar.
2. La banda dice «Válido del 18/12 al 20/12» y `vigencia_texto` trae punto final: la pieza lo saca (`vigenciaPieza`). El texto editable conserva el punto.
3. El nombre del dibujo es «900 ml» y el de la API «900ml»: se usa el de la API tal cual.
4. Combo o Grilla con un producto sin foto no tienen dibujo: propongo el nombre en el círculo o la tarjeta, como `PiezaSinFotoPosteo`.
5. Más de 4 productos: Grilla dibuja los 4 primeros y Combo los pone en fila achicando el círculo (sin dibujo de 3 o más).
6. «Fin de semana» en Almacén es bordó y naranja, no negro como decía la decisión 5 de `diseno.md`: manda el dibujo.
7. Sin dibujo para «No se pudo copiar el texto.», para el POST que falla por red (propongo: ningún aviso, la copia ya se hizo) ni para «cargando» (cuerpo vacío y pie deshabilitado, como NoCarga sin aviso).
8. El botón «Publicar» de la lista solo existe en filas Vigente: los avisos de borrador y finalizada aparecen solo si la oferta cambió desde que se cargó la lista (o en la ficha).

### Revisores previstos
revisor-alcance, revisor-caja (todo diff visible de `frontend/src/`: tokens y la excepción de `paleta.ts`), revisor-dinero (`ahorro` y formato de importes en la pieza), revisor-seguridad (enlace externo con `noopener`, portapapeles, nada sale del backend), verificador, `disenador` trabajo C (comparación lado a lado). Riesgo: **normal**.

### Riesgos
- Tauri 2 (WebKitGTK) con `permissions: []`: `ClipboardItem` con PNG y `target="_blank"` pueden no andar. Se prueba en Chromium; en Tauri queda como [Persona] al instalar. Si falla, el aviso de portapapeles cubre la imagen; abrir enlaces es el mismo camino que `wa.me` de Clientes.
- `navigator.onLine` dice «con red», no «con internet»: con LAN sin salida el botón queda habilitado y WhatsApp Web no carga en su pestaña.
- Choque con T-PC5-01 (zona) y T-PC5-03 (carteles, también en Ofertas): el modal vive en `components/publicar/` y en Ofertas solo se agregan los botones.
- Si T-PC5-01 tarda, el modal se puede adelantar a la tanda A (carpeta propia) y probar con `svelte/server`; los e2e esperan a los botones.
- Descartado: dibujar en el backend o subir la imagen (decisión del plan, `imagen_path` vacío); librería de canvas o de portapapeles (stack fijo); plugin `opener` de Tauri (necesita ADR y permisos IPC).

### Fuera de alcance
Texto con IA (T-PC6-09); Web Share y CP-27 (AND-3); «Guardar imagen» y logo (a ideas); fotos y quitar fondo (T-PC5-04); carteles (T-PC5-03); la lista y la ficha de Ofertas (T-PC5-01, salvo los dos botones).

### Elecciones del Dueño delegado (2026-12-17)
1 foto real; 2 pieza sin punto final, texto editable tal cual; 3 nombre de la API tal cual; 4 nombre en el círculo/tarjeta (captura para el Dueño); 5 Grilla 4 primeros, Combo en fila con círculo achicado y nombres con `ajustarTexto`, sin recortar (captura de 3+ para el Dueño); 6 manda el dibujo Almacén (bordó y naranja); 7 «No se pudo copiar el texto.» con el aviso de error de SinPortapapeles; POST que falla por red: sin aviso y sin insignia; cargando: cuerpo vacío y pie deshabilitado; 8 botón solo en filas Vigente.
