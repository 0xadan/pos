# Bitácora de implementación — T-DIS-01

## Tanda 0 — Vitest (qa-pruebas)
Archivos nuevos (sin tocar `src/` fuera de `lib/testdata` y `*.test.ts`):
| Archivo | Estado |
| :--- | :--- |
| `frontend/src/lib/testdata/modalesCaja.referencia.ts` + `.test.ts` (432 pruebas: 20 filas del JSON ×5, pares de banderas, precedencias) | verde |
| `frontend/src/lib/testdata/lecturaCaja.referencia.ts` + `.test.ts` (23 casos del JSON, pasos 1-8, paso por bandera, orden) | verde |
| `frontend/src/lib/testdata/rafaga.referencia.ts`, `rafaga.casos.ts` (tabla compartida con la Tanda 1) + `.referencia.test.ts` (14) | verde |
| `frontend/src/teclado/despachoCaja.cobertura.test.ts` (43: 42 acciones + conjunto exacto contra `despachoCaja.json`) | verde |
| `frontend/diseno/comparar.test.ts` (a)-(h) | rojo esperado: `./comparar` no existe |

Cambios mínimos de configuración:
- `frontend/vite.config.ts`: `test.include` suma `diseno/**/*.test.ts`.
- `frontend/diseno/playwright.config.ts`: `testMatch: 'capturas.spec.ts'`, para que Playwright (testDir `.`) no recoja `comparar.test.ts` (es de Vitest).

Notas:
- La referencia de `alLeer` devuelve la decisión como datos (`fila`, `aviso`, `codigo`, `entrada`); `colaLlena` y `sinTeclaConsultor` entran por contexto.
- `modalesCaja.json` cuenta las posiciones desde 1 (`filas[]`).
- Contrato de `comparar.ts` documentado en el encabezado de `comparar.test.ts`.

## Tanda 0 — e2e de caracterización (qa-pruebas)
Todo sobre `1c8e6bc`, sin tocar `src/` (solo archivos nuevos en `src/lib/testdata/`) ni specs/ayudas existentes.

**Archivos** (`frontend/e2e/`): `caracterizacion-{modales,lectura,atajos,dedupe-qr,cobro-errores,devolucion-errores,rafaga,latencia}.spec.ts` y `caracterizacion-ayudas.ts`. Tablas: `src/lib/testdata/{modalesCaja.json,lecturaCaja.casos.json,despachoCaja.json}`.

| Spec | Pruebas | Cubre |
| :--- | :-: | :--- |
| modales | 20 | F1/F7: 18 modales por teclado/clic (lectura según tipo, Esc, foco en `campo-codigo`), Enter (ayuda cierra; fondo/genérico no), foco tras cobrar y tras Esc en Búsqueda |
| lectura | 3 | F2: F3 en vuelo, V + consultor, ayuda abierta |
| atajos | 42 | F3: una por acción de `ACCIONES_IMPLEMENTADAS` |
| dedupe-qr | 4 | F4: Cancelado ×3, Aprobado ×2 (1 recarga), candidatas (suena/no suena/recarga), Aprobado con resto |
| cobro-errores | 19 | F5: 18 mensajes de `falla` + foco (manual, Point, rubro, CUIT de la C) |
| devolucion-errores | 10 | F5: 8 mensajes + orden + tope de 500 |
| rafaga | 8 | F6: 3 campos de ModalCobro, 4 de ConsultarVentas, `P` |
| latencia | 1 | RNF-01 (salteada sin `POS_LATENCIA=1`) |

**Evidencia**: `make test-e2e SPEC="e2e/caracterizacion-*.spec.ts"` ×3 seguidas con el código final: `106 passed, 1 skipped (2,7 min)` las tres. Latencia con `POS_LATENCIA=1` (una vez, solo comprobación, no es línea base): mediana 18,9 ms, p95 23,4 ms. Las tres tablas JSON las leen sin ajustes los `*.referencia.test.ts` y `despachoCaja.cobertura.test.ts` del otro agente (`pnpm vitest run src/lib/testdata src/teclado/despachoCaja.cobertura.test.ts`: 537 verdes; `comparar.test.ts` sigue rojo esperado). Durante el desarrollo: una corrida falló (`rafaga` ModalCobro, 2.º medio) por mi falta de cuenta de transferencia; corregido y repetido ×3.

**Vocabulario de `despachoCaja.json`** (sin `_comentario`, para que `Object.keys` = acciones): `preparacion` = ninguna | sin_turno | ayuda_abierta | ticket_con_item | ticket_2_items | ticket_2_items_primera_seleccionada | cobro_efectivo | cobro_efectivo_justo | venta_confirmada. `observable` = `dialogo:<id>` | `busqueda` | `pestana:N` | `linea:N` (desde 0) | `items:N` | `factura:on` | `recibido:<valor>` | `venta:cerrada` | `impresora:crece` | `sin-dialogos`.

