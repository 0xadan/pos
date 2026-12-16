# Análisis — T-PC6-05 Vencimientos y precios desactualizados

## Tarea (del plan)
> RF-36 y RF-45. *Acepta:* parte de precio desactualizado de HU-15.

Marcas: ninguna. Modo backend (nivel 4): se cierra Go + API; la pantalla va a `FRONTEND-PENDIENTE.md`.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-36 | Nota opcional de vencimiento próximo (Could, PC-6) | total (dato + API). Es una nota de texto, no controla ventas ni stock |
| RF-45 | Alerta de precio desactualizado (> X días) (Should, PC-6) | total (cálculo + lista por API) |
| HU-15 | Panel del Dueño: 45 días sin cambiar «Arroz 1kg» → se ve como precio desactualizado | solo la mitad de precio viejo; la anulación en el tablero es T-PC6-06 (RF-46) |
| HU-14 | Cita RF-36 en su cabecera, pero ningún escenario de HU-14 lo ejercita | sin escenario propio |
| 7.2 PRODUCTO | `nota_vencimiento string`, `precio_actualizado_en datetime` | agregar `nota_vencimiento` (migración 0050+) |
| Config 9 | `precio_desactualizado_dias: 30` en `features.json` | ya existe; "configurable desde Configuración (auditado, RN-21)" |
| RN-21 | «Cambio de configuración, feature flags» (PIN, auditado); «Cambio de precio o costo» | aplica al cambiar X; editar la nota no figura en la tabla |

### Escenarios de la etapa en curso
- `@PC-6` HU-15 «Panel del Dueño» (45 días sin cambiar Arroz 1kg): se verifica por API/servicio con reloj falso que Arroz 1kg figura desactualizado. La parte «anulación en el tablero» queda para T-PC6-06; el escenario se cierra completo con T-PC6-06 y la pantalla.
- No hay otro escenario `@PC-6` para RF-36. Se prueba a nivel de servicio y HTTP.

### Casos de prueba del criterio *Acepta*
- No hay CP citado para RF-45 ni RF-36 (la matriz de RF no los lista; confirmar con `grep CP-` al planificar). Se proponen pruebas propias que citen `// RF-45`, `// RF-36`, `// HU-15`.

### Reglas de CLAUDE.md que aplican
- Fechas en UTC; los días se cuentan contra `ahora` inyectable (reloj falso). Nada de `float`.
- Migraciones solo hacia adelante: la 0002 ya dice que `nota_vencimiento` la agrega la migración de su etapa. Reservar el número con `scripts/agentes/reservar.py`.
- Toda función de la PC expuesta por API. Solo el Dueño ve costos/alertas (permisos en `shared/permisos/rutas.go`).
- Auditoría RN-21 y PIN si se cambia X desde Configuración. Reutilizar lo existente de `shared/configuracion`/flags.
- `CHANGELOG`; ayuda `H` (pantalla, diferida).

## Qué hay ya en el código
- `precio_actualizado_en` (NOT NULL) ya existe en `0002_catalogo.sql`, en `Producto.PrecioActualizadoEn` y en la API (`precio_actualizado_en`). El servicio lo mueve solo con cambios de precio de venta o por kg (no del costo), y se fija al alta (`catalogo/servicio/productos.go:134,311`).
- `precio_desactualizado_dias` ya está en `features.json`, en `shared/flags` (`PrecioDesactualizadoDias`) y en el catálogo de claves con `Etapa: "PC-6"` (`flags/catalogo.go:52`). Falta confirmar que el valor se valida (> 0) y que se puede cambiar por la API de flags.
- `HISTORIAL_PRECIO` (RF-37) existe desde PC-1; es la fuente alternativa del último cambio.
- Falta: la columna y el campo `nota_vencimiento` (nada en migraciones, dominio, repositorio ni HTTP); la consulta/endpoint de productos desactualizados; el aviso para el Dueño. No existe un «panel de control» en el backend: lo más cercano es `GET /api/salud/avisos` (RF-75, `contabilidad`, con 6 códigos fijos, solo salud del sistema).

