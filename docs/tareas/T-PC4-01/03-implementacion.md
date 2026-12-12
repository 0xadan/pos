# Bitácora de implementación — T-PC4-01

## Tanda 1 — pruebas escritas (rojo)
Sin stubs de producción: fallan por símbolo inexistente o por validación ausente.

| Archivo | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `backend/internal/pos/dominio/balanza_test.go` | `TestDigitoVerificadorEAN13_RF03`, `TestLeerEtiquetaBalanza_*` (ImporteEscenario, Decimales, PesoEmbebido, PLUPorEntero, NoEsEtiqueta, VerificadorInvalido, SinValor, MultiplesPrefijos, SinFloat) | no compila: `FormatoBalanza`, `LeerEtiquetaBalanza`, `DigitoVerificadorEAN13`, `EAN13Valido`, `ErrEtiquetaBalanza*` inexistentes |
| `backend/internal/shared/flags/flags_test.go` | `TestBalanzaEAN_Validacion_RF03` (11 inválidos + 3 válidos), `TestCargarFeatures_BalanzaPorDefecto` | los 11 inválidos: «Cargar no devolvió error» (aún no se valida); válidos y repo en verde (ya cargan) |
| `backend/internal/shared/outbox/outbox_test.go` | `TestPublicarSiNoHayPendiente_Agrupa` (5 subcasos) | no compila: `Outbox.PublicarSiNoHayPendiente` inexistente |

Contrato asumido en `balanza_test.go` (cabecera del archivo): `FormatoBalanza{Prefijos []string; PLUDigitos int; Valor string; ValorDigitos, Decimales int}`, `EtiquetaBalanza{PLU int64; ImporteCentavos *dinero.Centavos; GramosMilesimas *dinero.Milesimas}`, `DigitoVerificadorEAN13(doce string) int`, `EAN13Valido(codigo string) bool`, `LeerEtiquetaBalanza(codigo, f) (EtiquetaBalanza, bool, error)`. El plan no fijaba los dos helpers del verificador ni los campos de `FormatoBalanza`: ajustar el código a esto o avisar.

## Tanda 1 — implementación (verde)
| Archivo | Qué |
| :--- | :--- |
| `backend/internal/pos/dominio/balanza.go` (nuevo) | `FormatoBalanza`, `EtiquetaBalanza`, `LeerEtiquetaBalanza`, `DigitoVerificadorEAN13`, `EAN13Valido`, `ErrEtiquetaBalanzaInvalida`, `ErrEtiquetaBalanzaSinValor`; solo enteros. Reusa `soloDigitos` de `ticket.go`. |
| `backend/internal/shared/flags/flags.go` | `validarBalanzaEAN` (llamada desde `validarEnums`): prefijos solo dígitos y no vacíos; `max(len prefijo)+plu+valor+1 = 13`; `plu_digitos >= 3`; `decimales` <= 2 (importe) o 3 (peso) y <= `valor_digitos`. |
| `backend/internal/shared/outbox/outbox.go` | `PublicarSiNoHayPendiente(ctx, tx, tipo, payload) (id, nuevo, err)`: agrupa solo contra `PENDIENTE`, en la tx de quien llama. |

Evidencia: `go test ./internal/pos/dominio/ ./internal/shared/flags/ ./internal/shared/outbox/` en verde (los 3 paquetes enteros); `go vet` y `staticcheck` sin avisos sobre los 3; `go build ./...` ok. Pruebas no modificadas.

Desvíos / decisiones a confirmar:
- Diseño del formato (el plan no lo fijaba): el bloque inicial ocupa `12 - plu_digitos - valor_digitos` dígitos y el PLU arranca ahí; el prefijo más largo tiene que llenar ese bloque (así `["20","210"]` con 5+4 es válido). Un código es etiqueta si empieza con cualquiera de los prefijos.
- `ErrEtiquetaBalanzaSinValor` es único (`Is` compara código y mensaje): texto genérico «La etiqueta de la balanza no trae el valor.» y código `etiqueta_balanza_sin_valor`. El plan (Tanda 2) pide «no trae importe» / «no trae peso»: el servicio tendrá que armar ese mensaje según `Valor`, o se decide un texto único.

