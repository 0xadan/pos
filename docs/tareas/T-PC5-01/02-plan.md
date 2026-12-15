# Plan — T-PC5-01 Ofertas en caja

Estado: **borrador** · Modo backend (§12.2) · Riesgo: **alto** (dinero en la línea de venta + migración)

## Resumen (lo que ve el Dueño)
Por API: crear, editar, activar y finalizar ofertas (precio, cantidad, combo y venta cruzada) con vigencia y margen mínimo; el simulador y el piso de RN-25 (bajo piso solo con PIN, auditado); la caja aplica la oferta al escanear sin red ni IA, propone la venta cruzada (aviso registrado) y quita el descuento si se quita un disparador; una lista avisa qué ofertas activas quedaron bajo el piso porque subió un costo. Se prueba con `make test` (dominio + integración HTTP/SQLite). Pantallas: diferidas.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/NNNN_ofertas.sql` (+ `ofertas_test.go`) | N | `oferta`, `oferta_item`, `oferta_aviso` (7.2), índice y trigger de `item_venta.oferta_id` |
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
| `docs/decisiones/NNNN-ofertas-en-la-linea.md`, `CHANGELOG.md` | N/M | ADR y cambio visible |

## Diseño
- **Módulos:** `ofertas` (dueño de la entidad, piso y simulador) y `pos` (aplicación en el ticket). `pos` no importa `ofertas`: usa su puerto con un adaptador, igual que con `catalogo`. Sin sistemas externos: ni puertos de red ni adaptadores falsos. Sin outbox (nada pasa después de confirmar).
- **Datos (`NNNN_ofertas.sql`, solo hacia adelante, 0006 no se toca):** `oferta` con las columnas de 7.2 (incluye `publicada_en`, `imagen_path`, `origen` = `MANUAL` por defecto y `asistente_paso_id` sin REFERENCES hasta su tarea) + `created_at/updated_at/deleted_at`; CHECK por tipo: PRECIO/CANTIDAD/COMBO llevan `precio_centavos` > 0 y ningún descuento; CANTIDAD `cantidad_minima` ≥ 2; CRUZADA, exactamente uno de `descuento_centavos` > 0 o `descuento_pb` 1..9999; `vigencia_desde < vigencia_hasta`; trigger sin DELETE y FINALIZADA final. `oferta_item` PK (`oferta_id`, `producto_id`), `rol` ITEM/DISPARADOR/COMPLEMENTO, `cantidad_milesimas` > 0. `oferta_aviso` (registro de solo agregado): UNIQUE(`venta_id`, `oferta_id`), sin DELETE, solo `aceptado` 0→1. `item_venta`: índice parcial por `oferta_id` y trigger BEFORE INSERT que rechaza un `oferta_id` inexistente (hueco 14: sin reconstruir la tabla).
- **Estados:** no toca las máquinas de 7.4. `oferta.estado` (7.2): BORRADOR→ACTIVA (piso), BORRADOR|ACTIVA→FINALIZADA (sin PIN). Vigente = ACTIVA y `desde ≤ ahora ≤ hasta` con el reloj inyectado.
- **Línea de venta (hueco 2, ADR):** PRECIO = la línea lleva `oferta_id` y el precio de la oferta como precio unitario. CANTIDAD y COMBO = líneas a precio normal con `oferta_id` + un `AJUSTE` por ítem (`item_ajustado_id`, `oferta_id`, descripción «Oferta: <título>»). CRUZADA = `AJUSTE` sobre el complemento con `oferta_id` (RN-18). Por qué: no hace falta dividir un precio de combo en unidades (2x$3.501 no se divide exacto); el descuento es un número exacto (`juegos × (precio normal del conjunto − precio de la oferta)`), y un `AJUSTE` por ítem ya lo toleran el total (`bruto + ajustes`), el cobro, la facturación por pago (se factura el monto de cada pago, no las líneas), `ProrratearItemsVenta` en devoluciones y Nota de Crédito (ajuste propio de la línea) y el ticket impreso. El total del ticket es exactamente el que pagaría el cliente con la oferta, y nada en cobro ni en fiscal cambia.
- **`AplicarOfertas` (pura, idempotente):** recalcula desde cero los ajustes de oferta que corresponden y devuelve los cambios: anula (cantidad 0) los que ya no van o cambiaron de monto y agrega los nuevos (el trigger de 0006 no deja cambiar `precio_unitario`). Ofertas consideradas: vigentes ahora ∪ las ya presentes en el ticket (hueco 12: lo puesto se mantiene). Reglas:
  - CANTIDAD: juegos = ⌊unidades con esa oferta / N⌋; un ajuste en la línea ancla (la de menor id con esa oferta).
  - COMBO: juegos = mín ⌊cantidad del producto / cantidad del ítem⌋; descuento total repartido entre las anclas de cada producto con `dinero.Prorratear` (suma exacta).
  - CRUZADA: veces = mín ⌊disparador / cantidad mínima⌋ (RN-18); cubierto = mín(complemento, veces × cantidad); descuento por juego = `descuento_centavos` o `importe del complemento × pb / 10000` truncado; cada línea del complemento recibe la diferencia de acumulados truncados (`D(k) − D(k−1)`, suma exacta, nunca a favor del descuento); tope: la línea nunca queda en $0.
  - Una oferta por línea (hueco 3: la de `vigencia_desde` más reciente, después mayor id); la cruzada solo cubre líneas del complemento sin `oferta_id` (no se acumulan); ofertas solo en líneas sueltas (`unidades_por_pack` = 1).
  - Se llama después de escanear, pesable, agregar por ID, sumar y Supr, dentro de la misma transacción. Quitar un disparador anula el ajuste (CP-59). El ajuste de oferta no se suprime a mano.
- **RF-60:** agrupa con mismo producto, precio, pack y **misma** `oferta_id`; un ajuste de oferta no impide agrupar; uno propio del cajero sí (hueco 13: el descuento del cajero va como `AJUSTE` aparte).
- **Piso RN-25 (dominio `ofertas`, enteros):** conjunto mínimo = 1 unidad (PRECIO), N (CANTIDAD), ítems (COMBO), disparadores + complemento (CRUZADA). `C` = Σ `ImporteLinea(costo, cantidad)`; costo real si `costo_real`, si no estimado = ⌈precio × 10000 / (10000 + margen)⌉ con el margen del producto o el `margen_objetivo_pb` de su categoría (RN-17; techo = más estricto; pesables por kg, RN-06) → marca «costo estimado» (hueco 7: siempre hay estimado, la categoría lo exige). Margen requerido `R = ⌈C × pb / 10000⌉`; cumple si `P_oferta − C ≥ R` (sin división, exacto). Descuento máximo seguro = máx(0, `P_normal − C − R`) (CP-58: ese cumple, uno más no). Simulador (hueco 8): margen $ y pb sobre costo (`ProporcionPB`, truncado), y `ventas_extra_cada_100 = ⌈100 × M0 / M1⌉ − 100` (M0 sin oferta, M1 con oferta; M1 ≤ 0 → `no_alcanza`).
- **Guardar/activar (hueco 10):** en cada alta, edición y activación se evalúa el piso. Bajo el piso sin `forzar_bajo_piso` → 409; forzado → PIN del Dueño (fuera de la transacción) y `OFERTA_BAJO_PISO` en `LOG_AUDITORIA` en la misma transacción (detalle: oferta, costo, margen, margen requerido, pb, costo estimado). Respuesta con `solapadas` si otra oferta vigente comparte producto (hueco 3).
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
| `POST /api/ofertas` | cuerpo de oferta | 201 `{oferta, solapadas:[id]}` | ver abajo | Dueño; PIN solo si fuerza |
| `PUT /api/ofertas/{id}` | cuerpo sin `estado` | 200 `{oferta, solapadas}` | ídem + 409 `oferta_finalizada` «Esa oferta ya terminó: no se puede editar.» | Dueño; PIN si fuerza |
| `POST /api/ofertas/{id}/activar` | `{forzar_bajo_piso?, pin?}` | `{oferta, solapadas}` | 409 `bajo_piso`, `pin_requerido`; 409 `transicion_invalida` «Solo se activa una oferta en borrador.» | Dueño; PIN si fuerza |
| `POST /api/ofertas/{id}/finalizar` | — | `{oferta}` | 409 `oferta_finalizada` | Dueño, sin PIN |
| `POST /api/ofertas/simular` | cuerpo de oferta (no guarda) | `{evaluacion}` | 400 de validación | Dueño |
| `GET /api/ofertas/alertas` | — | `{alertas:[{oferta_id, titulo, evaluacion}]}` | — | Dueño |
| `GET /api/caja/ofertas/aviso` | — | `{aviso:null|{oferta_id, titulo, texto, descuento_centavos, ya_mostrado, complemento:{producto_id, nombre, tipo, plu|null, cantidad_milesimas}}}` | — | Cajero y Dueño |
| `POST /api/caja/ofertas/aviso/mostrado` | `{oferta_id}` | `{aviso_id}` (idempotente) | 404 `sin_ticket` «No hay un ticket abierto.»; 409 «Ese aviso ya no corresponde.» | Cajero y Dueño |
| `POST /api/caja/ofertas/aviso/aceptado` | `{oferta_id}` | `{aviso_id}` (crea el «mostrado» si faltaba) | ídem | Cajero y Dueño |

- Validación (400 `datos_invalidos`): «Poné un título.», «Elegí un tipo de oferta válido.», «La vigencia tiene que terminar después de empezar.», «Una oferta de precio lleva un solo producto.», «Una oferta por cantidad lleva un producto y 2 o más unidades.», «Un combo lleva al menos dos productos distintos.», «Una venta cruzada lleva al menos un disparador y un complemento.», «Indicá el descuento en pesos o en porcentaje, no los dos.», «El precio de la oferta tiene que ser mayor a $0.», «El descuento no puede ser mayor que el precio del complemento.», «Los productos por peso solo van en una venta cruzada.», «Un producto de precio libre no puede ir en una oferta.», «Ese producto no existe o está dado de baja.», «El margen mínimo va de 0 a 10000.»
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
| `TestDevolucion_ConAjusteDeOferta` (devolución parcial y NC suman exacto) | integración · 2 | RN-08, ADR 0044 | `pos/servicio/ofertas_test.go` |

## Verificación
- `make test`, `make lint`. `make test-e2e` entera: cambia el comportamiento (no la forma) de rutas existentes del ticket (agrupación, Supr).
- Criterio para el Dueño: por API, crear «2 Yogures a $3.500», escanear dos y ver total $3.500; intentar guardar una cruzada con $500 de descuento y recibir el máximo $420.
- [Persona]: no aplica.

## Decisiones
- ADR NNNN (a reservar): representación de la oferta en la línea, `AplicarOfertas`, no acumulación, productos admitidos, costo estimado, métrica del simulador, alertas derivadas y semántica de `OFERTA_AVISO` (huecos 1–15, todos con la opción conservadora del análisis salvo 6: pesables solo en CRUZADA, y 8: ventas extra «cada 100» en lugar de ⌈M0/M1⌉−1, que redondea demasiado).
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
