# Revisión — T-NUE-159

## Ronda 1
### Caja y pantalla — sin bloqueantes
- IMPORTANTE C1 — `components/ofertas/FichaOferta.svelte:575` (con `lib/ofertasVista.ts:78`): «Sumarlo» solo reemplaza `participantes`; `participan` y `salidos` del detalle quedan viejos. En una «Sin productos», después de sumar siguen el aviso, el estado y sin cartel ni WhatsApp. Actualizar los dos (o releer la ficha), con prueba.
- IMPORTANTE C2 — `components/ofertas/PanelResultado.svelte:36,47`: con productos por peso, «Vendidas» muestra totales («212 u. y 3,4 kg») y «Antes de la oferta» solo unidades por día; `antesGramos` se mapea y no se usa. Con gramos, mostrar «antes» en total con `textoVendidas`.
- IMPORTANTE C3 — `components/ofertas/ParticipantesOferta.svelte:39-40`: al sumar (o con `no_cumple`) el foco cae en `body`. Enfocar la lista o su encabezado (`tabindex="-1"`), no el «Sumarlo» siguiente.
- MENOR C4 — `ParticipantesOferta.svelte:93`: con un pedido en curso los demás «Sumarlo» siguen prendidos. `disabled={sumando !== null}`.
- MENOR C5 — `FichaOferta.svelte:364-366`: si falla la lectura de categorías, el selector queda vacío sin error ni reintento. «No se pudieron leer las categorías.» con «Reintentar».
- Sin hallazgos: lector y modo de teclado, sin teclas nuevas, todo con mouse, piezas y tokens, caja sin motivos ni costos, doble clic no suma dos veces.

### Seguridad, permisos y auditoría — sin bloqueantes ni importantes
- MENOR G1 — `ofertas/servicio/participantes.go:312` y `servicio/apagado.go:146`: una comisión cargada con fecha futura, cuando empieza a regir, no anota la salida hasta reiniciar o hasta otro cambio que toque al producto. La caja ya no descuenta (evalúa con la comisión de hoy), pero no se avisa al Dueño y, si la comisión baja antes, el producto vuelve solo, sin «Sumarlo» ni auditoría. Deducido del código, sin reproducir.
- Verificado: las 3 rutas nuevas vedadas a Cajero, Encargado y celular; «Sumarlo» vuelve a evaluar y audita en la misma transacción, y repetirlo no audita de nuevo; sin PIN es correcto (tabla de RN-21: «Aceptar un producto en una oferta por categoría o por monto (solo el Dueño) | No | Sí»); ningún camino mete a un producto que no cumple (`forzar_bajo_piso` y el PIN no tienen efecto); el puerto de comisiones solo da porcentaje, medio y cuotas; nada de costos ni motivos hacia la caja ni el Cajero; sin logs con datos sensibles.

### Datos — sin bloqueantes
- IMPORTANTE B1 — `ofertas/servicio/participantes.go:154-158` (y `ofertas/adaptadores/catalogo/adaptador.go:35-55`): N+1 en la caja. Los participantes que hoy son de otra categoría (por ejemplo, tras cambiar la categoría de una oferta activa) se leen producto por producto en cada `VigentesParaCaja`. Medido con 500 + 500 productos: de 19 ms a 113 ms por llamada. Leerlos en una sola consulta por ids, sin códigos.
- MENOR B2 (igual a G1) — `ofertas/servicio/apagado.go:146`: la comisión con fecha futura no anota salidas al empezar a regir con el servidor prendido.
- MENOR B3 — `ofertas/servicio/ofertas.go` (`Activar`): `fijar(ctx, tx, id, o)` usa la `o` leída antes de la transacción; si en el medio editan el borrador, las filas salen con la categoría o el porcentaje viejos. Usar los de `actual`.
- Verificado: 0148 → 0149 sobre una base armada a mano con `foreign_keys=ON` aplica, con `foreign_key_check` e `integrity_check` limpios; ninguna migración aplicada editada; los triggers rechazan `UPDATE`, `DELETE`, `INSERT OR REPLACE`, `REPLACE` por rowid, `UPDATE OR REPLACE` y el tipo que no corresponde; la vista usa el índice (500 productos con 5.000 filas, 8 ms); ningún camino de `catalogo` ni de `pagos` cambia costo, precio, categoría, tipo, estado o comisión de un participante sin avisar; filas y auditoría en la misma transacción; «Sumarlo» y «salidas vistas» idempotentes.