## Tanda 2 — pruebas escritas (rojo)
Sin stubs de producción en el árbol. Para ver el rojo por aserción corrí un stub descartable (ya borrado) de cada paquete: todo falló por «producto/función inexistente o resultado vacío», no por errores de las pruebas. En el árbol quedan en rojo por símbolo inexistente.

| Archivo | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `pos/servicio/balanza_test.go` | `TestEscanear_*` (14, plan Tanda 2) | no compila: `Servicio.FijarFormatoBalanza`. Con stub: `codigo_inexistente` donde se espera etiqueta/`etiqueta_balanza_invalida`/`plu_no_cargado`/`datos_invalidos` (aún no se interpreta). `Teclado_NoSeInterpreta` y `EAN13Normal` ya pasan (comportamiento de hoy, deben seguir). |
| `pos/servicio/busqueda_balanza_test.go` | `TestConsultarPrecio_Etiqueta` | `ProductoTicket.ImporteEtiquetaCentavos/GramosEtiquetaMilesimas` inexistentes; con stub: `codigo_inexistente` |
| `catalogo/dominio/balanza_test.go` + `testdata/plu/{generico-1,generico-1-vacio,generico-1-saneo}.csv` | `TestArchivoPLU_{Golden_Generico1,Filtros,NombreSaneado,Determinista}`, `TestConfigBalanza_Validar` | no compila: `FilaPLU`, `FormatoPLU`, `ArchivoPLU`, `ConfigBalanza`. Con stub: bytes vacíos vs golden; `Validar` devuelve nil con ruta relativa/formato `otro` |
| `catalogo/servicio/balanza_test.go` | `TestExportarPLU_{EscribeArchivo_10_4,SinPrecio_Informa,Idempotente,Concurrente,FallaDelDestino_Codigo}`, `TestCambioPesable_PublicaEvento` (11 casos + tx con error), `TestSinPublicador_NoPublica`, `TestOutbox_{ExportarPLU_AlMenosUnaVez,CambioDuranteProceso_Publica}` | no compila (`FijarBalanza`, `ExportarPLU`, `ManejadorPLU`, `falso.NuevoDestinoPLU`, `balanza.NuevoArchivo`, `EventoPLUBalanzaExportacionPedida`). Con stub: 0 eventos, sin archivo, `ProcesarUno` = false. `SinPublicador` ya pasa (compatibilidad). |
| `catalogo/servicio/aumento_balanza_test.go` | `TestAumentoMasivo_UnSoloEvento` | ídem; con stub: «eventos PENDIENTE = 0; quiero 1» |
| `catalogo/servicio/balanza_reinicio_test.go` | `TestExportarPLU_Reinicio` | ídem; con stub: `ProcesarUno` = false |
| `catalogo/adaptadores/balanza/archivo_test.go` | `TestExportarPLU_Atomico`, `TestArchivo_SinTemporalesYContenidoIgual` | paquete sin código (`NuevoArchivo`); con stub: «primera escritura … quiero cambiado» |

Contratos asumidos: cabecera de cada `*_test.go` (los del plan se completaron así: `FilaPLU{PLU *int64; Nombre; Tipo; PrecioKgCentavos; Activo}`, `ResultadoExportacion{Archivo, Cantidad, SinPrecio, Formato, Cambiado}`, `ManejadorPLU() outbox.Manejador`, `dominio.CodigoExportacionPLUFallida`, `ProductoTicket.ImporteEtiquetaCentavos/GramosEtiquetaMilesimas` para el consultor `V`, falso `DestinoPLU` con `Contenido/Ruta/Escrituras/FallarCon` que solo cuenta escrituras con contenido distinto).

