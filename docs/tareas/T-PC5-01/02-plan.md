# Plan — T-PC5-01 Ofertas en caja

Estado: **borrador** · Modo backend (§12.2) · Riesgo: **alto** (dinero en la línea de venta + migración)

## Resumen (lo que ve el Dueño)
Por API: crear, editar, activar y finalizar ofertas (precio, cantidad, combo y venta cruzada) con vigencia y margen mínimo; el simulador y el piso de RN-25 (bajo piso solo con PIN, auditado); la caja aplica la oferta al escanear sin red ni IA, propone la venta cruzada (aviso registrado) y quita el descuento si se quita un disparador; una lista avisa qué ofertas activas quedaron bajo el piso porque subió un costo. Se prueba con `make test` (dominio + integración HTTP/SQLite). Pantallas: diferidas.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0039_ofertas.sql` (+ `ofertas_test.go`) | N | `oferta`, `oferta_item`, `oferta_aviso` (7.2), índice y trigger de `item_venta.oferta_id` |
| `internal/shared/dinero/dinero.go` | M | `MultiplicarDividirHaciaCero` exportada (truncado; hoy privada) |
| `internal/shared/flags/{flags,catalogo}.go`, `config/features.json` | M | `oferta_margen_minimo_pb` = 1500 (maestro 10.5; hoy falta), etapa PC-5, no editable desde la pantalla |
| `internal/shared/permisos/rutas.go` | M | rutas nuevas en `Vedadas` (ofertas) y `Permitidas` (aviso de caja) |
| `internal/ofertas/dominio/{oferta,piso,errores}.go` | N | entidad, validación por tipo, costo vigente/estimado, piso, descuento máximo seguro, simulador |
| `internal/ofertas/servicio/{servicio,ofertas,caja}.go` | N | ABM, activar/finalizar, PIN + `OFERTA_BAJO_PISO`, alertas de piso, lectura para caja, `OFERTA_AVISO` |
| `internal/ofertas/adaptadores/{sqlite,catalogo,usuarios,http}/` | N | repositorio; productos vía `catservicio` (`BuscarActivoPorID`, `Categoria`); PIN; rutas |
| `internal/pos/dominio/ofertas.go` | N | `OfertaTicket`, `(v *Venta) AplicarOfertas`, `(v *Venta) AvisoCruzada` (puros) |
| `internal/pos/dominio/{ticket,ajustes}.go` | M | `ProductoTicket.Oferta`; agrupación RF-60 por misma oferta; `TieneAjuste` solo ajustes propios; Supr rechaza un ajuste de oferta |
| `internal/pos/servicio/{ofertas,ticket}.go` | M | puerto `Ofertas` (nil = sin ofertas); aplicar en escanear, pesable, por ID, sumar y Supr; aviso |
| `internal/pos/adaptadores/{ofertas,http,sqlite}/` | N/M | adaptador al servicio de ofertas; rutas de aviso; `tiene_ajuste` con `aj.oferta_id IS NULL` |
| `backend/cmd/server/main.go` | M | cableado de ofertas y `svcPOS.ConOfertas(...)` |
| `docs/decisiones/0054-ofertas-en-la-linea.md`, `CHANGELOG.md` | N/M | ADR y cambio visible |

## Diseño
- **Módulos:** `ofertas` (dueño de la entidad, piso y simulador) y `pos` (aplicación en el ticket). `pos` no importa `ofertas`: usa su puerto con un adaptador, igual que con `catalogo`. Sin sistemas externos: ni puertos de red ni adaptadores falsos. Sin outbox (nada pasa después de confirmar).
- **Datos (`0039_ofertas.sql`, solo hacia adelante, 0006 no se toca):** `oferta` con las columnas de 7.2 (incluye `publicada_en`, `imagen_path`, `origen` = `MANUAL` por defecto y `asistente_paso_id` sin REFERENCES hasta su tarea) + `created_at/updated_at/deleted_at`; CHECK por tipo: PRECIO/CANTIDAD/COMBO llevan `precio_centavos` > 0 y ningún descuento; CANTIDAD `cantidad_minima` ≥ 2; CRUZADA, exactamente uno de `descuento_centavos` > 0 o `descuento_pb` 1..9999; `vigencia_desde < vigencia_hasta`; trigger sin DELETE y FINALIZADA final. `oferta_item` PK (`oferta_id`, `producto_id`), `rol` ITEM/DISPARADOR/COMPLEMENTO, `cantidad_milesimas` > 0. `oferta_aviso` (registro de solo agregado): UNIQUE(`venta_id`, `oferta_id`), sin DELETE, solo `aceptado` 0→1. `item_venta`: índice parcial por `oferta_id` y trigger BEFORE INSERT que rechaza un `oferta_id` inexistente (hueco 14: sin reconstruir la tabla).
- **Estados:** no toca las máquinas de 7.4. `oferta.estado` (7.2): BORRADOR→ACTIVA (piso), BORRADOR|ACTIVA→FINALIZADA (sin PIN). Vigente = ACTIVA y `desde ≤ ahora ≤ hasta` con el reloj inyectado.
- **Línea de venta (hueco 2, ADR):** PRECIO = la línea lleva `oferta_id` y el precio de la oferta como precio unitario. CANTIDAD y COMBO = líneas a precio normal con `oferta_id` + un `AJUSTE` por ítem (`item_ajustado_id`, `oferta_id`, descripción «Oferta: <título>»). CRUZADA = `AJUSTE` sobre el complemento con `oferta_id` (RN-18). Por qué: no hace falta dividir un precio de combo en unidades (2x$3.501 no se divide exacto); el descuento es un número exacto (`juegos × (precio normal del conjunto − precio de la oferta)`), y un `AJUSTE` por ítem ya lo toleran el total (`bruto + ajustes`), el cobro, la facturación por pago (se factura el monto de cada pago, no las líneas), `ProrratearItemsVenta` en devoluciones y Nota de Crédito (ajuste propio de la línea) y el ticket impreso. El total del ticket es exactamente el que pagaría el cliente con la oferta, y nada en cobro ni en fiscal cambia.
- **`AplicarOfertas` (pura, idempotente):** recalcula desde cero los ajustes de oferta que corresponden y devuelve los cambios: anula (cantidad 0) los que ya no van o cambiaron de monto y agrega los nuevos (el trigger de 0006 no deja cambiar `precio_unitario`). Ofertas consideradas: vigentes ahora ∪ las ya presentes en el ticket (hueco 12: lo puesto se mantiene). Reglas:
  - **Solo si conviene (AD-1):** una oferta se aplica solo si su descuento es > 0 con el precio vigente: PRECIO solo si `precio_oferta < precio normal`; CANTIDAD/COMBO solo si `juegos × precio normal del conjunto > juegos × precio_oferta`. Si no, la línea va a precio normal sin `oferta_id` (nunca un AJUSTE positivo).
  - CANTIDAD: juegos = ⌊unidades con esa oferta / N⌋; COMBO: juegos = mín ⌊cantidad del producto / cantidad del ítem⌋. **Reparto (AD-3):** el descuento total `D` se reparte con `dinero.Prorratear` entre **todas** las líneas activas con esa oferta, por su importe (suma exacta; cada parte < importe de su línea porque `D` < bruto del grupo). Si alguna línea quedara con neto ≤ 0 contando sus ajustes propios, la operación se rechaza sin mutar («No podés … $0 o menos», igual que hoy). Un ajuste por línea (`item_ajustado_id`).
  - CRUZADA: veces = mín ⌊disparador / cantidad mínima⌋ (RN-18); cubierto = mín(complemento, veces × cantidad); descuento por juego = `descuento_centavos` o `importe del complemento × pb / 10000` truncado; cada línea del complemento recibe la diferencia de acumulados truncados (`D(k) − D(k−1)`, suma exacta, nunca a favor del descuento); tope: la línea nunca queda en $0.
  - **Sin solapes (AD-4, reemplaza hueco 3):** un producto no puede estar en dos ofertas ACTIVA con vigencias que se superponen (en cualquier rol). Alta/edición/activación que lo produzca → 409 `oferta_solapada` «<producto> ya está en la oferta "<título>" en esas fechas. Terminala o cambiá las fechas.» (sin PIN). Así el piso de RN-25 de cada oferta vale con los precios normales de los demás productos y nunca se combinan dos ofertas en un mismo ticket por debajo del piso. Ofertas solo en líneas sueltas (`unidades_por_pack` = 1). **Defensa (obs. 1 del delegado):** en `AplicarOfertas` cada línea tiene a lo sumo una oferta: gana la que ya está puesta en el ticket; una línea sin oferta toma la vigente más reciente (`vigencia_desde`, después mayor id); la cruzada no cubre líneas con `oferta_id`. Probado en `TestAplicarOfertas_UnaOfertaPorLinea`.
  - Se llama después de escanear, pesable, agregar por ID, sumar y Supr, dentro de la misma transacción. Quitar un disparador anula el ajuste (CP-59). El ajuste de oferta no se suprime a mano.
- **Devolución con oferta (AD-2):** una devolución parcial que toque una línea de una oferta con AJUSTE (CANTIDAD, COMBO, o disparador/complemento de una CRUZADA) tiene que devolver **todas** las unidades de todas las líneas de esa oferta (y de sus disparadores y complemento en la cruzada); si no → 409 `oferta_incompleta`. La devolución total no cambia. PRECIO (sin AJUSTE) se devuelve parcial como hoy: el precio unitario ya es el de la oferta. Así nunca queda un juego incompleto con el descuento cobrado (RN-18, RN-08), y no se toca el cálculo de montos de devolución ni de la NC (ADR 0044). Opción conservadora del Dueño delegado; idea de devolver parcial con recálculo → `docs/ideas.md`.
- **Oferta con ventas (AD-5):** si existe algún `item_venta.oferta_id` con esa oferta, el `PUT` solo admite cambiar `titulo` y **acortar** `vigencia_hasta` (no antes de ahora); cambiar tipo, ítems, roles, cantidades, precio, cantidad mínima, descuento o margen → 409 `oferta_con_ventas` «Esa oferta ya tuvo ventas: terminala y creá una nueva.». Así la devolución (AD-2) siempre lee la oferta tal como era al vender. En AD-3, el rechazo por neto ≤ 0 dice «Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero.»
- **RF-60:** agrupa con mismo producto, precio, pack y **misma** `oferta_id`; un ajuste de oferta no impide agrupar; uno propio del cajero sí (hueco 13: el descuento del cajero va como `AJUSTE` aparte).
- **Piso RN-25 (dominio `ofertas`, enteros):** conjunto mínimo = 1 unidad (PRECIO), N (CANTIDAD), ítems (COMBO), disparadores + complemento (CRUZADA). `C` = Σ `ImporteLinea(costo, cantidad)`; costo real si `costo_real`, si no estimado = ⌈precio × 10000 / (10000 + margen)⌉ con el margen del producto o el `margen_objetivo_pb` de su categoría (RN-17; techo = más estricto; pesables por kg, RN-06) → marca «costo estimado» (hueco 7: siempre hay estimado, la categoría lo exige). Margen requerido `R = ⌈C × pb / 10000⌉`; cumple si `P_oferta − C ≥ R` (sin división, exacto). Descuento máximo seguro = máx(0, `P_normal − C − R`) (CP-58: ese cumple, uno más no). Simulador (hueco 8): margen $ y pb sobre costo (`ProporcionPB`, truncado), y `ventas_extra_cada_100 = ⌈100 × M0 / M1⌉ − 100` (M0 sin oferta, M1 con oferta; M1 ≤ 0 → `no_alcanza`).
- **Guardar/activar (hueco 10):** en cada alta, edición y activación se evalúa el piso. Bajo el piso sin `forzar_bajo_piso` → 409; forzado → PIN del Dueño (fuera de la transacción) y `OFERTA_BAJO_PISO` en `LOG_AUDITORIA` en la misma transacción (detalle: oferta, costo, margen, margen requerido, pb, costo estimado). Solape: ver AD-4 (409, no se guarda).
- **Productos admitidos (hueco 6):** NORMAL en cualquier tipo; PESABLE solo en CRUZADA (disparador o complemento, en milésimas = gramos); genéricos (PRECIO_LIBRE) nunca. PESABLE en PRECIO queda afuera: la etiqueta de la balanza trae el importe impreso (RF-03) y la caja lo cambiaría.
- **CP-60 (hueco 9):** derivado al leer: `GET /api/ofertas/alertas` recalcula con el costo vigente las ACTIVA no vencidas; no se desactivan; sin outbox ni cambios en `catalogo`.
- **RF-84 (hueco 11):** `AvisoCruzada` devuelve como mucho un candidato (la cruzada vigente más reciente con disparadores completos y sin complemento cubierto); nada si la venta está en `EsperandoPago`. «Mostrado» y «aceptado» los informa la caja; uno por oferta y venta.
- **Frontend:** diferido (ver «Pantalla diferida»).

## Contrato de la API
Importes `*_centavos` (int64), cantidades `*_milesimas` (unidad = 1000; pesable: 1 = 1 g), porcentajes `*_pb`, fechas UTC `2006-01-02T15:04:05.000Z` (el frontend arma el fin de día en Buenos Aires). Errores `{"error":{"codigo","mensaje"}}`. **Oferta**: `{id, titulo, tipo, estado, origen, precio_centavos|null, cantidad_minima|null, descuento_centavos|null, descuento_pb|null, margen_minimo_pb, vigencia_desde, vigencia_hasta, vigente, items:[{producto_id, nombre, tipo_producto, cantidad_milesimas, rol}], evaluacion, created_at, updated_at}`. **Evaluación**: `{precio_normal_centavos, precio_oferta_centavos, descuento_centavos, costo_total_centavos, costo_estimado, margen_centavos, margen_pb|null, margen_sin_oferta_centavos, margen_requerido_centavos, cumple_piso, descuento_maximo_seguro_centavos, ventas_extra_cada_100|null, no_alcanza}`. **Cuerpo de oferta**: `{titulo, tipo, precio_centavos?, cantidad_minima?, descuento_centavos?, descuento_pb?, margen_minimo_pb? (falta = feature), vigencia_desde, vigencia_hasta, items:[{producto_id, cantidad_milesimas, rol}], estado? ("BORRADOR"|"ACTIVA", alta; por defecto ACTIVA), forzar_bajo_piso?, pin?}`.

| Ruta | Pide | Devuelve | Errores (código y mensaje) | Permiso / PIN |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/ofertas?estado=` | — | `{ofertas:[Oferta]}` | — | Dueño (vedada al Cajero) |
| `GET /api/ofertas/{id}` | — | `Oferta` | 404 `no_existe` «Esa oferta no existe.» | Dueño |
| `POST /api/ofertas` | cuerpo de oferta | 201 `{oferta}` | ver abajo | Dueño; PIN solo si fuerza |
| `PUT /api/ofertas/{id}` | cuerpo sin `estado` | 200 `{oferta}` | ídem + 409 `oferta_finalizada` «Esa oferta ya terminó: no se puede editar.» y 409 `oferta_solapada`, 409 `oferta_con_ventas` (AD-5) | Dueño; PIN si fuerza |
| `POST /api/ofertas/{id}/activar` | `{forzar_bajo_piso?, pin?}` | `{oferta}` | 409 `bajo_piso`, `pin_requerido`; 409 `transicion_invalida` «Solo se activa una oferta en borrador.» | Dueño; PIN si fuerza |
| `POST /api/ofertas/{id}/finalizar` | — | `{oferta}` | 409 `oferta_finalizada` | Dueño, sin PIN |
| `POST /api/ofertas/simular` | cuerpo de oferta (no guarda) | `{evaluacion}` | 400 de validación | Dueño |
| `GET /api/ofertas/alertas` | — | `{alertas:[{oferta_id, titulo, evaluacion}]}` | — | Dueño |
| `GET /api/caja/ofertas/aviso` | — | `{aviso:null|{oferta_id, titulo, texto, descuento_centavos, ya_mostrado, complemento:{producto_id, nombre, tipo, plu|null, cantidad_milesimas}}}` | — | Cajero y Dueño |
| `POST /api/caja/ofertas/aviso/mostrado` | `{oferta_id}` | `{aviso_id}` (idempotente) | 404 `sin_ticket` «No hay un ticket abierto.»; 409 «Ese aviso ya no corresponde.» | Cajero y Dueño |
| `POST /api/caja/ofertas/aviso/aceptado` | `{oferta_id}` | `{aviso_id}` (crea el «mostrado» si faltaba) | ídem | Cajero y Dueño |