### Hallazgos de la caracterización (el código actual manda)
1. `ACCIONES_IMPLEMENTADAS` tiene **42** acciones, no 39 (el plan estimó). La tabla y la cobertura usan las 42.
2. `audio.error()`/`ok()` suenan **2 notas** (2 osciladores): un «tono» = `OSC_POR_SONIDO` = 2 en `contarTonosError/Ok`.
3. El contexto de una lectura se fija con su **primera tecla** (ADR 0013): una tecla de comando pegada (< 50 ms) a la lectura la absorbe (p. ej. `F` + lectura da «Abrí la caja con F…» y no «Cerrá esta ventana…»). Las specs separan con pausa de persona.
4. `F6` hace dos cosas según el contexto: Escaneo = `reimprimir_cierres`, cobro = `billete_2000`; ambas en la tabla (la tecla es la misma en `atajos.json`).
5. `fondo` (F) solo abre con turno `sin_turno` (se simula `GET /api/caja/turno` → `{"turno":null}`); sin turno no hay campo Código y el foco tras Esc no se puede afirmar (queda sin afirmar solo ahí).
6. **No alcanzables por pantalla** (no cubiertos, el código existe): «Los pagos tienen que sumar $ X» (los montos de 2 medios se completan solos y suman siempre el total) y el bloqueo `bloqueo` de `confirmarDevolucion` (el botón queda deshabilitado; lo cubre `nota-credito.spec.ts`). El aviso «hasta 500 caracteres» tampoco: `maxlength=500` corta antes (la prueba afirma el corte y que el siguiente error es el PIN).
7. «El total con recargo de tarjeta supera el tope permitido.» solo existe en el camino integrado (Point); en tarjeta manual `armarTramo` no controla el tope. Se alcanza con un ticket de $5.000.000 y recargo 9999 %.
8. «Elegí otra cuenta o tocá «Cobrar igual».» solo sale con **Enter** (el botón Confirmar queda deshabilitado por `faltaAlgoFiscal`) y con el foco fuera del aviso; con el foco en el aviso, Enter lo acciona.
9. La ruta de cobro es `/api/caja/ticket/cobrar` (el plan decía `/api/caja/cobrar`); la de devolución, `/api/ventas/<id>/devoluciones`.
10. `C` (alternar factura) exige un CUIT facturable con cuenta de cobro (`sin_cuit_facturable`): la prueba de atajos lo prepara (`prepararCuitFacturable` + cuenta) y la da de baja.
11. Dedupe confirmado como describe el plan: Cancelado ×3 = 1 aviso y 1 sonido; Aprobado ×2 = 1 aviso, 1 sonido ok y 1 recarga de `GET /api/caja/ticket`; candidata repetida no suena; tras recargar no suenan las guardadas. La sincronización usa un aviso «centinela» por `/ws` (sin `sleep`).
12. Latencia: se mide **dentro de la página** (oyente de captura del Enter instalado antes que la app → cambio de `xN` de la fila), no desde Playwright. Playwright **vacía `test-results/`** en cada corrida: la línea base hay que guardarla fuera con `POS_LATENCIA_DIR=<carpeta>` (y `POS_LATENCIA_BASE=<ruta>` para comparar).

**Efectos que dejan las specs en la base del e2e** (para la corrida completa): ventas cobradas (confirmar_imprimir, reimprimir_ultimo, ráfaga, devolución con 2 facturas), clientes `Carac …`, productos `… carac …` (Fiambre y Alfajor se dan de baja; Queso, Lingote, Aceite, Yerba quedan), cuentas de cobro dadas de baja, CUIT `20123456786` y `20333333334` (con rubro Almacén) dados de alta. **No se corrió `make test-e2e` completo** (solo `caracterizacion-*`): falta confirmar que las 219 existentes siguen verdes con estas specs adelante en el orden alfabético.

## Tanda 0 — comparar.ts, línea base y medición (dev-frontend)
**Código**: `frontend/diseno/comparar.ts` (decodificador PNG con `node:zlib`, filtros 0–4, también RGB/gris/paleta; máscara = mosaicos de 16×16 donde `antes-1` ≠ `antes-2` + un vecino por lado (4, no diagonales) + `mascaras.json`; compara `antes-1` contra `despues`). CLI en el mismo archivo (`node diseno/comparar.ts <antes1> <antes2> <despues> [mascaras.json]`, Node 26 quita los tipos solo). `frontend/diseno/mascaras.json` = `{}` (sin entradas: el ruido real es nulo, ver abajo). Target `make comparar-capturas ANTES1=… ANTES2=… DESPUES=…`: imprime por captura `OK|MAL nombre: fuera=N mascara=P%`, marca > 5 %, exit 1 con diferencias, archivos de más/menos, dimensiones distintas o máscara fuera de la imagen. `comparar.test.ts`: 13 verdes.

