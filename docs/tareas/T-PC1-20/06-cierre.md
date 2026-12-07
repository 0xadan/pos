# Cierre — T-PC1-20 Productos y etiquetas

Fecha: 2026-12-06 · Commit base: `ebdf376` · Etapa: PC-1

## Resumen
- Pantalla `#/productos` (Productos, Categorías y rubros, Aumento, Etiquetas) con búsqueda y filtros combinables.
- Alta por EAN con Open Food Facts (3 s, caché `CACHE_EAN`, sin internet sigue con campos vacíos), también en «Crear producto ahora» de la caja.
- Aumento masivo por % o $ con vista previa obligatoria (huella), historial y auditoría; % redondeado hacia arriba (RF-40).
- Cola `COLA_ETIQUETA` (una pendiente por producto) y etiqueta de 80 mm (precio grande, $/kg y $/100 g, EAN de unidad, fecha).
- `Alt+E` abre la cola en la caja; enlace «Productos»; `POS_EAN` (`openfoodfacts` | `falso` | `apagado`).
- Verificación: Go 4173 pruebas, Vitest 1301, e2e 109/109, lint 0 (ver `05-verificacion.md`).

## Entrada de CHANGELOG
Agregada en «Sin publicar / Agregado» (T-PC1-20: pantalla Productos, alta por código, aumento masivo, costo y margen, cola de etiquetas, `Alt+E`).

## Documentación de la tarea
- `docs/decisiones/0021-ean-aumento-etiquetas.md` (aceptada) y su fila en `docs/decisiones/README.md`.
- `docs/propuestas/0012-ean-etiquetas-precio-manual.md` (pendiente de aprobación del Dueño; el maestro no se editó).
- `CLAUDE.md` actualizado (Stack, Comandos, Reglas, Hardware) y `AGENTS.md` regenerado con `python3 scripts/agentes/generar.py` (`--check` OK).

## Mensaje de commit propuesto
`T-PC1-20: productos, alta por EAN, aumento masivo y etiquetas`

## Archivos para `git add` (excluidos los ajenos: `backend/server`, `backend/cmd/server/server`, `testdata/starpos/`, `docs/propuestas/plan-respaldo-ia-agy.md`)
```
git add Makefile CHANGELOG.md CLAUDE.md AGENTS.md \
  backend/cmd/server/main.go backend/cmd/server/main_test.go backend/cmd/server/sin_ean_real_test.go \
  backend/internal backend/migrations \
  frontend/e2e frontend/src \
  docs/decisiones docs/propuestas/0012-ean-etiquetas-precio-manual.md docs/tareas/T-PC1-20 \
  testdata/escpos/etiqueta-normal-42.* testdata/escpos/etiqueta-normal-48.* \
  testdata/escpos/etiqueta-pesable-42.* testdata/escpos/etiqueta-pesable-48.* \
  testdata/escpos/etiqueta-sin-ean-42.* testdata/escpos/etiqueta-sin-ean-48.*
```
Antes del commit, revisar `git status` para confirmar que no entró ninguno de los excluidos. Commit solo con pedido del Dueño, con el hook `commit-msg`.

## Pasos [Persona] (opcionales)
- Imprimir una etiqueta real en la TM-T20II (`POS_IMPRESORA=/dev/epson-pos`) y revisar tamaño, $/kg, $/100 g y acentos.
- Con internet, probar un EAN real con `POS_EAN=openfoodfacts` y confirmar que nombre y marca llegan bien (el fixture se armó con la documentación; no hubo captura en vivo).
- Revisar el criterio de aceptación manual de `05-verificacion.md` (pasos 1 a 6).

## Pendientes para el Dueño
- Aprobar o rechazar la propuesta 0012 (encolado por precio manual, columnas de la cola, margen como recargo).
- Deuda: filtros de marca y texto distinguen mayúsculas solo en ASCII (ADR 0021).
- Medir el aumento con 2.000 productos (objetivo < 2 s).

## Tarea en el plan
No se tilda acá: lo hace el orquestador con la aprobación del Dueño.