- Validación (400 `datos_invalidos`): «Poné un título.», «Elegí un tipo de oferta válido.», «La vigencia tiene que terminar después de empezar.», «Una oferta de precio lleva un solo producto.», «Una oferta por cantidad lleva un producto y 2 o más unidades.», «Un combo lleva al menos dos productos distintos.», «Una venta cruzada lleva al menos un disparador y un complemento.», «Indicá el descuento en pesos o en porcentaje, no los dos.», «El precio de la oferta tiene que ser mayor a $0.», «El descuento no puede ser mayor que el precio del complemento.», «Los productos por peso solo van en una venta cruzada.», «Un producto de precio libre no puede ir en una oferta.», «Ese producto no existe o está dado de baja.», «El margen mínimo va de 0 a 10000.»
- 409 `oferta_solapada`: «<producto> ya está en la oferta "<título>" en esas fechas. Terminala o cambiá las fechas.» (alta, edición, activación).
- Devolución (ruta existente `POST /api/ventas/{id}/devoluciones`): 409 `oferta_incompleta` «Ese producto entró en la oferta "<título>": devolvé todo lo de esa oferta junto y volvé a cobrar lo que el cliente se queda.» (AD-2).
- 409 `bajo_piso`: «La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420.» (PRECIO/CANTIDAD/COMBO: «El precio mínimo seguro es $X.»). 409 `pin_requerido`: «Ingresá el PIN del Dueño para guardar la oferta bajo el margen mínimo.» 403 `pin_incorrecto` «PIN incorrecto.»; 400 `pin_formato`; 429 `pin_bloqueado`; 409 `falta_dueno`. Cajero en una ruta del Dueño: 403 `sin_permiso` «Esto lo puede hacer solo el Dueño.»
- Rutas del ticket existentes: misma forma. Cambia el contenido: líneas con `oferta_id`, `AJUSTE` de oferta con `oferta_id` y `item_ajustado_id`, y `tiene_ajuste` cuenta solo ajustes propios. `POST /api/caja/ticket/items/{id}/supr` sobre un ajuste de oferta → 400 «El descuento de la oferta se quita solo: sacá el producto que lo da.»
- Eventos de WebSocket: ninguno nuevo.

