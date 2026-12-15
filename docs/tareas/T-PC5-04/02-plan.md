# Plan — T-PC5-04 Fotos de productos desde la PC

Estado: **aprobado** (Dueño delegado, 2026-12-15, con los cambios de la Parada 1)

## Resumen (lo que ve el Dueño)
Cada producto puede tener una foto: se sube un JPG o PNG (desde un archivo o sacada con la webcam, que el navegador manda igual), se ve en la ficha y en los botones de pesables, se reemplaza o se quita. Con un botón aparte, la IA le quita el fondo; si falla, no hay clave o la IA está apagada, queda la foto original. Las fotos se guardan en `<POS_DIR_DATOS>/fotos/` y **no entran en el backup** (limitación anotada en el ADR). Se prueba con Go (adaptador falso y `httptest`), sin pantalla (modo backend).

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0038_producto_foto.sql` (reservada) | nuevo | `ALTER TABLE producto ADD COLUMN foto_path TEXT CHECK (...)` |
| `backend/migrations/producto_foto_test.go` | nuevo | CHECK de `foto_path` y que las filas viejas quedan en NULL |
| `backend/internal/catalogo/dominio/foto.go` (+`_test`) | nuevo | `ValidarFoto(b) (Foto, error)`: tope 5 MiB, firma JPEG/PNG, `image.DecodeConfig` (lado 1–4096) y recién después `image.Decode`; `NombreFoto(id, b, formato)`; errores `*Error` |
| `backend/internal/catalogo/dominio/producto.go` | modif. | `Producto.FotoPath *string` (fuera de `DatosProducto`: `PUT` no la toca) |
| `backend/internal/catalogo/servicio/fotos.go` (+`_test`) | nuevo | `GuardarFoto`, `QuitarFoto`, `LeerFoto`, `ReemplazarFotoSi`; puerto `ArchivosFoto`; mutex de fotos (una a la vez: acota RAM) |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | puerto `ArchivosFoto` en el servicio, `ProductoPanel.FotoPath`, métodos del repo `FijarFoto` |
| `backend/internal/catalogo/adaptadores/fotos/disco.go` (+`_test`) | nuevo | adaptador de disco: escritura atómica (temporal + `fsync` + `rename`, 0600, carpeta 0700), leer, borrar; rechaza nombres fuera del patrón |
| `backend/internal/catalogo/adaptadores/sqlite/productos.go` | modif. | `foto_path` en `columnasProducto` y `selectProductoPanel`; `FijarFoto(id, anterior, nuevo)` con comparación (CAS) |
| `backend/internal/catalogo/adaptadores/http/fotos.go` (+`fotos_test.go`) | nuevo | `POST`/`GET`/`DELETE /api/productos/{id}/foto`; cuerpo binario con `MaxBytesReader` propio (no `LeerJSON`) |
| `backend/internal/catalogo/adaptadores/http/productos.go`, `rutas.go` | modif. | `foto_url` en el JSON del producto; registrar rutas |
| `backend/internal/pos/dominio` (ProductoPanel), `pos/adaptadores/catalogo/adaptador.go`, `pos/adaptadores/http` (panel) | modif. | `foto_url` en `GET /api/caja/panel` (RF-63 «foto opcional») |
| `backend/internal/compras_ia/dominio/llm.go`, `foto.go` (+`_test`) | modif./nuevo | método `QuitarFondo` en el puerto `LLM`; `ValidarFotoSinFondo` (PNG, lado ≤ 4096, al menos un píxel con alfa < 255) |
| `backend/internal/compras_ia/adaptadores/gemini/fondo.go` (+`fondo_test.go`) | nuevo | pedido Interactions con imagen y `response_format` PNG transparente; lee ≤ 16 MiB; sin reintentos ni redirecciones |
| `backend/internal/compras_ia/adaptadores/falso/falso.go` (+`_test`) | modif. | `QuitarFondo` determinista: decodifica y devuelve PNG NRGBA con el borde de 1 px en alfa 0; `ResponderFondo` programable |
| `backend/internal/compras_ia/servicio/fondo.go` (+`_test`), `config.go` | nuevo/modif. | `QuitarFondo(ctx, productoID)`: flag → clave → foto → LLM (45 s) → validar → `ReemplazarFotoSi`; `modelo_imagen` **opcional** en `ia.json` |
| `backend/internal/compras_ia/adaptadores/catalogo/lector.go` | modif. | puente `FotosCatalogo` hacia el servicio del catálogo; traduce sus errores a sentinelas de compras_ia |
| `backend/internal/compras_ia/adaptadores/http/fondo.go` (+`_test`), `rutas.go` | nuevo/modif. | `POST /api/productos/{id}/foto/quitar-fondo` |
| `backend/internal/shared/permisos/rutas.go` | modif. | las 4 rutas en `Permitidas` (H5) |
| `backend/cmd/server/main.go`, `llmclave.go` (+`fotos_test.go`) | modif./nuevo | carpeta `<DirDatos>/fotos` (0700) al arrancar; cablear disco, puente y `ModeloImagen`; prueba con `POS_LLM=falso` |
| `config/ia.json` | modif. | `"modelo_imagen": "gemini-nano-banana-3"` |
| F6: `CHANGELOG.md`, `docs/decisiones/0053-fotos-producto.md`, línea «Red» de `CLAUDE.md`, `docs/ideas.md` (respaldo OFF, H1), `docs/tareas/FRONTEND-PENDIENTE.md` (F7) | modif./nuevo | cierre |

## Diseño
- **Módulos:** `catalogo` es dueño de la foto (columna, archivo, validación de entrada, rutas de subida/lectura/baja). `compras_ia` orquesta quitar fondo (como pide el análisis) y habla con el catálogo por el puente `adaptadores/catalogo` (ya existe para la categorización). `pos` solo agrega `foto_url` al panel.
- **Puertos:** `compras_ia/dominio.LLM` suma `QuitarFondo(ctx, clave, ImagenEntrada{MimeType, Datos}) ([]byte, error)` con las sentinelas `ErrLLM*` de siempre; real `gemini` (`store:false`, clave solo en `x-goog-api-key`, `Api-Revision`, `model = modelo_imagen`, `input = [texto fijo, {type:image, mime_type, data base64}]`, `response_format {type:image, mime_type:image/png, background:transparent}`; toma el primer `content` `image` de `steps[model_output]`) y `falso`. `catalogo/servicio.ArchivosFoto` (Escribir/Leer/Borrar por nombre) con adaptador de disco; en pruebas, el mismo adaptador sobre `t.TempDir()`.
- **Subida (orden):** validar en memoria → escribir archivo nuevo `p<id>-<sha256[:16]>.<jpg|png>` (nombre del servidor, nunca del cliente) → tx `UPDATE producto SET foto_path` → después del commit, borrar el archivo anterior si cambió de nombre. Si la tx falla, se borra el nuevo. Fallo al borrar el viejo: `Warn` y queda huérfano (no rompe). Se guarda tal cual (sin redimensionar, H3). `Content-Type` del pedido se ignora: manda la firma.
- **Quitar fondo:** acción explícita (H6), sin outbox ni reintentos (H8). Lee la foto actual y su `foto_path`, llama al LLM con plazo propio `PlazoQuitarFondo = 45 s`, valida la salida y guarda con `ReemplazarFotoSi(id, fotoAnterior, png)`: si otra subida cambió la foto en el medio, 409 y se descarta el PNG. Cualquier error deja la original intacta.
- **Config:** `modelo_imagen` opcional (falta → `gemini-nano-banana-3`): `CargarConfig` es estricta y las copias de producción en `/var/lib/pos/config/ia.json` no lo tienen; vacío → error al arrancar.
- **Datos:** migración `0038`: `foto_path TEXT CHECK (foto_path IS NULL OR (length(foto_path) BETWEEN 8 AND 48 AND foto_path GLOB 'p[0-9]*-*' AND foto_path NOT GLOB '*[^a-z0-9.-]*' AND (foto_path GLOB '*.jpg' OR foto_path GLOB '*.png')))`. 7.2 ya define `foto_path` (string): sin ADR de datos. Ruta relativa a la carpeta de fotos.
- **Estados / outbox:** no aplica. **Auditoría/PIN:** no (no es RN-21, H5).
- **Frontend:** diferido (ver «Pantalla diferida»). Carriles: reservar 1 migración y 1 ADR; sin zonas calientes (`pantalla-catalogo` queda para la pantalla).

## Contrato de la API
Todas exigen sesión de dispositivo (cookie `pos_sesion`) y `Host`/`Origin` propios (ADR 0003). Errores con el formato `{"error":{"codigo","mensaje"}}`. Permiso: Dueño y Cajero (igual que `PUT /api/productos/{id}`), sin PIN ni auditoría.

| Ruta | Pide | Devuelve | Errores (código y mensaje) |
| :--- | :--- | :--- | :--- |
| `POST /api/productos/{id}/foto` | Cuerpo binario: los bytes del JPG o PNG (`fetch(url, {method:'POST', body: blob})`). La webcam manda el `canvas.toBlob('image/jpeg')` por acá | `200 {"foto_url":"/api/productos/12/foto?v=ab12cd34ef567890","formato":"jpeg","ancho":1280,"alto":720}`. Reemplaza la foto anterior | `400 datos_invalidos` «El id no es válido.» · `404 no_existe` «Eso no existe.» · `413 foto_muy_grande` «La foto pesa más de 5 MB. Elegí una más liviana.» · `400 foto_invalida` «La imagen no se pudo leer. Usá una foto JPG o PNG.» (vacío, otra firma, WebP, corrupta) · `400 foto_dimensiones` «La foto es muy grande: hasta 4096 píxeles por lado.» · `500 foto_no_guardada` «No se pudo guardar la foto. Probá de nuevo.» |
| `GET /api/productos/{id}/foto` | (`?v=` se ignora; sirve para refrescar la caché) | `200` bytes con `Content-Type: image/jpeg` o `image/png` fijo según la extensión guardada, `X-Content-Type-Options: nosniff`, `Cache-Control: no-cache`, `ETag` = hash; `304` con `If-None-Match` | `404 no_existe` · `404 sin_foto` «El producto no tiene foto.» (también si el archivo falta en disco, p. ej. después de restaurar un backup) |
| `DELETE /api/productos/{id}/foto` | — | `204`. Solo pone `foto_path` en NULL; el archivo queda en disco (C1). Sin foto también `204` (idempotente) | `404 no_existe` · `500 error_interno` «Algo falló. Probá de nuevo.» |
| `POST /api/productos/{id}/foto/quitar-fondo` | Sin cuerpo | `200 {"foto_url":"…?v=…","formato":"png","ancho":…,"alto":…}` (la foto pasa a PNG con transparencia; puede tardar hasta 45 s) | `404 no_existe` · `409 sin_foto` «Primero cargá una foto.» · `409 ia_desactivada` «La IA está desactivada.» · `409 ia_sin_clave` «Falta cargar la clave de la IA.» / «Volvé a cargar la clave de la IA.» (dañada) · `502 ia_clave_rechazada` «La IA rechazó la clave. Revisala en Configuración.» · `503 ia_no_disponible` «No se pudo conectar con la IA. Probá más tarde.» (también plazo vencido) · `502 ia_respuesta_invalida` «La IA contestó algo que no se entendió. Probá de nuevo.» (incluye salida sin transparencia o > 4096) · `409 foto_cambio` «La foto cambió mientras se quitaba el fondo. Probá de nuevo.» · `409 quitando_fondo` «Ya se está quitando el fondo de esta foto.» · `409 ya_sin_fondo` «Esta foto ya no tiene fondo.» (PNG vigente con algún píxel transparente; no llama a la IA) |

- Cambios a respuestas existentes: `foto_url` (`string` o `null`) en el producto de `GET/POST/PUT /api/productos…` y en cada botón de `GET /api/caja/panel`.
- Eventos de WebSocket: ninguno.

## Pantalla diferida (solo en modo backend)
- Ficha del producto (Gestión de productos): miniatura, «Subir foto» (selector de archivo `.jpg,.png`), «Sacar con la webcam» (`getUserMedia` → canvas → JPEG → misma subida), «Quitar fondo» (con espera de hasta 45 s y aviso de que la foto se manda a Google), «Quitar foto»; vista antes/después; mensajes de error del contrato (incluidos `quitando_fondo` y `ya_sin_fondo`: botón deshabilitado mientras espera o si ya no tiene fondo).
- Panel de pesables (RF-63): foto opcional en el botón, con `foto_url`; sin foto, el botón como hoy.
- Sin escenarios `@PC-5` propios; no hay teclas nuevas.

## Plan de pruebas
(Lo completa `qa-pruebas`; tandas previstas. Todas citan `// RF-56`.)
| Tanda | Prueba | Cubre |
| :--- | :--- | :--- |
| dominio | `TestValidarFoto` (tabla: JPEG y PNG válidos, JPEG de canvas 640×480 «webcam», vacío, WebP, GIF, firma JPEG con cuerpo corrupto, 4097 px, 5 MiB + 1) · `TestNombreFoto` · `TestValidarFotoSinFondo` (PNG con alfa, opaco, JPEG, 4097 px) | RF-56 validación |
| dominio | `TestFalsoQuitarFondo` (determinista, deja píxeles transparentes) · `TestCargarConfigModeloImagen` (falta → defecto, vacío → error) | RF-56, RNF-08 |
| integración | `TestMigracionFotoPath` (CHECK) · `TestDiscoEscrituraAtomica` · `TestGuardarFotoNoBorraAnterior` · `TestMismaFotoTxFallidaConservaVigente` · `TestRecodificaSinEXIFYOrientacion` (JPEG con orientación 6 → se guarda derecho y sin APP1) · `TestQuitarFotoIdempotente` | RF-56, H9 |
| integración | `TestGeminiQuitarFondo` con `httptest` (pedido: cabeceras, `store:false`, imagen base64, `response_format`; respuesta OK, 401/403, 400 `API_KEY_INVALID`, 500, 3xx, > 16 MiB, sin imagen, base64 roto; clave nunca en logs ni URL) | RF-56, RNF-04/07 |
| integración | `TestServicioQuitarFondo` (OK, IA apagada, sin clave, clave dañada, sin foto, error del LLM deja la original, `foto_cambio` por subida concurrente, `quitando_fondo` con una llamada en vuelo, `ya_sin_fondo` sin llamar al LLM, cliente cancelado igual guarda, plazo 45 s) | RF-56, H4/H8 |
| integración | HTTP de las 4 rutas: subida «desde archivo» (PNG) y «desde webcam» (JPEG de canvas), GET con `Content-Type`/`nosniff`/`ETag`/304, DELETE, quitar-fondo con el falso → GET devuelve PNG con transparencia; cada error de la tabla; `foto_url` en producto y panel; Cajero puede (permisos) | RF-56, RF-63, ADR 0052 |
| integración | `cmd/server` con `POS_LLM=falso`: arranca, crea `fotos/`, sube y quita el fondo de punta a punta; `ia.json` sin `modelo_imagen` arranca | RF-56 |

