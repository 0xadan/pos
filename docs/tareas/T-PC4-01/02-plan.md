# Plan — T-PC4-01 Etiquetas de balanza y exportación de PLU

Estado: **borrador**

## Resumen (lo que ve el Dueño)
- En caja, el lector lee la etiqueta EAN-13 de la balanza (prefijo `20`, PLU y luego importe o peso, según `balanza_ean`) y agrega el pesable con el importe de la etiqueta (o el peso al precio actual). Si el código está cargado tal cual en un producto, gana el producto. Una etiqueta mal leída (dígito verificador) se rechaza con aviso y sonido.
- El POS deja el archivo `plu.csv` (PLU; nombre; precio por kg; tipo) en una carpeta configurable y lo regenera solo cuando cambia un pesable. En Productos hay un botón «Exportar a la balanza».
- Se prueba con `make test` (tabla + integración + golden del CSV) y `make test-e2e` (escaneo de una etiqueta). La importación en iTegra/Qendra queda pendiente de la balanza real.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/flags/flags.go` | modif. | Validar `balanza_ean`: `valor` ∈ {`importe`,`peso`}; prefijos no vacíos y solo dígitos; `len(prefijo)+plu_digitos+valor_digitos+1 = 13` para cada prefijo; `plu_digitos ≥ 3`; `decimales ≤ 2` (importe) o `≤ 3` (peso) y `≤ valor_digitos`. Un archivo inválido no arranca (como hoy). |
| `backend/internal/pos/dominio/balanza.go` | nuevo | `FormatoBalanza`, `EtiquetaBalanza{PLU int64; ImporteCentavos *Centavos; GramosMilesimas *Milesimas}`, `LeerEtiquetaBalanza(codigo, formato) (EtiquetaBalanza, bool, error)` (bool = 13 dígitos con prefijo de balanza), dígito verificador EAN-13. Conversión con enteros: importe = valor·10^(2−decimales); gramos = valor·10^(3−decimales). Puro, sin E/S. |
| `backend/internal/pos/dominio/errores.go` | modif. | `ErrEtiquetaBalanzaInvalida` (código `etiqueta_balanza_invalida`) y `ErrEtiquetaBalanzaSinValor` (importe o peso 0). |
| `backend/internal/pos/servicio/ticket.go` | modif. | En `resolverProducto`, rama `BuscarCodigoBarra` (solo lector): si `CODIGO_BARRA` no encuentra y `LeerEtiquetaBalanza` dice que es etiqueta → valida, busca por PLU (`BuscarActivoPorPLU`) y completa importe o gramos del pedido. `resolverProducto` devuelve también el pedido resuelto. Multiplicador ≠ 1 o gramos/importe enviados por el cliente con una etiqueta = `datos_invalidos`. `ClasificarCodigo` no cambia. |
| `backend/internal/pos/servicio/busqueda.go` | modif. | `ConsultarPrecio` (consultor `V`): mismo respaldo, muestra el pesable del PLU (sin tocar el ticket). |
| `backend/internal/pos/servicio/servicio.go` | modif. | Campo `formatoBalanza` + `FijarFormatoBalanza(f)` (setter; no cambia los constructores existentes). |
| `backend/internal/shared/outbox/outbox.go` | modif. | `PublicarSiNoHayPendiente(ctx, tx, tipo, payload) (id int64, nuevo bool, err)`: si ya hay una fila `PENDIENTE` de ese tipo, no inserta. Agrupa el aumento masivo (misma tx) y ráfagas de cambios. Sin migración (usa el índice parcial `outbox_pendientes`). |
| `backend/internal/catalogo/dominio/balanza.go` | nuevo | `FilaPLU`, `FormatoPLU` (`generico-1`), `ArchivoPLU(filas, formato) []byte`: encabezado `PLU;NOMBRE;PRECIO_KG;TIPO`, una fila por pesable activo con PLU y precio/kg > 0, orden por PLU, precio con `dinero.FormatearCSV` (`1234,50`), tipo `PESABLE`, UTF-8 sin BOM, fin de línea `\r\n`; el nombre cambia `;`, `"`, tab y saltos por espacio. `ConfigBalanza{ArchivoPLU, FormatoPLU}` + validación (ruta absoluta o vacía). |
| `backend/internal/catalogo/servicio/balanza.go` | nuevo | Puertos `DestinoPLU` (`Escribir(ctx, ruta, contenido) (cambiado bool, err)`) y `PublicadorPLU` (`PublicarSiNoHayPendiente`, `Despertar`). `ExportarPLU(ctx) (ResultadoExportacion, error)` con mutex (lee en `EnLectura`, arma, escribe). `pedirExportacionTx(ctx, tx, antes, despues *Producto)`: publica `PLUBalanzaExportacionPedida` si alguno es PESABLE y cambió PLU, nombre, precio/kg, tipo o activo. Manejador de outbox = `ExportarPLU`. Cargar/Decodificar/Serializar `balanza.json` (sin archivo → valores por defecto). |
| `backend/internal/catalogo/servicio/productos.go` | modif. | Llamar a `pedirExportacionTx` en `CrearProducto`, `guardar` (cubre modificar, precios, aumento masivo, compras e importación de existentes), `BajaProducto`, `ReactivarProducto`; `Despertar` después del commit. |
| `backend/internal/catalogo/servicio/importador.go` | modif. | Ídem al insertar un PESABLE nuevo. |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | `FijarBalanza(destino, publicador, cfg)`; sin publicador no publica (las pruebas viejas no cambian). |
| `backend/internal/catalogo/adaptadores/balanza/archivo.go` | nuevo | Adaptador real: `MkdirAll` 0755, si el contenido es igual no escribe; si no, temporal en la misma carpeta + `fsync` + `rename` + `fsync` de la carpeta. |
| `backend/internal/catalogo/adaptadores/falso/balanza.go` | nuevo | Falso en memoria (último contenido, cantidad de escrituras, modo falla). |
| `backend/internal/catalogo/adaptadores/http/balanza.go` + `rutas.go` | nuevo/modif. | `POST /api/balanza/plu/exportar`. |
| `backend/internal/catalogo/dominio/testdata/plu/generico-1.csv` | nuevo | Golden del formato. |
| `backend/cmd/server/main.go`, `configuracion.go` | modif. | Cargar `balanza.json`, armar adaptador, `FijarBalanza`, `FijarFormatoBalanza`, registrar el manejador en el outbox, sección `balanza` en Configuración (Aplicar en caliente). Ruta por defecto `<POS_DIR_DATOS>/balanza/plu.csv`. |
| `config/balanza.json` | nuevo | `{ "archivo_plu": "", "formato_plu": "generico-1" }` (vacío = ruta por defecto). |
| `frontend/src/lib/productosApi.ts` (+ test) | modif. | `exportarPLU()`. |
| `frontend/src/components/productos/ExportarPLU.svelte` + `views/Productos.svelte` | nuevo/modif. | Botón «Exportar a la balanza» y resultado (ADR 0028: botón visible, sin atajo nuevo). |
| `frontend/src/components/configuracion/Balanza.svelte` + `views/Configuracion.svelte` + `lib/configuracionApi.ts` | nuevo/modif. | Campo «Archivo de PLU de la balanza» (guardar con PIN, como las demás secciones). |
| `docs/decisiones/0050-balanza-etiquetas-plu.md` | nuevo | ADR (ver Decisiones). |
| `docs/propuestas/0035-rn20-codigo-exacto-gana.md` + índice | nuevo/modif. | Propuesta del desvío de RN-20. |
| `CLAUDE.md`, `CHANGELOG.md` | modif. | Línea de Hardware/Balanza con ADR 0050; cambio visible. |

