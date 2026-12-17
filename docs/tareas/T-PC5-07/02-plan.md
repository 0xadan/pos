# Plan — T-PC5-07 Mermas y consumo interno (RF-51, CP-15)

Modo backend, plan aprobado por el carril (Dueño delegado, decisiones conservadoras abajo). Sin revisores como subagentes (ver ESTADO.md).

## Alcance
- Migración `0043_merma_consumo.sql` (reservada): tabla `merma_consumo` del modelo 7.2 (+ `dispositivo_id`, `costo_real`), solo agregado (triggers contra UPDATE, DELETE y reemplazo).
- `contabilidad/dominio/merma.go`, `servicio/mermas.go`, `adaptadores/sqlite/mermas.go`, `adaptadores/http/mermas.go`.
- Rutas vedadas al Cajero (`permisos.Vedadas`): muestran costos.

## Decisiones (Dueño delegado, conservadoras)
- Solo el Dueño registra y consulta (el Cajero no ve costos). Sin PIN: RN-21 no lista las mermas. Sin turno abierto obligatorio: la tabla del modelo 7.2 no tiene `turno_id`; no toca el arqueo.
- Se guarda el costo unitario del momento; `costo_real=false` marca costo estimado (RN-17).
- Costo de la baja = costo × cantidad con `dinero.ImporteLinea` (mitad lejos de cero).
- Productos NORMAL: cantidad entera; PESABLE: milésimas; PRECIO_LIBRE y dados de baja: rechazados.
- No descuenta stock (RN-05: apagado hasta PC-6). Sin clave de idempotencia (acción manual del Dueño).
- La rentabilidad (T-PC5-02/03) todavía no existe: `GET /api/mermas` entrega el costo por período para que la reste.

## Contrato de la API
- `POST /api/mermas` `{producto_id, tipo: "MERMA"|"CONSUMO_INTERNO", cantidad_milesimas, motivo}` → 201 `{id, producto_id, producto, tipo, cantidad_milesimas, costo_unitario_centavos, costo_centavos, costo_real, motivo, usuario, fecha_hora}`.
  - 400 `datos_invalidos`: «El tipo tiene que ser merma o consumo interno.», «La cantidad tiene que ser mayor a cero.», «Este producto se cuenta por unidad: poné una cantidad entera.», «Escribí el motivo.», «El motivo puede tener hasta 120 caracteres.», «Elegí un producto.».
  - 404 `no_existe` «Ese producto no existe.»; 409 `producto_inactivo` «Ese producto está dado de baja.»; 409 `producto_no_aplica` «Ese producto no se puede dar de baja: es de precio libre.».
- `GET /api/mermas?desde=AAAA-MM-DD&hasta=AAAA-MM-DD` (hora de Buenos Aires, ambos inclusivos; vacío = del 1 del mes a hoy) → 200 `{desde, hasta, mermas: [...más nueva primero], costo_merma_centavos, costo_consumo_centavos, costo_total_centavos, costo_estimado, por_producto: [{producto_id, producto, tipo, cantidad_milesimas, costo_centavos}]}` (por costo descendente). 400 «El período tiene que ser fechas AAAA-MM-DD, con «desde» no posterior a «hasta».».
- Sin eventos de WebSocket.

## Pruebas (`mermas_test.go`, HTTP con SQLite temporal)
Flujo y resumen CP-15 (costo del momento, redondeo, usuario, hora, vacío sin null), todos los errores, tabla de solo agregado. Permisos: la prueba que recorre todos los patrones queda en verde con las dos rutas vedadas.

## Pantalla diferida
Registrar baja desde el panel del Dueño y listado por período: ver `docs/tareas/FRONTEND-PENDIENTE.md`.

