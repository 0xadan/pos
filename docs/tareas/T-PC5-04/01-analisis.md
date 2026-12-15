# Análisis — T-PC5-04 Fotos de productos desde la PC

## Tarea (del plan)
> Archivo o webcam, quitar fondo con el adaptador LLM (falso en pruebas) (RF-56).
> *Acepta:* foto cargada desde archivo y desde webcam, con el fondo quitado por el adaptador falso.

Marcas: ninguna. Modo backend: tiene parte de backend (ver abajo).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-56 | Foto de producto: en PC archivo o webcam (PC-5); quitar fondo con IA; «respaldo de Open Food Facts». Should, OBJ-06 | Solo la mitad PC. El modo «foto rápida» del celular es AND-3 (T-AND3-01) |
| 7.2 PRODUCTO | `string foto_path` (columna aún NO existe: 0002 la deja a la «migración de su etapa»; ningún Go la usa) | Migración nueva que la agrega |
| RNF-07/08 | Puerto LLM con adaptador real y falso; sin pruebas contra el servicio real | Nuevo método en el puerto `dominio.LLM` + `gemini` + `falso` |
| RNF-04, ADR 0009 | Clave Gemini en `secreto` (`llm.clave_api`), `config/ia.json`, `ia_module_enabled`, `POS_LLM` | Reusar tal cual; sin clave → error claro, la foto original queda |
| RF-63 | Botones de pesables muestran «foto opcional» | Solo dejar la foto servible; el botón es pantalla |
| CU-04 / HU-11 | Oferta usa «foto sin fondo»; sin foto → plantilla sin foto o «Tomar foto ahora» | Solo lo consume T-PC5-02 (imagen de oferta); acá se entrega la foto |

### Escenarios de la etapa en curso
- `@PC-5`: ninguno propio. HU-11 `@PC-5` (copiar imagen, aplicar oferta) son de T-PC5-01/02. El único escenario con foto es `@AND-3` (fuera).
- Verificación: pruebas Go citando `RF-56` (archivo y «webcam» = misma subida con `image/jpeg` capturado; el falso quita el fondo).

### Casos de prueba del criterio *Acepta*
- Ningún CP del maestro cubre fotos (CP-14 y CP-27 de OBJ-06 son otros temas). Se prueba con tests propios que citan RF-56.

### Reglas de CLAUDE.md que aplican
- Hexagonal: el puerto LLM no se rompe; el dominio no importa adaptadores; falso en pruebas, nunca Gemini real (`httptest`).
- Secretos: la clave nunca en logs ni URL (ya resuelto en ADR 0009; el cliente nuevo usa el mismo patrón).
- Red: hoy Gemini no figura en la lista de salidas de CLAUDE.md como destino de imágenes; enviar fotos es dato nuevo → actualizar esa línea / ADR.
- Offline primero: sin internet o sin clave se guarda la foto original; quitar fondo es opcional y reintentable.
- Auditoría (RN-21): foto no es acción sensible; no pide PIN (hueco 5).
- Historial/registro: `producto` es maestro (borrado lógico); `foto_path` no es tabla de registro.
- Un solo binario, sin dependencias nuevas (stdlib `image`, `net/http`); versiones fijas.
- CHANGELOG y ADR nuevo (n.º vía `reservar.py`); migración vía `reservar.py`.
- Teclado RN-15 / interfaz gráfica ADR 0028: aplican solo a la pantalla diferida.

## Backend (esta sesión)
- Migración: `producto.foto_path` (TEXT, nulo; ruta relativa a la carpeta de fotos, no absoluta).
- Subida: `POST /api/productos/{id}/foto` con la imagen (bytes crudos o multipart); valida tipo real (JPEG/PNG/WebP por firma), tamaño máximo y dimensiones; no confía en el nombre.
- Guardado en disco bajo `<POS_DIR_DATOS>/fotos/` con nombre generado (id + hash), escritura atómica; reemplazar borra la anterior.
- Quitar fondo por puerto: nuevo método en `dominio.LLM` (imagen entra, imagen PNG con transparencia sale) + `gemini` + `falso` (el falso devuelve una imagen marcada/determinista); orquestado desde `compras_ia/servicio`, el catálogo solo guarda la ruta.
- Servir: `GET /api/productos/{id}/foto` (con `Content-Type` fijo, `nosniff`); `DELETE` para quitarla. Exponer `foto` (booleano/URL) en la ficha del producto y en el listado de pesables.
- Orden de la acción: guardar original, luego `POST …/foto/quitar-fondo` (o parámetro) → reemplaza solo si el LLM contesta bien; el fallo deja la original.

## Pantalla diferida (FRONTEND-PENDIENTE.md)
- Selector de archivo, captura de webcam (`getUserMedia` en Tauri/WebView, canvas → JPEG → misma subida), vista previa antes/después del fondo, botón «Quitar fondo», «Quitar foto», foto en botones de pesables. Escenarios solo visibles: ninguno `@PC-5`.

