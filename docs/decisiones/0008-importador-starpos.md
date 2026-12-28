# 0008 — Importador de catálogo StarPOS (CSV), migración 0003 y topes máximos

- Estado: aceptada (2026-12-01)
- Tarea: T-PC1-06
- Requisitos: RF-49, RF-34, RF-37, RN-20, RN-21, RNF-04, RNF-07, RNF-12, RNF-14, RNF-15, CP-12, `@PC-1 HU-05`

## Contexto
Al analizar los CSV reales exportados por StarPOS (`testdata/starpos/ARTICULOS.csv` y `ARTICULOS1.csv`) frente al esquema `0002_catalogo.sql` y el módulo `catalogo` (`docs/decisiones/0007-modulo-catalogo.md`), surgieron cinco definiciones técnicas que el documento maestro no especifica en detalle:
1. Cómo garantizar la idempotencia al reimportar productos cuya `referencia` original fue renumerada y su `barra` original resultó inválida/reservada (por ejemplo, las filas `105` y `351` de `ARTICULOS1.csv`, donde tanto `referencia` como `barra` caen en el rango reservado PLU `100`–`399`, por lo que no dejan fila en `codigo_barra`).
2. Dónde guardar las equivalencias configurables de genéricos y las opciones por defecto del importador sin violar la validación estricta de `config/features.json` (sección 10.5).
3. Cómo admitir archivos CSV reales (`ARTICULOS1.csv` ya pesa ~435 KiB y un catálogo actual de ~4.000 artículos supera el límite de `64 KiB` de `servidor.LeerJSON`) y cómo proteger la exportación CSV frente a inyección de fórmulas en planillas de cálculo (CWE-1236).
4. Qué topes máximos fijar para importes y unidades por pack (pendiente abierto desde `T-PC1-05`).
5. Cómo decodificar Windows-1252 y multiplicar costos netos con 4 a 10 decimales por `1 + iva/100` sin sumar dependencias externas ni usar punto flotante (`RNF-12`).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Tabla auxiliar `importacion_mapeo` (`0003`, `STRICT`), `config/importador_starpos.json`, streaming multipart `10 MiB` + sanitización CWE-1236, topes `$100.000.000` / `10.000` u/pack, y decoder Windows-1252 + `math/big.Int` propios | Idempotencia 100% determinista sin heurísticas por nombre; `64 KiB` intacto en APIs JSON; cero dependencias nuevas en `go.mod`; protege planillas al exportar | Suma una migración nueva (`0003`) y un archivo de configuración específico |
| B. Reimportar renumerados sin barra por nombre, ampliar globalmente `servidor.MaxCuerpo` y agregar `golang.org/x/text` | Evita la tabla `0003` y la tabla de 32 runas | Falla ante homónimos (10 pares reales en `ARTICULOS1.csv`); debilita todos los endpoints JSON; suma dependencia externa |

## Decisión
Se adopta la **Opción A**, aprobada en Parada 1 (migración `0003` y topes) y completada en la implementación:

1. **Tabla auxiliar `importacion_mapeo` (`backend/migrations/0003_importador_mapeo.sql`, `STRICT`):**
   - Esquema: `importacion_mapeo(origen TEXT NOT NULL, clave_origen TEXT NOT NULL, producto_id INTEGER NOT NULL REFERENCES producto(id), created_at TEXT NOT NULL CHECK (created_at GLOB '...'), PRIMARY KEY (origen, clave_origen)) STRICT` e índice `importacion_mapeo_producto (producto_id)`.
   - Permite reconocer de forma determinista en sucesivas importaciones los productos cuya `referencia` original fue renumerada (por ejemplo `105` y `351`) y no pudieron conservar su `barra` por ser reservada o inválida.
   - `0001_inicial.sql` y `0002_catalogo.sql` permanecen intactas.

2. **Archivo de configuración `config/importador_starpos.json`:**
   - Separa las reglas del importador de `config/features.json` (cuyo cargador exige coincidencia exacta con 10.5).
   - Valores por defecto: `equivalencias.prefijos` (`Ver` → `04`, `HU` → `05`), `equivalencias.exactos` (`01` → `01`, `02` → `02`, `000000002` → `02`), `sumar_iva_al_costo: true`, `incluir_inactivos: false`, `actualizar_existentes: false`, `referencia_inicial: 50000` (antes 4000; ver la actualización del 2026-12-25) y `max_archivo_bytes: 10485760` (`10 MiB`).
   - `cmd/server` lo carga desde `DirConfig` si existe (con validación estricta) y cae a los mismos defaults si el archivo no está presente en entornos de prueba mínimos.

3. **Streaming multipart hasta `10 MiB` y protección CSV en `/exportar`:**
   - Los endpoints `POST /api/catalogo/importar/starpos/previsualizar` y `POST /api/catalogo/importar/starpos` leen `multipart/form-data` en streaming mediante `r.MultipartReader()` acotado en memoria (sin archivos temporales) hasta `max_archivo_bytes` (`10 MiB`, respondiendo `413 archivo_muy_grande` si se excede), mientras la parte `opciones` JSON se mantiene acotada a `64 KiB` con `DisallowUnknownFields`. También aceptan `text/csv` con el mismo tope de `10 MiB`.
   - `servidor.MaxCuerpo` (`64 KiB`) de `LeerJSON` permanece sin cambios para el resto de la API.
   - `POST /api/catalogo/importar/starpos/exportar?formato=csv|json` neutraliza disparadores de fórmulas en planillas de cálculo (`CWE-1236`) anteponiendo `'` a las celdas de texto que comienzan con `=`, `+`, `-`, `@`, `\t` o `\r` (incluso tras espacios iniciales en `=`, `+`, `-`, `@`), y envía la cabecera `X-Content-Type-Options: nosniff`.