### Alcance — sin bloqueantes ni importantes
- MENOR A1 — `frontend/src/components/ofertas/FichaOferta.svelte:1097`: por el `&& !esCategoria`, una categoría vencida que sigue `ACTIVA` muestra «Guardar» (la lámina «terminada» va sin Guardar) y la ficha no ofrece «Repetir la oferta» (RF-14; la lista sí).
- MENOR A2 — CHANGELOG, `docs/sistema/`, ADR 0155 y propuesta 0195 van en F6; la 0195 tiene que incluir las columnas de `OFERTA_PARTICIPANTE` y `salidas_vistas_id`.
- MENOR A3 — `components/carteles/moldes/dibujoA4.ts` (`categoriaHorizontal`): el A4 de a 2 apaisado no tiene lámina; avisar al Dueño.
- Contrato: todas las filas implementadas. Diferencias aceptables: `categoria` con `omitempty`; en la publicación `precio_normal_centavos` también va en 0; `409 oferta_no_publicable` / `oferta_no_imprimible` sin participantes; `salidas/vistas` topea `hasta_id`, no hace nada en `FINALIZADA` y da 400 si es negativo; `vendidas_gramos` / `antes_gramos` null en los otros tipos.
- Verificado: RF-14, RN-31, RN-18, RF-16 y RN-30 cubiertos; CP-134, 135, 146 y 147 con pruebas que los citan; maestro, `.claude/`, `CLAUDE.md`, `config/`, `go.mod` y `package.json` sin cambios; no se adelanta «Por monto» ni sorteos; nombres iguales a 7.2. Los archivos del plan que no se tocaron no hacían falta.

### Diseñador (lado a lado) — cambios requeridos
- IMPORTANTE D1 — `categoria-caja.png`: el producto que participa lleva la etiqueta «Oferta» al lado del nombre además del renglón de descuento; en `C-Venta-oferta-categoria-1920` el renglón va sin etiqueta. `lib/lineaTicket.ts` (`llevaOferta`, donde la tarea sumó `CATEGORIA`). Decisión: gana la lámina; la línea queda a precio normal con su descuento debajo, como la oferta por cantidad.
- MENOR D2 — `categoria-hoy.png`: con el título en dos renglones, el ícono ámbar queda centrado; en `I-Hoy-oferta-categoria-1920` va a la altura del primer renglón. `views/Hoy.svelte`.
- Lámina a corregir (no la app): en `C-Venta-oferta-categoria-1920` el renglón de descuento se dibujó distinto al «renglón de oferta de siempre» (la app lo muestra con ícono de etiqueta, en verde y con «Oferta: …»). Vale la app.
- «Cómo le fue»: la app deja los rótulos de la lámina base vigente («Vendidas en 7 días», «Antes de la oferta»), iguales a las demás ofertas. Los de la lámina aprobada de categoría salen de que esa oferta rige martes y jueves, no del tipo. Queda así y va como pregunta al Dueño.
- Cartel A4 de a 2: sin lámina; hay que dibujar la variante apaisada y sacarle captura.
- Sin diferencias: ficha nueva, «Quedan afuera solos», «¿Conviene?», lista con aviso ámbar y «Salió 1 producto», cartel de 80 mm, pieza de WhatsApp.
- Capturas a rehacer: `categoria-afuera.png` es igual a `categoria-ficha.png`; `categoria-hoy.png` con el menú a mitad de transición; `categoria-ficha.png` con el foco en «Hasta».
- Estados dibujados sin captura: ficha con ventas, terminada, sin productos, «Sumarlo» y su error, lista larga, comisión cargada con los cuatro motivos; aviso «Sacá el cartel»; búsqueda y consultor en la caja; cartel A4 y lista de 80 mm; WhatsApp con varias ofertas.

