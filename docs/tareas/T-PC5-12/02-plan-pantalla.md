# Plan de pantalla — T-PC5-12 Combos sugeridos y resultado de ofertas

Estado: v1 (modo frontend, 2026-12-17), para aprobación. **Ofertas = lo aprueba solo el Dueño** (§12.3). Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`, renders en `almacen/render/`): están los 16 artboards de `diseno.md`, así que el boceto Mostrador no se usa. Valen las decisiones de `diseno.md` y las del Dueño del 2026-12-16. Backend ya integrado: contrato en `02-plan.md` → «Contrato de la API», sin cambios. **Sin teclas nuevas ni cambios en `H`** (no es la caja); todo con mouse y táctil (ADR 0028). Solo Dueño: `Ofertas.svelte` ya no monta nada sin el Dueño (AD-12 de T-PC5-01) y la subruta nueva hereda eso.

**Nombres verificados contra el Go** (`backend/internal/ofertas/adaptadores/http/combos.go`):
- Sugerencias: `{dias, desde, hasta, tickets_periodo, minimo_tickets, margen_minimo_pb, sugerencias[]}`; cada `S` con `titulo`, `disparadores[]{producto_id,nombre,tickets}`, `complemento{…}`, `tickets_grupo`, `tickets_disparadores`, `frecuencia_pb`, `precio_normal_centavos`, `costo_total_centavos`, `costo_estimado`, `descuento_maximo_seguro_centavos`, `descuento_propuesto_centavos`, `aviso` (string o null), `aceptable`, `oferta_existente_id` y `solapa_con_oferta_id` (int o null).
- Aceptar: cuerpo `{"disparadores":[…],"complemento_id":n}`; 201 `{"oferta": ofertaSalida}` (se mapea con `mapearOferta` existente).
- Resultado `R`: `oferta_id, titulo, tipo, estado, vigencia_desde, vigencia_hasta, final, avisos_mostrados, avisos_aceptados, ventas_asociadas, margen_minimo_pb, oferta{T}, conjunto{T + margen_requerido_centavos, cumple_piso}, avisos_comision[]{cuenta_cobro_id, mensaje}`; `T` = `monto/costo/ganancia/comision/neta_centavos`, `ganancia_tipo` (`real|estimada`), `comision_tipo` (`ninguna|estimada|real`).

## Dinero y números
- Todo importe llega en centavos enteros y se valida con `Number.isSafeInteger` al mapear (un valor no entero hace tirar el pedido, como `ofertasApi`). Nada de `float`.
- Se muestra solo con `formatearPantalla` (`$1.250,50`; `$420` sin `,00`) y los negativos con `importeConSigno` de `lib/rentabilidad.ts` («− » U+2212, como T-PC5-06).
- `Comisiones` = `importeConSigno(−comision_centavos)` («− $650»; con 0, «$0»).
- `Propuesto` con `descuento_propuesto_centavos` < 1 = «—»; `Máximo seguro` siempre con importe («$0» sin margen, dibujo `CombosSugeridos`).
- Frecuencia: `frecuencia_pb` → un decimal con aritmética entera, mitad lejos de cero sobre la décima: `d = (pb + 5) / 10` entero → «29,2 %» (2916), «7,5 %» (752), «6,7 %» (666), «5,4 %» (536), «0,0 %» (0), «100,0 %» (10000). Coincide con las 7 filas del dibujo.
- Tickets: «35 de 120» con miles con punto («1.234 de 5.678»).
- El cliente **nunca** manda montos al aceptar: solo los ids que vinieron en `S` (el servidor recalcula).

## Archivos
### Nuevos (no tocan la zona `pantalla-ofertas`)
| Archivo | Para qué |
| :--- | :--- |
| `src/lib/combosApi.ts` (+`.test.ts`) | `sugerencias()` (`GET /api/ofertas/sugerencias`), `aceptar({disparadores, complementoId})` (`POST …/sugerencias/aceptar`, devuelve `Oferta` con `mapearOferta`), `resultado(id)` (`GET /api/ofertas/{id}/resultado`). Snake → camel, enteros validados, enums cerrados. Archivo aparte para no tocar `ofertasApi.ts` (lo usan Publicar y la caja). |
| `src/lib/combos.ts` (+`.test.ts`) | Funciones puras de la lista (abajo). |
| `src/lib/resultadoOferta.ts` (+`.test.ts`) | Funciones puras del panel (abajo). |
| `src/lib/fixtures/combos.json`, `src/lib/fixtures/resultadoOferta.json` | Forma exacta del Go (citan `combos.go`). Combos: las 7 filas del dibujo (aceptable, solapada, costo estimado, ya aceptada, sin margen) con sus importes. Resultado: casos `parcial` (CRUZADA, 12 de 31, 12 ventas, $73.200/$62.400/$10.800/$650/$10.150, requerido $9.360, oferta neta −$710), `final` (COMBO, estimada, 38 ventas, $14.150), `bajoPiso` (PRECIO, requerido $19.500 > ganancia $13.000), `sinComision` (CANTIDAD, aviso «Almacén MP») y `sinVentas`. `comision_tipo` `real` en todos (el dibujo no lleva «≈»). |
| `src/components/ofertas/CombosSugeridos.svelte` (+`.test.ts`, `svelte/server`) | Pantalla «Combos sugeridos» (abajo). |
| `src/components/ofertas/PanelResultado.svelte` (+`.test.ts`, `svelte/server`) | Contenido de la pestaña «Resultado» (abajo). |
| `e2e/combos.spec.ts` | Spec nueva (tanda 3). |

### Modificados en la zona `pantalla-ofertas`
| Archivo | Cambio |
| :--- | :--- |
| `src/views/Ofertas.svelte` | `sub` suma `{tipo:'combos'}` para `#/ofertas/combos`; monta `CombosSugeridos`. Lector (RN-15): en combos no hace nada (como la lista sin modal). |
| `src/components/ofertas/ListaOfertas.svelte` | Botón secundario `boton-gestion` «Combos sugeridos» (`<a href={hrefGestion('ofertas','combos')}>`, `data-testid="ofertas-combos"`) antes de «+ Nueva oferta» (dibujo `OfertasCombos`). |
| `src/components/ofertas/FichaOferta.svelte` | Pestañas «Simulador \| Resultado» en la tarjeta derecha y carga del resultado (abajo). |
| `src/components/ofertas/Simulador.svelte` | Prop opcional `cabecera?: Snippet`: si viene, reemplaza el rótulo «Simulador» por las pestañas; sin ella queda igual (ficha nueva). No está en la lista de la zona, pero es de la familia: va en la misma tanda. |
| `e2e/ofertas.spec.ts` | Las pruebas que miran `sim-*` en una oferta **vigente** (CP-60, l. ~720–745) tocan primero la pestaña «Simulador»; las capturas `OfertaConVentas` y `OfertaTerminada` pasan a abrir en «Resultado» (ver diferencias). |

