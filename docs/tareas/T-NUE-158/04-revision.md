# Revisión — T-NUE-158

## Ronda 1
### Seguridad — sin bloqueantes ni importantes
- No hay camino para dejar vigente una escalera bajo el piso sin PIN del Dueño: alta, edición sin ventas y activar borrador pasan por `autorizarPiso` (todos los escalones), con `OFERTA_BAJO_PISO` en la misma transacción; «prender» una apagada bajo el costo pide PIN; simular no escribe; no hay ruta de copiar.
- RN-30: celular, asistente y sugerencias no crean ni editan una escalera; tipo mal escrito o `escalones` en otro tipo dan `datos_invalidos`.
- Lecturas de caja y `no_aplican` sin costos ni márgenes; sin rutas ni permisos nuevos; logs sin nombres ni secretos.
- MENOR (riesgo aceptado, para el Dueño): `pos/servicio/ajustes.go:128`. La previa del descuento está abierta al Cajero y el aviso aparece justo cuando el neto baja de costo + margen: probando importes se puede deducir el costo. RN-31 pide ese aviso antes de aplicar, así que no se cambia sin decisión.

### Datos — sin bloqueantes ni importantes
- 0147 → 0148 comprobada en memoria con `foreign_keys=ON`: 5 triggers, 3 índices y 24 columnas iguales; solo cambian los `CHECK` de `oferta` y se suman `oferta_escalon` y su trigger; `foreign_key_check` vacío e `integrity_check` ok. Sin vistas ni `RENAME`: `defer_foreign_keys` alcanza. Ninguna migración aplicada fue editada.
- Escalones guardados en la misma transacción y leídos con una sola consulta (sin N+1). `tickets_por_escalon` usa `item_venta_oferta` y claves primarias.
- MENOR: la 0148 cita el ADR 0154, que se escribe en F6.

### Alcance — sin bloqueantes
- IMPORTANTE A1 — `frontend/src/celular/lib/fichaCelular.ts:84-88, 172-178`: la ficha del celular no lee `oferta_escalera`; un producto con escalera vigente dice «Ninguna vigente». Sumar el campo y «2 o más: $X c/u», con prueba.
- MENOR A2 — `frontend/src/celular/lib/ofertasCelular.ts:93-96`: un borrador de escalera llega al celular del Dueño como «<producto> a $0». Para `ESCALERA`, devolver el título, con prueba.
- MENOR A3 — `ofertas/dominio/cartel.go:36`: `ArmarCartel` de una escalera sin prueba propia.
- MENOR A4 — `pos/adaptadores/http/ticket.go:465`: nada prueba `oferta_escalera` en `/api/caja/ticket/codigo/`.
- Contrato implementado fila por fila (única diferencia anotada: `precio_oferta_centavos` = primer escalón). Maestro, atajos, `go.mod` y `package.json` sin cambios. No se adelantan categoría, monto ni sorteos. Desvíos de `tickets_por_escalon` y de la previa: aceptables.

### Caja y pantalla — sin bloqueantes
- IMPORTANTE C1 — `frontend/src/components/ofertas/Escalones.svelte:96-125`: borde doble al enfocar «Precio por unidad» (al `<input>` le falta `sin-aro`). Como `base/Campo.svelte`: `sin-aro outline-none` en el input y `focus-within:border-azul` con sombra de 1px en el envoltorio.
- MENOR C2 — `Escalones.svelte:137`: después de «Sacar» el foco queda en `body` o en el «Sacar» siguiente (un segundo Enter borra otro). Enfocar el precio del renglón vecino o «Agregar un escalón».
- MENOR C3 — `pos/dominio/margen_ajuste.go:30-40`: un descuento sobre OTRA línea avisa por una oferta forzada que ya estaba bajo el margen. Nombrar solo las líneas a las que el descuento les baja el neto.
- Lector y modos, teclas, mouse, PIN, costos en la caja y celular: sin problemas.

### Dinero — sin bloqueantes ni importantes
- Reparto con escalera contra una fuerza bruta propia del revisor (6.000 tickets, grupo con precios distintos, más oferta de precio y por cantidad): 0 diferencias, idempotente. Las ofertas viejas no cambian de camino; piso y `BajoCosto` en centavos enteros; sin `float` ni redondeo propio en el frontend.
- MENOR D1 — `pos/dominio/ofertas.go:264-268` (`convieneUnidad`, ESCALERA): en un grupo, una línea cuyo precio quedó por debajo de todos los escalones no suma unidades. Ejemplo: A $2.000 y B $1.700 con «2 o más a $1.750»: 1 A + 1 B cobra $3.700; contando las dos sería $3.450. Muy de borde (el precio tiene que cambiar dentro del grupo).
- MENOR D2 — `frontend/src/lib/ofertasVista.ts` (`pbTruncado`): con margen negativo trunca hacia cero (-7,95 % se ve -7,9 %). Usar `Math.floor`.