## Correcciones de la ronda 1 — pantalla (dev-frontend)
- C1 y A1 (`FichaOferta.svelte`, `lib/ofertasVista.ts` `conParticipantes`): «Sumarlo» actualiza `participantes`, `participan` y `salidos`; sin el `&& !esCategoria`, la vencida o terminada ofrece «Repetir la oferta» sin «Guardar», como los otros tipos.
- C2 (`PanelResultado.svelte`): con peso, «Antes de la oferta» es el total de los mismos días (`antesPorDia × dias` y `antesGramos`).
- C3 y C4 (`ParticipantesOferta.svelte`, `focoTrasSumar`): el foco va al encabezado al sumar o con `no_cumple`; todos los «Sumarlo» se apagan con un pedido en curso.
- C5 (`FichaOferta.svelte`): `ErrorCarga` «No se pudieron leer las categorías.» con «Reintentar».
- D1 (`lib/lineaTicket.ts`): `llevaOferta` vuelve a ser solo `PRECIO`. D2 (`views/Hoy.svelte`): solo `hoy-aviso-salidas` lleva el ícono arriba.
- Pruebas: `components/ofertas/CategoriaRevision.test.ts` y `lib/precioOferta.test.ts`. Vitest entero 8.717 en verde (554 archivos), svelte-check y eslint limpios. Límite: sin DOM en Vitest, el cableado de C1, C4, C5, A1 y D2 se comprueba leyendo el código fuente; C1 se cubre además en la e2e.

### Dinero — sin bloqueantes
- IMPORTANTE M1 — `pos/dominio/ofertas_menos_juegos.go:19,237`: con ofertas de grupo y categoría sobre parte del grupo, la búsqueda agota `maxPruebas = 6000` y no cobra el mejor para el cliente: 19 de 120.000 tickets por fuerza bruta, todos con categoría (con el tope en 3.000.000, 0). En 3, agregar la categoría encarece el ticket (hasta $320); peor diferencia contra el óptimo, $2.016. Caso chico: 6/5/4 unidades a $800; grupo 2x$1.040, 2x$1.520 y escalera 3+ a $600; categoría 24 % (900, 901) y 12 % (901): cobra $8.080, el mejor es $7.888 y sin categorías $8.040. Corrección: sumar como candidato el reparto sin categorías, con las categorías sobre lo que quede libre, y quedarse con el mayor descuento (nunca encarece). Fuerza bruta en `/tmp/claude-1000/s/706477201647/scratchpad/din/z_test.go`.
- MENOR M2 — `pos/dominio/ofertas_categoria.go:49`: truncar sobre la línea puede descontar hasta q−1 centavos más que q veces el unitario y dejar la línea bajo el piso (a $1.000,09, 10 %, costo $900,09 y margen 0, 100 unidades quedan $0,90 bajo el costo). Solo con precios con centavos o porcentajes con decimales. Corrección: `DescuentoTruncado(unitario) × unidades`. Por gramos, ≤ 1 centavo.
- MENOR M3 (igual a G1 y B2): comisión con fecha futura.
- Sin hallazgos: `DescuentoTruncado`, piso (comisión sobre el precio con oferta, como pide RN-31), comisión más alta, cuotas aparte, costo estimado, pack, cruzada, etiqueta con importe, devolución parcial, `vendidas_gramos`, frontend sin `float`. Las ofertas sin categoría siguen el mismo camino que antes.

## Correcciones de la ronda 1 — láminas (disenador)
- `C-Venta-oferta-categoria-1920` corregida: el renglón de descuento es el de la app (ícono de etiqueta, verde, «Oferta: Lácteos 10 % menos»); el producto va sin la marca «Oferta».
- Nueva `P-Cartel-categoria-A4-de-a-2` (apaisado dos veces, con línea de corte), con los textos y el orden de `categoriaHorizontal`. Dibujada después de programar; pendiente de que la vea el Dueño (`laminas.md`, puntos 8 y 9). En el apaisado, la app angosta un nombre largo en un renglón en vez de partirlo en dos.