**Línea base** (HEAD `1c8e6bc`; `git diff HEAD -- frontend/src` vacío, solo hay archivos nuevos en `lib/testdata/` y `*.test.ts`). PNG en `../pos-rediseno/t-dis-01/` (fuera del repo).
| Medida | Valor |
| :--- | :--- |
| Capturas | `antes-1` y `antes-2`: 112 PNG cada una (56 × 2 resoluciones; el plan decía 113, la corrida da 76 pruebas / 112 archivos) |
| Ruido `antes-1` vs `antes-2` | 112 capturas con 0 px fuera de máscara (se comparó `antes-2` contra `antes-1`); máscara máx. 1,22 % (`30-productos-1366x768`), `32-compras` y `32b` 1,10 %, `23-modal-consultar-ventas` 0,93 %; ninguna > 5 %; el resto ≤ 0,5 % (la mayoría 0,00 %). Salida completa: `../pos-rediseno/t-dis-01/comparar-base.txt` |
| Latencia p95 (3 corridas) | 22,5 / 21,9 / 21,0 ms → **base = 21,9 ms** (mediana de p95); medianas 17,5 / 18,0 / 18,3 ms; dispersión de p95 6,8 % (< 15 %). Límite tras la tanda: ≤ 25,2 ms y < 300 ms. Archivos: `../pos-rediseno/t-dis-01/latencia/latencia-antes-{1,2,3}.json`; `latencia-antes.json` (copia de la corrida 2, la mediana) es el que va en `POS_LATENCIA_BASE` |
| JS gzip (`pnpm build`) | **183 654 B** (tope tanda: ≤ 187 327 B) |
| CSS gzip | **6 831 B** |
| Script (líneas) | CajaPC 1870 · ModalCobro 1101 · ModalConsultarVentas 613 |
Notas: `mascaras.json` queda sin entradas porque no hay ruido de reloj/ticket en el conjunto de capturas; si aparece tras una tanda se agrega una por una con motivo. Latencia corrida con `POS_LATENCIA=1 POS_LATENCIA_ETIQUETA=antes-N POS_LATENCIA_DIR=… make test-e2e SPEC=…`.

## Tanda 1 — pruebas (rojo)
- `frontend/src/lib/rafaga.test.ts`: corre `CASOS_RAFAGA` (importada de `testdata/rafaga.casos.ts`, sin copiar) × 3 comprobaciones por caso (estado tras teclas, restaurar, estado final) contra `crearGuardaRafaga`. El contrato (firma y semántica) está en la cabecera del archivo; el módulo no expone sus campos, se observan por comportamiento (`restaurarSi`, `aplicar`, `capturar` con centinela).
- Rojo: `pnpm vitest run src/lib/rafaga.test.ts` falla por import inexistente (`./rafaga`), 0 pruebas ejecutadas. Es el motivo correcto; `src/` intacto.

## Tanda 1 — implementación
- `frontend/src/lib/rafaga.ts`: `crearGuardaRafaga<S>` (sin runas, estado en la clausura) según el contrato de `rafaga.test.ts`.
- `ModalCobro` y `ModalConsultarVentas` usan el módulo en lugar de `enRafaga`/`previoALaRafaga`/`candidatoPrevio`. Mismos oyentes y momentos de captura; en ConsultarVentas la `P` de reimprimir sigue antes de `guardaRafaga.alTeclear`. En ConsultarVentas `aplicarSnapshot` ya no resetea la ráfaga (lo hace `restaurarSi`; solo se llamaba desde ahí). Otros 5 modales sin tocar.
- Script (líneas): ModalCobro 1101 → 1086, ModalConsultarVentas 613 → 597.
- `rg enRafaga|previoALaRafaga|candidatoPrevio` en ambos modales: sin resultados.
- Verde: `pnpm vitest run` (76 archivos, 2610 pruebas), eslint, svelte-check 0 errores. E2E: 102 pruebas en verde (caracterizacion-{rafaga,lectura,modales,cobro-errores,devolucion-errores}, cobro-*, consultar-ventas*, validacion-cobro).

## Tanda 2 — pruebas (rojo)
- `frontend/src/lib/devolucionForm.test.ts`: `validarDevolucion(entrada)` → `{ ok:true, pedido } | { ok:false, mensaje, foco:'motivo'|'pin'|null }`; contrato en la cabecera. Cubre los 8 mensajes de `caracterizacion-devolucion-errores.spec.ts` + el bloqueo por factura en trámite (primero), orden con dos errores, motivo 500/501 por puntos de código, «Sin nota de crédito» permitido o no, factura no candidata, pesable (0,250 kg = 250), monto con coma en centavos, mixto con monto 0 omitido, devolución total (items y tramos vacíos) y sin reparto.
- La guarda `detalle/enviando/puedeDevolver` queda en el componente (sin mensaje ni sonido).
- Rojo: `pnpm vitest run src/lib/devolucionForm.test.ts` falla por import inexistente (`./devolucionForm`), 0 pruebas ejecutadas. `src/` intacto salvo el test.

