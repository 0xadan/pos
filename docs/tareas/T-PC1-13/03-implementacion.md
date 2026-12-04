# Implementación: T-PC1-13

## Pruebas en rojo (qa-pruebas, 2026-12-03)
- Go: fallan 6 paquetes (símbolos nuevos indefinidos y 404 en las rutas nuevas); 31 pasan.
- Vitest: 11 fallan / 911 pasan.
- Playwright (caja-busqueda + caja-modos): 16 fallan / 14 pasan.

Precisiones fijadas por las pruebas: texto solo con espacios = `datos_invalidos`; `codigo_exacto` solo cuando coincide un código de barras (una referencia exacta va primera pero se agrega por `producto_id`); la capa HTTP del consultor repite el `codigo` pedido; "No encontramos ese código." lo arma el frontend.

## Backend (dev-backend, 2026-12-03)
Archivos: `catalogo/dominio/busqueda.go` (N), `catalogo/servicio/busqueda.go` (N), `catalogo/servicio/servicio.go` (M, puerto), `catalogo/adaptadores/sqlite/busqueda.go` (N), `pos/dominio/busqueda.go` (N), `pos/servicio/busqueda.go` (N), `pos/servicio/servicio.go` (M, puerto `Catalogo`), `pos/adaptadores/catalogo/adaptador.go` (M), `pos/adaptadores/falso/adaptadores.go` (M), `pos/adaptadores/http/busqueda.go` (N), `pos/adaptadores/http/rutas.go` (M). Sin migración ni dependencias.

Go: 611 pruebas en verde, 3 en rojo por pruebas con datos mal calculados (ver abajo). `go vet` y `staticcheck` (también `-tags e2e`) en verde.

### Desvíos del plan
- **Prefiltro SQL por palabras.** El plan decía leer las ~2.000 filas `id,nombre,marca` y filtrar en Go. Con modernc, cada fila que llega a Go cuesta ~1 µs: la lista completa sola eran 3–5 ms. `ListarNombresActivos(ctx, q, FiltroNombres{Palabras, IDs})` arma un `LIKE … ESCAPE '\'` por palabra donde las vocales, `n`, `c` y toda runa no ASCII van como `_`: deja pasar de más, nunca de menos. El filtro exacto sin acentos sigue en Go (`dominio.CoincideTodas`). Para que el superconjunto sea seguro, `NormalizarTexto` nunca convierte una runa no ASCII en ASCII (el signo Kelvin queda igual).
- **Nombres de los encontrados por código.** Hasta 200 productos se piden por id; con más, una sola lectura de todos los activos sirve para las palabras y para ordenar.
- **`BuscarCodigosPorPrefijo`** hace dos consultas ya ordenadas por su índice (barras y referencias) y las intercala en Go, sin `UNION … ORDER BY`. El contrato no cambia.
- **Filtro de vendibles.** `ListarNombresActivos` y los prefijos filtran por `producto.activo = 1`. La categoría y el rubro sin baja los exige `LeerResultadosBusqueda`, igual que `buscarActivoPor`.
- **Primer código** (`codigo` si no es exacto): primero los de unidad (`unidades_por_pack = 1`), después por código.

### Benchmark RNF-01 (2.000 productos, 2.500 códigos; Ryzen 5 5500U; `-count 5`)
| Caso | ms/op |
| :--- | ---: |
| `nombre` "yerba mate" | 3,1–3,3 |
| `articulo` "cafe arcor" | 2,6–2,7 |
| `articulo` "779" (los 2.500 códigos coinciden) | 11,0–11,6 |
| `referencia` "1" (las 2.000 referencias coinciden) | 8,3–8,4 |

La primera versión, que seguía el plan al pie de la letra, daba 8 / 8 / 17 / 12 ms. Las búsquedas por texto quedan bien abajo de 10 ms. El prefijo de código corto que coincide con casi todo el catálogo queda en el límite o un poco arriba. Ahí manda el costo por fila del driver: solo leer 2.500 filas a Go ya son ~2,5 ms.

### Pruebas que parecen incorrectas (no se tocaron)
1. `catalogo/dominio/busqueda_test.go:130` "parte de palabra": `"yerb ada"` en `"playadito yerba mate 1kg"` espera `true`. "playadito" no contiene "ada" (contiene "aya", "yad", "adi").
2. `catalogo/servicio/busqueda_test.go:244` "B 910": espera Rexona, pero su referencia es `9110`, que no empieza con `910`.
3. `catalogo/servicio/busqueda_test.go:358` "galletita 0": espera 50 filas sin "hay más", pero "Galletita 051" también contiene "0". Coinciden las 51.