### Diseño (app contra láminas) — cambios requeridos
Las capturas salieron a 1366×768 (no 1920×1080): los tamaños fijos coinciden en escala, pero anchos de columna y cortes de renglón no se pudieron juzgar.
- IMPORTANTE S1 — borde doble en «Precio por unidad» con foco (el mismo C1). `Escalones.svelte`.
- MENOR S2 — el «$» queda a ~13 px del número; en la lámina va pegado (~5 px). `Escalones.svelte`.
- MENOR S3 — falta el estado «Borrador» (azul, con ícono) en la cabecera de la oferta nueva. `FichaOferta.svelte`.
- MENOR S4 — falta el panel «Cómo le fue» con «Todavía no tuvo ventas.» en la oferta nueva (puede venir de antes: comparar con otro tipo). `FichaOferta.svelte` / `PanelResultado.svelte`.
- MENOR S5 — pieza de WhatsApp: renglones de escalón más apretados (19 px contra 26 sobre 290) y «Hasta el … · <local>» en negrita blanca (lámina: peso 400, `#D7E0EE`). `lib/publicar/piezaVarias.ts`.
- MENOR S6 — letra de la vista previa del cartel (Arial 700 contra Inter 800/900): es la letra del raster de todos los carteles, anterior a la tarea. No se toca.
- Sin captura (hay que sacarlas a 1920×1080): búsqueda con un producto en escalera y su botón rápido (`C-Busqueda-escalera`); ficha de una escalera guardada y con ventas (`P-Oferta-escalera`); descuento con sesión de cajera (aviso entre el total y el PIN).
- Verificado sin hallazgos: tabla de escalones (columnas 110 y 146, «o más» solo en el último, «Bien», renglón rojo, «3 de 3»), franja de PIN, «¿Conviene?», aviso ámbar (texto, `#FFF6E5`, `#E8CF9B`), estructura y textos del cartel y de la pieza.
- No cuentan (anteriores o con decisión previa): pestaña «Lista», «Sin guardar» (U-095), diferencias de `ModalAjuste` y `ModalPublicar` iguales desde antes.

## Correcciones de la ronda 1
- Hechas (dev-frontend): C1/S1 (una sola caja con el «$»), S2, C2 (foco al precio vecino o a «Agregar un escalón») en `Escalones.svelte`; S5 (paso entre renglones y pie en peso 400 cuando hay escalones) en `lib/publicar/piezaVarias.ts`. Vitest de ofertas y publicar (275), svelte-check y eslint en verde.
- **No se cambian S3 ni S4** (decisión del orquestador): ningún tipo de oferta muestra «Borrador» ni «Cómo le fue» en una oferta sin guardar, las láminas base vigentes dibujan ofertas guardadas y `e2e/combos.spec.ts:267` exige que un borrador no tenga «Cómo le fue». Se prioriza que todas las fichas de oferta se vean igual; queda para que lo mire el Dueño.
- S6 no se toca (letra del raster de todos los carteles, anterior).

### Pruebas — sin bloqueantes (28 mutaciones, 10 sobrevivieron; 5 equivalentes o casi)
Murieron: `>=`/`>`, precio de otro escalón, piso solo el primero, `BajoCosto`, descuento ignorado en `OfertasBajoMargen`, trigger de 4, validaciones y PIN al editar.
- IMPORTANTE P1 — `pos/dominio/ofertas_escalera_test.go:136`: sobrevive invertir el desempate de `MejorEscalon` entre dos escaleras.
- IMPORTANTE P2 — `cmd/server/ofertas_escalera_test.go:805`: sobreviven no restar `devuelto_milesimas` y excluir `DevueltaParcial` en `tickets_por_escalon`.
- IMPORTANTE P3 — `cmd/server/ofertas_escalera_test.go:712`: sobrevive borrar `oferta_escalera` en `/api/caja/ticket/codigo/` (= A4).
- MENOR P4 — terminada con línea marcada que suma unidades; P5 — CP-143 con escalera de grupo (`oferta_incompleta`); P6 — e2e `:265` afirma antes de la respuesta; P7 — tope de 100 ms con reloj real.
Todas pasadas a qa-pruebas junto con las pruebas de D1, C3, A1 a A4 y D2.