## Pantalla diferida
- ABM de ofertas del Dueño (lista con «vigente», «costo estimado» y «bajo el piso»; formulario por tipo con simulador en vivo vía `/simular`; forzar con PIN) y aviso de alertas de piso (CP-60).
- Caja: tarjeta de venta cruzada no bloqueante, una a la vez, sin sonido, oculta con el cobro abierto; «Agregar» (pesable → recuadro con la cantidad sugerida); no volver a mostrar en la venta una tarjeta cerrada; línea de oferta y su ajuste en el ticket. Tecla de acceso y ayuda `H` → `config-atajos`, con la pantalla.
- Probar en pantalla: «La oferta se aplica en caja», «Venta cruzada con piso de margen», «No se guarda una oferta por debajo del piso», CP-26, CP-59 y CP-61 (Playwright).

## Plan de pruebas
| Prueba | Tipo · tanda | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestMultiplicarDividirHaciaCero` | tabla · 1 | RNF-12, RN-25 | `shared/dinero/dinero_test.go` |
| `TestOferta_ValidarPorTipo` | tabla · 1 | RF-14, huecos 5 y 6 | `ofertas/dominio/oferta_test.go` |
| `TestPiso_CostoRealYEstimado` | tabla · 1 | RN-25, RN-17, RN-06 | `ofertas/dominio/piso_test.go` |
| `TestCP58_DescuentoMaximoSeguro` (y un centavo más no cumple; costo 0; sin descuento seguro) | tabla · 1 | CP-58, RN-25 | `ofertas/dominio/piso_test.go` |
| `TestSimulador_MargenYVentasExtra` | tabla · 1 | RF-85 b | `ofertas/dominio/piso_test.go` |
| `TestAplicarOfertas_PrecioCantidadCombo` (2x$3.500, 3 y 4 unidades, combo con reparto exacto) | tabla · 1 | CP-26, RN-18, RF-14 | `pos/dominio/ofertas_test.go` |
| `TestAplicarOfertas_Cruzada` (veces, proporcional truncado, varias pesadas, tope, sin acumular) | tabla · 1 | RN-18, escenario «Venta cruzada con piso de margen» | `pos/dominio/ofertas_test.go` |
| `TestCP59_QuitarDisparadorQuitaAjuste` | tabla · 1 | CP-59, RN-18 | `pos/dominio/ofertas_test.go` |
| `TestRF60_AgrupaMismaOferta` (+ existentes de `ticket_test.go` intactas) | tabla · 1 | RF-60, hueco 13 | `pos/dominio/ticket_test.go` |
| `TestAvisoCruzada_UnoSinCobroAbierto` | tabla · 1 | RF-84 | `pos/dominio/ofertas_test.go` |
| `TestMigracionOfertas` (CHECK, triggers, `oferta_id` inexistente) | integración · 2 | 7.2, hueco 14 | `migrations/ofertas_test.go` |
| `TestEscenarioOfertaSeAplicaEnCaja` (HTTP: 2 yogures → $3.500, venta confirmada con `oferta_id`) | integración · 2 | @PC-5 HU-11, CP-26 | `cmd/server/ofertas_test.go` |
| `TestEscenarioCruzadaConPiso` (aviso, mostrado, aceptado, 100 g → −$300, margen ≥ 15 %) | integración · 2 | @PC-5 HU-11, RF-84, RN-25 | `cmd/server/ofertas_test.go` |
| `TestEscenarioNoSeGuardaBajoPiso` (409 con $420; con PIN guarda y audita `OFERTA_BAJO_PISO`) | integración · 2 | @PC-5 HU-11, RN-25, RN-21 | `ofertas/servicio/ofertas_test.go` |
| `TestCP59_SuprDisparadorHTTP` (total vuelve al normal; Supr del ajuste rechazado) | integración · 2 | CP-59 | `pos/servicio/ofertas_test.go` |
| `TestCP60_CostoSubeAlertaSinDesactivar` (compra RF-65 sube el costo → alerta; sigue ACTIVA y aplicando) | integración · 2 | CP-60, RN-25 | `ofertas/servicio/alertas_test.go` |
| `TestCP61_SinRedNiIA` (flujo cruzado solo con SQLite y reloj; `ofertas` y `pos/dominio` no importan red ni IA) | integración · 2 | CP-61, S7 | `ofertas/servicio/caja_test.go` |
| `TestOfertas_VigenciaYEstados` (borrador no aplica, vencida no aplica pero lo puesto queda, finalizar) | integración · 2 | huecos 1 y 12 | `pos/servicio/ofertas_test.go` |
| `TestPermisos_RutasOfertas` (Cajero 403 en ABM, 200 en aviso) + prueba de rutas completas | integración · 2 | RN-21, T-PC4-02 | `shared/permisos`, `cmd/server` |
| `TestDevolucion_ConAjusteDeOferta` (devolver 1 de 2 yogures 2x$3.500 → 409 `oferta_incompleta`; devolver los 2 → $3.500 exactos y NC $3.500; devolver el pan de una cruzada → 409; PRECIO parcial OK; PUT de ítems/descuento de una oferta con ventas → 409 `oferta_con_ventas`, título y acortar vigencia OK) | integración · 2 | AD-2, RN-18, RN-08, ADR 0044 | `pos/servicio/ofertas_test.go` |
| `TestAplicarOfertas_UnaOfertaPorLinea` (A finalizada ya en el ticket + B activa sobre el mismo producto: gana A en sus líneas; cruzada no cubre líneas con oferta) | tabla · 1 | obs. 1, hueco 12 | `pos/dominio/ofertas_test.go` |
| `TestAplicarOfertas_NoCobraDeMas` (yogur baja a $1.700 → 2 a $3.400 sin oferta ni AJUSTE; PRECIO mayor al normal no aplica) | tabla · 1 | AD-1, RN-18 | `pos/dominio/ofertas_test.go` |
| `TestAplicarOfertas_RepartoEntreLineas` (línea A 1 u con descuento del cajero + B 3 u: reparto proporcional exacto; neto ≤ 0 → rechazo sin mutar) | tabla · 1 | AD-3, RN-08 | `pos/dominio/ofertas_test.go` |
| `TestOfertas_SinSolapes` (alta, edición y activación con producto en otra ACTIVA superpuesta → 409; vigencias contiguas sin superponer OK; BORRADOR no cuenta) | integración · 2 | AD-4, RN-25 | `ofertas/servicio/ofertas_test.go` |
| `TestEditarActivaBajoPiso` (PUT de ACTIVA que queda bajo piso → 409 sin PIN; con PIN guarda y audita) | integración · 2 | RN-25, RN-21 | `ofertas/servicio/ofertas_test.go` |

## Verificación
- `make test`, `make lint`. `make test-e2e` entera: cambia el comportamiento (no la forma) de rutas existentes del ticket (agrupación, Supr).
- Criterio para el Dueño: por API, crear «2 Yogures a $3.500», escanear dos y ver total $3.500; intentar guardar una cruzada con $500 de descuento y recibir el máximo $420.
- [Persona]: no aplica.

## Decisiones
- Parada 1 (Dueño delegado APROBADO; abogado del diablo CAMBIOS AD-1..AD-4 y, en la vuelta 2, AD-5; aplicados arriba).
- ADR 0054: representación de la oferta en la línea, `AplicarOfertas`, no acumulación, productos admitidos, costo estimado, métrica del simulador, alertas derivadas y semántica de `OFERTA_AVISO` (huecos 1–15, todos con la opción conservadora del análisis salvo 6: pesables solo en CRUZADA, y 8: ventas extra «cada 100» en lugar de ⌈M0/M1⌉−1, que redondea demasiado; y AD-1..AD-4). El ADR lista como **decisiones** (no requisitos): pesables solo en CRUZADA, sin solapes, sin acumular, solo líneas sueltas, complemento nunca en $0, devolución de la oferta completa. Ideas para el Dueño en `docs/ideas.md`: oferta por kg para pesables, devolución parcial con recálculo y varias cruzadas con el mismo disparador. AD-2 y AD-4 también en CHANGELOG, `AUTONOMO.md` y `FRONTEND-PENDIENTE.md` (la pantalla de devolución las explica).
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.
- Números a reservar: migración y ADR. Zonas calientes: ninguna (no toca `frontend/`, `config/atajos.json`, archivos de cobro ni el plan).

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas (riesgo alto), revisor-seguridad (PIN, permisos, `cmd/server`).

## Fuera de alcance
Pantallas y atajos; diseñador, texto IA y WhatsApp (T-PC5-02); carteles (T-PC5-03); rentabilidad y ranking (T-PC5-06); alerta de costo por boleta IA (T-PC5-09); combos sugeridos y resultado real de la oferta (T-PC5-12); borradores del asistente (T-PC6-09).

## Riesgos
- Tarea grande: si no entra en una sesión, partir en (a) `ofertas` + piso + simulador + ABM y (b) aplicación en caja + aviso.
- Tocar la agrupación y `TieneAjuste` puede romper pruebas de caja: se corren todas y la e2e.
- Ajustes anulados y re-agregados dejan filas en 0 (solo agregado): ya pasa con Supr; los informes ignoran cantidad 0.
- Descartado: precio unitario para todo (no divide exacto), `AJUSTE` global (ensucia el prorrateo), tabla de alertas (cambia el maestro), evento en outbox por costo (pedido mínimo).

## Plan de pantalla (modo frontend, 2026-12-17)
Estado: v1. Manda el dibujo Almacén del mismo nombre (`../pos-rediseno/almacen/project/<Nombre>.dc.html`, renders en `almacen/render/`) para los 23 artboards de `diseno.md`; las decisiones del Dueño (2026-12-15) mandan sobre el dibujo. No se toca backend ni el maestro: todo sale del «Contrato de la API» de arriba. **Sin teclas nuevas ni cambios en `H`** (decisión 1 del Dueño: sin tecla de acceso), así que no hace falta `config-atajos`. Dinero en centavos enteros: se parsea con `parsearCentavos` y se formatea solo con `formatearPantalla` (`lib/dinero`); porcentajes en pb enteros; nada de `float` para importes. Mensajes del backend tal cual (salvo `sin_conexion` → `MENSAJE_SIN_CONEXION`). Todo con mouse/táctil (ADR 0028): botones de 44 px en gestión y 56 px en la caja.

**Zonas:** `pantalla-ofertas` (tandas 1 y 2) y `caja` (tanda 3), ya tomadas. **Archivos compartidos del marco de gestión** (sin zona propia): `lib/gestion.ts`, `components/gestion/BarraGestion.svelte`, `components/gestion/MarcoGestion.svelte`, `stores/ruta.svelte.ts` y `App.svelte`, con el cambio mínimo de abajo (un ítem, un contador, una ruta). Si otra pantalla (Conciliación, Control) agrega su ítem a la vez, el conflicto es de una línea y se resuelve al integrar.

**Huecos del contrato (salida conservadora, sin tocar backend):**
- **H1.** La línea del ticket trae `oferta_id` pero no el tipo de oferta: una línea de PRECIO y la primera unidad de una de CANTIDAD (sin juego completo, también con `oferta_id` y sin AJUSTE) no se distinguen. La pantalla **no** muestra «Precio de oferta» (diferencia 3). Corrección de backend sugerida al Dueño: `oferta_tipo` en el ítem.
- **H2.** La oferta no dice si «ya tuvo ventas» (AD-5). Al abrir una ACTIVA, la ficha pide `GET /api/ofertas/{id}/resultado` (T-PC5-12, ya existe, Dueño, local) y usa `ventas_asociadas > 0`. Si falla o no alcanza, el `PUT` puede dar 409 `oferta_con_ventas`: el mensaje va tal cual y la ficha pasa al modo «con ventas».
- **H3.** El aviso de cruzada no trae el precio por kilo del complemento pesable (lo pide el recuadro). Con `plu` se pide `GET /api/caja/ticket/codigo/{plu}` (ruta de la caja que ya existe). Sin `plu` se abre la búsqueda de la caja con el nombre del complemento y el recuadro sale sin la cantidad puesta (diferencia 6).
- **H4.** No hay `PUT` con `estado`. En un borrador, «Guardar y activar» hace `PUT` y después `/activar`. Si hay que forzar, el mismo PIN viaja en los dos pedidos: quedan dos `OFERTA_BAJO_PISO` en la auditoría.
- **H5.** El contrato de ofertas no da el margen mínimo por defecto. La oferta nueva lo lee de `GET /api/configuracion` (`flags.valores.oferta_margen_minimo_pb`). Si no viene, el campo arranca vacío y no se manda (el backend usa el valor configurado).
- **H6.** Ninguna prueba Go afirma las claves de `Oferta`/`evaluacion` por HTTP. El fixture sale de los tags de `backend/internal/ofertas/adaptadores/http/salida.go` (l. 9–52) con los valores de `TestEscenarioNoSeGuardaBajoPiso` (`ofertas/servicio/ofertas_test.go` l. 251).

### Tanda 1: lista y marco (zona `pantalla-ofertas` + marco compartido)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/gestion.ts` | `PantallaGestion` suma `'ofertas'`; `NAV_GESTION` suma `{ id: 'ofertas', texto: 'Ofertas', href: '#/ofertas', contador: 'ofertas' }` después de Productos; `ContadorNav` suma `'ofertas'`; `navGestionPara('CAJERO')` saca también `ofertas`, y `pantallaPermitida('ofertas', 'CAJERO')` da `false` (la ruta es vedada: 403). |
| `src/stores/ruta.svelte.ts`, `src/App.svelte` | Ruta `ofertas` → `<Ofertas />` dentro de `MarcoGestion`. |
| `src/components/gestion/BarraGestion.svelte` | Clase del contador `ofertas` = la ámbar (`bg-aviso-fondo text-aviso-texto`), como Facturación pendiente. |
| `src/components/gestion/MarcoGestion.svelte` | `contadores.ofertas` = `ofertasAlertas.cantidad`. `onMount` llama a `ofertasAlertas.cargar()` solo con rol `DUENO`; si falla, queda en 0 sin aviso. |
| `src/stores/ofertasAlertas.svelte.ts` (N) | `{ cantidad, ids, cargar() }` desde `GET /api/ofertas/alertas`; descarta respuestas viejas. Lo refrescan la lista y la ficha después de guardar o terminar. |
| `src/lib/ofertasApi.ts` (N) | Cliente y mapeo a camelCase: `listar()`, `obtener(id)`, `crear(cuerpo)`, `modificar(id, cuerpo)`, `activar(id, forzar?)`, `finalizar(id)`, `simular(cuerpo)`, `alertas()` y `ventasAsociadas(id)` (H2). Valida enteros seguros (`Number.isSafeInteger`) en importes, pb y milésimas. Cada error es `ErrorApi` con el mensaje del backend. |
| `src/lib/ofertasVista.ts` (N) | Funciones puras: `estadoVisible(o, ahora)` → «✓ Vigente» / «Empieza el 19/12» / «Vencida» / «Borrador» / «Terminada»; `subtitulo(o)` («Por cantidad · 11/12 al 20/12», en Buenos Aires); `textoMargenPb(pb)` («20,6 %», «10 %», «—» con null; trunca a un decimal con enteros); `marca(o, idsAlerta)` (`bajo-piso` si está en alertas, si no `costo-estimado` si `evaluacion.costo_estimado`, si no null); `filtrar(ofertas, chip, idsAlerta, ahora)` (Activas = ACTIVA no vencida; Terminadas = FINALIZADA + vencidas); `textoAvisoPiso(n)` («1 oferta quedó bajo el margen mínimo.», «N ofertas quedaron…»). |
| `src/views/Ofertas.svelte` (N) | Subrutas: `#/ofertas` (lista), `#/ofertas/nueva` y `#/ofertas/<id>` (ficha, tanda 2). Esc vuelve con `hashAlVolver`. |
| `src/components/ofertas/ListaOfertas.svelte` (N) | Lienzos `Ofertas`, `OfertasBajoPiso`, `OfertasVacia` y `OfertasError`. Lleva `CabeceraGestion` «Ofertas» con «+ Nueva oferta». Con alertas > 0 va el aviso ámbar fijo (`AvisoGestion` tono `aviso`, sin ✕) con «Ver», que elige el chip «Bajo el piso». Chips «Todas · Activas · Borradores · Terminadas» y «Bajo el piso · N» (solo con N > 0). La tabla es Oferta (título + subtítulo) · Margen · marca (`Insignia` ámbar «! Bajo el piso» o neutra «Costo estimado») · Estado · botón «Editar» (o «Ver» si es Terminada), en el orden del backend. Sin buscador ni tarjetas de resumen. Error: `AvisoGestion` rojo «No se pudieron cargar las ofertas.» con «Reintentar», sin tabla. Vacía: «Todavía no hay ofertas.». |