### Pruebas — 32 mutaciones, 10 sobrevivieron (2 equivalentes); sin defectos en el código
- BLOQUEANTE P1 — `ofertas/servicio/participantes.go:156`: sacar `|| !evaluar(...).Participa` sobrevive. Es lo único que protege la caja cuando una comisión con fecha futura empieza a regir sin reinicio. Falta: en `cmd/server`, comisión QR 25 % con `vigente_desde` de ayer sin reiniciar, escanear A y exigir 100_000 sin AJUSTE.
- IMPORTANTE P2 — `participantes.go:99`: contar en `participan` a los no aceptados sobrevive; ninguna prueba mira la `evaluacion` de una oferta activa.
- IMPORTANTE P3 — `participantes.go:352`: editar porcentaje o margen hasta dejar la oferta sin ninguno; sacar el 409 sobrevive.
- IMPORTANTE P4 — `participantes.go:272` y `:485`: sacar el control de vencida sobrevive en `revisarParticipantes` y en «Sumarlo».
- IMPORTANTE P5 — `ofertas/servicio/ofertas.go:609`: editar con ventas sin revisar participantes sobrevive.
- IMPORTANTE P6 — `pos/servicio/balanza.go:99`: sacar `SinCategorias` sobrevive (la etiqueta con importe daría 133 g en vez de 120 g).
- IMPORTANTE P7 — `participantes.go:597`: sacar el tope de `hasta_id` sobrevive.
- MENOR P8 — `cmd/server/categoria_caja_test.go:97`: acepta cualquier descuento `<= -20_000`. P9 — `categoria_caja_test.go:280`: `vigencia_hasta` fija en 2030-01-06 contra el reloj real. P10 — `pos/dominio/ofertas_categoria_disputa_test.go:209,241`: tope de 100 ms de reloj real.
- CP-134, CP-135, CP-146 y CP-147 con importes exactos; Vitest nuevo 61/61.

## Correcciones de la ronda 1 — pruebas (qa-pruebas)
- Nuevas en `backend/cmd/server/categoria_revision_test.go`, cada una comprobada contra su mutación (las 8 mueren): P1 `TestCategoriaRev_ComisionQueEmpiezaARegir_LaCajaNoDescuenta`, P2 `…EvaluacionSinElNoAceptado`, P3 `…EditarHastaVaciar_409`, P4 `…VencidaNoAnotaSalidas` y `…VencidaNoSuma`, P5 `…EditarConVentasAnotaSalida`, P6 `…ConsultorEtiquetaConImporte`, P7 `…VistasConNumeroInventado`.
- P8: total 280.000 y descuento −20.000 exactos. P9: vigencia relativa al reloj. P10: sin cambio; usa el mismo tope de 100 ms (mejor de 5) que `TestAplicarOfertas_GrupoEnormeEsRapido`.
- `go test ./cmd/server/ -run Categoria` en verde.

## Correcciones de la ronda 1 — backend (dev-backend)
- M1 (`pos/dominio/ofertas_competencia.go`, `mejorReparto`): candidato sin categorías más las categorías sobre lo libre; se queda con el mayor descuento. El caso chico da $8.040 (antes $8.080). Propiedad sobre 1.500 tickets: con categorías nunca más caro que sin ellas. Límite que queda: en la fuerza bruta siguen 19 de 120.000 tickets sin el óptimo teórico (ninguno más caro que sin categorías); es el tope de intentos de la búsqueda, que no se cambió.
- M2 (`pos/dominio/ofertas_categoria.go`): unitario truncado × unidades; 100 × $1.000,09 al 10 % descuenta $10.000,00 (antes $10.000,90). Prueba existente cambiada: `TruncaPorLinea` pasa a `TruncaPorUnidad` (2 u.: 2001 → 2000; 10 u.: 10009 → 10000).
- B1: `catalogo` `ActivosPorID` y puerto `ProductosPorID`; de 103 consultas a 4 o menos. B3: `Activar` usa la oferta releída en la transacción. Pruebas en `ofertas/servicio/categoria_revision_test.go`.
- G1/B2/M3: no había trabajo periódico; se sumó `RevisarComisiones` cada 1 minuto (`cadaTick` en `cmd/server/main.go`, con apagado limpio; escribe solo si cambió la comisión). Un producto no vuelve solo: la caja evalúa con la comisión de hoy y la salida queda anotada al arrancar, al editar o en el minuto. Hueco aceptado: una comisión que rige y se revierte en menos de un minuto. `cmd/server/tareas_arranque_test.go` suma la tarea nueva.
- Riesgo: `TestCategoria_TicketEnormeEsRapido` pasó de ~25 a ~45 ms (tope 100) y falló una vez con la máquina cargada.
- `go test ./internal/...` tres corridas en verde; `cmd/server` (Categoria, Oferta, Escalera, tareas) en verde; build, vet, staticcheck y gofmt limpios.