## `lib/combos.ts`
- `textoFrecuencia(pb)`, `textoTickets(grupo, disparadores)`, `textoPropuesto(c)` («—» si < 1), `encabezadoTickets(dias)` → «Tickets · 90 días» (90 por defecto antes de cargar).
- `claveSugerencia(s)` = ids de disparadores ordenados + `>` + complemento (clave del `each` y de los cambios locales).
- `accionSugerencia(s, creadas)` con esta precedencia: 1) creada en esta pantalla o `ofertaExistenteId` → `{tipo:'ver', id}`; 2) `solapaConOfertaId` → `{tipo:'ver', id}` + insignia; 3) `descuentoPropuestoCentavos < 1` o `!aceptable` → `{tipo:'sin-margen'}`; 4) `{tipo:'crear'}`.
- `insignias(s)`: «Ya está en otra oferta» (`aviso`, solo si solapa y no hay existente) y «Costo estimado» (`neutra`, si `costoEstimado`), en ese orden; puede haber las dos. La frase `S.aviso` **no se muestra** (decisión 2 del Dueño).
- `cuerpoAceptar(s)` = `{disparadores: s.disparadores.map(id), complemento_id}`.
- `errorAceptar(e)` → `{texto, actualizar}`: `sugerencia_vencida` lleva «Actualizar»; los demás 409/400 van tal cual (`e.message`); `sin_conexion` → `MENSAJE_SIN_CONEXION`; otro → `MENSAJE_GENERICO`.