Se reutilizan `CabeceraGestion`, `AvisoGestion`, `Chips`, `TablaGestion`, `FilaGestion`, `Insignia` y `EstadoVacio`. Solo tokens.

**Lector (RN-15):** en la lista no se hace nada con el lector (no hay campo de código), igual que en Clientes.

`data-testid` nuevos: `nav-gestion-ofertas` y `contador-nav-ofertas` (salen del patrón), `nueva-oferta`, `ofertas-aviso-piso`, `ofertas-aviso-ver`, `filtro-ofertas` (los chips dan `filtro-ofertas-todas|activas|borradores|terminadas|bajo-piso`), `tabla-ofertas`, `oferta-fila` (con `data-id` y `data-estado`), `oferta-margen`, `oferta-marca` (con `data-marca`), `oferta-estado`, `oferta-abrir`, `ofertas-vacia` y `ofertas-error`.

**Pruebas que fallan primero (tanda 1):**
- `src/lib/ofertasApi.test.ts`: el fixture `src/lib/fixtures/oferta.json` (H6, cita `salida.go` y `TestEscenarioNoSeGuardaBajoPiso`: cruzada con `descuento_centavos` 42000, `cumple_piso` true y `descuento_maximo_seguro_centavos` 42000) se mapea completo, con `margen_pb` null → null. `alertas()` mapea `{alertas:[{oferta_id, titulo, evaluacion}]}`. Un 409 `bajo_piso` llega como `ErrorApi` con el mensaje exacto «La oferta queda por debajo del margen mínimo (15 %). El descuento máximo seguro es $420.». `listar()` pide `GET /api/ofertas` sin filtro.
- `src/lib/ofertasVista.test.ts`: los 7 estados y subtítulos del dibujo `Ofertas` con un `ahora` fijo (17/12/2026, Buenos Aires); `textoMargenPb` da 2060 → «20,6 %», 1734 → «17,3 %», 1000 → «10 %» y null → «—»; con el bajo piso, la marca gana sobre el costo estimado; filtros: «Terminadas» incluye la vencida, «Activas» incluye «Empieza el…»; `textoAvisoPiso(1)` exacto.
- `src/lib/gestion.test.ts` y `gestion.cajero.test.ts` (se ajustan): el orden y los textos de `NAV_GESTION` con «Ofertas» después de «Productos»; tres contadores; el Cajero sin `compras` ni `ofertas`; `pantallaPermitida('ofertas', 'CAJERO')` da false.
- `e2e/ayudas.ts`: `PantallaGestionE2E` y `PANTALLAS_GESTION` suman `ofertas`. Se revisa `gestion-marco.spec.ts`, por si cuenta ítems o posiciones.
- `e2e/ofertas.spec.ts` (N), parte de lista:
  1. **`Ofertas` y `OfertasBajoPiso`** (con `page.route` sobre `GET /api/ofertas` y `/alertas`, con las 7 filas del dibujo). Se ven el aviso, el contador «1» en la barra, las marcas y los estados. «Ver» deja solo la fila de los fideos. Capturas para el comparador.
  2. **`OfertasVacia` y `OfertasError`**. Con `[]` se ve «Todavía no hay ofertas.». Con un 500 se ve el error, y «Reintentar» muestra las filas.
  3. **Cajero** (RN-21): no ve «Ofertas» en la barra y `#/ofertas` vuelve a la caja.