## Tanda 2 — implementación
- `frontend/src/lib/devolucionForm.ts`: `validarDevolucion` (mismo orden y mensajes que `confirmarDevolucion`, `armarTramos` adentro), `nombreMedio`, y puros extra: `formularioInicial`, `alternarFactura`, `alternarSinNC`, `mediosConSaldo`, `eleccionesPorMedio`.
- `frontend/src/components/ConsultarListaVentas.svelte`: lista de ventas (props `ventas, cargando, seleccionadaId, tope, formatoFecha, onElegir`); `FiltroPeriodo` y sus `bind:` siguen en el padre.
- `frontend/src/lib/fecha.ts`: `fechaHoraAR` (el formateador que estaba en el modal).
- `ModalConsultarVentas`: aplica el resultado (audio, error, foco motivo/PIN) y llama a la API; la guarda `detalle/enviando/puedeDevolver` sigue ahí. `buscar()` junta las dos condiciones del ticket inválido en una (mismo mensaje y foco).
- Correcciones al test: ninguna; los 28 casos pasaron contra el código tal cual.
- Script de ModalConsultarVentas: 597 → 478 líneas (meta ≤ 480).
- Verde: vitest completo (77 archivos, 2638), eslint, svelte-check 0 errores; e2e 60 pruebas (consultar-ventas*, nota-credito, ajustes-devoluciones, caracterizacion-devolucion-errores/-lectura/-modales/-rafaga).

## Tanda 2 — verificación (orquestador)
- `make test`, `make lint` y `make test-e2e` (325) en verde.
- Capturas `despues-2` contra `antes-1/2`: VERDE (112 capturas, 0 px fuera de máscara). La línea base se sacó en la misma hora y no captó el ruido de las horas (apertura del turno, hora del ticket, fecha del movimiento): se enmascararon esas zonas una por una en `frontend/diseno/mascaras.json`, cada una con su motivo. Verificado a ojo que la diferencia es solo la hora (20:42 → 21:43). Para las próximas tandas, si hay que tocar la máscara, repetir la línea base en la misma hora.
- Script de ModalConsultarVentas: 478 líneas (meta ≤ 480).

## Tanda 3 — pruebas (qa-pruebas, rojo)
- `frontend/src/lib/tramosCobro.test.ts` (nuevo, ~70 casos) y `frontend/src/lib/fiscalCobro.test.ts` (nuevo, ~45 casos). Contratos de firma en la cabecera de cada archivo. Las puras devuelven `{ ok, error: { mensaje, selector } }` (selector `null` = `falla` sin foco); el id del tramo y los montos (`montoDe`) llegan como parámetro.
- Rojo: `pnpm vitest run src/lib/tramosCobro.test.ts src/lib/fiscalCobro.test.ts` falla por `Cannot find module './tramosCobro'` y `'./fiscalCobro'` (0 pruebas ejecutadas). `src/` intacto salvo los dos tests.
- Derivadas del código actual (anotar si el implementador discrepa):
  - Mensajes y selectores: los de `e2e/caracterizacion-cobro-errores.spec.ts`; los casos sin selector (monto, cuotas y recargo en `armarTramo`) son `null`.
  - `validarIntegrado`: el selector de «monto válido en cada pago» usa el tramo integrado (`t`), no el que falló; el de la cuenta, el del tramo `x`. La suma ≠ restante no se alcanza por pantalla (solo unitaria).
  - Recargo: los «−X,5» no existen (base ≤ 0 y % negativo dan `null`); el redondeo mitad lejos de cero se prueba con X,5 positivos (50,5→51; 52,5→53). El tope del recargo = `calcularRecargoCuotas` tira y `recargoDe` devuelve `null`.
  - `montoComprobante` toma el MAYOR digital (la tarjeta suma recargo), no la suma; la C suma efectivo+fiado solo con `facturar`.
  - `derivarReceptor`: «tope − 1 no exige; tope y tope + 1 sí; tope 0 nunca» (`exigeReceptor`); `receptorForzado` muestra el bloque aun sin aptitud.
  - Duda: `avisosTope` usa niveles reales (`normal`, no `verde`); el test de `avisosTope` mira solo `cuit`, `nivel` y que el texto nombre al CUIT/razón social.