## Diseño
- Módulos: lectura de etiqueta en `pos` (dominio puro + servicio); exportación de PLU en `catalogo` (dueño de los pesables; mismo criterio que las etiquetas de góndola, ADR 0021). `shared/flags` valida el formato; `shared/outbox` gana la publicación agrupada.
- Puertos y adaptadores: `DestinoPLU` (real: archivo atómico; falso: memoria). La balanza no tiene conexión directa: el «sistema externo» es la carpeta que lee iTegra/Qendra. `PublicadorPLU` lo implementa `*outbox.Outbox`.
- Datos: **sin migración**. Se lee `producto` (`plu`, `nombre`, `precio_kg_centavos`, `tipo`, `activo`). Nada nuevo en 7.2.
- Estados (7.4): ninguno nuevo. La etiqueta solo agrega un ítem a una venta `EnCurso` (la regla de cobro abierto sigue igual).
- Outbox: evento `PLUBalanzaExportacionPedida`, payload `{}`, política por defecto (10 intentos con espera). Idempotente: regenera el archivo completo desde la base y no reescribe si el contenido es igual. Si el cambio llega con el evento `EN_PROCESO`, se publica otro y gana el último.
- Reglas de la etiqueta (decisiones del Dueño):
  1. Solo lector (`origen=lector`); tecleado no se interpreta (hueco 14).
  2. `CODIGO_BARRA` exacto activo gana; si no, prefijo + 13 dígitos = etiqueta.
  3. Dígito verificador inválido → rechazo.
  4. PLU por entero (`00101` → 101); fuera de 100–399 o sin pesable activo → `plu_no_cargado` (no ofrece «Crear producto ahora»).
  5. Importe: `AgregarPesablePorImporte` (importe tal cual, gramos informativos, RN-06; costo por kg del producto, RN-17).
  6. Peso: `AgregarPesablePorGramos` al precio vigente.
  7. Sin agrupar ni multiplicador.