### Tanda 2: ficha y simulador (zona `pantalla-ofertas`)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/ofertasVista.ts` | Funciones puras del formulario: `formDesdeOferta(o)` y `formNuevo(margenPb\|null, hoy)`; `cuerpoOferta(form)` arma el JSON del contrato según el tipo (PRECIO/CANTIDAD: un ítem `ITEM` de 1000; COMBO: `ITEM` con su cantidad; CRUZADA: `DISPARADOR` + `COMPLEMENTO`; unidades × 1000, pesable en gramos = milésimas) y **conserva las fechas originales si no se tocaron**; `inicioDiaBA('2026-12-12')` → `2026-12-12T03:00:00.000Z` y `finDiaBA('2026-12-31')` → `2027-01-01T02:59:59.999Z` (Argentina, UTC−3 fijo); `listoParaSimular(form)`; `filasSimulador(ev, tipo)`: «Costo real» o «Costo estimado» según `costo_estimado`; «Descuento máximo seguro» en CRUZADA y «Precio mínimo seguro» = `precio_normal − descuento_maximo_seguro` (resta entera) en los demás; el pie dice «Para ganar lo mismo: N ventas más cada 100» y es null si `ventas_extra_cada_100` es null. `modoFicha(o, conVentas)` → `nueva \| borrador \| activa \| con-ventas \| terminada`. |
| `src/components/ofertas/FichaOferta.svelte` (N) | Lienzos `OfertaCantidad`, `OfertaCruzada`, `OfertaPrecioAlerta`, `OfertaConVentas`, `OfertaTerminada` y `OfertaSolapada`. Es una página: el formulario va a la izquierda y el `Simulador` a la derecha. Lleva título y miga («Nueva oferta / Ofertas › Nueva», «Editar oferta» con la insignia de estado, «Oferta» + «Terminada» / «Ofertas › Ver») y `Segmentado` de 4 («Precio · Por cantidad · Combo · Venta cruzada»). Los campos van por tipo, como el dibujo. Descuento «en $» y «en %» (si se llenan los dos se mandan los dos y el 400 del backend lo dice); Margen mínimo; Desde y Hasta (`type=date`). **Botones** (decisión 4): nueva o borrador = «Volver a la lista» · «Guardar borrador» · «Guardar y activar»; activa = «Volver a la lista» · «Terminar oferta» (contorno rojo) · «Guardar» (sin «Publicar»: diferencia 1); terminada = solo «Volver a la lista». **Con ventas** (H2): nota fija «Ya tuvo ventas: solo cambian el título y el fin.» y todo deshabilitado salvo Título y Hasta. **Terminada**: todo deshabilitado y la nota «Esa oferta ya terminó: no se puede editar.». **Errores al guardar:** 400, `oferta_solapada`, `oferta_con_ventas`, `oferta_finalizada` y `transicion_invalida` van en un `AvisoGestion` rojo arriba, tal cual. `bajo_piso` va dentro del simulador. `pin_requerido` abre el PIN directo (decisión 3 del Dueño). Al guardar bien, la ficha se queda y muestra `AvisoGestion` éxito «✓ Oferta guardada.» (como `OfertaGuardada`, sin «Imprimir cartel»: eso es de T-PC5-03). Una oferta nueva pasa a `#/ofertas/<id>` sin rearmar la ficha. Se refresca `ofertasAlertas`. |
| `src/components/ofertas/ProductosOferta.svelte` (N) | Filas de producto (lienzo: nombre y «$850 c/u» o «$13.000/kg», con la cantidad en un campo y ✕ de 44 px; el complemento y PRECIO/CANTIDAD van con «Cambiar»), «+ Agregar producto» punteado y las secciones «Si lleva» y «Se le ofrece» (decisión 3). El precio sale del `Producto` elegido. Al abrir una oferta guardada, cada ítem pide `GET /api/productos/{id}`; si falla, la fila va sin precio. Cantidad: entero ≥ 1 para unidades y gramos enteros para pesables (`parsearGramosEnteros`). |
| `src/components/ofertas/BuscarProductoOferta.svelte` (N) | El buscador de productos que ya existe (decisión 6 del Dueño), con el mismo marcado que `FormCompra`: `Buscador` «Código o nombre» + la lista de resultados (`productosApi.listar({texto})`). Con un solo resultado lo elige directo. Se abre en línea bajo la sección que lo pidió y Esc lo cierra. No filtra tipos: un pesable fuera de cruzada o un precio libre los rechaza el backend con su mensaje. |
| `src/components/ofertas/Simulador.svelte` (N) | Lienzo: tarjeta «Margen con la oferta» ($ y %), 6 filas y el pie. Con `cumple_piso` false, la tarjeta pasa a ámbar con «! Bajo el piso» (`OfertaPrecioAlerta`). Con el 409 `bajo_piso`, arriba va la caja roja con el mensaje tal cual y «Guardar igual · PIN» (`OfertaBajoPiso`). Simula con `POST /api/ofertas/simular` 300 ms después del último cambio, solo si `listoParaSimular`, y descarta respuestas viejas. Sin datos, o con 400, las filas muestran «—», sin mensaje (el mensaje sale al guardar). |
| `src/components/ofertas/ConfirmarTerminar.svelte` (N) | Lienzo `OfertaTerminar`: `MarcoModal` 640×460 con «¿Terminar la oferta?», «No se puede deshacer.» y «Terminar oferta» (rojo), más ✕. Llama a `/finalizar`, sin PIN, y la ficha pasa a terminada. |
| `src/views/Ofertas.svelte` | PIN: `configuracion/ModalPIN.svelte` con `motivo={{ para: '', que: 'Oferta bajo el margen mínimo' }}` (`OfertaPin`, §3.7). `accion(pin)` repite el mismo pedido con `forzar_bajo_piso: true` y `pin` (H4: en un borrador activado, son dos pedidos). El PIN nunca se guarda. **Lector:** `instalarLector` como en `Compras.svelte`. Con el buscador abierto, la lectura llena su campo y busca (RN-15: «modal con campo de código… compras»). Si no, se ignora con sonido de error. En el PIN la deshace la guarda de ráfaga de `VentanaPin`. |