## `CombosSugeridos.svelte` — estados y textos exactos
- `CabeceraGestion` «Combos sugeridos», miga «Ofertas › Combos sugeridos» (Ofertas enlaza a `#/ofertas`), acción `boton-gestion` «Volver a la lista».
- `TablaGestion` columnas Combo | «Tickets · 90 días» | «Máximo seguro» (derecha) | «Propuesto» (derecha) | acción. Fila: título en negrita en hasta dos renglones (sin truncar) e insignias debajo; tickets «**35 de 120** · 29,2 %» (el «· %» en `tinta-2`); importes en negrita.
- Acción (botón de fila de 44): «Crear borrador» (`combo-crear`); «Ver oferta» (`<a>` a `#/ofertas/<id>`, `combo-ver`); «Sin margen» apagado (`disabled`, `combo-sin-margen`, motivo en el texto).
- **`CombosCargando`**: cabecera y encabezados, cuerpo `EstadoVacio` «Cargando…».
- **`CombosVacio`**: «Todavía no hay combos para sugerir.» (`combos-vacio`).
- **`CombosError`** (GET falló): sin tabla, `AvisoGestion` error «No se pudieron cargar los combos sugeridos.» con «Reintentar» (`combos-error`); reintentar hace un solo GET.
- **`CombosBorradorCreado`** (201): `AvisoGestion` éxito «Borrador creado.» con «Ver oferta» (a la oferta nueva) y ✕; **se queda en la lista** (decisión 3) y la fila pasa a «Ver oferta» en el acto (cambio local por `claveSugerencia`). Después se pide la lista de nuevo sin mostrar «Cargando…», para que otras filas que comparten productos pasen a «Ya está en otra oferta»; si ese GET falla, queda la lista actual.
- **`CombosSolapada`** (409 `oferta_solapada`), `sugerencia_ya_aceptada`, `sin_margen`, `datos_invalidos`: `AvisoGestion` error con el mensaje tal cual, sin ✕ ni botón.
- **`CombosVencida`** (409 `sugerencia_vencida`): el mismo aviso con «Actualizar», que vuelve a pedir la lista (con «Cargando…») y borra el aviso.
- Un aviso nuevo reemplaza al anterior. **Candado en vuelo**: mientras hay un POST, todos los «Crear borrador» quedan apagados (el doble clic manda un solo POST). Si se pierde la respuesta (sin conexión), reintentar es seguro: el servidor contesta `sugerencia_ya_aceptada` y no duplica.
- `data-testid`: `combos`, `tabla-combos`, `combo-fila` (con `data-clave`), `combo-titulo`, `combo-tickets`, `combo-maximo`, `combo-propuesto`, `combo-insignia`, `combo-crear|ver|sin-margen`, `combos-aviso` (+`combos-aviso-texto`), `combos-actualizar`, `combos-ver-creada`.

## Ficha: pestañas y `PanelResultado.svelte`
- Con `oferta !== null` la tarjeta derecha lleva arriba un `Segmentado` «Simulador | Resultado» (`oferta-pestanas`). La ficha nueva no tiene pestañas (igual que hoy).
- Pestaña inicial (`pestanaInicial(estado)`): BORRADOR → Simulador; ACTIVA y FINALIZADA → Resultado (decisión 5). Al cambiar de pestaña no se pierde el formulario.
- Carga: al abrir una ACTIVA o FINALIZADA se pide **un solo** `GET …/resultado`, que alimenta el panel y además `conVentas = ventas_asociadas > 0` (reemplaza a la llamada actual a `ventasAsociadas`: no se pide dos veces). En un BORRADOR se pide al entrar a «Resultado». Después de «Terminar oferta» o de «Guardar y activar» se vuelve a pedir si la pestaña está en Resultado. Respuestas viejas descartadas (secuencia, como `cargaSeq`).
- Panel con datos (`OfertaResultadoParcial`, `Final`, `BajoPiso`, `SinComision`):
  - Cifra grande sobre `bg-suave`: rótulo «Va dejando» (`final:false`) o «La oferta dejó» (`final:true`) y `importeConSigno(conjunto.neta_centavos)` (decisión 6 del Dueño). Con `conjunto.cumple_piso` falso la caja pasa a ámbar y lleva «! Bajo el piso» a la derecha (texto además del color).
  - Insignias: «… Parcial» (`info`) o «✓ Final» (`exito`); «Costo estimado» (`neutra`) si `conjunto.ganancia_tipo === 'estimada'`.
  - Renglones: «Avisos aceptados» «12 de 31» (`aceptados de mostrados`, **solo venta cruzada**); «Ventas»; «Vendido»; «Costo real» o «Costo estimado» (según `ganancia_tipo`); «Ganancia»; «Margen mínimo» (`margen_requerido_centavos`); «Comisiones».
  - Solo venta cruzada: caja `bg-suave` «Solo el producto ofrecido» con `importeConSigno(oferta.neta_centavos)`.
  - `avisos_comision`: caja ámbar con cada `mensaje` tal cual y «Cargar comisiones», que navega a `hrefSeccionConfiguracion('cuentas-de-cobro')`.