## Plan de pantalla (modo frontend, 2026-12-17)
Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`), por encima de los bocetos Mostrador. Sin teclas nuevas: no se tocan `config/atajos.json` ni la ayuda `H`. Dinero en centavos enteros, formateado solo con `formatearPantalla`; cantidades en milésimas enteras, formateadas con `formatearKg` o como entero. Solo el Dueño. Funciona sin internet: todo es local.

**Huecos del contrato:**
1. `pesable` en `mermas` y `por_producto` (aprobado por el Dueño; Tanda 1). También en el 201 del POST (misma estructura).
2. Gramos de la etiqueta de balanza en el consultor (Tanda 1b, **requiere OK del Dueño delegado**): el backend ya los calcula al leer la etiqueta pero `GET /api/caja/consultor/{codigo}` no los manda; sin esto la decisión del Dueño 3 queda a medias.
3. `GET /api/caja/busqueda` exige turno: el buscador usa `GET /api/caja/consultor?q=`, que no lo exige (`busqueda.consultarNombre`).
4. `fecha_hora` llega en UTC (`db.Fecha`): se usa `fechaHoraCorta` de `clientesVista.ts`, que convierte a Buenos Aires, y no la de `informeControl.ts`.

### Tanda 1: backend `pesable` (sin migración)
| Archivo | Cambio |
| :--- | :--- |
| `contabilidad/dominio/merma.go` | `MermaConsumo` y `MermaProducto` suman `Pesable bool`. |
| `contabilidad/adaptadores/sqlite/mermas.go` | `selectMerma` suma `p.tipo = 'PESABLE'` (tipo **actual** del producto, ya en el JOIN) y `leerMerma` lo escanea. |
| `contabilidad/servicio/mermas.go` | El acumulador de `por_producto` copia `Pesable` de la baja. |
| `contabilidad/adaptadores/http/mermas.go` | `mermaSalida` y `porProducto` suman `pesable`. |

- **Prueba que falla primero:** `TestMermas_Pesable` (RF-51) en `adaptadores/http/mermas_test.go`: un NORMAL (3000) y un PESABLE (350); el 201 trae `pesable` false/true y `GET /api/mermas` igual en `mermas[]` y `por_producto[]`.
- **Tanda 1b (requiere OK):** en `pos/adaptadores/http/busqueda.go`, `consultorSalida` suma `gramos_etiqueta_milesimas` (`*int64`, `omitempty`; de `prod.GramosEtiquetaMilesimas`, que ya calcula `resolverEtiqueta`). Prueba en `busqueda_test.go`: una etiqueta de importe con `origen=lector` trae los gramos de `dinero.GramosPorImporte`; un EAN común no trae la clave. Sin OK: la lectura carga solo el producto y «Gramos» queda vacío (diferencia en `ESTADO.md`).

### Tanda 2: zona `pantalla-mermas`
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/periodo.ts` | Suma `PeriodoMes` (`mes`, `mes_pasado`), `PERIODOS_MES` («Este mes», «Mes pasado»), `rangoMes(p, hoy)` y `periodoElegidoMes`. Lo existente no cambia. |
| `src/components/marco/PildorasPeriodo.svelte` | Prop opcional `variante: 'dias' \| 'meses'` (por defecto `'dias'`). |
| `src/lib/mermasApi.ts` | `crearClienteMermas(api)`: `listar({desde, hasta})` (`GET /api/mermas?desde=&hasta=`, siempre explícito) y `darDeBaja({productoId, tipo, cantidadMilesimas, motivo})`. El mapeador exige enteros; deja pasar los `ErrorApi`. |
| `src/lib/mermasVista.ts` | Funciones puras: `textoCantidad` («3», «0,350 kg»), `textoTipo`, `tarjetasMermas` («—» cargando o con error), `filasBajas(res, destacadoId)`, `filasPorProducto`, `MOTIVOS_RAPIDOS` (5 fijos), `motivoElegido`, `cantidadMilesimas(texto, pesable)`, `textoBotonBaja` («Dar de baja», «… 1 unidad», «… 3 unidades», «… 1,250 kg»), `puedeDarDeBaja`, `resultadosBaja` (saca `PRECIO_LIBRE`), `ubicarError` (producto: `no_existe`, `producto_inactivo`, `producto_no_aplica`, «Elegí un producto.»; `cantidad`/`motivo`: sus 400; `general`: «No se pudo dar de baja.»), `crearCargaMermas` (descarta respuestas viejas; no pide con período incompleto o invertido). |
| `src/components/mermas/ModalMermas.svelte` | 1160×700, estructura de `ModalInformeControl`: `Segmentado` «Bajas \| Por producto»; `PildorasPeriodo variante="meses"` (por defecto «Este mes») + «Otro rango»; tres tarjetas (insignia neutra «Costo estimado» en el total con `costo_estimado`); tabla de 7 columnas, filas de 52, «Estimado» bajo el costo con `costo_real=false`; vacío «Sin bajas en el período.»; error «No se pudo cargar el listado.» con «Reintentar» y tarjetas «—»; pie con «✓ Baja registrada» un momento y primaria «+ Dar de baja». |
| `src/components/mermas/ModalMermaBaja.svelte` | 860×640: aviso rojo de una línea arriba; buscador «Nombre o código» (250 ms, descarta respuestas viejas; código solo si viene); elegido con «Cambiar», sin iniciales; `Segmentado` «Merma \| Consumo interno»; «Cantidad» o «Gramos (g)» con `CampoGrande` + `TecladoNumerico` sin coma; chips de motivo, «Otro» abre campo de hasta 120 («Otro» vacío → «✕ Escribí el motivo.» sin pedir); errores de campo con `aria-invalid`/`aria-describedby`. Exporta `elegirPorCodigo(codigo)` (consultor con `origen=lector`; elige o cambia el producto y, con 1b, carga los gramos editables; código inexistente, precio libre o etiqueta inválida → `false` y aviso arriba), `confirmar()` y `volver()`. |