Se reutilizan `CabeceraGestion`, `AvisoGestion`, `Buscador`, `Segmentado`, `MarcoModal`, `ModalPIN`, `Insignia`, `.campo-gestion`, `.etiqueta-campo` y `.boton-fila`, más `CampoConUnidad` de `components/productos` (solo se importa, no se toca).

`data-testid` nuevos:
- campos: `oferta-titulo`, `oferta-tipo` (da `oferta-tipo-PRECIO|CANTIDAD|COMBO|CRUZADA`), `oferta-cantidad-minima`, `oferta-precio`, `oferta-descuento-pesos`, `oferta-descuento-pct`, `oferta-margen-minimo`, `oferta-desde` y `oferta-hasta`;
- productos: `oferta-producto` (con `data-rol` y `data-producto-id`), `oferta-producto-cantidad`, `oferta-producto-quitar`, `oferta-agregar-producto` (con `data-rol`), `oferta-cambiar-producto`, `buscar-producto-oferta` y `oferta-resultado-busqueda`;
- notas y botones: `oferta-nota`, `oferta-error`, `oferta-ok`, `oferta-volver`, `oferta-guardar-borrador`, `oferta-guardar-activar`, `oferta-guardar`, `oferta-terminar` y `oferta-terminar-confirmar`;
- simulador: `simulador`, `sim-margen` (con `data-bajo-piso`), `sim-margen-pct`, `sim-precio-normal`, `sim-con-oferta`, `sim-costo` (con `data-estimado`), `sim-margen-sin-oferta`, `sim-margen-minimo`, `sim-seguro`, `sim-ventas-extra`, `sim-bajo-piso` y `sim-guardar-igual`.

**Pruebas que fallan primero (tanda 2):**
- `src/lib/ofertasVista.test.ts` (más casos):
  - `cuerpoOferta` de los 4 tipos con las cantidades del dibujo (4 hamburguesas → 4000; 100 g → 100; `cantidad_minima` 2 con el ítem en 1000);
  - el descuento «$300» da `descuento_centavos` 30000, y «15» da 1500 pb;
  - con «en $» y «en %» llenos van las dos claves;
  - margen vacío → no se manda la clave;
  - fechas sin tocar → los instantes originales; `inicioDiaBA` y `finDiaBA` exactos;
  - `filasSimulador` con el fixture: CRUZADA da «Descuento máximo seguro $420»; COMBO del dibujo `OfertaTerminada` da «Precio mínimo seguro $2.300» y «Costo estimado $2.000»; `ventas_extra_cada_100` null da el pie null;
  - `modoFicha` en sus 5 casos.
- `e2e/ofertas.spec.ts`, parte de ficha (backend real; productos y costos creados por API con `asegurarProducto` y `PUT` de costo):
  4. **`OfertaCantidad`** (HU-11): crear «2 Yogures Tregar 900ml a $3.500» con el buscador, ver el simulador ($600, 20,6 %, precio mínimo seguro $3.335 con costo $1.450 c/u) y «Guardar y activar». En la lista sale «✓ Vigente».
  5. **«No se guarda una oferta por debajo del piso»** (HU-11 @PC-5, CP-58, `OfertaCruzada`, `OfertaBajoPiso` y `OfertaPin`): una cruzada con $500 da la tarjeta ámbar y, al guardar, la caja roja con el mensaje tal cual. `GET /api/ofertas` no la tiene. «Guardar igual · PIN» abre la ventanita «Oferta bajo el margen mínimo»: con un PIN malo queda abierta con «PIN incorrecto.»; con `ingresarPin` se guarda. Otra con $420 se guarda sin PIN.
  6. **`OfertaSolapada`**: otra oferta con el mismo producto y fechas que se superponen muestra el mensaje tal cual arriba y no se guarda.
  7. **`OfertaTerminar` y `OfertaTerminada`**: confirmar → «Terminada», la nota y todo apagado. Solo queda «Volver a la lista».
  8. **`OfertaConVentas`**: después de una venta con la oferta (tanda 3) o con `page.route` sobre `/resultado` (`ventas_asociadas: 1`), se ven la nota y Título y Hasta habilitados. Cambiar el título guarda. Con `/resultado` en 0 y el `PUT` en 409 `oferta_con_ventas` (route), sale el mensaje y la ficha cambia de modo.
  9. **CP-60 (`OfertaPrecioAlerta`)**: una oferta de precio activa, y después sube el costo por `POST /api/compras` (RF-65). Al volver a la lista se ven el aviso, el contador, el filtro y la tarjeta ámbar del simulador, y la oferta sigue «✓ Vigente».
  10. **Lector**: con el buscador abierto, `escanearConLector` lo llena y elige el producto; cerrado, `tonosError` sube 1 y no cambia nada.