## Verificación
- `make test`, `make lint`. `make test-e2e` entera: **sí aplica** (cambia la respuesta de `GET /api/productos` y `GET /api/caja/panel`).
- Criterio manual: ninguno (pantalla diferida; no se prueba Gemini real).

## Decisiones
- ADR `0053-fotos-producto.md` (reservado): carpeta y nombres, límites (5 MiB, JPEG/PNG, 4096 px, sin redimensionar), fotos **fuera del backup** (ADR 0026 no cambia; al restaurar quedan `sin_foto`), quitar fondo explícito con `modelo_imagen` (pago por imagen, la foto sale a Google), sin reintentos, permisos.
- `CLAUDE.md` «Red» y Stack: Gemini recibe la foto solo al pedir «Quitar fondo» (F6).
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna (`image`, `image/jpeg`, `image/png`, `crypto/sha256`).

## Revisores previstos
revisor-alcance, verificador, revisor-datos (migración, repositorio), revisor-seguridad (`cmd/server`, clave, red, archivos), revisor-pruebas (**riesgo alto**: migración), revisor-dinero (toca `internal/pos`, solo para descartar).

## Fuera de alcance
- Respaldo de Open Food Facts (H1 → `docs/ideas.md`). Foto rápida del celular (T-AND3-01). Imagen de oferta (T-PC5-02). Fotos dentro del backup. Redimensionar o WebP.

