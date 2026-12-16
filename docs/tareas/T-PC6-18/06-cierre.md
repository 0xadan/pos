# Cierre — T-PC6-18 Carteles de ofertas con los modelos del Dueño

Modo backend (§12.2): backend y API cerrados; la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md` (T-PC5-03). Estado propuesto: `cerrada salvo [Frontend]`. Riesgo alto (migración e importes en `shared/dinero`): revisión en F4 (alcance, datos, dinero, pruebas, seguridad). Verificador y verificación de F5 (`make test`, `make lint`, `make test-e2e` entera) **pendientes**: todavía no hay `05-verificacion.md`. Este cierre no se aprueba hasta que F5 pase en verde.

## Qué se hizo
- Migración `0055_carteles_contenido_neto.sql` (provisoria, solo hacia adelante y de solo agregado): `producto.contenido_milesimas` y `producto.unidad_contenido` con triggers (las dos o ninguna, solo productos NORMAL); tabla `cola_cartel` con triggers de inmutabilidad, de tope de 20 pendientes y de estados finales.
- `shared/dinero` (funciones nuevas): `PorcentajeHaciaAbajo`, `PrecioCadaUna` (rechaza precio negativo) y `PrecioPorMedida`, con topes que impiden desborde.
- `shared/raster` (nuevo): PNG a mapa de 1 bit, alfa sobre blanco, `DecodeConfig` antes de decodificar.
- `ofertas/dominio`: `PartesCartel`, `Modelos` y `Version` (sha256 de importes, productos con nombre, presentación y código de barras, estado, vigencia y `updated_at`), con «500 g», «1,5 L» y días locales de Buenos Aires.
- Contenido neto en `catalogo`: dominio, repositorio, y campos opcionales en `POST`/`PUT /api/productos` (PUT sin el campo conserva el valor).
- `ofertas/servicio/carteles.go` y `cola_cartel.go`: partes, lote (20), vigentes (200), cola (encolar, imprimir, reintentar, descartar, listar), duplicados por huella, doble clic de 10 s, `puede_haber_salido` y PDF.
- Impresión: `hardware/dominio/imagen.go` (`ESC @`, `GS v 0` por franjas de 128 filas, avance y corte, sin pulso) y `ImprimirCartel` (un `Enviar` por copia; el candado del dispositivo se toma y se suelta en cada copia).
- PDF: `(*Pagina).Imagen` en `shared/pdf` (XObject de 1 bit, `FlateDecode` con `compress/zlib`) y validador `pdfprueba` que revisa la imagen.
- HTTP: 8 rutas nuevas (`/api/ofertas/{id}/cartel`, `/api/ofertas/carteles`, `/api/carteles/imprimir`, `GET /api/carteles`, `/api/carteles/{id}/imprimir`, `/api/carteles/{id}/descartar`, `/api/carteles/pdf`), vedadas al Cajero (403 `sin_permiso`), con `MaxBytesReader` propio por ruta.
- Decisiones: ADR `0068-carteles-como-imagen.md` completado (cola `cola_cartel`, versión, límites, A4); propuestas 0043 y 0045 aplicadas al maestro v3.12 (en `main`).
- Sin dependencias nuevas (`image/png`, `compress/zlib`, `crypto/sha256`, `encoding/base64`). Sin cambios en `frontend/` ni en `docs/analisis-funcional.md`.

## Archivos (esta sesión de F6)
- `CHANGELOG.md`: entrada T-PC6-18 en «Sin publicar / Agregado».
- `docs/decisiones/0068-carteles-como-imagen.md`: completado.
- `docs/decisiones/README.md`: fila 0068 en el índice.
- `CLAUDE.md`: Stack (carteles como imagen con `image/png` y `compress/zlib`) y Hardware (`GS v 0` solo para los carteles, ADR 0068).
- `AGENTS.md` y `plugins/pos/skills/escpos-tm-t20/SKILL.md`: regenerados con `scripts/agentes/generar.py` (copias de CLAUDE.md y de la skill).
- `.agents/skills/escpos-tm-t20/SKILL.md`: la línea «`GS v 0` no se implementa» ajustada a ADR 0068.
- `docs/ideas.md`: dos ideas nuevas (aviso de carteles impresos cuando baja el precio normal; límite de PDFs simultáneos).
- `docs/tareas/FRONTEND-PENDIENTE.md`: entrada T-PC6-18 (contrato, pantalla y mensajes extra del PDF).
- `docs/tareas/T-PC6-18/06-cierre.md`: este archivo.

## Revisores (F4, ronda 1 con correcciones)
- **alcance:** sin bloqueantes ni importantes. Menores aceptados (ver `04-revision.md`).
- **datos:** sin bloqueantes ni importantes. El comentario de la migración `0055` sobre `recursive_triggers` es incorrecto; se aclara en el ADR 0068 y la migración no se edita.
- **dinero:** importante corregido (topes de `ArmarPartes` contra desborde, prueba `TestPartesCartel_TopesSinDesborde`); menor corregido (precio negativo en `PrecioCadaUna`).
- **pruebas:** importante corregido (doble clic en 10 s justos, `TestColaCartel_DobleClicImpresaMenos10s`). Mutaciones: 5 de 7 muertas.
- **seguridad:** sin bloqueantes ni importantes. Menor aceptado: sin tope de PDFs simultáneos (va a `docs/ideas.md`).

## Qué quedó fuera
- Pantalla: modal «Cartel», lote, «Lista de ofertas», carteles en `Alt+E` y «Contenido neto» en la ficha (ver `FRONTEND-PENDIENTE.md`). Se diseña cuando el Dueño lo pida (`modo: diseno`, `/pos:disenar`) y después se programa.
- Aviso de carteles impresos cuando baja el precio normal (`docs/ideas.md`).
- Escalera por cantidad, «Producto nuevo» y etiquetas de góndola como imagen (ya en `docs/ideas.md` o en `FRONTEND-PENDIENTE.md` de T-PC5-03).

## Entrada de CHANGELOG
```markdown
- T-PC6-18: **carteles de ofertas con los modelos del Dueño** (solo por dentro; la pantalla llega con T-PC5-03, así que por ahora se piden con la API). Los números salen al centavo: precio, antes, ahorro, % para abajo, cada una y precio por kilo o litro (y por 100 g si el producto tiene contenido neto). El sistema dice qué modelos le sirven a cada oferta (Epson 80 mm o A4). La Epson imprime el cartel como imagen por una cola propia, en `Alt+E` junto con las etiquetas; si la impresora no responde, queda en la cola. A4: PDF con 1, 2 o 4 carteles por hoja. Ver `docs/decisiones/0068-carteles-como-imagen.md`.
```

## Mensaje de commit propuesto
```text
T-PC6-18: carteles de ofertas con los modelos del Dueño

Cálculo de partes al centavo en Go, cola propia cola_cartel para la Epson
(imagen GS v 0), PDF A4 de 1, 2 o 4 por hoja y contenido neto opcional.
Pantalla en T-PC5-03.

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- Primera impresión real del cartel en la TM-T20II (la hace el Dueño, sin `POS_IMPRESORA=falso`): una oferta de prueba, una copia, mirar el resultado (nitidez, código de barras, tiempo y papel), y revisar que la cola quede en IMPRESA.

## Pendientes antes del cierre
- F5: `make test`, `make lint` y `make test-e2e` entera (la tarea cambia la respuesta de `/api/productos`); verificador; `05-verificacion.md`.
- [Frontend] T-PC5-03: pantalla de carteles (ver `FRONTEND-PENDIENTE.md`).
- [Persona] primera impresión real en la TM-T20II.

## Aprobación
- Dueño delegado: plan APROBADO en 2.ª vuelta (2026-12-16). Cierre: pendiente de F5 · Commit: el de cierre en `tarea/T-PC6-18`, integrado con `carril.sh integrar`
