# Cierre — T-PC1-06 Importador StarPOS (CSV)

Estado: lista para cerrar (F6 completa; pendiente Parada 2 de aprobación del Dueño). **No** tildada en `docs/PLAN_IMPLEMENTACION.md` todavía.

## Qué se hizo
- **Parser y reglas StarPOS en `catalogo/dominio/importador.go`:** autodetección de codificación (`UTF-8` con/sin BOM y `Windows-1252` con tabla propia de 32 runas sin dependencias nuevas) y separador (`,` con comillas o `;`), mapeo de columnas configurable, descarte de inactivos (`activo = 'N'`) por defecto y de códigos equivalentes a genéricos (`Ver*` → `04`, `HU*` → `05`, `01` → `01`, `02`/`000000002` → `02` cuando son `PRECIO-LIBRE`), importación de `PRECIO-LIBRE` y `BALANZA-PRECIO` no genéricos como `NORMAL` con advertencia, renumeración `>= 4000` de referencias inválidas/vacías/reservadas en 2 pasadas, descarte de `barra` inválida o reservada conservando la nueva `referencia`, creación automática de categorías faltantes bajo `Almacén` (`General` si viene vacía) y detección de duplicados intra-CSV y conflictos de `codigo_barra`.
- **Aritmética decimal exacta y topes en `shared/dinero` y `catalogo/dominio`:** `ParsearCentavos`, `ParsearPorcentajePB` y `ParsearCostoConIVA` con `math/big.Int` en un solo paso y redondeo mitad lejos de cero (sin `float` ni `big.Float`), sumando por defecto el IVA al costo neto que exporta StarPOS. Se cerraron los topes pendientes de `T-PC1-05`: `$100.000.000,00` (`10_000_000_000` centavos) en `ValidarProducto`/`ValidarPack` y `10.000` unidades/pack en `ValidarPack`.
- **Idempotencia en reimportaciones y auditoría:** nueva migración `backend/migrations/0003_importador_mapeo.sql` (`importacion_mapeo` `STRICT`) para reconocer productos renumerados sin código de barras válido (`105`, `351`). En `actualizar_existentes=true`, reutiliza `cambiarPreciosTx` en transacción única (`IMPORTACION`), dejando `HISTORIAL_PRECIO` y `LOG_AUDITORIA` (sin pisar costos existentes si la columna `costo` no vino o está vacía, y revirtiendo con `409 falta_dueno` si el Dueño no tiene PIN).
- **Configuración y API HTTP (100% offline):** `config/importador_starpos.json` cargado desde `DirConfig` (con fallback a defaults), `GET /api/catalogo/importar/starpos/config`, `POST /api/catalogo/importar/starpos/previsualizar`, `POST /api/catalogo/importar/starpos` (streaming `multipart/form-data` en memoria hasta `10 MiB` sin subir el límite global `64 KiB` de `LeerJSON`, y soporte `text/csv`, con `413 archivo_muy_grande`) y `POST /api/catalogo/importar/starpos/exportar?formato=csv|json` (con neutralización CWE-1236 de fórmulas CSV y cabecera `X-Content-Type-Options: nosniff`).
- **Documentación:** entrada en `CHANGELOG.md` (sección «Sin publicar»), ADR `docs/decisiones/0008-importador-starpos.md` (con fila en `docs/decisiones/README.md`) y correcciones de revisión F4 (2 rondas aprobadas sin hallazgos pendientes).

## Qué quedó fuera
- **Pantalla Svelte del Importador (deuda registrada):** la UI de subida, mapeo visual, vista previa y descarga de resumen en navegador (sección 11 del documento maestro) queda pendiente para después de que nazca `frontend/` en `T-PC1-08` (junto con la deuda de pantalla de Proveedores de `T-PC1-05`, aún sin tarea asignada en el plan).
- **Categorización asistida por IA (`RF-62`, escenario `@PC-1` de `HU-05`)** → `T-PC1-07`.
- **Migración opcional desde PostgreSQL de StarPOS (`RF-61`)** → `T-PC1-27`.
- **Redondeo de precios calculados al múltiplo (`RF-40` en alta/aumento masivo) y alta por API EAN** → `T-PC1-20`.
- **Uso de packs y búsqueda `RN-20` en caja** → `T-PC1-10`.
- **Balanza (`RF-03`)** → `PC-4`; **ofertas (`RF-14`)** → `PC-5`; **stock y vencimientos (`RF-19`, `RF-36`)** → `PC-6`.