## Ronda 2
### Dinero — sin hallazgos
- Sin categorías: 30.000 tickets, antes y después de apagar o terminar ofertas, con el mismo total y los mismos ajustes que `5d11671a`.
- Con categorías: 60.000 tickets; 0 más caros que sin categorías, 0 líneas con ajuste mayor o igual al importe, 0 reaplicaciones con cambios. Contra fuerza bruta (47.151): 0 descuentan de más y 20 no llegan al óptimo (límite conocido de `maxPruebas`, decisión 60).
- M2: unitario truncado × unidades, igual en ticket, cartel, ficha y consultor; por peso sigue truncando sobre el importe; la devolución parcial da múltiplos exactos.
- `RevisarComisiones` solo saca participantes; la caja evalúa con la comisión de hoy.

## Verificación previa — `make test` (01:14), FALLÓ con dos pruebas
- `TestCategoria_TicketEnormeEsRapido`: 156 ms con tope de 100 ms, con todos los paquetes a la vez. La corrección M1 duplicó el costo del ticket enorme (de ~25 a ~45 ms sola). No se afloja el tope: dev-backend abarata el cálculo.
- `TestCP135_ElCostoSubeConElTicketEnEspera`: la corrección P8 fijó 280.000 y −20.000 sin correrla (`-run Categoria` no la alcanza). La app da 270.000 y −30.000: tras «Sumarlo» el producto vuelve a participar y las tres unidades llevan el descuento, también la cargada mientras estaba afuera. Se corrigió la prueba (decisión 61).
- Log: `/tmp/pos-suites-1000/20270101-011440-make-test-ji18o8q0.log`.
- Aviso del descuento a mano (RN-31, hueco 12): funciona con categoría. Pruebas nuevas `pos/dominio/margen_ajuste_categoria_test.go` (`TestOfertasBajoMargen_CategoriaYSinOferta_RN31`: $150 sin aviso, $150,01 avisa) y `cmd/server/categoria_ajuste_test.go` (`TestCategoria_DescuentoAManoAvisaBajoMargen_RN31`). `oferta_bajo_margen` nombra el producto del renglón, como en T-NUE-158. `-run 'CP13|CP14|Categoria'` de `cmd/server` en verde.

### Diseñador, ronda 2 — D1 y D2 confirmados; 2 importantes y 2 menores
- IMPORTANTE D3 — `categoria-consultor.png`: la lámina `C-Consultor-oferta-categoria-1920` pone en el recuadro amarillo el precio normal y el descuento solo en «Oferta vigente»; la app pone en amarillo lo que paga el cliente («Oferta, antes $1.000 / $900»), con el recuadro de la oferta de precio (`ModalConsultor.svelte:111-114`, sin tocar). Decisión: vale la app (el amarillo es lo que paga el cliente, igual que en la oferta de precio); se corrige la lámina.
- IMPORTANTE D4 — `categoria-whatsapp-dos.png` y `categoria-whatsapp.png`: «en productos participantes» va en un renglón que llega a tocar la cifra, y el nombre queda a ~5 px del «10 % menos» (se pisan con un nombre más largo); la lámina lo parte en dos renglones dentro de la columna del nombre. `lib/publicar/piezaVarias.ts`. Se corrige.
- MENOR D5 — orden de «Quedan afuera solos» entre los que nunca entraron: láminas «No cubre la comisión», «No llega a tu margen», «Sin costo cargado»; la app al revés. Corregido por el orquestador en `ofertas/dominio/participantes.go` (`motivos` de `Resumir`; la prioridad con que se elige el motivo no cambia) y en `TestResumir_OrdenYExtremos_RN31`; `go test ./internal/ofertas/...` en verde.
- MENOR D6 — signo de los importes negativos: láminas «−$85» y «comisión: −$16,39» (U+2212); app «-$50 · −5,3 %» y «comisión: -$26,70» (`ParticipantesOferta.svelte:90-92`, `textoGanasEscalon` en `lib/ofertasVista.ts:371`). Se corrigen las dos juntas con `formatearConMenos`.
- Lámina a actualizar: `P-Oferta-categoria-terminada-1920` con «Repetir la oferta» (corrección A1).
- Para el Dueño: una oferta sin productos con cartel impreso muestra a la vez la franja roja («Sacá el cartel») y la ámbar en la lista; las láminas no dicen si van las dos.
- Sin diferencias: ficha con ventas, terminada, «Se quedó sin productos», franjas y estado de la lista, búsqueda, cartel A4, A4 de a 2, lista de 80 mm.
- Sin captura (no se arman con el arnés en un tiempo razonable): «Comisión de las cuotas», lista larga, «Sumarlo» en curso y con error, «Se pisa», errores de campo, «ningún producto llega», «Sacá el cartel» en Hoy, cartel de 80 mm con nombre largo.
- Velocidad (dev-backend): `mejorReparto` reutiliza para el candidato sin categorías las permutaciones de la búsqueda con categorías y solo rehace la de menos juegos. Ticket enorme con categorías, sola: de 41,0 ms a 18,5–27,4 ms; sin categorías, 19,7 → ~18 ms. Propiedad, caso de $8.040 y `GrupoEnormeEsRapido` en verde sin tocar pruebas; `go test ./internal/pos/...` dos veces en verde.