- **`OfertaResultadoSinVentas`** (`ventas_asociadas === 0`): solo «Todavía no tuvo ventas.» (`EstadoVacio`).
- **`OfertaResultadoError`** (500): «Algo falló. Probá de nuevo.» con «Reintentar».
- **`OfertaBorradorSinResultado`** (409 `oferta_sin_resultado`): «Esa oferta todavía es un borrador: no tiene resultado.» tal cual, sin botón.
- **`OfertaBorradorSugerida`**: borrador nacido de la sugerencia, abre en Simulador (el simulador actual con la cabecera de pestañas).
- `data-testid`: `resultado`, `res-cifra` (+`data-bajo-piso`), `res-rotulo`, `res-bajo-piso`, `res-insignia-estado`, `res-insignia-costo`, `res-fila-{avisos|ventas|vendido|costo|ganancia|minimo|comisiones}`, `res-solo-ofrecido`, `res-avisos-comision`, `res-cargar-comisiones`, `res-vacio`, `res-error`, `res-reintentar`.

## `lib/resultadoOferta.ts`
- `pestanaInicial(estado)`.
- `vistaResultado(r)` → `{rotulo, cifra, bajoPiso, estado: 'parcial'|'final', costoEstimado, filas[{id, rotulo, valor, estimada?}], soloOfrecido: string|null, avisos: string[]} | {sinVentas: true}`.
- `celdaComision(t)`: `ninguna` → «—»; `estimada` → «≈ − $…» con `estimada:true` (`<span aria-label="estimada">`, como Rentabilidad); `real` → «− $…».
- `estadoErrorResultado(e)` → `{texto, reintentar}`: `oferta_sin_resultado` y `no_existe` → mensaje tal cual, sin reintentar; `sin_conexion` → `MENSAJE_SIN_CONEXION` con reintentar; otro → `MENSAJE_GENERICO` con reintentar.

## Textos sin dibujo (para que el Dueño los vea)
1. Panel «Resultado» cargando: «Cargando…».
2. Resultado sin conexión: «Sin conexión con el sistema.» con «Reintentar»; 404: «Esa oferta no existe.».
3. Comisión `ninguna`: «—»; `estimada`: «≈ − $…» (RN-26 pide marcarla; misma marca que aprobó el Dueño en Rentabilidad). Los dibujos solo muestran comisión real.
4. Fila solapada **y** con costo estimado: las dos insignias, una al lado de la otra.
5. Crear borrador sin conexión: «Sin conexión con el sistema.» en el aviso rojo.
6. Tickets con miles: «1.234 de 5.678».

## Diferencias deliberadas contra el dibujo
1. «Cartel» (filas y ficha) y «Lista de ofertas» (cabecera) **no entran**: son de T-PC5-03, que espera a T-PC6-18. `OfertasCombos` y la ficha se comparan sin esos botones.
2. Negativos con «− » (U+2212), no «– », como T-PC5-06.
3. `OfertaConVentas` y `OfertaTerminada` (T-PC5-01) muestran el simulador; desde esta tarea una vigente o terminada abre en «Resultado» (decisión 5). Esos dibujos quedan superados por `OfertaResultadoParcial` y `OfertaResultadoFinal`.
4. Lo que encuentre el comparador (`disenador`, trabajo C) se corrige o se lista en `ESTADO.md` → «Diferencias con el lienzo».

## Tandas
### Tanda 1 — libs, cliente y componentes nuevos (**no toca la zona**)
Archivos: `combosApi.ts`, `combos.ts`, `resultadoOferta.ts`, fixtures, `CombosSugeridos.svelte`, `PanelResultado.svelte` y sus pruebas. Verificación: `make test-frontend`.