## Evidencia resumida
*(Detalle completo en `docs/tareas/T-PC1-06/05-verificacion.md`)*
- `make test`: **19 paquetes** con pruebas en verde (`348` pruebas top-level / `349 PASS`, `0` fallas, incluye `ARTICULOS.csv` y `ARTICULOS1.csv` reales).
- `make lint`: `go vet ./...`, `go tool staticcheck ./...`, `CGO_ENABLED=0 go build ./...` y `gofmt -l backend/` en verde.
- `make test-e2e`: N/A — aún no existe `frontend/` (`T-PC1-08`).
- `python3 scripts/agentes/guardarrailes.py --base 46c6d701e21b7b64ae7fb92cb6705c4899112e1a`: `39 archivos · 0 errores · 0 avisos`.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-06`: `Cubiertos: 2/2` (`RF-49` en 9 archivos, `CP-12` en 5 archivos).
- `docs/analisis-funcional.md`, `backend/migrations/0001_inicial.sql` y `backend/migrations/0002_catalogo.sql`: sin cambios (sha256 verificados en pruebas).
- Revisión F4 (`04-revision.md`): Ronda 1 con `revisor-alcance` APROBADO y 3 importantes + 6 menores corregidos; Ronda 2 con `revisor-dinero`, `revisor-seguridad` y `revisor-datos` APROBADO sin observaciones.

## Entrada de CHANGELOG
```markdown
- T-PC1-06: ya podés importar el catálogo desde archivos CSV de StarPOS por la API (todavía sin pantallas; la pantalla llega después de tener la interfaz en `T-PC1-08`). Hay vista previa sin tocar los datos, importación definitiva y descarga del resumen en JSON o en CSV protegido para abrir en planillas de cálculo. Detecta solo si el archivo usa coma o punto y coma y si viene en Windows-1252 o UTF-8, manteniendo las tildes y la ñ (por ejemplo, «Azúcar»). Omite por defecto los artículos inactivos y descarta códigos con letras que ya cubren los genéricos (`Ver*` como `Ver1356` en Verdulería `04`, `HU*` en Huevos `05`, y los genéricos `01` y `02` de precio libre). Los artículos de precio libre o balanza que no son esos genéricos entran como productos normales con su precio de lista y un aviso en el resumen para revisarlos. Si una referencia viene vacía, con letras o choca con los rangos reservados (`01`–`09` o `100`–`399`), le asigna una referencia nueva desde `4000`; si el código de barras trae letras o cae en esos rangos, se descarta el código de barras y el producto queda ubicable por su referencia. Por defecto suma el IVA al costo neto que exporta StarPOS con cálculo exacto al centavo (configurable), y crea las categorías faltantes bajo Almacén (o usa «General» si viene vacía). Detecta repetidos dentro del mismo archivo sin pisarlos y, si volvés a subir el mismo CSV, no duplica productos (tampoco los renumerados sin código de barras); con la opción de actualizar precios y costos de los que ya existen, deja historial (`IMPORTACION`) y auditoría si ya cargaste el PIN del Dueño. Además, quedan fijados los topes máximos del catálogo: `$100.000.000` para precios, costos y packs, y `10.000` unidades por pack.
```

## Mensaje de commit propuesto
```text
T-PC1-06: importador de catálogo StarPOS desde CSV

Implementa el importador por API con autodetección UTF-8/Windows-1252 y
separador (,/;) sin nuevas dependencias, equivalencias de genéricos,
renumeración 4000+, aritmética entera exacta de costo con IVA, límite
streaming de 10 MiB, protección CSV CWE-1236 y topes máximos del
catálogo ($100.000.000 y 10.000 u/pack). Agrega migración 0003
(importacion_mapeo), config/importador_starpos.json y ADR 0008.
```

## Aclaración sobre `testdata/starpos/` (qué incluir en el commit)
En `testdata/starpos/` hay 6 archivos nuevos sin trackear:
- **Incluir obligatoriamente en el commit:** `testdata/starpos/ARTICULOS.csv` y `testdata/starpos/ARTICULOS1.csv`. Las pruebas automáticas de `T-PC1-06` (`catalogo/dominio`, `catalogo/servicio` y `catalogo/adaptadores/http`) los leen directamente; sin ellos `make test` falla desde un checkout limpio.
- **Opcionales (no usados por pruebas de `T-PC1-06`):** `VENTAS_CABECERA_2026-11-27-135454.csv`, `VENTAS_DETALLE_2026-11-27-135454.csv`, `VENTAS_DETALLE_CABECERA_2026-11-27-135454.csv` y `VENTAS_PIE_2026-11-27-135454.csv`. Son exportaciones reales de referencia (útiles como muestra de formato para tareas posteriores como `T-PC1-27`) y no contienen secretos (`guardarrailes.py` 0 errores), pero si preferís no versionar ventas históricas del local en git podés dejarlos fuera del `git add` sin afectar `make test`.

## Pasos [Persona]
- (ninguno marcado en el plan)
- **Prueba manual opcional del criterio *Acepta* (para el Dueño):** correr `make dev` (y `make dev-pin` si se quiere probar `actualizar_existentes=true`) y ejecutar los pasos de `curl` detallados en `docs/tareas/T-PC1-06/05-verificacion.md` contra `testdata/starpos/ARTICULOS.csv` y `ARTICULOS1.csv`.

## Aprobación
- Dueño aprobó: (pendiente Parada 2) · Commit: (pendiente)