## Pruebas de la ronda 1 (qa-pruebas)
- Rojas por el defecto: D1 (1 A + 1 B da $3.700, pide $3.450; y el azar de grupo con precios distintos, 1.000 casos); C3 (firma nueva `(v) OfertasBajoMargen(antes *Venta, margenes)`); A1, A2 y D2 en Vitest.
- Guardas en verde (ningún defecto nuevo): A3 (`ArmarCartel`), P1 (desempate de `MejorEscalon`), P2 (`tickets_por_escalon` con devolución parcial y total, pack y anulada), P4 (terminada que suma unidades), P5 (CP-143 de grupo: `oferta_incompleta`), P7 (tope holgado).
- A4/P3: `/api/caja/ticket/codigo/` solo admite genéricos y PLU, que no llevan escalera: se prueba `oferta_escalera: null`.
- e2e: capturas a 1920×1080, espera `oferta-pin-error` (P6), capturas nuevas `escalera-busqueda`, `escalera-guardada` y `escalera-descuento-cajera`. No se pudo armar el botón rápido («Más usados» sale del historial al abrir el turno).
- Correcciones en curso: dev-backend (D1, C3) y dev-frontend (A1, A2, D2).
- **Corregidos** (dev-backend): D1 en `pos/dominio/ofertas.go` (`convieneUnidad`; efecto de borde: la línea marcada no puede ser complemento de una venta cruzada, igual que las demás del grupo) y C3 en `pos/dominio/margen_ajuste.go` + `pos/servicio/{ofertas,ajustes}.go`. `go test ./internal/pos/... ./internal/ofertas/...` y `cmd/server -run 'Escalera|Ajuste|CP133'` en verde.
- **Corregidos** (dev-frontend): A1 y A2 en `celular/lib/{fichaCelular,ofertasCelular}.ts`; D2 en `lib/ofertasVista.ts`. Vitest de celular y ofertas 887/887.

## Ronda 2
### Dinero — D1, C3 y D2 resueltos; sin bloqueantes ni importantes nuevos
- D1: nunca sube un precio; 30.000 tickets de escalera de grupo con fuerza bruta propia: 4.013 bajan, 0 suben, 0 difieren de min(precio propio, escalón). Quien no llega a la cantidad no recibe escalón.
- C3: el descuento al total se prorratea (RN-08) y avisa toda línea con oferta cuyo neto baja y queda bajo costo + margen.
- MENOR aceptado (límite conocido): una venta cruzada que **empieza** con B ya cargado no toma a B como complemento, porque la línea quedó marcada por la escalera (igual que cualquier línea ya marcada por otra oferta). Ejemplo: A $2.000 + B $1.700, «2 o más a $1.750», 50 % en B llevando C: $3.450 + C en vez de $2.850 + C. Pide precios distintos dentro de un grupo y una oferta que empiece con el ticket abierto. Va a `docs/ideas.md`.
- MENOR aceptado: la B marcada entra en «devolver junto»: devolver solo B da `oferta_incompleta` si el ticket tiene `AJUSTE` de esa escalera. Coherente con la regla de devolución de las ofertas.

### Diseño, ronda 2 (capturas a 1920×1080) — S1, S2 y S5 resueltos
- IMPORTANTE S7 — `escalera-guardada.png`: parche blanco en la celda «Llevando» de los renglones de solo lectura (x=250 a 370), que tapa el gris del recuadro y el rosa del renglón rojo; en `P-Oferta-escalera-con-ventas-1920` solo el campo es blanco (`#EEF1F5` el resto). `Escalones.svelte` (el `span` que envuelve el campo y «o más») choca con el selector `[&_span:has(>input…` de `FichaOferta.svelte:1005`.
- MENOR S8 — tabla de «¿Conviene?»: la columna «Ganás por unidad» termina en x=1641 y en la lámina en x=1621. `Simulador.svelte`.
- MENOR S9 — `escalera-busqueda.png`: «2 o más: $950 c/u» sale más liviano que en la lámina (parece 600 contra 700). Si «2 por $X» ya sale así, es anterior.
- Sin hallazgos: descuento con cajera (aviso entre el total y el PIN, `#FFF6E5`, `#E8CF9B`), ficha guardada (estado, botones, «Tickets que llevaron 1 · 2 · 3 o más», pie).
- Sin verificar: «antes del stock» en la búsqueda (la captura no tiene stock cargado) y el aviso verde «Conviene…» (la escalera de la captura está bajo el piso).
- **Corregidos** (dev-frontend): S7 (`FichaOferta.svelte:1005`, el selector ya no toma la celda: `span:not([role=cell]):has(>input:disabled)`; comprobado por el orquestador en una captura nueva: la celda muestra el fondo del renglón y solo el campo es blanco) y S8 (`Simulador.svelte`, columnas de 130 y 190 con separación de 10). S9 sin cambio: «2 por $X» y la escalera salen del mismo `<b>` de `PanelBusqueda.svelte:208` (peso 700).

## Cierre de la revisión
Dos rondas. Sin BLOQUEANTE ni IMPORTANTE abiertos. Quedan aceptados y anotados: S3/S4 (fila 38 de DELEGADO), el aviso de RN-31 visible para el cajero (fila 39), S6 y los límites de `docs/ideas.md`.
