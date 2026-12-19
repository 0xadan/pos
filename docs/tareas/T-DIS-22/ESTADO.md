# Estado — T-DIS-22 Más fuentes de códigos de barras y foto sugerida

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | F4/F5: revisión (seguridad, datos, alcance, caja) y `make test`, `make lint` y las specs e2e afectadas (`productos-etiquetas`, `configuracion`), que no se corrieron |
| Plan aprobado | sí (propuesta 0062, Dueño, 2026-12-18) |
| Etapa | DIS |
| Modo | frontend |
| Motor | claude |

## Hecho
- **Fuentes en orden** (ADR 0080): `catalogo/servicio.ConsultarEAN` recorre la familia Open Food Facts (API v3, un pedido con `product_type=all`, hasta 2 saltos entre sus cuatro bases) y Precios Claros (solo si la primera no encontró o trajo un nombre pobre). `dominio.CombinarEAN` prefiere nombre, marca y presentación de Precios Claros y la foto de Open Food Facts, y la respuesta dice la fuente de cada dato. 3 s por fuente, 5 s toda la cadena; una fuente caída, lenta, apagada o rara no frena el alta.
- **Adaptadores**: `adaptadores/openfoodfacts` (reescrito, con `Descargador` de fotos), `adaptadores/preciosclaros` (nuevo, coordenadas fijas del centro de CABA como constantes) y `adaptadores/eancomun` (tope por minuto, `User-Agent`, limpieza). Solo https, lista cerrada de hosts, tope de tamaño, y solo sale un EAN-8 o EAN-13 válido.
- **Caché** sin migración: `cache_ean.respuesta_json` versionado (`v: 2`, una entrada por fuente); las filas viejas sirven y se reconsultan sin error.
- **Foto sugerida**: `GET /api/catalogo/ean/{codigo}/foto-sugerida` (miniatura por el backend) y `POST /api/productos/{id}/foto/sugerida` (cuerpo `{"codigo"}`), las dos solo del Dueño; la foto entra por el camino de una subida (RF-56) y la atribución queda en `<foto>.atribucion.json`. `GET /api/productos/{id}` suma `foto_atribucion`.
- **Llave** `fuentes_codigos` (`openfoodfacts`, `preciosclaros`; opcional, prendidas por defecto, con PIN, efecto inmediato).
- **Pantallas**: en la ficha y en el alta rápida, una insignia por dato completado («Nombre · Precios Claros») que se va si se edita el dato; tarjeta Foto con la miniatura sugerida y «Usar esta foto» (solo el Dueño; en el alta se baja al guardar) y la línea «Foto: Open Food Facts · CC BY-SA 3.0» con enlace a la ficha. Configuración › Precios y stock: tarjeta «Códigos de barras» con una casilla por fuente y la atribución detrás del «?». Se sacó la frase fija «Datos de Open Food Facts».
- **Documentación**: ADR 0080, `CLAUDE.md` (stack, «Red», «Pruebas automáticas») y `AGENTS.md` regenerado.
- **e2e editadas, sin correr**: `frontend/e2e/productos-etiquetas.spec.ts` (insignias de fuente, foto sugerida, atribución guardada) y `frontend/e2e/configuracion.spec.ts` (prueba nueva de la tarjeta «Códigos de barras»).

## Diferencias deliberadas
- Las rutas de la foto reciben el **código**, no una dirección: el servidor saca la dirección de su caché y la vuelve a validar; la dirección remota no viaja a la pantalla.
- **Webp no se acepta** (la biblioteca estándar no lo decodifica y la foto se vuelve a codificar): solo JPG y PNG.
- **Sin migración**: caché versionada dentro de `respuesta_json` y atribución en un archivo junto a la foto.
- **Una llave con dos casillas** (`fuentes_codigos`) en vez de dos llaves. La lista 10.5 del documento maestro no la nombra: hace falta una propuesta (no se editó el maestro).
- El descargador de fotos **no sigue ninguna redirección**.
- El corte de la pantalla **sigue en 4 s** (CP-13); la cadena del backend termina sola y guarda en la caché.
- En el alta rápida de la caja se indica solo la fuente del Nombre (la Marca no se ve en ese modal) y no hay foto (ese modal no tiene tarjeta Foto).
- La miniatura y «Usar esta foto» están vedadas al Cajero, aunque la consulta del código y subir una foto propia siguen permitidas.

## Pendiente para quien verifique
- Los cuatro hosts de imágenes (`images.` + cada base) y la forma del sobre de la API v3 salen de la documentación, no de una prueba en vivo (ADR 0080). Si una base sirve fotos desde otro host, esa foto no se ofrece.
- Propuesta para sumar `fuentes_codigos` a la lista 10.5 del documento maestro.
- `docs/decisiones/README.md` no lista los ADR 0077 a 0080.

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | `go test` de lo tocado y `./cmd/server`, `gofmt -l`, `go vet` y `make test-frontend` en verde; e2e sin correr; ninguna fuente real consultada |
