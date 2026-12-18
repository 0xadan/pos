# Cierre — T-PC6-09 Asistente IA: borradores

Modo backend (§12.2): backend y API cerrados; la pantalla queda en `docs/tareas/FRONTEND-PENDIENTE.md`. Estado propuesto: `cerrada salvo [Frontend]`. Riesgo alto (migración, IA externa, ofertas con piso): revisión en F4 (alcance, datos, seguridad, pruebas, dinero) y verificador en F5.

## Qué se hizo
- Migración `0053_asistente_borradores.sql` (provisoria, solo hacia adelante y de solo agregado): `asistente_adjunto`; `cola_etiqueta.origen` y `asistente_paso_id` con triggers; guardas de `oferta.asistente_paso_id`; `lectura_boleta.asistente_adjunto_id`; `lectura_boleta_revision`; `UNIQUE(mensaje_id, numero)` en `asistente_paso`.
- Dominio de `compras_ia`: `ClaseBorrador`, `TipoListaEnteros` (≤ 20, sin repetidos), los cinco nombres nuevos y el catálogo de 16 funciones (12 de lectura y 4 de borrador). El catálogo acepta BORRADOR solo para esos cuatro nombres.
- Gancho en `catalogo` (`EncolarEtiquetasAsistente`, `CrearPedidoAsistente`) y `ofertas` (`CrearBorradorAsistente`): el paso y el borrador se escriben en la misma transacción (un paso por llamada).
- Servicio del asistente: foto adjunta al pedido, topes por pedido y por día (`config/ia.json` → `asistente.borradores`), `borradores` en la respuesta desde los pasos OK en cualquier estado final, errores tipados al modelo y genérico para el resto. `cargar_boleta` corta antes de leer si quedan menos de 60 s.
- Lectura de boleta del asistente: revisión guardada 24 h (`lectura_boleta_revision`), `vence_en`, y `GET /api/compras/boleta/lecturas/{id}` (200/404/410/409).
- Conversador Gemini: listas de enteros (`type:"array"`, `items: integer`).
- HTTP: `POST /api/asistente/mensajes` acepta `multipart/form-data` (foto ≤ 10 MiB, JPEG o PNG por bytes mágicos); Cajero 403 sin llamar a la IA.
- Pruebas (tanda 1 dominio y migración; tanda 2 servicio, herramientas, conversador y HTTP): HU-23 `@PC-6`, CP-54 (lector y error hostiles), CP-55 (sin internet), CP-56 (403 y sin llamada a Gemini), CP-57 (seis pasos y tope diario), más las de atomicidad, solape, piso y `ya_habia`. `go test` y `make lint` en verde según la bitácora de F3; `make test` y `make test-e2e` se corren en la verificación (F5).
- Desvíos respecto del plan, anotados en el ADR 0073: `cargar_boleta` devuelve `proveedor_id` (no el nombre); `encoladas` y `ya_estaban` llevan `etiqueta_id`; errores de oferta llegan con el mensaje del servicio de ofertas; el tope de etiquetas por pedido cuenta productos y el diario, etiquetas encoladas; la vigencia de la oferta va de las 00:00 del día `desde` al fin del día `hasta`, en hora local.
- Documentación: `docs/decisiones/0073-asistente-borradores.md` (ADR), `docs/propuestas/0048-asistente-borradores-7-2.md` (para aprobar), `CHANGELOG.md`, `CLAUDE.md` (Stack: 16 funciones; Red: foto de boleta adjunta al asistente), `docs/tareas/FRONTEND-PENDIENTE.md` (pantalla del asistente con borradores) y los índices de `docs/decisiones/` y `docs/propuestas/`.
- Atajos: ninguna tecla nueva. `config/atajos.json` y la ayuda `H` no cambian.

## Qué quedó fuera
- Pantalla: botón «Adjuntar boleta», tarjetas de borrador, marca «La armó el asistente» y la pantalla de revisión (ver `FRONTEND-PENDIENTE.md`). Se diseña cuando el Dueño lo pida (`modo: diseno`, `/pos:disenar`) y después se programa.
- Imagen 1080×1350 de la oferta (CU-04, la dibuja la pantalla); carteles de T-PC6-18.
- Asistente desde el celular (T-AND1-03); CRUZADA desde el asistente.
- Imprimir, enviar pedidos, aplicar compras o cambiar precios desde el asistente (siguen fuera de alcance, RN-24).
- Desvío de `compra` respecto de 7.2 (`origen` y `asistente_paso_id`): queda en el ADR 0073 y la propuesta 0048.

## Entrada de CHANGELOG
```markdown
- T-PC6-09: **el asistente te deja cosas preparadas, sin aplicarlas** (solo por dentro; la pantalla llega después). Solo lo ves vos. Etiquetas en la cola de `Alt+E`, una oferta en borrador, el texto de un cartel, un pedido de reposición en borrador y una compra a revisar desde la foto de una boleta («cargala»; queda 24 horas). Nada cambia hasta que lo confirmes con PIN y auditoría de siempre. Topes en `config/ia.json`. Ver `docs/decisiones/0073-asistente-borradores.md`.
```

## Mensaje de commit propuesto
```text
T-PC6-09: asistente IA: borradores (API, cerrada salvo [Frontend])

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno para esta tarea; las pruebas de pantalla de HU-23 se hacen con la pantalla, cuando el Dueño la pida)
- Decisión pendiente del Dueño, no bloquea: aprobar o rechazar la propuesta 0048 (7.2).

## Aprobación
- Dueño delegado: APROBADO (2026-12-16, riesgo alto) · Commit: el de cierre en `tarea/T-PC6-09`, integrado con `carril.sh integrar`


## Cierre de la pantalla (2026-12-18)
```text
T-PC6-09: pantalla del asistente con borradores (cerrada)

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```
- Desvíos del dibujo, para el Dueño: la miniatura de la boleta en la tira es un ícono (la foto no se muestra); el desplegable de proveedor fuerza 56 px de alto; sin respuesta de la consulta de la lectura, «Revisar compra» queda activo.
- Menores sin corregir de la comparación con el lienzo: ver `04-revision.md` → «disenador».
- Sin pasos [Persona]. Sigue la decisión del Dueño sobre la propuesta 0048.