## Tanda 3 — implementación
- `frontend/src/lib/tramosCobro.ts` y `frontend/src/lib/fiscalCobro.ts`: puras, centavos int64, recargo en pb con `calcularRecargoCuotas`. Extras fuera del contrato: `esIntegradoTramo`, `pasoDeMedio`, `valorPrevio` + tipos `EstadoEdicion/ClaveCampo/CampoTramo`, y `ERRORES_POINT` (los 3 mensajes de Point tras los que el modal limpiaba `onLimpiarError` antes de mostrar el error; así `pedirIntegrado` conserva ese efecto).
- Componentes en `frontend/src/components/cobro/`: `CobroSelector`, `CobroPin`, `CobroAvisosTope` (tope + aviso de rubro), `CobroPie` (botones finales) y un quinto, `CobroSumar` (el «Sumar otro medio» está dentro del scroll de tramos, no es contiguo al pie). La fila «Cambiar medio / texto de impresión» quedó en línea (sin script). Todos ≤ 18 líneas de script. `propsCobro.ts` guarda el tipo de las props y `PasoCobro` (se reexporta con `<script module>` porque `export type X = Importado` no compila en el script de instancia).
- `ModalCobro.svelte`: mismas props, `export` (`elegir*`, `aplicarBillete`, `confirmar`, `mostrarAviso`), plantilla de cada tramo y bloque del receptor en el lugar. Los derivados fiscales se envuelven en `$derived` (`receptor` se usa como objeto, sin desestructurar). Repetidos unificados: `limpiarError`, `elegirDigital`, `errorFiado`, `editar` (campos con guarda de ráfaga), `falla/fallar`.
- Correcciones al test (el código actual manda):
  - `fiscalCobro.test.ts` «monto o recargo inválido cuenta 0»: con monto null y recargo 500 el código suma `(monto ?? 0) + recargo` = 500, no 0. Esperado corregido a 500.
  - `fiscalCobro.test.ts` «sin razón social conocida»: el texto real es «El CUIT … va por el 80 % …» (mayúscula); ahora busca `CUIT ${CUIT_A}`.
  - `tramosCobro.test.ts` L364-365: faltaba `cuentaCobroId` en `PagoParcialCobro` (error de tipos de svelte-check); se agregó `cuentaCobroId: 1`.
- Script de ModalCobro: 1086 → 576 líneas (meta ≤ 580).
- Verde: vitest completo (79 archivos, 2759), eslint, svelte-check 0 errores; e2e 171 pruebas (caja-cobro, validacion-cobro, cobro-*, cobros-recibidos*, fiscal-cuits/-tope, transferencia-automatica, caracterizacion-*).

## Tanda 3 — verificación (orquestador)
- `make test`, `make lint`, `make test-e2e` (325) en verde. Capturas `despues-3` contra `antes-1/2`: VERDE, 112 capturas, 0 px fuera de máscara.
- Revisores dinero y fiscal: 0 bloqueantes y 0 importantes. Menor pendiente (ambos): `ERRORES_POINT` decide por el texto del mensaje si limpia el error; conviene una marca `limpiaAntes` en `ErrorCobro`. No se toca ahora (riesgo sin beneficio visible); anotado para el cierre de la tarea.
- Latencia p95 (3 corridas): 22,4 / 21,7 / 27,2 ms; mediana 22,4 ms contra base 21,9 (límite 25,2). La corrida 3 pasó el límite por un valor atípico (máx. 28 ms); todas muy por debajo de 300 ms (RNF-01).
- JS gzip 184.944 B (base 183.654 B, +0,70 %, tope +2 %); CSS gzip 6.840 B (base 6.831).
- Script: ModalCobro 575 (meta ≤ 580), ModalConsultarVentas 476, CajaPC 1870 (tanda 4).

## Tanda 4a — pruebas escritas (rojo)
| Archivo | Cubre | Rojo por |
| :--- | :--- | :--- |
| `frontend/src/lib/modalesCaja.test.ts` | 20 filas de `modalesCaja.json`, precedencias y las 2^20 combinaciones contra la referencia (los 5 resultados + `bloqueoDeLectura`) | `Cannot find module './modalesCaja'` |
| `frontend/src/lib/lecturaCaja.test.ts` | 23 casos de `lecturaCaja.casos.json`, orden de los 8 pasos, 2^20 contra `alLeer` de la referencia | `Cannot find module './lecturaCaja'` |
| `frontend/src/teclado/despachoCaja.test.ts` | cada atajo de `ACCIONES_IMPLEMENTADAS` -> acción(es) de `AccionCaja` con manejador; llama solo al suyo; sin manejador lanza con el nombre | falta `./despachoCaja` (mismo error de módulo) |

Contratos en la cabecera de cada test. Decisiones para el implementador: `EstadoModalesCaja` usa las 20 banderas de `modalesCaja.json`; `bloqueoDeLectura` devuelve `'cobro'|'modal'|null` (pasos 1 y 2 de `alLeer`); `decidirLectura` devuelve lo mismo que la referencia (`error` con `aviso` y `fila`); `crearDespachoCaja` lanza al crearse si falta un manejador y exporta `ACCIONES_DESPACHABLES`. `src/` sin tocar salvo los 3 tests.