## Riesgos
- Respuesta real del modelo de imagen no probada (solo `httptest`); se valida la salida y se conserva la original.
- Fotos fuera del backup: se pierden al restaurar en otra PC (documentado; `GET` da `sin_foto`).
- Huérfanos en `fotos/` si se corta la luz entre escribir y confirmar (inofensivos; sin limpieza en esta tarea).
- `fotos/` crece sin limpieza (C1: no se borran archivos; limpieza de huérfanos en `docs/ideas.md`).
- Un Cajero puede pedir «Quitar fondo», que cuesta ~USD 0,034 por imagen (H5 aceptado).
- `ia.json` estricta: `modelo_imagen` obligatorio rompería el arranque en producción → opcional.
- Alternativas descartadas: blob en SQLite (agranda la base y el backup); puerto aparte para fondo (duplica clave/config del LLM); multipart (más código sin ganancia).

## Cambios de la Parada 1 (abogado del diablo, aceptados por el orquestador)
Mandan sobre lo de arriba cuando chocan.
- **C1 No se borran archivos de fotos** (puntos 1 y 5): ni al reemplazar, ni al quitar, ni si falla la tx. Así una restauración de la misma PC (RF-74) encuentra sus fotos y una re-subida idéntica nunca borra la vigente. Los huérfanos se aceptan; su limpieza va a `docs/ideas.md`. Se borra solo el temporal de la escritura atómica. Pruebas: `TestGuardarFotoNoBorraAnterior`, `TestMismaFotoTxFallidaConservaVigente`.
- **C2 Gasto de IA acotado** (punto 2): una sola llamada en vuelo por producto (`409 quitando_fondo` «Ya se está quitando el fondo de esta foto.»); si la foto vigente ya es PNG con transparencia, `409 ya_sin_fondo` «Esta foto ya no tiene fondo.» sin llamar al LLM. Tope diario y «solo Dueño» no entran (serían requisitos nuevos): nota al Dueño.
- **C3 Cancelación** (punto 3): el servicio usa `context.WithoutCancel(ctx)` + `PlazoQuitarFondo` (45 s): si el cliente se va, el resultado igual se guarda.
- **C4 Sin metadatos** (punto 4): al guardar, la foto se **recodifica** con la stdlib (JPEG calidad 90 o PNG) desde la imagen decodificada: se van EXIF/GPS. La salida del LLM también se recodifica como PNG. Sin redimensionar. Prueba: JPEG con segmento APP1 (EXIF) → el guardado no lo tiene.
- **C5 Memoria** (punto 6): tope exacto 4096×4096 = 16.777.216 px (lado ≤ 4096, así el mensaje «hasta 4096 píxeles por lado» es exacto), en la entrada y en la salida del LLM, siempre con `DecodeConfig` antes de `Decode`; un único semáforo de decodificación (`shared` o `catalogo/dominio`, 1 a la vez) que nunca se tiene tomado durante la llamada de red. Error `400 foto_dimensiones` con el mismo mensaje.
- **C6 Config** (punto 7): `modelo_imagen` validado con `^[a-z0-9.-]{1,64}$` al cargar; va solo en el cuerpo JSON; el endpoint sigue siendo el de ADR 0009 (solo `https://`, riesgo ya aceptado).
- **C7 Pruebas sin Gemini real** (punto 8): `make dev` y `frontend/e2e/servidor.sh` ya fijan `POS_LLM=falso`; F6 suma Gemini a «Pruebas automáticas» y «Red» de `CLAUDE.md`.
- **C8 Durabilidad** (punto 9): escritura atómica = temporal + `fsync` + `rename` + `fsync` de la carpeta, antes del `UPDATE`.
- **C9 Orientación** (Dueño delegado, vuelta 2): antes de recodificar un JPEG se aplica su orientación EXIF (parser mínimo de APP1/TIFF con la stdlib, valores 1–8; ilegible = 1). Prueba en `TestRecodificaSinEXIFYOrientacion`.
- ADR: un PNG subido con algún píxel transparente cuenta como «ya sin fondo»; `DELETE` deja el archivo en disco.

Parada 1: APROBADO (Dueño delegado, vuelta 2, 2026-12-15).