## Backend (esta tarea)
1. Migración: `PRODUCTO.nota_vencimiento TEXT` nulo, con límite de largo.
2. Dominio, repositorio y API de producto: leer y guardar la nota (alta, edición, listado y detalle), en el patrón de `foto_path`.
3. Consulta de desactualizados: productos activos de venta cuyo `precio_actualizado_en` sea anterior a `ahora − X días`, con X = `PrecioDesactualizadoDias`. Orden: el más viejo primero; devuelve días sin cambio, nombre, categoría y precio. Ruta nueva en `catalogo`, solo Dueño, paginada o con tope.
4. Pruebas: el límite exacto (X vs X+1 días), un precio que se cambia sale de la lista, un cambio de costo no lo saca, un producto inactivo no aparece, el escenario Arroz 1kg a 45 días, la nota (guardar, borrar, largo máximo), permisos (403 al Cajero).

## Pantalla diferida (a `FRONTEND-PENDIENTE.md`)
- Panel del Dueño con la lista «Precios desactualizados» y un acceso desde el tablero.
- Campo «Nota de vencimiento» en el alta/edición de producto y su aviso visible (¿insignia en la búsqueda?).
- Edición de X en Configuración.
- Ayuda `H` y el escenario completo de HU-15, que se prueba en pantalla.

## Fuera de alcance (y quién lo hace)
- Tablero de auditoría y la anulación con PIN → T-PC6-06 (RF-46).
- Fechas de vencimiento por lote y descuentos por vencimiento: no están en el documento (RF-36 es solo una nota). Se ofrecen ideas en `docs/ideas.md` si el Dueño las quiere.
- La IA de ofertas que usa «vencimiento próximo» (RF-14, RF-85) → PC-5, sin cambios.
- Stock opcional → T-PC6-04.

## Dependencias
- T-PC1-05 (catálogo e historial) y T-PC1-08/flags (config) listos. T-PC6-04 y T-PC6-06 son independientes; ambas tocan `PRODUCTO` o el panel, así que conviene reservar el número de migración con `reservar.py`.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación (conservadora) | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Desde qué fecha cuenta «desactualizado»: `precio_actualizado_en` o el último `HISTORIAL_PRECIO` de precio? | a) la columna; b) historial; c) el más reciente de los dos | a: ya existe y sigue al precio | no |
| 2 | ¿Qué productos entran: solo los activos? ¿Los genéricos de precio libre (01–09) y los pesables con precio por kg? | a) activos NORMAL y PESABLE, sin precio libre; b) todos los activos | a: un precio libre no tiene precio fijo que envejezca | no |
| 3 | ¿«> X días» es estricto? ¿Cuenta días corridos o por fecha en hora argentina? | a) estricto, 24 h exactas desde la marca (> X×24 h); b) por fecha local | a | no |
| 4 | Producto recién importado de StarPOS: `precio_actualizado_en` es la fecha del alta, así que todos aparecen viejos a los X días | a) se acepta; b) importar con la fecha del CSV si la hay | a, sin tocar la importación | no |
| 5 | ¿Cómo se ve la nota de vencimiento: es solo texto libre o tiene fecha? El maestro dice `string` | a) texto libre ≤ 120 caracteres; b) fecha + texto | a | no |
| 6 | ¿Editar la nota o cambiar X requiere PIN/auditoría? RN-21 pide PIN para config y precio, no menciona la nota | a) la nota sin PIN y con el historial normal de producto; b) auditarla | a (solo Dueño, sin PIN); X por la vía existente de configuración | no |
| 7 | ¿Dónde se expone el aviso «hay N desactualizados»: endpoint de catálogo, o sumarlo a `salud/avisos`? Salud es de sistema (RF-75, PC-4) | a) endpoint propio `GET /api/productos/desactualizados` con total; b) nuevo código de aviso en salud | a, sin tocar RF-75 | no |
| 8 | ¿Alerta única o se puede «posponer/dar por bueno» un producto? El documento no lo prevé | a) no; el aviso se va al tocar el precio; b) botón «dejar así» | a (agregar b sería ampliar alcance) | no |
| 9 | Validación de X: rango permitido | a) entero 1–365; b) sin tope | a, por ser coherente con `fiado_plazo_dias` | no |

## Riesgos
- Un escenario HU-15 queda solo parcial hasta T-PC6-06 y la pantalla: dejarlo anotado en `FRONTEND-PENDIENTE.md` para no marcarlo como cumplido de más.
- Que `precio_actualizado_en` se mueva con operaciones masivas (aumento por % de RF-40, importador, listas de IA de T-PC6-01): confirmar que esas rutas pasan por el mismo servicio. Si no, el dato queda mal.