## Fuera de alcance (y quién lo hace)
- Foto rápida con el celular (escanear → foto → quitar fondo) → T-AND3-01.
- Imagen de oferta con foto → T-PC5-02. Carteles A4 → T-PC5-03 (u otra del plan).
- Respaldo de Open Food Facts: ver hueco 1 (propuesto: NO entra).
- Foto en etiquetas o ticket → no pedido.

## Dependencias
- Previas: T-PC1-07 (puerto LLM, clave, falso), T-PC1-05/06 (catálogo y API productos), T-PC4-02 (roles, para permisos).
- Deja preparado: ruta/URL estable de foto para T-PC5-02 y botones de pesables.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Entra el «respaldo de Open Food Facts» (foto desde la API por EAN)? La tarea no lo cita; ADR 0021 consulta solo datos y envía solo el EAN | a) No, queda fuera b) Sí, traer `image_url` si no hay foto | a) Conservadora: no entra; anotarlo en `docs/ideas.md`/plan para una tarea aparte (descargar imágenes es un destino nuevo en la lista de red) | no |
| 2 | ¿Dónde se guardan los archivos y entran en el backup? ADR 0026 empaqueta base, config y plantillas, no fotos | a) `<POS_DIR_DATOS>/fotos/`, fuera del backup (se pierden al restaurar) b) dentro del backup (cambia ADR 0026) c) blob en SQLite | a) hoy; avisar la limitación en el ADR y proponer ampliar el backup aparte (no tocar el formato sin aprobación) | no |
| 3 | Límites de imagen (tamaño, lado, tipos) | a) 5 MiB, JPEG/PNG/WebP, lado ≤ 4096; reducir a 1024 px al guardar b) sin reducir | a) El cuerpo en un servidor con tope propio (no `LeerJSON`, 64 KiB) | no |
| 4 | Contrato del modelo para quitar fondo: Gemini devuelve imagen (edición) y no hay modelo fijado en ADR 0009 (`gemini-3.5-flash-lite` es de texto) | a) modelo de imagen nuevo en `config/ia.json` (`modelo_imagen`), según investigación b) recorte local sin IA (no pedido) | a) investigar el modelo/respuesta en F1b; validar que la salida sea PNG decodificable, con alfa y dimensiones razonables; si no, error y se conserva la original | **sí, para el plan** (investigador) |
| 5 | Permisos y auditoría: ¿quién sube fotos (Dueño/Cajero) y se audita? | a) mismo permiso que editar producto, sin PIN, sin auditoría b) solo Dueño c) auditar | a) Alinear con PUT de producto (ADR 0052); sin PIN (no es RN-21) | no |
| 6 | Privacidad: la foto sale a Google al quitar el fondo; el nivel gratuito puede usar los datos (ADR 0009) | a) acción explícita del Dueño (botón), nunca automática b) automática al subir | a) Explícita; el pedido nuevo con `store: false`; documentarlo en ADR y en la línea «Red» de CLAUDE.md | no |
| 7 | La webcam, ¿backend? | La captura es del navegador; llega como archivo | Sin endpoint especial; el test «webcam» sube un JPEG como lo haría el navegador | no |
| 8 | Reintento del fondo ante falla/sin internet | a) manual b) cola | a) manual, sin outbox ni cola (no hay efecto fiscal ni de caja) | no |
| 9 | Tope de fotos: ¿una por producto? y baja lógica del producto | Una; al dar de baja el producto la foto queda | Una por producto; el archivo viejo se borra solo al reemplazar o quitar | no |

## Riesgos
- Respuesta del modelo de imagen no confirmada contra el servicio real (solo `httptest`, como ADR 0009).
- Fotos grandes en HDD lento y 8 GB RAM: decodificar con tope de píxeles antes de procesar.
- Path traversal / nombres de archivo: nombre generado por el servidor, nunca del cliente.
- Fotos fuera del backup: pérdida al restaurar en PC nueva (hueco 2).
## Investigación Gemini (investigador-apis, 2026-12-15)
- Interactions API (la misma de gemini.go): `POST …/v1beta/interactions`, `x-goog-api-key`, `Api-Revision`.
- Request: input [{type:text},{type:image,mime_type,data base64}]; respuesta steps[] model_output → content[] type image, data base64.
- Modelo sugerido `gemini-nano-banana-3` (único con `response_format{type:image,mime_type:image/png,background:transparent}`); configurable en config/ia.json.
- Sin nivel gratis: ~USD 0,034 por imagen 1K; hace falta clave con facturación.
- Tope 20 MB por request; achicar a ~1024 px antes de mandar. Respuesta: leer hasta ~16 MiB.
- Timeout 45 s, sin reintentos; si falla, la foto original queda sin tocar.
- Fuentes: aistudio.google.com/docs/image-generation, /docs/pricing.