4. **Topes máximos del catálogo (cierre del pendiente de `T-PC1-05`):**
   - **Importes:** `$100.000.000,00` (`dinero.MaxImporteCentavos = 10_000_000_000` centavos), validado en `ValidarProducto` (costo, precio venta y precio por kilo) y `ValidarPack` (precio de pack).
   - **Unidades por pack:** `10.000` (`dominio.MaxUnidadesPorPack = 10_000`), validado en `ValidarPack`.
   - En el importador, las filas cuyo importe supera el tope se reportan como error de fila sin abortar el resto del archivo.

5. **Sin nuevas dependencias en `go.mod`:**
   - La decodificación de Windows-1252 se implementa con una tabla fija de 32 runas para el rango `0x80`–`0x9F` (`U+FFFD` en los 5 códigos indefinidos `0x81`, `0x8D`, `0x8F`, `0x90`, `0x9D`; `0xA0`–`0xFF` mapea directo a Unicode).
   - El parseo decimal (`ParsearCentavos`, `ParsearPorcentajePB` y `ParsearCostoConIVA` en `shared/dinero/parseo.go`) usa aritmética entera exacta con `math/big.Int` en un único paso con redondeo mitad lejos de cero, evitando errores de 1 centavo observados en costos netos con 4 a 10 decimales de `ARTICULOS1.csv`.

### Actualización 2026-12-25 (T-NUE-116, punto I42 de la auditoría, aprobado por el Dueño)
- `referencia_inicial` pasa de 4000 a **50000**: StarPOS ya va por el artículo 3964 y se sigue usando mientras se prueba el POS, así que pronto daría números que el importador ya había puesto. No renumera lo ya importado.
- Un número del archivo que en el POS es de un producto renumerado por el importador (está en `importacion_mapeo` con otra clave) **no** es ese producto: la fila se busca por `importacion_mapeo` y por código de barras y, si no aparece, es un alta con número nuevo, que guarda su clave para las reimportaciones. En la planilla propia (`PorNombre`), si además coincide el nombre, sí es el mismo producto.

### Actualización 2026-12-25 (T-NUE-116, punto I44 de la auditoría, aprobado por el Dueño)
- Con `actualizar_existentes`, un costo `0` del archivo cuenta como «no informado», igual que la columna ausente o la celda vacía: no toca el costo ni `costo_real` del producto que ya existe (misma regla que en las compras, ADR 0022). En las altas el costo queda en 0.

### Actualización 2026-12-25 (T-NUE-116, punto M176 de la auditoría, aprobado por el Dueño)
- Si el número de la fila no lleva a ningún producto, se busca por `importacion_mapeo` y por código de barras **también cuando el número es válido** (un producto cargado en la caja, por ejemplo): es el mismo producto y no un «Duplicado». No vale si ese producto tiene su propia fila en el archivo: ahí la otra fila sigue siendo «Duplicado». Tampoco vale el código de un pack (ese artículo no es el producto suelto), ni si filas con códigos distintos llevan al mismo producto: quedan todas «Duplicado» y no cambian precio ni costo, para no elegir una por el orden del archivo.
- Un código de barras del archivo, libre y nuevo para un producto normal que ya existe, se agrega con `actualizar_existentes` (conserva los anteriores; la fila cuenta como actualizada aunque no cambie el precio). Sin `actualizar_existentes` no se toca y queda como advertencia en el resumen.

### Actualización 2026-12-25 (T-NUE-116, punto M175 de la auditoría, aprobado por el Dueño)
- Los `PRECIO-LIBRE` y `BALANZA-PRECIO` que no son genéricos siguen entrando como `NORMAL`, y un precio en $0 sigue entrando: los dos llevan ahora una advertencia que se ve en «Revisar» (esas filas van primero), en el resumen («Para revisar», con enlace a cada ficha por `producto_id`) y en el `para_revisar` del primer uso (duplicados + errores + advertencias). Un producto que en el POS ya no es `NORMAL` no repite el aviso del tipo. Al saltear los cargados, el aviso de $0 sale si el producto sigue en $0 en el POS.

## Consecuencias
- El módulo `catalogo` incorpora el flujo completo de previsualización, importación transaccional y exportación del resumen sin tocar `0002_catalogo.sql`, `servidor.MaxCuerpo` ni `go.mod`.
- Las importaciones de otro origen futuro (por ejemplo `T-PC1-27` desde PostgreSQL) pueden reutilizar `importacion_mapeo` con su propio valor de `origen`.
- La deuda de interfaz gráfica del Importador (y de Proveedores de `T-PC1-05`) queda registrada para cuando exista `frontend/` (`T-PC1-08`+).
- Cambios en `CLAUDE.md`: ninguno (no cambia el stack ni las reglas del proyecto; no hace falta regenerar adaptadores).

## Cómo se revierte
- La vuelta atrás de esquema antes de producción se hace restaurando un backup previo (RF-74) o mediante una nueva migración `0004_*.sql` que retire `importacion_mapeo` si dejara de usarse; las migraciones `0001`–`0003` ya publicadas no se editan.
- Los topes máximos y parámetros por defecto pueden ajustarse en `shared/dinero`, `catalogo/dominio` y `config/importador_starpos.json` con un ADR que actualice o reemplace este documento.