- API: `POST /api/balanza/plu/exportar` → `200 {archivo, cantidad, sin_precio, formato, cambiado}`; falla de escritura → `503 {codigo: "exportacion_plu_fallida"}`. Configuración por `PUT /api/configuracion/balanza` (existente, con PIN y auditoría de la sección). El escaneo sigue por la API actual de ticket y la del consultor.
- Mensajes:
  - «La etiqueta de la balanza no se leyó bien. Escaneala de nuevo.»
  - «La etiqueta de la balanza no trae importe.» / «… no trae peso.»
  - «No hay un pesable cargado con el PLU 101.» (existente)
  - «Ese pesable no tiene precio por kilo cargado.» (existente)
  - Botón: «Listo: se exportaron 23 pesables a /var/lib/pos/balanza/plu.csv.» / «El archivo ya estaba al día.» / «No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración.»
  - Pesables sin precio: «3 pesables sin precio por kilo no se exportaron.»
- Frontend: sin cambios en `teclado/` (la etiqueta es una lectura más; RN-15 ya decide el destino). Sin tecla nueva: ayuda `H` sin cambios.

## Plan de pruebas
Reglas: cada prueba cita sus IDs (`// RF-03 RN-20 @PC-4 HU-02 "…"`); sin red, sin hardware, rutas en `t.TempDir()`, `Reloj` falso, sin `time.Sleep`. Ninguna toca Open Food Facts, MP, ARCA ni la impresora (adaptadores falsos: `falso/balanza.go`, `POS_EAN=falso`, `POS_MP=falso`, `POS_IMPRESORA=falso`).

**Datos comunes** (los reconoce el Dueño): «Jamón Cocido» PLU 101, precio/kg $12.000 (1.200.000 c), costo/kg $8.000 (800.000 c); formato por defecto `{prefijos:["20"], plu_digitos:5, valor:"importe", valor_digitos:5, decimales:0}`. Etiqueta del escenario: `2000101012009` (PLU 00101, valor 01200, verificador 9). Importe $1.200 = 120.000 c → cantidad = 120000·1000/1200000 = **100** (100 g, milésimas de kg con 1 g = 1); costo de línea = 800000·100/1000 = **80.000 c**.

Códigos de prueba (12 dígitos + verificador, calculados): `2000101012009` (PLU 101, valor 1200), `2000101001508` (valor 150), `2000101012504` (valor 1250), `2000101000006` (valor 0), `2000101000013` (valor 1), `2000101999997` (valor 99999), `2000099012005` (PLU 99), `2000100012000` (PLU 100), `2000201012008` (PLU 201), `2000399012002` (PLU 399), `2000400012007` (PLU 400), `2100101012006` (prefijo 21). Inválido: `2000101012008`.