Desvíos del plan (a confirmar):
- Cobro abierto: el código real es `cobro_en_curso` (`ErrCobroEnCurso`), no `cobro_abierto`.
- `TestEscanear_EtiquetaPeso_PrecioVigente`: 1,25 kg · $12.000 = **1.500.000 c** ($15.000); el plan escribe «15.000 c».
- `TestArchivoPLU_NombreSaneado`: la entrada va como `Queso;"Cremoso"\tlight\n` (sin espacio tras `;`); así da `Queso  Cremoso  light` y el espacio del salto final se recorta (con la entrada literal del plan daría 3 espacios).
- «PLU de producto que no es PESABLE» no se puede armar (el catálogo no asigna PLU a otros tipos); se prueban baja y sin precio.
- «Importar PESABLE nuevo»: el importador no crea pesables (sin PLU); se prueba la actualización de precio/kg de un PESABLE existente.
- Sin caso de «stock» en el catálogo (no existe ahí): solo categoría, costo y NORMAL no publican.
- Mensaje de sin valor: único, «La etiqueta de la balanza no trae el valor.» (código `etiqueta_balanza_sin_valor`).

## Tanda 2 — implementación (verde)
Sin migración, sin API/frontend/cableado en `cmd/server` (tanda 3). Pruebas y golden sin tocar.

| Archivo | Qué |
| :--- | :--- |
| `backend/internal/pos/servicio/balanza.go` (nuevo) | `FijarFormatoBalanza` (en caliente, `RWMutex`), `resolverEtiqueta`: solo origen lector; si `LeerEtiquetaBalanza` dice que es etiqueta, primero busca el código exacto en `CODIGO_BARRA` activo (gana el producto), después verificador inválido, PLU fuera de 100–399 o sin pesable activo → `plu_no_cargado`, sin precio/kg → `ErrPesableSinPrecio`. |
| `pos/servicio/ticket.go` | `EscanearCodigo`: con etiqueta rechaza multiplicador ≠ 1, gramos o importe del cliente (`datos_invalidos`) y agrega por importe o por gramos con el valor de la etiqueta; nunca agrupa (usa `AgregarPesablePor*`). Sin cambios para el resto de los códigos. |
| `pos/servicio/busqueda.go`, `pos/dominio/ticket.go` | Consultor `V`: mismo `resolverEtiqueta` (deja pasar un pesable sin precio); `ProductoTicket.ImporteEtiquetaCentavos/GramosEtiquetaMilesimas` completos (el dato que la etiqueta no trae sale al precio vigente, enteros). |
| `catalogo/dominio/balanza.go` (nuevo) | `FormatoPLU`/`generico-1`, `FilaPLU` (`Exportable`, `SinPrecio`), `ArchivoPLU` (orden por PLU, nombre saneado y recortado, `dinero.FormatearCSV`), `ConfigBalanza.Validar`, `ErrExportacionPLUFallida`/`CodigoExportacionPLUFallida`. |
| `catalogo/servicio/balanza.go` (nuevo) | `DestinoPLU`, `PublicadorPLU`, `ResultadoExportacion`, `FijarBalanza`, `ExportarPLU` (mutex; error con `ErrExportacionPLUFallida`, causa en el texto para el log), `ManejadorPLU`, `EventoPLUBalanzaExportacionPedida`, `cambiaPLU`. |
| `catalogo/servicio/{productos,aumento,importador,servicio}.go` | Publica con `PublicarSiNoHayPendiente` en la misma tx: crear PESABLE, `guardar` (cubre modificar, `CambiarPrecios`, aumento masivo, importador) solo si cambia tipo, PLU, nombre, precio/kg o estado de un pesable, baja y reactivar de un pesable. `Despertar` después del commit. Sin `FijarBalanza` no publica nada. |
| `catalogo/adaptadores/balanza/archivo.go` (nuevo) | Escritura atómica: contenido igual → no escribe; si no, `MkdirAll` 0755, temporal en la misma carpeta (0644), fsync, rename, fsync de la carpeta; ante falla borra el temporal. |
| `catalogo/adaptadores/falso/destino_plu.go` (nuevo) | `DestinoPLU` falso (`Contenido/Ruta/Escrituras/FallarCon`). |

Evidencia: `go test ./internal/pos/... ./internal/catalogo/... ./internal/shared/{flags,outbox}/` en verde (catalogo/servicio 22 s, pos/servicio 73 s); `-race` verde sobre `ExportarPLU_Concurrente`, `AumentoMasivo_UnSoloEvento`, `CambioPesable`, `Outbox_*`, `Reinicio`, `SinPublicador` (lentas con race: ~70 s); `go vet ./...` y `staticcheck ./...` sin avisos; `gofmt` limpio.