## Corrección de 3 pruebas mal escritas (orquestador)
"yerb ada" → "yerb adito" ("playadito" no contiene "ada"); el caso "B 910" ya no espera la referencia 9110; el caso de 50 sin `hay_mas` usa 50 productos "Bizcocho" ("galletita 0" coincidía con las 51). `go test ./...` en verde.

## Frontend (dev-frontend, 2026-12-03)
Archivos: `frontend/src/lib/busqueda.ts` (N), `frontend/src/stores/busqueda.svelte.ts` (N), `frontend/src/components/ModalConsultor.svelte` (N), `frontend/src/components/PanelBusqueda.svelte` (M), `frontend/src/views/CajaPC.svelte` (M), `frontend/src/teclado/caja.ts`, `modos.ts`, `acciones.ts` (M). Sin dependencias nuevas. No se tocaron pruebas ni `backend/`.

Evidencia:
- `make test`: Go 37 paquetes `ok`; Vitest 946/946 (25 archivos).
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 0 errores y 0 avisos).
- `make test-e2e`: 52 pasan, 1 falla y 6 no corren (la spec es serial) por la prueba mal escrita de abajo. Con una copia temporal de `caja-busqueda.spec.ts` que solo suma `importe_centavos: null` a esos dos cuerpos esperados (ya borrada), la spec da 13/13 y `caja-modos.spec.ts` 17/17.

### Prueba que parece incorrecta (no se tocó)
`frontend/e2e/caja-busqueda.spec.ts:404-407` y `:454-456` comparan con `toEqual` el cuerpo de `POST /api/caja/ticket/escanear` sin la clave `importe_centavos`. El cliente la manda siempre (`null` si no hay importe), y eso lo exige `frontend/src/lib/ticket.test.ts:221-226` (`importe_centavos: null` con `toEqual`). Las dos pruebas no pueden pasar a la vez. Arreglo propuesto: agregar `importe_centavos: null` a esos dos cuerpos esperados de la e2e, o comparar con `toMatchObject`. La segunda (CP-25 con lector) fallaría igual aunque no hubiera código nuevo: usa el camino del lector de T-PC1-11.

### Desvíos y decisiones
- **V seguida de una lectura a menos de `lector_umbral_ms`.** El detector junta `v` y los dígitos en una sola ráfaga (`v7791…`) con el destino del modo en que arrancó (Escaneo → ticket, hallazgo 1 de T-PC1-11). Le pasa a la e2e "la lectura del lector llena el campo", donde Playwright escanea enseguida después de apretar `v`. En `CajaPC.alLeer`: si el consultor quedó abierto y la ráfaga arrancó afuera, la primera tecla fue la que lo abrió. La lectura va al consultor sin esa letra (la tecla vigente de `consultar_precio`), con origen `lector`. Es el mismo límite de ADR 0013 que el plan anota en "Riesgos": un código que empieza con `V` en Escaneo abre el consultor.
- **↑/↓ en Búsqueda andan con tecla repetida** (mantener apretada recorre la lista). `Enter` repetido no elige, como pide la prueba.
- **`elegir()` devuelve `null` si el texto cambió mientras esperaba** la respuesta, para no agregar una fila vieja. La caja suena error y la búsqueda sigue abierta.
- **Errores al elegir una fila que no cierran la búsqueda:** pesable con N* ("El multiplicador no aplica a productos pesables.") o sin precio por kilo (aviso "Ese pesable no tiene precio por kilo cargado."), y NORMAL que el backend rechaza (error bajo "Código"). En todos queda la búsqueda abierta con su texto.
- **Filas:** nombre, marca, "Ref. N", código, PLU o código de genérico. El precio sale como "$X", "$X/kg", "Sin precio por kilo" o "Precio libre". Con `codigo_exacto` de un pack se ve "Pack x N: $X".
- **Ficha del consultor:** pack "Pack x N: $X" y "Unidad: $Y". Si el pack no tiene `precio_pack_centavos`, se muestra "Pack x N" sin calcular el total (el frontend no calcula precios).
- **Sin turno se cierra la búsqueda** (`$effect`), porque el backend la rechaza con 409.
- Pendiente para otro rol: ADR `docs/decisiones/0015-busqueda-consultor.md` y la entrada de `CHANGELOG.md` que lista el plan.