Pruebas que fallan primero (Vitest; cada `describe` cita su ID):
- `combosApi.test.ts` (RF-85): el fixture se mapea campo por campo (con `aviso`, `ofertaExistenteId` y `solapaConOfertaId` en null y con valor); URLs exactas; **cuerpo del POST exacto** `{"disparadores":[1,2],"complemento_id":3}` (sin montos); el 201 devuelve una `Oferta` BORRADOR/SUGERIDA/CRUZADA; un importe no entero o un `ganancia_tipo` desconocido tiran; el 409 conserva `codigo` y `mensaje`.
- `combos.test.ts` (RF-85, RN-25, RN-17, **HU-11 @PC-5**): con `S` del ejemplo (120/35, 2916 pb) da «35 de 120» y «29,2 %»; los 7 casos de frecuencia de arriba; precedencia de `accionSugerencia` (existente > solapa > sin margen > crear; creada localmente gana); `insignias` (las dos a la vez; nunca la frase `aviso`); `textoPropuesto(0)` «—»; `errorAceptar` con los 5 códigos del contrato y sin conexión.
- `resultadoOferta.test.ts` (RF-85 b, RN-25, RN-17, RN-26): `parcial` da «Va dejando», «$10.150», «12 de 31», «− $650», «Solo el producto ofrecido» «− $710»; `final` da «La oferta dejó», «✓ Final», «Costo estimado» y el renglón «Costo estimado»; `bajoPiso` da `bajoPiso:true`; un PRECIO no tiene «Avisos aceptados» ni «Solo el producto ofrecido»; `sinVentas`; `celdaComision` con los tres tipos; neta negativa «− $…»; `pestanaInicial`; `estadoErrorResultado` con 409, 404, 500 y sin conexión.
- `CombosSugeridos.test.ts`: con el fixture, 7 filas, «Sin margen» `disabled`, dos «Ver oferta» y las insignias; vacío y error con sus textos.
- `PanelResultado.test.ts`: los 6 estados con sus textos exactos y `aria-label="estimada"` cuando corresponde.

### Tanda 2 — zona `pantalla-ofertas` (Ofertas, ListaOfertas, FichaOferta, Simulador)
Archivos: los cuatro modificados. Verificación: `make test-frontend` y `make test-e2e SPEC="e2e/ofertas.spec.ts"` (con el ajuste de la pestaña «Simulador» en las pruebas de vigentes).
- Vitest: si `ofertasVista.test.ts` o una prueba de la ficha depende del rótulo «Simulador», se ajusta; `svelte-check` sobre `Simulador` con y sin `cabecera`.

### Tanda 3 — e2e `combos.spec.ts` (**no toca código de la zona**)
Backend real con adaptadores falsos; productos con `Date.now()` en el nombre y costo real (helper `producto` de `ofertas.spec.ts`); ventas por API (`/api/caja/ticket/escanear` + `/cobrar` en efectivo, como `ofertas.spec.ts` l. 659); `terminar` de las ofertas en `finally`.
1. **HU-11 @PC-5 «Combo sugerido desde las ventas» + CP-61.** Se venden 8 tickets con H y P, 6 de ellos también con C (H, P y C con margen). En Ofertas se hace clic en «Combos sugeridos»: queda `#/ofertas/combos` y la fila «H + P → C» muestra «6 de 8 · 75,0 %», el máximo y el propuesto iguales a `formatearPantalla` de la respuesta del GET. «Crear borrador»: `waitForRequest` mira el cuerpo exacto (`disparadores` en el orden de `S`, `complemento_id`); aparece «Borrador creado.» y la fila pasa a «Ver oferta». La respuesta es BORRADOR/SUGERIDA/CRUZADA. **La caja no cambia:** en la caja se escanean H y P y no aparece `cruzada-texto` ni hay AJUSTE en el ticket. «Ver oferta» abre la ficha en «Borrador», con la pestaña Simulador elegida (`OfertaBorradorSugerida`); «Resultado» muestra «Esa oferta todavía es un borrador: no tiene resultado.» (`OfertaBorradorSinResultado`). «Guardar y activar»; en la caja, H y P ahora muestran la venta cruzada. Durante todo el flujo de combos y resultado ningún pedido sale del origen ni va a `/api/ia` (`page.on('request')`).
2. **Resultado real (RF-85 b).** Se acepta el aviso en la caja y se cobra; la ficha abre en «Resultado» con «Va dejando», «… Parcial», «Avisos aceptados 1 de 1» y «Ventas 1». «Terminar oferta»: «La oferta dejó» y «✓ Final».
3. **Doble clic** en «Crear borrador» → un solo POST (se cuentan). Un segundo intento sobre la misma sugerencia (por API) da el aviso de `sugerencia_ya_aceptada` tal cual.
4. **Estados del dibujo con `page.route`** y capturas (`test.info().attach` con el nombre del artboard): `OfertasCombos`, `CombosSugeridos`, `CombosCargando` (ruta demorada), `CombosVacio`, `CombosError` (Reintentar = un solo GET), `CombosBorradorCreado`, `CombosSolapada`, `CombosVencida` («Actualizar» vuelve a pedir y borra el aviso), `OfertaResultadoParcial`, `OfertaResultadoFinal`, `OfertaResultadoBajoPiso`, `OfertaResultadoSinComision` («Cargar comisiones» deja `#/configuracion/cuentas-de-cobro`), `OfertaResultadoSinVentas`, `OfertaResultadoError` (Reintentar), `OfertaBorradorSugerida`, `OfertaBorradorSinResultado`.
5. **Cajero (RN-21).** Operando como Cajero (como `ofertas.spec.ts` l. 345), `#/ofertas/combos` vuelve a la caja y no sale ningún pedido a `/api/ofertas/sugerencias`.
6. **Lector (RN-15).** En combos, `escanearConLector` no manda ningún POST ni cambia la tabla.
7. Todo con clics; ninguna tecla (ADR 0028).