### Tanda 1 — dominio puro y validación (tabla Go)
| Prueba | Caso → valor esperado | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestDigitoVerificadorEAN13_RF03` | tabla: `200010101200`→9, `200010100150`→8, `200010101250`→4, `200010100000`→6, `200010199999`→7, `210010101200`→6; `4006381333931` válido (EAN real) | RF-03 | `backend/internal/pos/dominio/balanza_test.go` |
| `TestLeerEtiquetaBalanza_ImporteEscenario_PC4HU02` | `2000101012009`, formato por defecto → ok, `PLU=101`, `ImporteCentavos=120000`, `GramosMilesimas=nil` | RF-03 RN-06 @PC-4 HU-02 | ídem |
| `TestLeerEtiquetaBalanza_Decimales` | importe con `decimales` 0/1/2: valor `00150` → 15000 / 1500 / 150 c; peso con `decimales` 3/2/0 y valor `01250` → 1250 / 12500 / 1.250.000 milésimas; `valor_digitos` 6 y `plu_digitos` 4 con formato válido (suma 13) | RF-03, interp. de `decimales` | ídem |
| `TestLeerEtiquetaBalanza_PesoEmbebido_RF03` | `valor:"peso"`, `decimales:3`, `2000101012504` → `GramosMilesimas=1250`, `ImporteCentavos=nil` | RF-03 RN-06 | ídem |
| `TestLeerEtiquetaBalanza_PLUPorEntero` | `00101`→101, `00100`→100, `00399`→399, `00099`→99 y `00400`→400 (el dominio no filtra rango; lo hace el servicio) | RN-20 hueco 9 | ídem |
| `TestLeerEtiquetaBalanza_NoEsEtiqueta` | falso en `(_, false, nil)`: 12 dígitos; 14 dígitos; letras; vacío; prefijo `21`; `7790001000019` (EAN normal con verificador válido); `2` + 11 dígitos | RN-20.1 | ídem |
| `TestLeerEtiquetaBalanza_VerificadorInvalido` | `2000101012008` → `(_, true, ErrEtiquetaBalanzaInvalida)`, código `etiqueta_balanza_invalida`, sin etiqueta | RN-20, decisión 6 | ídem |
| `TestLeerEtiquetaBalanza_SinValor` | `2000101000006` (importe 0) y peso 0 → `ErrEtiquetaBalanzaSinValor`; `2000101000013` (importe 1 c con `decimales:2`) válido y `=1` | RN-06 | ídem |
| `TestLeerEtiquetaBalanza_MultiplesPrefijos` | `prefijos:["20","21"]`: `2100101012006` es etiqueta; `22…` no | RF-03 | ídem |
| `TestLeerEtiquetaBalanza_SinFloat_RNdinero` | `2000101999997` importe 99999 pesos → 9.999.900 c exacto (sin desborde ni redondeo) | CLAUDE.md dinero | ídem |
| `TestBalanzaEAN_Validacion_RF03` | tabla de `flags` inválidos que **no arrancan**: `valor:"otro"`; prefijo vacío o con letra; `len(prefijo)+plu+valor+1 ≠ 13`; `plu_digitos=2`; `decimales` 3 con importe; 4 con peso; `decimales > valor_digitos`; válidos: el por defecto, peso `decimales:3`, dos prefijos de distinto largo con sus sumas | RF-03 | `backend/internal/shared/flags/flags_test.go` |
| `TestCargarFeatures_BalanzaPorDefecto` | `config/features.json` del repo carga y valida sin error | RF-03 | ídem |
| `TestPublicarSiNoHayPendiente_Agrupa` | 1.ª llamada → `nuevo=true`, id; 2.ª misma tx → `nuevo=false`, mismo id, 1 fila; con fila `EN_PROCESO` → inserta otra; con `PROCESADO` → inserta; otro tipo → inserta; tx con rollback → 0 filas | outbox agrupado | `backend/internal/shared/outbox/outbox_test.go` |

### Tanda 2 — servicio, exportación y catálogo (integración SQLite en `t.TempDir()` + falsos)
| Prueba | Caso → valor esperado | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestEscanear_EtiquetaImporte_Escenario_PC4HU02` | lector, `2000101012009`, «Jamón Cocido» PLU 101 cargado → 1 línea PESABLE: subtotal **120.000 c**, cantidad **100**, costo de línea **80.000 c** (costo/kg del producto); total de la venta 120.000 | RF-03 RN-06 RN-17 @PC-4 HU-02 | `backend/internal/pos/servicio/balanza_test.go` |
| `TestEscanear_EtiquetaImporte_PrecioCambiado_RN06` | precio/kg sube a $15.000 después de imprimir la etiqueta → subtotal sigue 120.000 c, cantidad = 120000·1000/1500000 = **80**; el importe manda | RN-06 | ídem |
| `TestEscanear_EtiquetaPeso_PrecioVigente` | formato peso, `2000101012504` (1250 g), precio $12.000/kg → subtotal 15.000 c (1,25 kg · 12.000), cantidad 1250 | RF-03 RN-06 | ídem |
| `TestEscanear_EtiquetaImporte_CostoEstimado_RN17` | pesable sin costo cargado → costo de línea por margen estimado igual que `AgregarPesablePorImporte`; con costo real usa el real | RN-17 | ídem |
| `TestEscanear_CodigoExactoGana_RN20` | producto NORMAL activo con `CODIGO_BARRA` = `2000101012009` → se agrega el producto (1 u, su precio), no el pesable; mismo código con producto **inactivo** → se toma como etiqueta | RN-20, decisión 11 | ídem |
| `TestEscanear_VerificadorInvalido_Rechazo` | `2000101012008` → `etiqueta_balanza_invalida` («La etiqueta de la balanza no se leyó bien. Escaneala de nuevo.»); ticket sin cambios (0 ítems) | RN-20, decisión 6 | ídem |
| `TestEscanear_EtiquetaSinValor` | `2000101000006` → `ErrEtiquetaBalanzaSinValor` («… no trae importe.»); con peso «… no trae peso.» | RN-06 | ídem |
| `TestEscanear_PLUNoCargado_Etiqueta` | `2000099012005` (PLU 99), `2000400012007` (400) y `2000201012008` (201 sin producto) → `plu_no_cargado` («No hay un pesable cargado con el PLU 101.» con el número que corresponda), sin acción «Crear producto ahora» | hueco 9, 10 | ídem |
| `TestEscanear_PLUDeProductoNoPesable_Rechazo` | PLU 150 que no es PESABLE o PESABLE inactivo → `plu_no_cargado`; PESABLE sin precio/kg → `ErrPesableSinPrecio` («Ese pesable no tiene precio por kilo cargado.») | hueco 10 | ídem |
| `TestEscanear_EtiquetaNoAgrupa_RF60` | dos veces `2000101012009` → 2 líneas separadas ($1.200 cada una), total 240.000 c | RF-60 hueco 13 | ídem |
| `TestEscanear_EtiquetaConMultiplicador_Rechazo` | `3*` + etiqueta → `datos_invalidos`; gramos o importe enviados por el cliente junto con etiqueta → `datos_invalidos`; ticket sin cambios | hueco 13 | ídem |
| `TestEscanear_EtiquetaPorTeclado_NoSeInterpreta` | `origen=teclado` con los 13 dígitos → se busca como `CODIGO_BARRA`, sin etiqueta (no encontrado) | RN-20 hueco 14 | ídem |
| `TestEscanear_EtiquetaConCobroAbierto_Rechazo` | venta con intento de cobro abierto → rechaza igual que hoy (`cobro_abierto`) | CLAUDE.md (reglas de cobro) | ídem |
| `TestEscanear_EAN13Normal_SigueIgual_CP64` | `7790001000019` (EAN normal con producto) y `2100101012006` con formato por defecto → búsqueda normal en `CODIGO_BARRA` | CP-64, RN-20.1 | ídem |
| `TestConsultarPrecio_Etiqueta` | consultor `V` con `2000101012009` → muestra «Jamón Cocido» $12.000/kg, importe 120.000 c y cantidad 100; el ticket sigue vacío; inválida → mismo rechazo | RF-03, RN-20 | `backend/internal/pos/servicio/busqueda_balanza_test.go` |
| `TestArchivoPLU_Golden_Generico1` | filas 101 «Jamón Cocido» 1.200.000 c, 102 «Queso Cremoso» 985.050 c, 201 «Pan Francés» 320.000 c, 301 «Tomate» 249.000 c (se entregan desordenadas) → bytes **iguales** al golden (encabezado `PLU;NOMBRE;PRECIO_KG;TIPO`, `\r\n`, UTF-8 sin BOM, `12000,00`, `PESABLE`, orden por PLU) | 10.4, RF-03 | `backend/internal/catalogo/dominio/balanza_test.go` |
| `TestArchivoPLU_Filtros` | excluye inactivos, sin PLU, precio/kg 0, NORMAL y GENERICO; lista vacía → solo encabezado (golden vacío) | 10.4 | ídem |
| `TestArchivoPLU_NombreSaneado` | nombre `Queso; "Cremoso"\tlight\n` → `Queso  Cremoso  light` (cada `;` `"` tab y salto → un espacio, sin comillas); golden `generico-1-saneo.csv` | 10.4 | ídem |
| `TestArchivoPLU_Determinista` | dos corridas con las mismas filas → bytes idénticos; sin float: precio 985.050 c → `9850,50`, 1 c → `0,01` | idempotencia, dinero | ídem |
| `TestConfigBalanza_Validar` | ruta relativa → error; absoluta o vacía → ok; `formato_plu` desconocido → error | 10.4 hueco 3 | ídem |
| `TestExportarPLU_EscribeArchivo_10_4` | 4 pesables en la base, destino real en `t.TempDir()/balanza/plu.csv` (carpeta inexistente se crea) → archivo == golden; resultado `{cantidad:4, sin_precio:0, cambiado:true}` | 10.4 | `backend/internal/catalogo/servicio/balanza_test.go` |
| `TestExportarPLU_SinPrecio_Informa` | 3 pesables sin precio/kg → no están en el archivo y `sin_precio:3` | 10.4 | ídem |
| `TestExportarPLU_Idempotente` | segunda corrida sin cambios → `cambiado:false`, mismo mtime y bytes, 0 escrituras en el falso | idempotencia | ídem |
| `TestExportarPLU_Atomico` | adaptador real: falla de `rename` simulada (destino es una carpeta) → el `plu.csv` anterior queda intacto y sin `.tmp` huérfano; carpeta sin permiso de escritura → `exportacion_plu_fallida` | atomicidad | `backend/internal/catalogo/adaptadores/balanza/archivo_test.go` |
| `TestArchivo_SinTemporalesYContenidoIgual` | éxito → solo `plu.csv` en la carpeta; mismo contenido → no se reescribe | atomicidad | ídem |
| `TestExportarPLU_Concurrente` | 8 llamadas simultáneas → archivo final íntegro (== golden), sin carreras (`-race`) | mutex | `…/catalogo/servicio/balanza_test.go` |
| `TestCambioPesable_PublicaEvento` | tabla: crear PESABLE, cambiar precio/kg, PLU, nombre, baja, reactivar, importar PESABLE nuevo → 1 `PLUBalanzaExportacionPedida` `PENDIENTE` en la misma tx; cambiar categoría, costo, stock o un NORMAL → 0 eventos; tx con error → 0 eventos | 10.4 hueco 4 | ídem |
| `TestAumentoMasivo_UnSoloEvento` | aumento de +10 % sobre 30 pesables y 50 normales → 1 evento `PENDIENTE` (no 30); después de procesarlo, el archivo tiene los 30 precios nuevos redondeados hacia arriba (RF-40) | RF-40, outbox agrupado | `backend/internal/catalogo/servicio/aumento_balanza_test.go` |
| `TestOutbox_ExportarPLU_AlMenosUnaVez` | procesar el evento dos veces (reentrega) → archivo idéntico, sin error; falla del destino (falso en modo falla) → reintento con espera y a la 2.ª ok; ráfaga de 5 cambios con uno pendiente → 1 evento | outbox idempotente | ídem |
| `TestOutbox_CambioDuranteProceso_Publica` | cambio de precio mientras el evento está `EN_PROCESO` → se publica otro y el archivo final tiene el último precio | outbox | ídem |
| `TestExportarPLU_Reinicio` | evento `PENDIENTE` + reinicio del servicio (reabrir la base) → el worker lo procesa y escribe el archivo | proceso | `backend/internal/catalogo/servicio/balanza_reinicio_test.go` |
| `TestSinPublicador_NoPublica` | catálogo sin `FijarBalanza` → crear pesable no genera eventos (pruebas viejas intactas) | compatibilidad | `…/catalogo/servicio/balanza_test.go` |