## Tanda 4a — implementación (verde)
- Nuevos, puros y sin runas: `frontend/src/lib/modalesCaja.ts` (una `TABLA` con orden de Esc/Enter y columnas `sinConsultor`, `cancelar`, `confirmar`, `bloqueo`, `tipo`), `frontend/src/lib/lecturaCaja.ts` (`decidirLectura`, `TXT_ESPERA`) y `frontend/src/teclado/despachoCaja.ts` (`ACCIONES_DESPACHABLES`, `crearDespachoCaja`, lanza al crearse si falta un manejador).
- `CajaPC.svelte`: un `$derived` `estadoModales` (20 banderas); `modalAbierto` y `tipoModal` salen de la tabla; se borró `modalAbiertoSinConsultor`; `alLeer` aplica la decisión (audio, aviso, campos, cola); `cancelarModalActivo`/`confirmarModalActivo` son un `switch` sobre `modalActivo`; `alTeclear` termina en `despachar(accion, ev)` con la tabla `crearDespachoCaja({...})`. Mismos oyentes y orden, refs `bind:this` y campo Código en la vista. Cola llena: la vista decide con `colaLlena: false` y, si `encolar` devuelve false, avisa igual que antes (el estado de la cola solo se sabe al encolar).
- Las listas duplicadas ya no existen (`rg 'modalFondoAbierto \|\|'` sin coincidencias en `src/`).
- Script de CajaPC: 1870 → 1802 líneas (la baja grande llega con los stores de 4b-4d).
- Correcciones a los tests: ninguna (los 219 casos pasaron sin cambios contra el código actual).
- Verde: vitest completo (82 archivos, 2978), eslint, svelte-check 0 errores 0 avisos; e2e de caracterizacion-*, caja-*, cobro-qr*, validacion-cobro: 220 pruebas pasaron (9,7 min).

## Tanda 4a — verificación (orquestador)
- Vitest 82 archivos / 2978 pruebas, eslint y svelte-check en 0; `make test-e2e` completo 325 en verde; capturas `despues-4a` contra la base: VERDE (112, 0 px fuera de máscara).
- `make test` y `make lint` de la raíz fallan por el trabajo en curso de **otra sesión** (T-PC4-03: migración 0033 y paquete `backups`, pruebas escritas en rojo a propósito). No hay ningún fallo de T-DIS-01. Se commitea por ruta, sin tocar sus archivos.

## Tanda 4b — pruebas (rojo)
- `frontend/src/stores/cobroCaja.test.ts` (18 casos): parte pura de los 3 `$effect` en el helper `frontend/src/lib/cobroCajaPuro.ts` (no en el store, así se prueba sin runas): `marcaCobro`, `crearDedupeMarca().cambio(c)`, `accionCobro(c, cerradoPorCajero)` (reabrir-parcial, recargar-ticket, avisar-cobrada, cancelado-aviso/mudo, volver-error, ninguna), `crearCandidatasVistas().alVer(c)` (true = suena ok) y `reaperturaParcial` re-exportada de `cobroQR.ts`. Contrato en la cabecera del test.
- Cubre F4 1 a 5: Cancelado ×3 y Aprobado repetido = una acción; candidata nueva suena una vez, mismo conjunto no, tercera sí; primera vista no suena (RF-77); reapertura con y sin resto.
- Rojo: `pnpm vitest run src/stores/cobroCaja.test.ts` falla por módulo inexistente `../lib/cobroCajaPuro`. `src/` sin tocar.

## Tanda 4b — implementación (verde)
- Nuevos: `frontend/src/lib/cobroCajaPuro.ts` (puro: `marcaCobro`, `crearDedupeMarca`, `accionCobro`, `crearCandidatasVistas`, `reaperturaParcial` re-exportada) y `frontend/src/stores/cobroCaja.svelte.ts` (`crearCobroCaja(deps)`, sin singleton; objeto con getters y setters, no se desestructura).
- Movido desde `CajaPC.svelte` al store: cuentas de cobro y habilitados por medio, estado del cobro (`abierto`, `paso`, `enCampoTexto`, `reabriendo`, QR/Point integrados, errores y manuales), apertura/cierre/confirmación, `pedirQR/Transferencia/Point`, `confirmarTransferencia`, `accionQR`, reapertura parcial, `avisarCobradaQR`, `entenderPagoQR`, `restoTrasTramo`, `leerCobroQR`, `cargarCuentasCobro`. Lo que sigue en la vista (`avisoCaja`, `ultimaVentaAviso`, `entradaCodigo`, campo Código, cola, `modalAbierto`, `operandoEspera`) entra por `deps` (callbacks).
- Desvío menor al plan: la fábrica se instancia antes (junto a `audio`) porque svelte-check no admite usar una `const` declarada más abajo dentro de un `$derived`. Los 4 `$effect` (ticketDelQR, marca, candidatas, avisos de pago) viven en `cobro.crearEfectos()`, que la vista llama en el mismo lugar de antes (tras el efecto de «ticket desaparece»). `rg -n '\$effect'` antes/después: los 9 primeros siguen en el mismo orden y los 4 del cobro vienen después, como en el original. En el efecto de marca, `accionCobro` decide la rama y el `switch` hace los mismos pasos y en el mismo orden que el `if` original (`untrack`, lecturas dentro/fuera iguales).
- Se dejó en la vista `const esperaQR = $derived(cobro.espera)` para no cambiar la plantilla ni el estrechamiento de tipos.
- Correcciones a los tests: ninguna (15 casos en verde contra la implementación; el encabezado decía 18).
- Script de CajaPC: 1802 → 1366 líneas (store: 533 con comentarios y getters).
- Verde: vitest completo (83 archivos, 2993), eslint, svelte-check 0/0; e2e de caracterizacion-dedupe-qr, cobro-qr*, cobro-point, transferencia-automatica, cobros-recibidos*, caja-cobro y validacion-cobro: 54 pasaron (7,1 min).