Riesgo de la e2e: el backend e2e se comparte entre specs; si otras dejan más de 20 grupos con más tickets, el combo propio quedaría fuera del tope. Se mitiga con 8 tickets y, si falla, se busca la fila por `data-clave` y se sube la cantidad.

## Verificación y revisores
- Tandas 1–3: `make test-frontend`; tanda 2 y 3, `make test-e2e SPEC="e2e/ofertas.spec.ts e2e/combos.spec.ts"` (y `caja-ofertas.spec.ts` si cambia algo que use).
- F5: `make test`, `make lint` y las specs de `specs_afectadas.py`. `trazabilidad.py` con RF-85, HU-11, CP-61.
- Comparación lado a lado de los 16 dibujos; pares en `../pos-rediseno/T-PC5-12/`.
- Revisores: revisor-alcance, revisor-dinero (formato, frecuencia, signos), revisor-pruebas, revisor-caja (sección 1 de `diseno-mostrador`), disenador (trabajo C), verificador. Al final, el Dueño (ofertas).

## Condiciones v2 (Dueño delegado: APROBADO; abogado del diablo, 11 objeciones incorporadas)
1. **Vacío del panel Resultado:** «Todavía no tuvo ventas.» solo si `ventas_asociadas === 0` **y** `avisos_mostrados === 0` **y** los cinco importes de `conjunto` son 0; si no, panel completo (cruzada con «0 de N» avisos; neta negativa por comisión).
2. **`conVentas` (bloqueo de editar/borrar):** viene del `GET …/resultado`; si ese GET falla o no llegó, la ficha de una oferta ACTIVA queda bloqueada hasta tener 200 (falla cerrado) y el PUT sigue pasando a `oferta_con_ventas`. Prueba Vitest de ese caso.
3. **Comisión estimada:** «≈» en la cifra grande y insignia «Comisión estimada» cuando `conjunto.comision_tipo` es `estimada` (y en «Solo el producto ofrecido» con `oferta.comision_tipo`); «✓ Final» no sale sin la marca. Fixture con `estimada`.
4. **Aviso del 201:** «Borrador creado.» muestra el `descuento_centavos` de la oferta creada y avisa si difiere del de la fila o pasó a costo estimado.
5. **Tras error:** después de `sin_conexion` y de todo 409 (`sugerencia_ya_aceptada`, `oferta_solapada`, `sugerencia_vencida`) se vuelve a pedir la lista en silencio (sin «Cargando…»), con secuencia que descarta GET viejos, antes de rehabilitar los botones.
6. **Candado en vuelo:** bandera chequeada dentro del manejador (no solo `disabled`) y plazo con salida a `sin_conexion`; e2e con `dblclick` real que cuenta un solo POST.
7. **e2e con valores exactos:** precios y costos fijos; «Máximo seguro» y «Propuesto» calculados a mano; importe exacto de «Va dejando».
8. **Comisión 0:** «$0» si no hay `avisos_comision`; «—» solo si los hay.
9. **Frecuencia:** truncada a 1 decimal; nunca «100,0 %» si `tickets_grupo < tickets_disparadores` (tope «99,9 %»).
10. **Zona `pantalla-ofertas`** (incluye `Simulador.svelte`): se toma antes de la tanda 2; hoy la tiene T-PC5-03.
