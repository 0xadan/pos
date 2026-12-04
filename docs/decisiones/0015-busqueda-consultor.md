# 0015 — Búsqueda por texto, consultor `V` y excepción de RNF-01

- Estado: aceptada (2026-12-04); excepción de RNF-01 aceptada por el Dueño el 2026-12-04
- Tarea: T-PC1-13
- Requisitos: RF-01, RF-20, RF-27, RF-28, RF-29, RF-30, RF-34, RF-60, RF-63, RF-68, RN-06, RN-15, RN-20, RNF-01, RNF-03, RNF-09, RNF-12, HU-01, CP-25

## Contexto
`T-PC1-11` dejó `A`, `M` y `B` abriendo un recuadro vacío y `V` sin hacer nada. `T-PC1-12` dejó `GET /api/caja/ticket/codigo/{codigo}` solo para `01`–`09` y `100`–`399`. No había búsqueda por texto ni índice por nombre. Hacía falta decidir cómo buscar sobre unos 2.000 productos en una PC con HDD y CPU de entrada, con respuesta a medida que se escribe, sin distinguir mayúsculas ni acentos, y cómo consultar un precio sin tocar el ticket.

Decisiones del Dueño (2026-12-03): después de agregar con `Enter`, la búsqueda se cierra y vuelve a Escaneo; `V` consulta solo por código tecleado o escaneado (no por nombre ni sobre un resultado).

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Datos de búsqueda | Sin migración. Un prefiltro SQL (`LIKE` por palabra) reduce los candidatos y el filtro exacto sin acentos corre en Go | Columna normalizada en una migración nueva, con índice | Con 2.000 filas el prefiltro cumple RNF-01 en casi todos los casos. Una columna nueva se deja como plan B si el local lo pide (ver "Cómo se revierte" y consecuencias) |
| Normalización | Minúsculas, sin acentos y `ñ`→`n` en Go (tabla de runas propia). `NormalizarTexto` nunca convierte en ASCII una runa no ASCII | Depender de `COLLATE` o de funciones de SQLite | `COLLATE` no quita tildes en SQLite y la tabla en Go es pura y probada |
| Prefiltro | `LIKE … ESCAPE '\'` por palabra donde las letras con variante (`aeiounc`, `dominio.LetrasConVariante`) y toda runa no ASCII se reemplazan por `_`. Deja pasar de más, nunca de menos | `LIKE` literal con la palabra normalizada | Un prefiltro literal pierde "Jamón" con "jamon" o "Ñandú" con "nandu"; el `_` cubre la variante |
| Candidatos | Una sola consulta de candidatos (`ListarCandidatos`) que une nombre/marca, referencia por `GLOB` y código de barras por `IN` sobre `codigo_barra`. Los exactos de código van aparte por índice (`BuscarActivoPorReferencia`, `BuscarActivoPorCodigoBarra`) | Dos o tres consultas (nombres, prefijos de código, luego detalle) y unir en Go | Una consulta es más rápida en modernc (el costo por fila del driver pesa). La versión de dos consultas daba ~11 ms en "779" |
| Filtro por código en la consulta | `CASE WHEN <palabras> THEN EXISTS(…) ELSE 1 END` con `IN` una sola vez | `EXISTS` correlacionado o el `IN` repetido en el `SELECT` | Medido: `EXISTS` 19 ms, `IN` repetido ~18 ms, `IN` una sola vez 12,7 ms |
| Endpoints | Dos rutas nuevas: `GET /api/caja/busqueda?tipo=articulo\|nombre\|referencia&texto=…` (exige turno) y `GET /api/caja/consultor/{codigo}?origen=teclado\|lector` (sin turno) | Ampliar `GET …/ticket/codigo/{codigo}` (ADR 0014) para códigos y texto | No se cambia el contrato de ADR 0014. La búsqueda es parte de la caja y exige turno; el consultor es solo lectura y no lo necesita |
| Consultor sin turno | `ConsultarPrecio` no escribe (ni ticket, ni outbox, ni auditoría) y funciona sin turno; la búsqueda sigue exigiendo turno (409) | Exigir turno a `V` | RN-20 y RF-30: consultar precios no depende de la caja abierta |
| Tipos de búsqueda | `M` (nombre y marca), `B` (`referencia`, exacta o prefijo; no numérico = sin resultados), `A` (`M` más dígitos exactos o prefijo de `referencia` o `CODIGO_BARRA`). Nunca productos dados de baja | `B` también mira código de barras | Lo fijó el plan; `B` no mira `codigo_barra` y así `B` nunca deja afuera una referencia |
| Pack por código exacto | Si un código de barras coincide exacto, la fila lleva `codigo_exacto` y `unidades_por_pack`. La caja lo agrega como si lo hubieran escaneado (`N*` + código, con `escanear`) | Agregar siempre la unidad por nombre | RF-34: el pack se vende como pack; por nombre se agrega la unidad |
| `codigo` de la fila | `codigo` solo si es de unidad (`unidades_por_pack = 1`) y no hay coincidencia exacta; si no, `null`. Primero los de unidad, después por código | Mostrar cualquier código del producto | Un pack como primer código confunde el precio de la fila |
| Cierre de la búsqueda | Pesable o genérico de precio libre: la búsqueda se cierra y abre su modal (pesable o importe); cancelar deja en Escaneo. NORMAL que se agrega: la búsqueda se cierra. Errores (sin resultados, pesable sin precio, `N*` sobre pesable, NORMAL rechazado) dejan la búsqueda abierta con el aviso | Dejar la búsqueda abierta debajo del modal | Un solo modal activo a la vez (RN-15); el cajero no tiene que cerrar nada después de cancelar |
| `V` con lector | `V` abre el consultor; la lectura llena el campo y consulta sola con origen `lector` (solo `CODIGO_BARRA` por RN-20). Si la ráfaga empezó en Escaneo y la `V` es la primera tecla de la ráfaga, la lectura llega al consultor sin esa letra | Descartar la lectura o agregarla al ticket | RN-15: en un modal con campo de código la lectura llena ese campo y no toca el ticket. La letra perdida es el límite de ADR 0013, no un error del cajero |
| Límite de códigos con `V` | Un código que empieza con `V` en Escaneo abre el consultor en vez de cargarse (igual que `A`, `M`, `B`, `H` y `F`) | Interceptar las lecturas con `V` | Es el límite de ADR 0013 (lectura que empieza con letra). Se acepta y se deja anotado; la solución de fondo (tratar la ráfaga entera) queda para una decisión aparte |