## Tanda 4b — verificación (orquestador)
- Vitest 83 archivos / 2993 pruebas, eslint y svelte-check en 0. `make test-e2e` completo en un worktree aparte (HEAD de la otra sesión, que compila, más los cambios de frontend de esta tanda, porque el árbol principal tenía el backend de T-PC4-03 a medias): 325 de 327; fallaron 2 specs de caracterización en la parte 2 bajo carga (informe Alt+Z y ráfaga en Consultar ventas) y repetidas solas pasan 3 de 3 (28 pruebas). Mismo patrón de flake bajo carga que `caja-pesables:540`.
- Capturas `despues-4b`: VERDE (112, 0 px fuera de máscara).
- CajaPC script: 1802 → 1366.

## Tanda 4c — pruebas (qa-pruebas), rojo por módulo inexistente
Solo lo puro; los stores con runas los cubren las specs e2e de la zona. Contrato en la cabecera de cada test.
| Módulo nuevo (aún no existe) | Test | Funciones puras acordadas |
| :--- | :--- | :--- |
| `lib/entradaCajaPuro.ts` | `entradaCajaPuro.test.ts` | `mensajeErrorApi`, `precioKgValido`, `validarImporteGenerico`, `categoriaPorDefecto`, `validarAltaRapida` (orden: código > nombre > precio > categoría > costo), `multiplicadorTipeado`; consts `AVISO_PESABLE_SIN_PRECIO`, `MSG_IMPORTE_GENERICO` |
| `lib/operacionesCajaPuro.ts` | `operacionesCajaPuro.test.ts` | `validarFondo`, `resolverErrorFondo`, `decidirCancelacion` (null > sin ítems > pago parcial no pasado a mano > confirmar), `validarAjuste`, `avisoFacturaSinTicket`, `avisoSenaEnvaseDevuelta`; consts de texto |
| `stores/modalesCaja.svelte.ts` | (sin test nuevo) | Sin lógica pura que valga: abrir/cerrar son asignaciones de banderas; la decisión ya está en `lib/modalesCaja` (4a). Cubren las e2e `caracterizacion-modales` |
Sin pura (e2e): espera pausar/retomar (esperas con `colaLecturas`), cliente/Alt+W, consultor (token `consultaVigente`), seña/envase abrir/confirmar.
Rojo: `pnpm vitest run` de los 2 archivos -> `Cannot find module './entradaCajaPuro'` / `'./operacionesCajaPuro'` (2 archivos, 0 tests).

## Tanda 4c — implementación (verde)
- Nuevos puros: `frontend/src/lib/entradaCajaPuro.ts` y `operacionesCajaPuro.ts` (centavos, sin runas); los 14 casos de 4c pasaron sin cambios contra el código actual (correcciones al test: ninguna). Extra fuera del contrato: `AVISO_SIN_TICKET_PARA_CANCELAR`.
- Nuevos stores (fábricas, sin singleton, objeto con getters/setters, no se desestructura): `stores/modalesCaja.svelte.ts` (banderas, `estado`/`abierto`/`tipo` derivados, avisos, abrir/cerrar de caja, cajón, informe, etiquetas y consultar ventas, `operando*`), `stores/entradaCaja.svelte.ts` (entrada, N*, genérico, pesable, alta rápida, categorías, `alEditarCodigo`/`alTeclearCodigo`) y `stores/operacionesCaja.svelte.ts` (fondo, espera, cliente y Alt+W, factura C, cancelar ticket, cierre Z, ajuste, seña/envase, consultor). Ninguno crea `$effect`.
- Orden de creación en `CajaPC`: `audio` -> `modales` -> `cobro` -> `entrada` -> `ops`; se leen entre sí con callbacks perezosos y las tres instancias llevan tipo explícito (`ModalesCaja`, `CobroCaja`, ...) para que TS no vea un ciclo de inferencia. `rg '\$effect'` antes/después: misma secuencia (9 + `cobro.crearEfectos()`); los dos `onMount` en el mismo orden.
- Se quedan en la vista: refs `bind:this`, campo Código y foco (`enfocarCampo`), `alLeer`, `alTeclear` (burbuja), lector en captura, búsqueda (`agregarFila` usa `entrada.rechazarPesableSinPrecio/abrirPesable/abrirGenerico`), `cancelarModalActivo`/`confirmarModalActivo`, despacho y features (`fiadoHabilitado`, impresión).
- Repetidos unificados sin cambiar comportamiento: abrir genérico/pesable (3 copias), limpieza tras pausar/retomar. El `onCobrado` de Alt+W pasó a `ops.alCobrarCC`.
- Script de CajaPC: 1366 -> 669 líneas (los modales del cobro ya salieron en 4b; el resto de la baja a ≤ 560 depende de 4d: las refs, los `switch` de cancelar/confirmar y el despacho siguen acá).
- Verde: vitest completo (85 archivos, 3007), eslint src y svelte-check 0/0.
- e2e (ajustes-devoluciones, caja-*, caracterizacion-*, productos-etiquetas): 213 pasaron, 1 salteado (caracterizacion-latencia, sin `POS_LATENCIA`), 7,2 min; el prebuild de Go compiló en el árbol principal.