Se reutilizan `MarcoModal`, `Segmentado`, `Pildoras`, `CampoGrande`, `TecladoNumerico`, `Insignia`, `AvisoGestion`, `EstadoVacio`. Solo tokens.

`data-testid`: `mermas-modal`, `mermas-vista`, `mermas-periodo`, `mermas-total`, `mermas-merma`, `mermas-consumo`, `mermas-insignia-estimado`, `merma-fila` (`data-destacado`), `merma-cantidad`, `merma-costo`, `merma-estimado`, `merma-producto-fila`, `mermas-vacio`, `mermas-error`, `mermas-reintentar`, `mermas-baja-hecha`, `mermas-dar-de-baja`; `baja-modal`, `baja-aviso`, `baja-buscar`, `baja-resultado`, `baja-elegido`, `baja-cambiar`, `baja-tipo`, `baja-cantidad`, `baja-cantidad-error`, `baja-motivo-<id>`, `baja-motivo-otro`, `baja-motivo-error`, `baja-confirmar`.

**Pruebas que fallan primero (Vitest):** `mermasApi.test.ts` (fixture `src/lib/fixtures/mermas.json` copiado de la salida de `TestMermas_Pesable`, rutas y cuerpo exactos, no enteros = error); `mermasVista.test.ts` (RF-51, CP-15: todas las funciones con los textos del dibujo, los 9 mensajes en `ubicarError`, precio libre filtrado, período invertido sin pedido); `periodo.test.ts` (día 1, enero → diciembre del año anterior, bisiesto); `ModalMermas.test.ts` y `ModalMermaBaja.test.ts` (`svelte/server`: estados, etiquetas exactas, botón apagado sin producto).