### Tanda 3: caja (zona `caja`)
| Archivo | Cambio |
| :--- | :--- |
| `src/lib/ticket.ts` | `ItemVentaJSON` e `ItemTicket` suman `oferta_id` / `ofertaId?: number \| null` (`mapearItem`). |
| `src/lib/lineaTicket.ts` | Suma `esAjusteOferta(it)` (`tipo === 'AJUSTE' && ofertaId != null`) y `ordenarTicket(items)`, que pone cada ajuste de oferta pegado debajo de su `itemAjustadoId` (el resto conserva su orden). `controlesLinea` da `'ninguno'` para un ajuste de oferta. |
| `src/components/caja/CajaTicket.svelte` | Itera `ordenarTicket(items)`. El ajuste de oferta es una fila propia más baja, sin cantidad, sin insignia «AJUSTE» y sin ✕ ni «Quitar» (`CajaOferta`, `CajaCruzadaAplicada`, decisión 9). La descripción viene del backend («Oferta: …», truncada) y el importe va con `formatearPantalla` («− $700»). Se puede elegir con flechas o con un clic: Supr da el 400 tal cual en la banda de error (`CajaOfertaSupr`). |
| `src/lib/cruzadaCaja.ts` (N) | Cliente (`aviso()`, `mostrado(ofertaId)`, `aceptado(ofertaId)`) y lógica pura: `tarjetaVisible(aviso, ventaId, mostradas, cerradas, cobroAbierto)`. Se ve si hay aviso, la venta está `EnCurso` sin cobro abierto, no fue cerrada y (`!ya_mostrado` o la mostró esta pantalla). Así una tarjeta cerrada nunca vuelve, ni después de recargar. `debeMarcarMostrado` (una vez por venta y oferta) y `multiplicadorComplemento(milesimas)` (entero ≥ 1 o error). Lleva memoria por `ventaId`, para que sobreviva a F3/Q. |
| `src/components/caja/TarjetaCruzada.svelte` (N) | Lienzo `CajaCruzada`: azul (familia info), `aviso.texto` tal cual, «Agregar» de 56 px y ✕. No suena. Ningún control toma el foco (`tabindex=-1` y `mousedown` con `preventDefault`), así el lector sigue yendo al ticket. |
| `src/components/caja/CajaColumnaProductos.svelte` | Prop `cruzada?: Snippet`, fija arriba de «Pagos que no pasaron por la caja» (decisión 8). Con una categoría llena, la grilla se desplaza. |
| `src/views/CajaPC.svelte` | `$effect` sobre `venta.id`, la firma de ítems (`id:cantidad`) y `venta.estado`: con `EnCurso`, ítems y el cobro cerrado, pide el aviso (descarta los viejos; si falla, no hay tarjeta y no suena). Al verse por primera vez: `mostrado`. ✕ la cierra. «Agregar»: primero `aceptado`; el 404 `sin_ticket` o el 409 `aviso_no_corresponde` van tal cual a la banda de error y ocultan la tarjeta. NORMAL → `ticket.agregarProductoPanel(id, multiplicador)`. PESABLE → recuadro con los gramos puestos (H3). |
| `src/stores/ticket.svelte.ts` | `agregarProductoPanel(productoId, multiplicador?)`: sin el segundo argumento usa el de hoy. |
| `src/stores/entradaCaja.svelte.ts`, `src/components/ModalPesable.svelte` | `abrirPesable` y `PesablePendiente` suman `gramosIniciales?`; el recuadro arranca «Por peso» con esa cantidad e importe (`CajaCruzadaPesable`, sin textos nuevos). |
| `src/components/ModalDevolucion.svelte` | Sin cambios: el 409 `oferta_incompleta` ya se ve tal cual en su aviso rojo (`DevolucionOferta`). Solo se prueba. |

`data-testid` nuevos: `tarjeta-cruzada`, `cruzada-texto`, `cruzada-agregar` y `cruzada-cerrar`. `ticket-item` suma `data-oferta="true"` en el ajuste de oferta. Se conservan `ticket-item`, `item-nombre`, `quitar-item` y `devolucion-item`.

**Pruebas que fallan primero (tanda 3):**
- `src/lib/ticket.test.ts`: el fixture `src/lib/fixtures/ticketOferta.json` cita `TestEscenarioOfertaSeAplicaEnCaja` (`cmd/server/ofertas_test.go` l. 180–215, `ventaHTTP` l. 145–156): una línea de 2 yogures con `oferta_id` y un AJUSTE −30000 con `item_ajustado_id` y el mismo `oferta_id`, total 350000. Se mapea `ofertaId` en los dos.
- `src/lib/lineaTicket.test.ts`: `ordenarTicket` sube el ajuste debajo de su línea aunque haya filas en el medio y no mueve los ajustes del cajero; `controlesLinea` da `'ninguno'` para el ajuste de oferta.
- `src/lib/cruzadaCaja.test.ts`: el fixture `src/lib/fixtures/avisoCruzada.json` cita `TestEscenarioCruzadaConPiso` (l. 263–300: `oferta_id`, `descuento_centavos` 30000, `ya_mostrado` false, complemento PESABLE de 100 milésimas con `plu` 101) y `avisoSalida` (`pos/adaptadores/http/ofertas.go` l. 10–25: `titulo`, `texto`, `nombre`). Se prueban la visibilidad en sus 6 casos (cerrada no vuelve; `ya_mostrado` de otra sesión no se ve; con el cobro abierto no se ve), `mostrado` una sola vez, una respuesta vieja descartada y `multiplicadorComplemento(1000)` = 1 (y 1500 da error).
- `e2e/caja-ofertas.spec.ts` (N). Las ofertas se crean por API con el Dueño:
  1. **HU-11 «La oferta se aplica en caja», CP-26** (`CajaOferta`, `CajaOferta1920`): 2 yogures → «$2.100 c/u $4.200», debajo «Oferta: 2 Yogures…» «− $700» y total $3.500. Se cobra en efectivo y `GET` de la venta da las dos filas con `oferta_id`. Capturas en 1366 y 1920.
  2. **HU-11 «Venta cruzada con piso de margen»** (`CajaCruzada`, `CajaCruzada1920`, `CajaCruzadaPesable`, `CajaCruzadaAplicada`): con 4 hamburguesas y el pan se ve la tarjeta con el texto del backend; `tonosError` y `tonosOk` no cambian; sale un solo `POST …/mostrado` (`waitForRequest` y conteo). «Agregar» manda `…/aceptado`, y el recuadro abre con 100 g y $1.300. «Agregar» pone el ajuste «− $300» bajo el cheddar, total $7.600, y la tarjeta se va.
  3. **Cerrar y cobro abierto**: ✕ la cierra, y otro escaneo y una recarga no la traen de vuelta. En otra venta, al abrir Cobrar la tarjeta no está. Con un cliente asignado (`CajaCruzadaConCliente`), la tarjeta sigue en el panel.
  4. **CP-59** (`CajaOfertaSupr`): con el ajuste elegido no hay «Quitar»; Supr muestra «El descuento de la oferta se quita solo: sacá el producto que lo da.». Elegir el pan y Supr hace que el ajuste desaparezca y el total vuelva al normal.
  5. **Neto ≤ 0** (`CajaOfertaNetoCero`): yogur con un descuento del cajero de $2.000 + otro yogur → el mensaje tal cual y el ticket sin cambios.
  6. **CP-61**: todo pedido fuera de `ORIGEN` se aborta y se cuenta (como `offline.spec.ts`). El flujo 2 completo anda y el conteo da 0.
  7. **`DevolucionOferta`**: se vende 2x$3.500, se devuelve 1 desde Consultar ventas y sale el mensaje tal cual; con 2 sí devuelve.