## Tanda 4c — verificación (orquestador)
- `make test`, `make lint` y `make test-e2e` (325) en verde en el árbol principal (la otra sesión ya había cerrado su parte de backend y compila).
- Capturas: al cambiar el día (13/12) las de la base (12/12) ya no servían: la fecha de apertura y de los movimientos difería en 72 capturas. Se repitió la línea base con el código anterior al refactor (worktree en 24926e5, sin cambios de la app respecto de 1c8e6bc): `antes-1b` y `antes-2b`. `despues-4c` contra esas: VERDE (112, 0 px fuera de máscara). Para las capturas de 4d usar `antes-1b/2b` (mismo día) o repetir la base si cambia el día otra vez.
- CajaPC script: 1366 → 669 (meta ≤ 560, queda para 4d).

## Tanda 4d — componentes de la caja (dev-frontend)
- Nuevos en `frontend/src/components/caja/` (solo presentación, props y callbacks, sin stores): `CajaCabecera` (22 líneas de script), `CajaResumenTurno` (15, lleva su `fechaHora`), `CajaTicket` (25; cliente, destacado, tabla, totales; recibe `items` y `venta`, el `itemDestacado` derivado se mudó adentro; las filas PESABLE conservan `text-3xl`), `CajaAccionesTicket` (31) y `CajaSinTurno` (26; con su `PanelCobrosRecibidos`). Marcado cortado en bordes de bloque; el `{#if}` del botón de espera pasó a la prop `cantidadEspera` (0 = oculto).
- Se quedan en `CajaPC`: `bind:this`, campo Código y su foco, los `{#if modal}`, `PanelBusqueda`, `PanelGenericos`/`PanelCobrosRecibidos` de la columna derecha, oyentes y los `switch`.
- Para llegar a la meta se sacó la lógica de búsqueda (abrir/cerrar, elegir resultado, `agregarFila`, pestañas por tecla, `TIPO_BUSQUEDA`) movida sin cambios a `stores/busquedaCaja.ts` (fábrica `crearBusquedaCaja`, sin runas; `bloqueado()` reemplaza `modales.abierto || ops.operandoEspera`), y se compactaron `cargarAptitud`, `teclasCobro` (helper `teclaMapa`) y `enviandoModal`. Mismo comportamiento.
- Script de CajaPC: 669 -> 556 (meta ≤ 560 cumplida). Plantilla 1523 -> ~1330.
- Espacios: Svelte recorta los blancos en el borde de cada componente; entre bloques (`div`, `table`, `button`, `dl`) no cambia nada visible. Lo confirma la comparación de capturas (abajo).
- Verde: vitest completo (85 archivos, 3007), eslint src y svelte-check 0/0.
- Capturas `despues-4d` contra `antes-1b`/`antes-2b`: VERDE (112 capturas, 0 px fuera de máscara). e2e: 248 pasaron (12 min).

- Mutaciones de `tramosCobro.ts` (revisor): 4 casos nuevos en `tramosCobro.test.ts` (`validarIntegrado`: suma menor, suma mayor, tramo en 0, tramo vacío). Con `suma < a` falla el de suma mayor; con `m < 0` falla el de monto 0; sobre el código real pasan (82/82). Las mutaciones se aplicaron un instante sobre el archivo y se restauraron (`git status` limpio en src).
- El selector del error de monto con `t.id` (el tramo integrado) es heredado: `1c8e6bc:ModalCobro.svelte` línea 874-879 usa `base` de `t.id` para ese error; solo el de cuenta usa `x.id`. Ya hay una prueba que lo fija.