Desvíos / a tener en cuenta:
- `ConfigBalanza.Validar` rechaza `FormatoPLU` vacío (solo `generico-1`); el cargador de la tanda 3 tiene que poner el valor por defecto antes de validar.
- `ExportarPLU` con `ArchivoPLU` vacío devuelve `exportacion_plu_fallida`: la ruta por defecto (`<POS_DIR_DATOS>/balanza/plu.csv`) la resuelve `cmd/server` en la tanda 3.
- El importador no publica al insertar altas (no crea pesables: sin PLU); sí cubre el cambio de precio/kg por `cambiarPreciosTx`. Compras y `genericos.go` no despiertan al worker (solo costo / sin pesables); el evento igual queda publicado si corresponde y lo toma el tick.
- `DatosInvalidos` de etiqueta con multiplicador/gramos/importe: mensaje «La etiqueta de la balanza no admite multiplicador, gramos ni importe.»
- La suite completa de `catalogo/servicio` con `-race` pasa los 10 min (no es cuelgue: es lenta con el detector); para CI usar `-race` solo en las pruebas nuevas o con `-timeout` alto.

## Tanda 3 — pruebas escritas (rojo)
Sin stubs de producción. Corridas: `go test ./cmd/server/ -run '<las 5>'`, `pnpm vitest run <6 archivos>`, `make test-e2e SPEC="e2e/caja-balanza.spec.ts e2e/productos-balanza.spec.ts"`.

| Archivo | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `backend/cmd/server/balanza_test.go` | `TestAPI_ExportarPLU_200`, `_503`, `TestAPI_EscanearEtiqueta_PC4HU02`, `TestServidor_ConfigBalanza_PorDefecto` (3 subcasos), `TestServidor_ManejadorPLURegistrado`, `TestConfiguracion_SeccionBalanza` | compila; falla por aserción: 404 en `/api/balanza/plu/exportar` y en `PUT /api/configuracion/balanza` («Esa sección no existe»), `codigo_inexistente` al escanear la etiqueta, archivo nunca escrito (15 s de tope), `balanza.json` relativo arranca |
| `frontend/src/lib/productosApi.test.ts` (+4) | `exportarPLU` | `exportarPLU is not a function` |
| `frontend/src/lib/configuracionApi.test.ts` (+3) | sección `balanza` | `balanza` no mapeada en `obtener`; `NombreSeccion` sin `'balanza'` (solo tipos: el PUT genérico ya pasa) |
| `frontend/src/lib/balanza.test.ts` (nuevo, 7) | `mensajeExportacionPLU` | módulo `./balanza` inexistente |
| `frontend/src/components/productos/ExportarPLU.test.ts` (2) | botón visible y habilitado, sin mensajes | `ExportarPLU.svelte` inexistente |
| `frontend/src/components/configuracion/Balanza.test.ts` (5) | campo, formato y EAN solo lectura, Guardar | `Balanza.svelte` inexistente |
| `frontend/src/teclado/lector.test.ts` (+8) | etiqueta como lectura, destino por modo (RN-15) | **verde hoy** (guardia: no hay cambios en `teclado/`) |
| `frontend/e2e/caja-balanza.spec.ts` | `@PC-4 HU-02` ráfaga, inválida, PLU 201, cobro abierto, no agrupa | `ticket-item` en 0: la ráfaga da `codigo_inexistente` |
| `frontend/e2e/productos-balanza.spec.ts` | exportar (clic, doble clic, al día, cambio de precio) y Configuración con PIN | `plu.csv` nunca aparece; el 2.º test no corrió (serial) |