### Tanda 3 — API, arranque, flags y pantalla
| Prueba | Caso → valor esperado | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestAPI_ExportarPLU_200` | `POST /api/balanza/plu/exportar` con sesión → `200 {archivo, cantidad:4, sin_precio:0, formato:"generico-1", cambiado:true}`; repetida → `cambiado:false`; sin sesión → 401 | 10.4 | `backend/internal/catalogo/adaptadores/http/balanza_test.go` |
| `TestAPI_ExportarPLU_503` | destino falso en modo falla → `503 {codigo:"exportacion_plu_fallida"}`, mensaje «No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración.» | 10.4 | ídem |
| `TestAPI_EscanearEtiqueta_PC4HU02` | `POST` de escaneo (origen lector) `2000101012009` → 200 con la línea de 120.000 c; inválida → 400 (se agrega `etiqueta_balanza_invalida` a la lista de 400 en `estadoDe`) con `etiqueta_balanza_invalida`; PLU no cargado → `plu_no_cargado` | RF-03 @PC-4 | `backend/cmd/server/balanza_test.go` |
| `TestServidor_ConfigBalanza_PorDefecto` | sin `balanza.json` → ruta `<POS_DIR_DATOS>/balanza/plu.csv` (en `t.TempDir()`); con `archivo_plu` absoluto → esa ruta | hueco 3 | ídem |
| `TestServidor_ManejadorPLURegistrado` | arranque con adaptadores falsos: crear un pesable por API → tras `Despertar` el archivo aparece (sincronizado con el worker, sin `Sleep`) | outbox | ídem |
| `TestConfiguracion_SeccionBalanza` | `PUT /api/configuracion/balanza` con PIN → guarda, audita, aplica en caliente (el siguiente export usa la ruta nueva); sin PIN → rechazo; ruta relativa → `datos_invalidos`; `balanza_ean` sigue solo lectura | ADR 0025 | `backend/cmd/server/configuracion_test.go` (casos nuevos) |
| `exportarPLU` (Vitest) | `productosApi.test.ts`: `POST` a `/api/balanza/plu/exportar`, mapea respuesta y `503` | 10.4 | `frontend/src/lib/productosApi.test.ts` |
| `ExportarPLU.svelte` (Vitest + testing-library) | botón «Exportar a la balanza» visible y habilitado; ok → «Listo: se exportaron 4 pesables a …/plu.csv.»; `cambiado:false` → «El archivo ya estaba al día.»; `sin_precio:3` → «3 pesables sin precio por kilo no se exportaron.»; 503 → mensaje de error con `role="alert"`; doble clic no duplica la llamada | ADR 0028 | `frontend/src/components/productos/ExportarPLU.test.ts` |
| `Balanza.svelte` (Vitest) | campo «Archivo de PLU de la balanza» con valor actual; guardar pide PIN; `balanza_ean` se muestra solo lectura | ADR 0025 | `frontend/src/components/configuracion/Balanza.test.ts` |
| `Teclado/lector: etiqueta` (Vitest) | una ráfaga `2000101012009` + Enter en Escaneo y Búsqueda llega al ticket como lector; en modal de cobro y modal de pesable se ignora con sonido de error (no hay cambios en `teclado/`, la prueba fija que siga así) | RN-15 | `frontend/src/teclado/lector.test.ts` (casos nuevos) |
| `e2e: etiqueta de balanza` (Playwright) | `@PC-4 HU-02`: crea «Jamón Cocido» PLU 101 $12.000/kg costo $8.000; ráfaga `2000101012009` en Escaneo → fila «Jamón Cocido» con «$1.200» y «0,100 kg»; total $1.200; inválida `2000101012008` → aviso con `role="alert"` y ticket intacto; PLU no cargado → aviso sin botón «Crear producto ahora»; con modal de cobro abierto la ráfaga se ignora | RF-03 RN-06 RN-15 @PC-4 | `frontend/e2e/caja-balanza.spec.ts` |
| `e2e: exportar PLU` (Playwright) | en Productos, clic en «Exportar a la balanza» → mensaje «Listo: se exportaron N pesables a …»; segundo clic → «El archivo ya estaba al día.»; el archivo se escribe en la carpeta temporal del backend e2e (`POS_DIR_DATOS`); limpieza del PLU 101 al terminar | 10.4 | `frontend/e2e/productos-balanza.spec.ts` |

### Golden files y vectores
| Archivo | Contenido |
| :--- | :--- |
| `backend/internal/catalogo/dominio/testdata/plu/generico-1.csv` | encabezado + 101 «Jamón Cocido» `12000,00`, 102 «Queso Cremoso» `9850,50`, 201 «Pan Francés» `3200,00`, 301 «Tomate» `2490,00`; todos `PESABLE`, `;`, `\r\n`, UTF-8 sin BOM |
| `…/testdata/plu/generico-1-vacio.csv` | solo la línea de encabezado |
| `…/testdata/plu/generico-1-saneo.csv` | una fila con nombre con `;`, `"`, tab y salto ya reemplazados por espacios |
| `testdata/balanza/etiquetas.json` (vectores Go; opcional compartido con Vitest del e2e) | `[{codigo, formato, plu, importe_centavos|gramos, error}]` con los códigos de arriba; lo lee la tabla de `TestLeerEtiquetaBalanza_*` |
Regenerar un golden exige bandera `-actualizar` explícita (no se reescribe solo). No hay vectores Go↔frontend de cálculo: la etiqueta se resuelve solo en el backend.