## Orquestador: corrección de prueba e2e
Se agregó `importe_centavos: null` en dos cuerpos esperados de `caja-busqueda.spec.ts` (contradecían `ticket.test.ts`). `make test-e2e`: 59/59.

## Correcciones de la revisión F4, ronda 1 (dev-backend, 2026-12-03)
Esta sección reemplaza los desvíos de "Backend" sobre el prefiltro, los nombres por id y el primer código. Las 3 pruebas mal calculadas ya estaban corregidas en el árbol.

1. **Una consulta de candidatos (RNF-01).** El puerto cambia: `ListarCandidatos(ctx, q, FiltroCandidatos{Palabras, PrefijoReferencia, PrefijoBarra})` reemplaza a `ListarNombresActivos` y a `BuscarCodigosPorPrefijo`. Devuelve como mucho una fila por producto vendible.
   - Filtra por referencia con `GLOB ?1`, por CODIGO_BARRA con `p.id IN (subselect GLOB ?2)` y por un `LIKE` por palabra.
   - `por_codigo` usa `CASE WHEN <palabras> THEN EXISTS(... por codigo_barra_producto) ELSE 1 END`. Así el IN se calcula una sola vez: duplicado en el SELECT costaba ~5 ms más.
   - Medí `IN` contra `EXISTS` correlacionado en el WHERE: `EXISTS` daba 19 ms contra 18 ms con el IN repetido, y 12,7 ms con el IN una sola vez.
   - Los exactos van aparte por índice: `BuscarActivoPorReferencia` y `BuscarActivoPorCodigoBarra`, que trae el pack.
   - `Candidato.Normal` (opcional) evita normalizar dos veces en `OrdenarYRecortar`. `BuscarCodigosPorPrefijo` queda en el adaptador solo por su prueba de contrato: la búsqueda ya no lo usa y se puede borrar junto con esa prueba.