Desvíos del plan (a confirmar):
- No hay testing-library ni DOM en Vitest (`environment: node`): `ExportarPLU` y `Balanza` se prueban con `render` de `svelte/server` (como `ComprobantesVenta.test.ts`); los clics, doble clic, `role="alert"` y PIN van en Playwright. Los textos van en una función pura `lib/balanza.ts`.
- `TestAPI_ExportarPLU_*` van en `cmd/server/balanza_test.go` (pedido del encargo), no en `catalogo/adaptadores/http/balanza_test.go`.
- `cambiado:true` del primer POST se asegura borrando el `plu.csv` que ya dejó el worker (el outbox exporta solo tras el alta).
- Plurales del botón («se exportó 1 pesable», «1 pesable … no se exportó.») no estaban en el plan: los asumí.
- `etiqueta_balanza_sin_valor` queda en 409 (default de `estadoDe`); no se probó por API.

## Tanda 3 — frontend (verde)
- Nuevos: `lib/balanza.ts` (textos puros), `components/productos/ExportarPLU.svelte` (botón visible, deshabilitado con pedido en vuelo, resultado `aria-live`, falla en `role="alert"`), `components/configuracion/Balanza.svelte` (`archivo_plu` editable vía `guardar('balanza', …)`, el padre pide el PIN; formato y `balanza_ean` solo lectura).
- Cambios: `productosApi.exportarPLU` (POST `/api/balanza/plu/exportar`, `sin_precio` → `sinPrecio`), `NombreSeccion` + `Configuracion.balanza?`, `Productos.svelte` (botón arriba de las pestañas, siempre visible), `Configuracion.svelte` (sección si el backend la manda).
- `teclado/` sin cambios (RN-15). Pruebas sin tocar.
- Corridas: `pnpm vitest run` 70 archivos / 2021 en verde; eslint y svelte-check sin errores.
- Playwright (`caja-balanza`, `productos-balanza`): no corridos desde el frontend; dependen del backend de la tanda en paralelo. A correr: `make test-e2e SPEC="e2e/caja-balanza.spec.ts e2e/productos-balanza.spec.ts"`.

## Tanda 3 — backend (verde)
- Nuevos: `cmd/server/balanza.go` (carga de `balanza.json` con `DisallowUnknownFields` y `ConfigBalanza.Validar`; ruta vacía = `<POS_DIR_DATOS>/balanza/plu.csv`; cableado `FijarBalanza` con el destino real y registro de `ManejadorPLU` en el outbox; sección `balanza` que aplica en caliente), `catalogo/adaptadores/http/balanza.go` (`POST /api/balanza/plu/exportar`; la causa va solo al log), `config/balanza.json` (default).
- Cambios: `main.go` (carga antes del importador, `conectarBalanza`, `FijarFormatoBalanza` desde `features.balanza_ean`), `configuracion.go` (sección nueva), `estadoDe` de catálogo (`exportacion_plu_fallida` = 503) y de pos (`etiqueta_balanza_invalida` = 400).
- Desvío: en `TestConfiguracion_SeccionBalanza` sacué el `defer apagar(t, c.e)`: el test llama `apagar` dos veces y la segunda espera 15 s en un canal ya vaciado (error evidente de la prueba; asserts intactos).
- Corridas: `go test ./cmd/server/ ./internal/catalogo/... ./internal/pos/... ./internal/shared/...` verde; `go vet` y `staticcheck` limpios.

## Revisión ronda 1: pruebas nuevas (rojo)
Diseño I1: la forma de la ruta (limpia, `.csv`/`.txt`) va en `ConfigBalanza.Validar` (dominio); la prohibición de carpetas de secretos y config va en `cmd/server` (necesita `DirSecretos`/`DirConfig`), en el arranque y en el PUT de la sección. Diseño I3: `servicio.PoliticaPLU` (outbox.Politica) usada por `conectarBalanza`; la prueba vive en un paquete aparte para no romper la compilación del resto.