### Evidencia de rojo (F3)
Cada tanda debe fallar por **función inexistente** (`LeerEtiquetaBalanza`, `ArchivoPLU`, `PublicarSiNoHayPendiente`, `FijarBalanza`) o por aserción (hoy `2000101012009` da `producto_no_encontrado`). Se usan stubs mínimos que compilen y devuelvan error; se anota en `03-implementacion.md`.

### Orden de tandas
1: dominio + flags + outbox. 2: servicio `pos` + catálogo (exportación, adaptadores, outbox). 3: API, arranque, frontend y Playwright.

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`.
- Criterio manual para el Dueño: con `make dev`, escanear (o pegar como ráfaga) `2000101012009` con «Jamón Cocido» PLU 101 cargado → línea de $1.200 (con `decimales: 0`); cambiar su precio/kg y ver `plu.csv` regenerado.
- Pendiente de balanza (no [Persona] del plan): importar `plu.csv` en iTegra/Qendra y escanear una etiqueta real; se anota en `05-verificacion.md`.

## Decisiones
- ADR necesarios: **0050** — formato `generico-1` (columnas, separador, decimales, CRLF, sin BOM, solo pesables activos con precio), `config/balanza.json`, escritura atómica, evento y agrupamiento por pendiente, regla «código exacto gana», interpretación de `decimales`, validación de `balanza_ean`, adaptador de la carpeta.
- Propuestas al documento maestro: **0035** — RN-20.1: «si el código está en `CODIGO_BARRA` tal cual, gana el producto; si no y es EAN-13 con prefijo de balanza, es etiqueta; dígito verificador inválido se rechaza». También: 10.4.1 «cada vez que cambia un PLU, nombre, precio por kg o estado de un pesable» y la clave `balanza.json` en 10.5 si corresponde.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-dinero, revisor-datos, revisor-caja, revisor-pruebas, verificador.

## Fuera de alcance
- Peso en vivo serie, `K`, CP-03 (`balanza_serie_enabled`).
- Formatos propios de iTegra o Qendra (`formato_plu` deja lugar; se agregan con la balanza comprada).
- Editar `balanza_ean` desde la pantalla (sigue solo lectura, ADR 0025).
- Estado o historial de exportaciones en pantalla, avisos por WebSocket ante falla automática (queda en el log y en el outbox).
- Aviso en el importador por choques con el prefijo `20` (con «código exacto gana» deja de ser problema).

## Riesgos
- Formato genérico no aceptado tal cual por el software del fabricante → `formato_plu` versionado y golden; se ajusta al llegar la balanza.
- Un producto **inactivo** con ese EAN no gana: la etiqueta se toma como balanza (se busca solo entre activos, como hoy).
- Un evento pendiente en espera tras una falla retrasa la próxima exportación hasta su reintento (máx. 10 min); el botón lo cubre.
- Carpeta compartida sin permiso → el evento termina en `ERROR` tras 10 intentos; el próximo cambio publica otro.
- Alternativas descartadas: escribir el archivo dentro de la tx del cambio (rompe la regla del outbox); un evento por producto (el aumento masivo generaría cientos); migración con tabla de exportaciones (no hace falta: el archivo se deriva de `producto`); exportar desde `hardware` (obligaría a un adaptador de lectura del catálogo sin ganancia).
