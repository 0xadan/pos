# Plan: T-PC1-13 Búsqueda y consultor

Estado: **aprobado** (2026-12-03)

## Resumen
`A`/`M`/`B`: resultados mientras se escribe, sin distinguir mayúsculas ni acentos; `↑`/`↓` eligen y `Enter` o toque agregan; la búsqueda se cierra. `V`: consulta por código, no toca el ticket, anda sin turno.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/internal/catalogo/dominio/busqueda.go` | N | Puro: `NormalizarTexto` (minúsculas, sin acentos, `ñ`→`n`, tabla de runas propia), `Palabras`, coincidencia, orden (código exacto, prefijo, alfabético, id), tope 50 + `hay_mas`. |
| `backend/internal/catalogo/servicio/busqueda.go` | N | `BuscarProductos(ctx, q, FiltroBusqueda)`: valida, pide candidatos, filtra, ordena, lee detalle. |
| `backend/internal/catalogo/servicio/servicio.go` | M | Puerto `Repositorio`: `ListarNombresActivos`, `BuscarCodigosPorPrefijo`, `LeerResultadosBusqueda`. |
| `backend/internal/catalogo/adaptadores/sqlite/busqueda.go` | N | Esas consultas; prefijos con `GLOB` solo con dígitos (usa índice); siempre `activo = 1`. |
| `backend/internal/pos/dominio/busqueda.go` | N | `FiltroBusqueda`, `ResultadoBusqueda`, `FilaBusqueda` (`pos` no importa `catalogo`). |
| `backend/internal/pos/servicio/servicio.go` | M | Puerto `Catalogo` suma `BuscarProductos`. |
| `backend/internal/pos/servicio/busqueda.go` | N | `BuscarProductos` (exige turno) y `ConsultarPrecio(ctx, codigo, origen)` (sin turno, RN-20: genérico, PLU, código de barras con pack, referencia; si no, `ErrCodigoInexistente`). No escribe. |
| `backend/internal/pos/adaptadores/catalogo/adaptador.go`, `.../falso/adaptadores.go` | M | Método nuevo en real y falso. |
| `backend/internal/pos/adaptadores/http/busqueda.go`, `rutas.go` | N/M | Dos rutas. |
| `frontend/src/lib/busqueda.ts` | N | Cliente `buscar` y `consultarPrecio`. |
| `frontend/src/stores/busqueda.svelte.ts` | N | Texto, resultados, selección, `hayMas`, debounce ~80 ms, secuencia contra respuestas viejas. |
| `frontend/src/components/PanelBusqueda.svelte` | M | Lista, resaltado, avisos, clic/toque. |
| `frontend/src/components/ModalConsultor.svelte` | N | Campo y ficha: precio, $/kg y $/100 g (Fiambrería), "Precio libre", "Pack x N: $X" + unitario, errores. |
| `frontend/src/views/CajaPC.svelte` | M | Elegir reusa `alElegirProductoPanel`; con `codigo_exacto` usa `escanear(N*codigo,'teclado')`; modal consultor y lectura en `V`. |
| `frontend/src/teclado/caja.ts`, `modos.ts`, `acciones.ts` | M | Búsqueda: `Enter`/`↑`/`↓`; Escaneo: `V` abre consultor antes del chequeo de turno; `TipoModal` `'consultor'`; `consultar_precio` implementada. |
| `frontend/src/teclado/caja.test.ts`, `frontend/e2e/caja-modos.spec.ts` | M | Pruebas heredadas de T-PC1-11. |
| `docs/decisiones/0015-busqueda-consultor.md`, `CHANGELOG.md` | N/M | ADR y entrada. |

## Datos
**Sin migración.** `SELECT id,nombre,marca FROM producto WHERE activo=1` (~2.000 filas) filtrado en Go; prefijos de código en SQL con índice; detalle de hasta 51 ids. Guardia: benchmark con 2.000 productos y 2.500 códigos, objetivo < 10 ms (RNF-01). Plan B: columna normalizada en `0007` con ADR (no se adelanta). Sin estados nuevos, outbox ni sistemas externos.

## Reglas
- `M`: todas las palabras en nombre+marca, cualquier orden y posición. `B`: `referencia` exacta o prefijo (no numérico = sin resultados). `A`: `M`, o dígitos exactos/prefijo de `referencia` o `CODIGO_BARRA`. Bajas nunca.

## API (con `ProtegerOrigen` + sesión)
- `GET /api/caja/busqueda?tipo=articulo|nombre|referencia&texto=…`: exige turno (409). `texto` 1–100 (400 `datos_invalidos`). 200 `{"resultados":[{producto_id,nombre,marca,tipo,precio_venta_centavos,precio_kg_centavos,codigo_generico,plu,referencia,codigo,codigo_exacto,unidades_por_pack,precio_pack_centavos,rubro_nombre,categoria_nombre}],"hay_mas":bool}`.
- `GET /api/caja/consultor/{codigo}?origen=teclado|lector`: sin turno. 200 `{"producto":{…como /ticket/codigo + codigo,unidades_por_pack,precio_pack_centavos}}`. 404 `codigo_inexistente`/`generico_no_cargado`/`plu_no_cargado`; 400 código inválido. Pesable sin precio: "Sin precio por kilo".
- `GET /api/caja/ticket/codigo/{codigo}` no se toca (ADR 0014).

## Teclado
- Búsqueda: primera fila resaltada; sin resultados `Enter` = error + "No hay resultados", sin alta; `Esc`/`Alt+V` cierran; lectura del lector se agrega y la búsqueda sigue abierta. NORMAL: si agrega, cierra; si falla, queda con el aviso. PESABLE/PRECIO_LIBRE: cierra y abre su modal; cancelar deja en Escaneo. `N*` se conserva.
- `V`: modal `consultor`; `Enter` consulta (teclado); lectura llena y consulta sola (lector); queda abierto hasta `Esc`; sin botón de agregar.

## Plan de pruebas
Cada prueba cita sus IDs.

### Go
| Prueba (archivo) | Tipo | Comprueba | Cita |
| :--- | :--- | :--- | :--- |
| `TestNormalizarTexto`, `TestCoincide_TodasLasPalabras`, `TestOrdenYTope_HayMas` (`catalogo/dominio/busqueda_test.go`) | tabla | acentos y ñ; palabras en cualquier orden; exacto, prefijo, alfabético, id; 50/51 | RF-01 |
| `TestBuscarProductos_TiposAMB_RF01`, `_Validacion` (`catalogo/servicio/busqueda_test.go`) | integración/tabla | `A`/`M`/`B`, bajas, pack exacto; texto vacío, 101, tipo inválido | RF-01, RF-34 |
| `TestBuscarProductos_ARTICULOS1_RF01` | integración | 1.934 artículos: "yerba" = 26, "jamon" encuentra "Jamón" | RF-01, RNF-01 |
| `BenchmarkBuscarProductos_RNF01` | benchmark (a mano, se anota) | 2.000 productos y 2.500 códigos, < 10 ms | RNF-01 |
| `TestBuscarCodigosPorPrefijo_GlobSeguro` (`catalogo/adaptadores/sqlite`) | integración | sin comodines inyectados, solo activos, usa índice | RF-01, RNF-01 |
| `TestBuscarProductos_ExigeTurno_RF20`, `TestConsultarPrecio_RN20_RF30`, `TestConsultarPrecio_NoTocaTicket_RF30` (`pos/servicio`) | tabla + integración | turno; sin turno en `V`; genérico, PLU, pesable sin precio, pack, referencia solo por teclado, inexistente, baja; ticket, outbox y auditoría intactos | RF-30, RF-20, RN-20, RF-34, RF-63 |
| `TestGetBusqueda_200YErrores`, `TestGetConsultor_200YErrores_RN20` (`pos/adaptadores/http`) | HTTP | forma y centavos enteros; 400/401/403/405/409/404 | RF-01, RF-30, RNF-12 |
| `TestRun_RutasCajaMontadas` (amplía) | integración | rutas nuevas montadas | RF-01, RF-30 |

### Vitest
| Archivo | Comprueba | Cita |
| :--- | :--- | :--- |
| `lib/busqueda.test.ts` | URL codificada, mensajes de error, sin conexión | RF-01, RF-30 |
| `stores/busqueda.svelte.test.ts` | debounce, respuesta vieja descartada, selección y límites, `hayMas` | RF-01, RNF-01 |
| `teclado/caja.test.ts` | Búsqueda: `Enter`/`↑`/`↓`, letras no son comandos; `V` abre consultor con y sin turno y con aviso; ráfaga/Ctrl/repetición no | RN-15, CP-25, RF-30, @PC-1 HU-01 |
| `teclado/modos.test.ts`, `mapa.test.ts` | lectura llena el consultor incluso sin turno; `V` habilitada en `H` | RN-15, RF-27 |

### Playwright (`frontend/e2e/caja-busqueda.spec.ts`)
`A` "yerba" + `Enter` agrega y cierra (Acepta); `↓`+`Enter` y clic; `3*` y agrupación (RF-60, RF-68); `M` "jamon" abre recuadro de pesable (RF-63, RN-06); genérico abre importe (RF-28); pack exacto vs. nombre (RF-34); sin resultados; `V` tecleado y con lector sin cambiar total ni hacer POST (Acepta, RF-30, RN-15); `V` sin turno; fichas de inexistente, PLU de fiambre, `02` y pack.

### Datos
Helper `asegurarProducto` en `e2e/ayudas.ts` (Rexona, yerbas, pack, Jamón PLU 101); sembrador masivo Go; `testdata/starpos/ARTICULOS1.csv`.

### Pruebas heredadas que cambian
`caja.test.ts` (líneas 215-218, 377, 422-425, 467), `modos.test.ts:39`, `e2e/caja-modos.spec.ts` (170, 198, 404-407). Las de `GET …/ticket/codigo/{codigo}` no cambian (regresión ADR 0014).

### Aclaraciones
`V` con un aviso visible abre el consultor (igual que `A`/`M`/`B`). `V` respeta el origen de RN-20: lectura solo `CODIGO_BARRA`.

## Verificación
`make test`, `make lint`, `make test-e2e`. Manual: `A` "yerba" + `↓` + `Enter`; `M` "jamon" encuentra "Jamón"; `V` + escaneo muestra precio sin cambiar total. Sin [Persona].

## Decisiones
ADR 0015: sin migración y benchmark; dos endpoints y consultor sin turno; `codigo_exacto` para packs; `ñ`→`n`; la búsqueda se cierra antes del modal de pesable/genérico. Sin dependencias nuevas ni propuestas al documento maestro.

## Revisores
revisor-alcance, revisor-caja, revisor-datos, revisor-dinero, verificador.

## Fuera de alcance
`Alt+S` y stock (PC-6), ofertas (PC-5), precio desactualizado (PC-6), fotos, editar producto (T-PC1-20), `V` por nombre, alta rápida desde búsqueda/`V`, balanza en `V` (PC-4), cobro abierto (T-PC1-16).

## Riesgos
HDD/CPU del local (debounce, secuencia, benchmark); `↑`/`↓` cambian según modo; código que empiece con `V` en Escaneo abre el consultor (límite ADR 0013); si no entra en una sesión, partir en búsqueda y consultor.