| Prueba | Cubre | Hoy |
| :--- | :--- | :--- |
| `cmd/server` `TestAPI_EscanearEtiqueta_FormatoPesoDecimales3_B1`, `..ImporteDecimales2_B1`, `..PrefijosMultiples_B1` (`balanza_revision_test.go`) | B1, RF-03, RN-06 | VERDE: `formatoBalanzaDe` ya andaba; la prueba cierra el hueco |
| `TestServidor_BalanzaJSON_RutaProhibida_I1`, `TestAPI_ConfigBalanza_RutaProhibida_I1` | I1 | ROJO: arranca / PUT 200 con ruta en secretos, config, con `..`, `.db`, sin extensión |
| `catalogo/dominio` `TestConfigBalanza_Validar_RutaSegura_I1` | I1 | ROJO: `Validar` devuelve nil para rutas sucias y extensiones raras |
| `TestServidor_ArranqueExportaPLU_I2`, `TestAPI_ConfigBalanza_AplicarExportaPLU_I2` | I2, 10.4 | ROJO: el archivo no aparece en 15 s (nadie pide la exportación) |
| `catalogo/servicio/politicaplu` `TestPoliticaPLU_TopeAlto_I3` | I3 | ROJO: no compila, falta `servicio.PoliticaPLU` |
| `pos/servicio` `TestEscanear_PLUDeBorde_100y399_I4` | I4, RN-20 | VERDE (cierra el hueco de borde) |
| `catalogo/servicio` `TestCambioPesable_DespiertaTrasCommit_I4` | I4 | VERDE (Despertar tras commit ya se cumple) |
| `pos/dominio` `TestLeerEtiquetaBalanza_Literales_I4` | I4 | VERDE (literales sin `refVerificador`) |
| `shared/flags` `TestBalanzaEAN_PrefijoMasLargoNoUltimo_RF03` | flags | VERDE (usa el máximo) |

Verdes = cobertura que faltaba, sin bug detrás. No se tocó producción.

## Revisión ronda 1: correcciones
- I1: `ConfigBalanza.Validar` exige ruta limpia (`filepath.Clean`), `.csv`/`.txt`; `cmd/server/balanza.go` `verificarRutaBalanza` rechaza rutas dentro de `DirSecretos` y `DirConfig` al arrancar (corta) y en el `Validar` de la sección (PUT 400). `seccionBalanza` recibe `dirSecretos` y `dirConfig`.
- I2: `catalogo/servicio.PedirExportacionPLU` (publica con `PublicarSiNoHayPendiente` y despierta); `conectarBalanza` la llama al arrancar y `Aplicar` de la sección al cambiar la ruta.
- I3: `servicio.PoliticaPLU` (`SinTope`), usada en `conectarBalanza`. La prueba queda en `catalogo/servicio/politicaplu` (paquete solo de prueba, compila y es inocuo; no se movió para no tocar pruebas).
- Menores: constantes `pluPesableMin/Max` (RN-20, 10.4) en `pos/servicio/balanza.go`; comentario del error ignorado en el consultor V.
- Verde: `go vet`, `staticcheck`, `./internal/catalogo/...`, `./internal/pos/...`, `./internal/shared/...`.
- ROJO que no puedo cerrar sin tocar pruebas (para el orquestador):
  1. `TestAPI_ConfigBalanza_RutaProhibida_I1`, caso «con ..»: la prueba arma la ruta con `filepath.Join(otra, "a", "..", "plu.csv")`, que ya la limpia, así que manda una ruta válida y el PUT da 200 (correcto). Hay que armarla con concatenación de texto. La validación de `..` está probada en `TestConfigBalanza_Validar_RutaSegura_I1` (verde).
  2. `TestRunNoCreaCarpetas/arranque_y_apagado_completos` (main_test.go): ahora el arranque crea `balanza/plu.csv` en `POS_DIR_DATOS`, que es justo lo que exige `TestServidor_ArranqueExportaPLU_I2`. Las dos pruebas chocan; hay que agregar `balanza` y `balanza/plu.csv` a las excepciones de la vieja.

- Pedido del Dueño (visual, ADR 0028): en `CajaPC.svelte` las filas `PESABLE` del ticket muestran nombre y peso en `text-3xl font-semibold` (nombre a 2 líneas con `line-clamp-2`, peso sin cortar) e importe en `text-2xl`; el resto del ticket no cambia.
- Vitest, eslint y svelte-check en verde. `make test-e2e SPEC=e2e/caja-balanza.spec.ts` no corrió: falla la compilación del backend (`dentroDe` redeclarada en `cmd/server/semilla_e2e.go:204` y `cmd/server/balanza.go:111`).