## Decisión
1. **Sin migración ni dependencias nuevas.** La búsqueda usa el esquema existente (`0002`, `0005`, `0006`). `ListarCandidatos` trae como mucho una fila por producto vendible (producto activo, categoría y rubro sin baja, igual que el detalle). `pos` no importa `catalogo`: consume el puerto `Catalogo` con `BuscarProductos` y `ConsultarPrecio`.
2. **Normalización y prefiltro.** `catalogo/dominio/busqueda.go` normaliza a minúsculas, sin acentos y con `ñ`→`n`. El prefiltro usa `LIKE` por palabra con las letras `aeiounc` como `_`; el filtro exacto (todas las palabras, cualquier orden y posición, en nombre+marca) corre en Go. Pruebas: `TestSinAcento_SoloLetrasConVariante` (dominio) y `TestPrefiltroLike_NuncaDeMenos` (SQLite real, con acentos, Ñ, mayúsculas, NBSP, Kelvin, emoji y los comodines `_`, `%`, `\` escapados).
3. **Orden y tope.** Código exacto primero, después prefijo, después alfabético y por id. Tope de 50 filas con `hay_mas`. Texto de 1 a 100 caracteres; solo espacios = `datos_invalidos` (400).
4. **Endpoints:**
   - `GET /api/caja/busqueda?tipo=articulo|nombre|referencia&texto=…` → `{"resultados":[…],"hay_mas":bool}`. 409 sin turno.
   - `GET /api/caja/consultor/{codigo}?origen=teclado|lector` → `{"producto":{…}}`. Sin turno. 404 `codigo_inexistente`, `generico_no_cargado` o `plu_no_cargado`; 400 si el código es inválido; pesable sin precio por kilo se muestra como "Sin precio por kilo".
   - `GET /api/caja/ticket/codigo/{codigo}` y `POST …/ticket/escanear` no cambian.
5. **Packs.** `precio_pack_centavos` y `unidades_por_pack` viajan en cada fila. Si el pack tiene precio propio, se muestra ese; si no, el total es `N × unitario` con `BigInt` en `frontend/src/lib/dinero.ts` (`precioPack`), la misma regla que `pos/dominio/ticket.go`. En `V` se ve "Pack x N: $X" y "Unidad: $Y".
6. **Frontend.** Búsqueda: primera fila resaltada; `↑`/`↓` mueven la selección (en Búsqueda, no son líneas del ticket); `Enter` elige; `Esc` y `Alt+V` cierran. Debounce ~80 ms y secuencia contra respuestas viejas: si el texto cambia mientras se espera, `elegir()` devuelve `null` y no agrega una fila vieja. Sin turno se cierra la búsqueda (el backend la rechaza). `V` con `Enter` consulta lo tecleado; el modal queda abierto hasta `Esc`; sin botón de agregar.
7. **Excepción aceptada a RNF-01 (Dueño, 2026-12-04).** RNF-01 pide consultas SQLite < 10 ms. Medido con 2.000 productos y 2.500 códigos de barras, en Ryzen 5 5500U (`BenchmarkBuscarProductos_RNF01`, anotado en la verificación):

   | Caso | ms |
   | :--- | ---: |
   | `nombre` "yerba mate" | 2,5 |
   | `articulo` "cafe arcor" | 2,1 |
   | `referencia` "1" (coinciden las 2.000 referencias) | 7,9 |
   | `articulo` "779" (coinciden los 2.500 códigos) | **13,2** |
   | `articulo` "7" | **14,3** |

   Los dos casos con **13–14 ms** quedan **por encima del objetivo de 10 ms** y se aceptan como excepción. Son prefijos de un dígito que coinciden con casi todo el catálogo: el costo está en leer las filas de código a Go y en el subselect `IN`. Se probó sin éxito: `CROSS JOIN` y un índice cubriente `codigo_barra(codigo, producto_id)`; ninguno bajó de ~13 ms. Ambos se descartaron (se midieron en una copia de trabajo fuera del repositorio). No se agregó columna normalizada ni índice en memoria.
   - Las búsquedas por texto y por código completo quedan debajo de 10 ms.
   - **Seguimiento:** volver a medir `articulo` "779" y "7" en la PC del local (Ryzen 5 5500U no es la máquina de producción; la PC del local es un equipo de entrada con HDD). Si la medición del local supera lo aceptado, se abre una decisión nueva (columna normalizada en migración nueva, con ADR propio).

## Consecuencias
- Sin migraciones SQLite ni eventos de outbox. Sin auditoría (solo lectura), sin estados nuevos y sin sistemas externos.
- Se suman dos rutas bajo `/api/caja/` con `ProtegerOrigen` y sesión. Ningún cambio de red: sigue en `127.0.0.1`.
- Pruebas heredadas de T-PC1-11 actualizadas (`caja.test.ts`, `modos.test.ts`, `e2e/caja-modos.spec.ts`): `V` ya no es "no disponible" y `A`, `M`, `B` ya muestran resultados. Las de `GET …/ticket/codigo/{codigo}` no cambian (regresión ADR 0014).
- `BuscarCodigosPorPrefijo` se borró (quedó muerto tras la consulta única de candidatos).
- Cambios en `CLAUDE.md`: ninguno. `config/atajos.json` no cambia (`consultar_precio` ya es `V`). La ayuda `H` marca `V` como implementada en `ACCIONES_IMPLEMENTADAS`.
- Sin cambios en `docs/analisis-funcional.md`. Sin propuestas de cambio al documento maestro.
- Benchmark: la excepción de RNF-01 queda registrada acá; el seguimiento de la PC del local se hace en la verificación de esa máquina, no en `make test`.

## Cómo se revierte
Quitar `catalogo/dominio/busqueda.go`, `catalogo/servicio/busqueda.go` y `catalogo/adaptadores/sqlite/busqueda.go` con sus pruebas; quitar `pos/dominio/busqueda.go`, `pos/servicio/busqueda.go`, `pos/adaptadores/http/busqueda.go` y sus rutas en `pos/adaptadores/http/rutas.go`; quitar `BuscarProductos` del puerto `Catalogo` y de sus adaptadores real y falso. En el frontend, quitar `lib/busqueda.ts`, `stores/busqueda.svelte.ts` y `ModalConsultor.svelte`, y volver a `no_disponible` las acciones de búsqueda y `consultar_precio` en `teclado/acciones.ts`. No hay migraciones que deshacer.