### Tanda 3: zona `caja` (espera a que T-PC5-01 la libere)
- `src/stores/modalesCaja.svelte.ts`: `mermasAbierto`, `mermaBajaAbierta`, abrir/cerrar y `volverAlListado(destacadoId?)`; el listado queda montado debajo y conserva período y vista.
- `src/lib/modalesCaja.ts`: banderas opcionales `mermaBaja` (antes en la tabla, Esc/Enter actúan sobre ella; tipo `'campo_codigo'`) y `mermas` (tipo `'ignorar'`).
- `src/lib/lecturaCaja.ts`: decisión `{ tipo: 'mermaBaja', codigo }` después de `etiquetas`; en el listado la lectura se ignora con sonido y `AVISO_MODAL`.
- `src/views/CajaPC.svelte`: ítem `{ id: 'mermas', texto: 'Mermas y consumo' }` después de `informe-control`, solo si el rol no es CAJERO; monta los dos modales; `mermaBaja` llama a `elegirPorCodigo` (si da `false`, suena el error); Esc en «Dar de baja» vuelve al listado.
- Vitest: `modalesCaja.mermas.test.ts` y casos nuevos en `lecturaCaja.test.ts`.
- **`e2e/mermas.spec.ts`** (backend real salvo donde se indica):
  1. **CP-15 parte merma, RF-51:** línea de base con `GET /api/mermas`; producto NORMAL con costo conocido; todo con clics (ADR 0028): menú → «Mermas y consumo» → «+ Dar de baja», buscar, elegir, 3 en el teclado en pantalla, «Vencido», «Dar de baja 3 unidades» → listado con primera fila destacada y costo = costo × 3; «Mermas» y «Costo total» suben exactamente eso; se ve `mermas-baja-hecha`; el foco vuelve a `mermas-dar-de-baja`.
  2. **Lector (RN-15):** en «Dar de baja», escanear una etiqueta de balanza elige el producto y carga los gramos (1b); se edita a 350, «Consumo interno», «Otro» con texto → fila «0,350 kg», «Consumo interno», tarjeta Consumo sube. Escanear en el listado: +1 tono de error, sin pedidos. Código inexistente en la baja: `baja-aviso` y +1 tono. Escanear otro producto con uno elegido lo cambia.
  3. **Errores (`page.route`):** POST 409 `producto_inactivo` → aviso arriba con el texto exacto; POST 400 de cantidad → bajo «Cantidad»; 500 sin mensaje → «No se pudo dar de baja.»; «Otro» vacío → «✕ Escribí el motivo.» sin POST; GET 500 → error, «Reintentar» hace un solo pedido y muestra las filas.
  4. **Período:** «Mes pasado» pide `desde`/`hasta` exactos; «Otro rango» invertido no pide nada.
  5. **Buscador (`page.route` sobre `/api/caja/consultor?q=`):** `PRECIO_LIBRE` no aparece; sin `codigo`, solo el nombre.
- **`e2e/mermas-diseno.spec.ts`:** 11 capturas 1366×768 con `page.route` y los datos del dibujo, en `POS_CAPTURAS_DIR`, como `control-diseno`.
- **Specs existentes:** `e2e/operador-cajero.spec.ts` suma `menu-item-mermas` con count 0.

### Diferencias deliberadas contra el dibujo
1. El ítem del menú no está dibujado: dice «Mermas y consumo», igual que el título.
2. Estados no dibujados: cargando (tarjetas «—»), «No se pudo dar de baja.», aviso de lectura fallida (mismo aviso rojo que el 409).
3. «Gramos» puede mostrar «1250» si `CampoGrande` no pone separador de miles (el dibujo dice «1.250»); si es así, va a la lista.
4. Lo que encuentre el comparador (`disenador`) se corrige o se anota en `ESTADO.md` → «Diferencias con el lienzo».

### Riesgos
- Zona `caja` tomada por T-PC5-01: la Tanda 3 espera.
- `pesable` sale del tipo **actual** del producto; si se cambia el tipo, la fila cambia de unidad. Una columna nueva (migración + ADR) sería desproporcionada.
- Dos modales apilados: foco al volver al listado, probado en la e2e 1.

### Verificación y revisores
- Tanda 1: `go test ./backend/internal/contabilidad/... ./backend/internal/pos/adaptadores/http/...`. Tandas 2 y 3: `make test-frontend` y `make test-e2e SPEC="e2e/mermas.spec.ts e2e/mermas-diseno.spec.ts e2e/operador-cajero.spec.ts"`. Cierre: `make test`, `make lint` y las specs de `specs_afectadas.py 79da1fff T-PC5-07`.
- Comparación lado a lado de los 11 artboards contra `almacen/`.
- Revisores: alcance, datos (SELECT de la Tanda 1), caja, pruebas, disenador (comparación), verificador.
