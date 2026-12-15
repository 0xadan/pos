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