- **Specs existentes**: se corren `caja-ticket`, `caja-pesables`, `caja-diseno-ticket-almacen` y `ajustes-devoluciones` (orden de filas y `controlesLinea`).

### Diferencias deliberadas contra el dibujo
1. **Sin «Publicar»** en las filas vigentes ni en la ficha activa (decisión 5): abre el modal de T-PC5-02, que todavía no tiene pantalla; lo suma esa tarea. Tampoco va «Cartel» (T-PC5-03).
2. La barra lateral no tiene «Conciliación» ni «Control» (otras tareas). Los contadores y la sesión dependen de la base y solo se fuerzan con `page.route` en las capturas.
3. La línea de una oferta de precio no dice «Precio de oferta» (H1).
4. En la lista, el plural del aviso («N ofertas quedaron…») y el vacío de un filtro sin filas («Ninguna oferta en este filtro.») no están dibujados. Los aprueba el Dueño delegado.
5. Con `no_alcanza` el simulador no muestra el pie (no hay texto dibujado).
6. Un complemento pesable sin PLU abre la búsqueda de la caja en vez del recuadro con la cantidad (H3).
7. El buscador de productos de la ficha no tiene dibujo propio: es el de Compras (decisión 6 del Dueño). Lo mismo «✓ Oferta guardada.», tomado de `OfertaGuardada` sin «Imprimir cartel».
8. Lo que encuentre el comparador (`disenador`, trabajo C) se corrige o se lista en `ESTADO.md` → «Diferencias con el lienzo».

### Verificación por tanda y revisores
- En cada tanda: `make test-frontend` y `make test-e2e SPEC="e2e/<specs tocadas>.spec.ts"` (1: `ofertas`, `gestion-marco`; 2: `ofertas`; 3: `caja-ofertas`, `caja-ticket`, `caja-pesables`, `caja-diseno-ticket-almacen`, `ajustes-devoluciones`). Al cierre: `make test`, `make lint` y `make test-e2e` completo (toca la caja).
- Comparación lado a lado de los 23 artboards contra las capturas; los pares quedan en `../pos-rediseno/T-PC5-01/`.
- Revisores: revisor-alcance, revisor-caja (sección 1 de `diseno-mostrador` en todo el diff visible), revisor-dinero (parseo y formato de importes y pb, `cuerpoOferta`), revisor-pruebas, disenador (trabajo C) y verificador.
- Riesgos: `CajaPC.svelte` y el orden de filas del ticket (selección con flechas, RF-68 «último agregado») pueden romper specs de la caja, por eso se corren las cinco de arriba. Las e2e de CP-60 y de «con ventas» necesitan costos y compras por API: si el armado no entra, van con `page.route` y lo backend queda en `TestCP60_CostoSubeAlertaSinDesactivar`. Si la tarea no entra en una sesión, se parte por tandas (1+2 pantalla, 3 caja).

### Cambios de la Parada 1 (v2, 2026-12-17)
Dueño delegado: **APROBADO** con observaciones; abogado del diablo: **CAMBIOS** AD-1…AD-12. Todo lo que sigue es obligatorio y manda sobre lo anterior si choca.

**Observaciones del Dueño delegado**
- O1. H1 («Precio de oferta» sin `oferta_tipo` en el ítem): no se muestra rótulo inventado. Va a ESTADO.md → «Diferencias con el lienzo», a «Para el Dueño» (corrección sugerida: `oferta_tipo` en el ítem del ticket) y queda pendiente en FRONTEND-PENDIENTE.md (decisión 9 no cumplida del todo).
- O2. FRONTEND-PENDIENTE.md: T-PC5-02 suma «agrega el botón "Publicar" en las filas vigentes y en la ficha activa (decisión 5 de T-PC5-01)»; T-PC5-03, lo mismo con «Cartel».
- O3. CP-60 y «con ventas» contra backend real; si se cae a `page.route`, se anota en 05-verificacion.md citando `TestCP60_CostoSubeAlertaSinDesactivar`.
- O4. H4 (doble `OFERTA_BAJO_PISO` al activar un borrador forzado) va a «Para el Dueño».
- O5. `caja-ofertas` 1 afirma que la línea de precio de oferta no muestra rótulo inventado; cada prueba cita su ID (`// CP-26`, `// RF-84`, `// RN-25`).
- Textos sin dibujo aprobados por el delegado: «N ofertas quedaron bajo el margen mínimo.» y «Ninguna oferta en este filtro.»; igual se listan en «Para el Dueño» (AD-11: ofertas las aprueba el Dueño; puede reabrirlos).

**Abogado del diablo**
- AD-1. Candado «en vuelo» en la ficha: Guardar borrador, Guardar y activar, Guardar, Terminar y el PIN quedan deshabilitados hasta la respuesta. Tras `sin_conexion` en un alta (POST), se vuelve a listar/buscar antes de permitir reintentar (si el borrador quedó creado, se abre ese). Vitest/e2e: doble clic en guardar → un solo POST.
- AD-2. «Agregar» de la tarjeta de venta cruzada: al primer toque la tarjeta se oculta y queda bloqueada (un solo `aceptado` y un solo agregado). e2e: doble clic → una sola línea del complemento.
- AD-3. H3: tras `GET /api/caja/ticket/codigo/{plu}`, exigir `producto_id` igual a `aviso.complemento.producto_id`; si no coincide (o falla), abrir la búsqueda de la caja. Verificar en el backend que esa ruta solo consulta y no agrega al ticket (si agrega, no se usa: va directo a la búsqueda).
- AD-4. Cualquier edición del formulario borra la caja roja de `bajo_piso` y el forzado pendiente; el pedido con PIN se arma siempre del formulario vigente. Prueba Vitest del estado.
- AD-5. «Guardar y activar» de un borrador con forzado: si el `PUT` pasa y `/activar` falla, la ficha muestra «Se guardó como borrador; no se activó.» más el error, y el reintento hace solo `/activar` (no repite el PUT). e2e con `page.route` sobre `/activar`.
- AD-6. RN-15 en la ficha: una ráfaga del lector en cualquier campo que no sea el buscador de productos se deshace (como `VentanaPin`) con sonido de error; el Enter de una ráfaga nunca envía ni confirma. En «¿Terminar la oferta?» el foco inicial va a «Cancelar», no al botón rojo. e2e: foco en precio y con el modal de terminar abierto → valor intacto y cero pedidos.
- AD-7. La selección del ticket (flechas, Supr, último agregado) va por `id` de ítem, no por índice, con el orden de `ordenarTicket`. El «último agregado» nunca es la fila AJUSTE. Prueba: ajuste reubicado con filas en el medio → Supr actúa sobre la fila resaltada (CP-59).
- AD-8. Ajustes en cantidad 0 que mande la API no se dibujan (verificar qué manda el ticket). Fixture con un ajuste anulado en Vitest.
- AD-9. Porcentajes por texto, sin float: `parsearPb` (coma o punto, hasta 2 decimales; «8,2» → 820, «8,25» → 825, «8,255» y «abc» → error) para «en %» y «Margen mínimo». `textoMargenPb` con negativos (−50 → «−0,5 %»).
- AD-10. e2e: el «precio mínimo seguro / descuento máximo» que muestra el simulador es igual al importe del mensaje del 409 `bajo_piso`. Si el simulador no lo trae calculado por el backend, se muestra solo lo que manda `/simular` (sin restar en el frontend); con descuento máximo 0 se muestra «—».
- AD-12. Cajero: `#/ofertas`, `#/ofertas/nueva` y `#/ofertas/<id>` vuelven a la caja sin pedir `/api/ofertas`, `/simular` ni `/resultado`; si la sesión pasa a Cajero con la ficha abierta, se desmonta.