## Correcciones de la ronda 2
- D4 (`lib/publicar/piezaVarias.ts`): el renglón por categoría parte «en productos» / «participantes», deja 48 px hasta «10 % menos» y corta el nombre con «…» dentro de su columna. Los otros tipos no cambian. Pendiente de mirar en la captura de la e2e.
- D6: `formatearConMenos` en `ParticipantesOferta.svelte` y `textoGanasEscalon` (alcanza a `Escalones` y `ConvieneParticipantes`). Tres líneas de `lib/ofertasEscalera.test.ts` pasan del guion a «−».
- Vitest 8.720 en verde (554 archivos); svelte-check y eslint limpios.
- Láminas (disenador): `C-Consultor-oferta-categoria-1920` (amarillo con lo que paga el cliente), `P-Oferta-categoria-terminada-1920` («Repetir la oferta») y la nota de `P-Oferta-categoria-lista-larga-1920`; las 11 fichas con lista ya respetaban el orden. Sin tocar: en `P-Oferta-categoria-sumarlo-error-1920` el orden de dos salidos no sigue «el último primero» (lámina sin captura; queda anotado en `laminas.md`).
- Dinero, repetición tras el cambio de velocidad: sin categorías, 30.000 tickets con el mismo hash que `5d11671a`; con categorías, 60.000 tickets, 0 más caros, 0 de más; 20 de 47.151 sin el óptimo, igual que antes.

## Verificación previa — `make test` (01:28), FALLÓ con dos pruebas
- `TestCategoria_MotivosYComision_RN31` fijaba el orden viejo de la lista de afuera (cambió con D5): corregida la prueba al orden de las láminas.
- `TestCategoria_TicketEnormeEsRapido`: 122 ms con todos los paquetes a la vez; sola, 19–20 ms (el mismo ticket sin la categoría, 12 ms). El tope de reloj real no aguanta la carga de la suite entera. La prueba ahora mide intercalados el ticket sin la categoría y con ella, y falla si pasa los 100 ms y además tarda más del doble que sin la categoría (con categorías se prueban dos repartos). Decisión 62.
- Log: `/tmp/pos-suites-1000/20270101-012845-make-test-jz3zfo6l.log`.
- D4 y D6 mirados por el orquestador en la captura `categoria-whatsapp-dos.png` de la e2e entera: «en productos / participantes» en dos renglones con aire hasta la cifra, y «comisión: −$26,70» con el signo de las láminas.

## Verificación — e2e entera (01:39), FALLÓ: 15 de 1.210, ninguna de la tarea
- Las tres pruebas de `oferta-categoria.spec.ts` pasaron. Las 15 fallas son de specs viejas que dependen de la fecha real (hoy es 1 de enero): 13 por el aviso «Recategorización hasta el 5 de febrero», que en enero ocupa la banda de la caja; 2 o 3 por el día y el mes de un dígito («1/1», formato sin cero a propósito); 1 por fechas de 2026 que ahora llevan año. Se corrigen las specs en FIX-20270101-pruebas-anio y se repite la e2e entera.
- Log: `/tmp/pos-suites-1000/20270101-013916-make-test-e2e-xtn63yat.log`.