2. **B no mira `codigo_barra`.** Sin tope de 5000: la consulta única no corta filas. Las referencias nunca quedan afuera.
3. **Invariante del prefiltro.** `dominio.LetrasConVariante = "aeiounc"` lo usa `patronLike`. Pruebas: `TestSinAcento_SoloLetrasConVariante` (dominio) y `TestPrefiltroLike_NuncaDeMenos` (SQLite real). Cubren toda subcadena de acentos, Ñ, Ç, Ü, mayúsculas, NBSP, Kelvin, emoji, `_`, `%` y `\`; también prueban que los comodines del usuario se escapan. La mutación "sacar la n" hace fallar 19 casos.
4. **Vendibles.** Los candidatos usan la misma condición que el detalle: producto activo, categoría y rubro sin baja. Prueba: `TestBuscarProductos_SoloVendibles_RF01`; con 50 vendibles más uno de una categoría de baja, "hay más" queda en false. Sin el filtro, falla.
5. **EXPLAIN.** `TestPlanes_ConsultasReales_RNF01` corre sobre las constantes reales (`consultaCandidatos`, `selectResultados`) con sus parámetros:
   - B: por `producto_referencia_activo`, sin `codigo_barra`.
   - A con dígitos: rango por la PK de `codigo_barra` y `EXISTS` por `codigo_barra_producto`, IN no correlacionado y una sola vez.
   - Detalle: por `codigo_barra_producto`.
6. **`codigo` sin exacto.** Solo un código con `unidades_por_pack = 1`; si no hay, null. Prueba: `TestBuscarProductos_CodigoSoloDeUnidad_RF34`.

Prueba del punto 2: `TestBuscarProductos_ReferenciaNoQuedaAfuera_RF01` usa 5.100 códigos y una referencia que ordena después de todos. Además, el benchmark suma `articulo "7"` y `referencia "7"`.

Go: 621 pruebas en verde. `go vet` y `staticcheck` (también `-tags e2e`) en verde.

### Benchmark RNF-01 (Ryzen 5 5500U, 200x, `-count 5`)
| Caso | ms/op |
| :--- | ---: |
| `nombre` "yerba mate" | 3,35–3,47 |
| `articulo` "cafe arcor" | 2,49–3,01 |
| `articulo` "779" (coinciden los 2.500 códigos) | **13,07–13,37** |
| `articulo` "7" | **13,47–13,71** |
| `referencia` "1" (coinciden las 2.000 referencias) | 7,78–7,89 |
| `referencia` "7" | 0,24–0,25 |

**Siguen arriba de 10 ms:** `articulo "779"` (~13,2 ms) y `articulo "7"` (~13,5 ms). La versión anterior, con dos consultas, daba ~11 ms en "779". Casi todo el costo está en el subselect `IN` sobre 2.500 códigos. La PK de `codigo_barra` no cubre `producto_id`, así que cada código lee además su fila de la tabla, y después SQLite arma la lista del IN. Solo eso son ~5 ms en modernc. No agregué índice en memoria ni columna nueva.

## Correcciones de la revisión F4, ronda 1 (dev-frontend, 2026-12-03)
Archivos: `frontend/src/lib/dinero.ts` (`precioPack`), `frontend/src/lib/busqueda.ts` (`textoPack`), `frontend/src/stores/busqueda.svelte.ts`, `frontend/src/components/ModalConsultor.svelte`, `frontend/src/components/PanelBusqueda.svelte`, `frontend/src/views/CajaPC.svelte`. Pruebas agregadas en `src/lib/dinero.test.ts`, `src/lib/busqueda.test.ts`, `src/stores/busqueda.svelte.test.ts` y `e2e/caja-busqueda.spec.ts` (bloque "F4"). No se tocó `backend/`. El cambio del backend (`codigo` sin exacto = solo de unidad) no pide cambios en el frontend: la fila muestra el código que llega.

1. **Pack sin precio propio.** `precioPack(unidades, unitario, propio)` usa el precio propio si lo hay; si no, N × unitario con BigInt. Es la misma regla que `pos/dominio/ticket.go`. `textoPack` arma "Pack x N: $X" para la ficha de V, que suma "Unidad: $Y", y para la fila con `codigo_exacto`. e2e: pack x4 sin precio a $800 muestra "Pack x 4: $3.200" en V y en la fila, y el ticket cobra $3.200 con 4 unidades.
2. **Campo de V seleccionado al llegar ficha o error.** `ModalConsultor` recibe `respuesta {codigo, marca}`. Si el campo todavía tiene el código consultado, lo selecciona; si el cajero escribió otra cosa mientras esperaba, solo enfoca. e2e: tres consultas seguidas sin `fill('')`, con la selección `[0,13]` tras ficha y tras error. Con una respuesta demorada 800 ms, lo tecleado mientras tanto queda (`779370400092877`) y sin selección.
3. **Selección movida sobre filas viejas.** Si ↑/↓ o un clic mueven la selección con la búsqueda pendiente o en vuelo, `elegir()` devuelve `null` y la caja suena error. Al llegar las filas nuevas, la primera queda resaltada y el próximo Enter elige. Vitest: con debounce pendiente y con búsqueda en vuelo. Con las filas al día, sí elige la movida.
4. **`v` + EAN + Enter en una sola ráfaga** (5 ms por tecla), con turno y sin turno. El campo queda sin la `v` y la consulta va con origen `lector`. No sale ningún POST ni aviso. Con turno, "Código" conserva el `12` tecleado antes, y sin turno no aparece "Abrí la caja con F antes de escanear.".
5. **Lectura en Búsqueda.** Si el texto vuelve a ser el de las filas vigentes (mismo tipo, sin error), `escribir()` conserva filas y selección sin pedir de nuevo. Vitest, y e2e: ↓, lectura de Coca y la fila 2 sigue resaltada sin GET nuevo. Enter agrega Playadito.
6. **Enter en vuelo + Esc.** `elegir()` devuelve `null` y la caja no suena si la búsqueda ya está cerrada. Vitest, y e2e con la respuesta demorada: 0 tonos nuevos, ningún POST.
7. **Enter con la búsqueda en error.** La relanza y devuelve `null` sin agregar. Si vuelve bien, no suena error; el próximo Enter agrega. Vitest, y e2e: primer pedido abortado ("Sin conexión con el sistema."), Enter muestra las 3 filas sin POST ni tono, y el segundo Enter agrega Mañanita.

Evidencia: `make test` verde (Go ok, Vitest 958/958). `make lint` verde. `make test-e2e` 66/66.
