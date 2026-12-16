# Plan — T-PC6-03 Agenda de proveedores

Estado: **aprobado con ajustes** (Parada 1, Dueño delegado + abogado del diablo) (modo `backend`; riesgo **alto**: migración que agrega una columna a `compra`, tabla nueva con importes y transiciones de estado de `PEDIDO_PROVEEDOR`)

## Resumen (lo que ve el Dueño)
El Dueño anota pagos pendientes a proveedores (concepto, monto, fecha de vencimiento), los marca pagados o los anula, y ve un aviso cuando un pago vence hoy o mañana (advertencia) o ya venció (grave). Al cargar una compra (a mano o de boleta) puede elegir un pedido `ENVIADO` de ese proveedor y ver pedido contra recibido (faltantes, de menos, de más y no pedidos), sumando todas las compras vinculadas; la comparación solo informa. Cierra el pedido a mano como recibido o anulado. «Pedido desde la agenda» reusa `GET /api/reposicion?proveedor_id=` y `POST /api/pedidos` (sin ruta nueva). Todo local, offline y solo Dueño. Pantalla diferida.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0049_agenda_proveedores.sql` | nuevo | `compra.pedido_id` (`ADD COLUMN`, FK, índice parcial), trigger que valida el pedido al insertar la compra, trigger que impide anular un pedido con compras, tabla STRICT `pago_pendiente_proveedor` con triggers (número provisorio) |
| `backend/migrations/esquema_test.go` + `agenda_proveedores_test.go` | modif./nuevo | Tabla STRICT en la lista; CHECKs, triggers y `compra_sin_update` intacto |
| `backend/internal/catalogo/dominio/comparacion_pedido.go` (+`_test`) | nuevo | `CompararPedido(pedidos, recibidos)` pura: renglones y situación por producto |
| `backend/internal/catalogo/dominio/pago_pendiente.go` (+`_test`) | nuevo | `PagoPendiente`, validación, `SituacionPago(vence, hoy)`, `AvisosPagos(hoy, pagos)` |
| `backend/internal/catalogo/dominio/compra.go`, `errores.go` | modif. | `Compra.PedidoID *int64`; errores nuevos (ver contrato) |
| `backend/internal/catalogo/servicio/compras.go`, `servicio.go` | modif. | `PedidoCompra.PedidoID` validado dentro de la transacción; puertos nuevos del repositorio |
| `backend/internal/catalogo/servicio/recepcion.go` | nuevo | `CerrarPedido(id, RECIBIDO\|ANULADO)` y `Comparacion(id)` (solo lectura) |
| `backend/internal/catalogo/servicio/pagos_pendientes.go` | nuevo | Alta idempotente, listar, ver, pagar, anular, avisos (día local AR con `s.ahora()`) |
| `backend/internal/catalogo/adaptadores/sqlite/compras.go`, `reposicion.go` | modif. | `pedido_id` en insert/select; `CerrarPedido` (`UPDATE … WHERE estado='ENVIADO'`); recibidos por pedido (`SUM` sobre `compra_item` de compras con ese `pedido_id`) |
| `backend/internal/catalogo/adaptadores/sqlite/pagos_pendientes.go` | nuevo | SQL de la tabla nueva |
| `backend/internal/catalogo/adaptadores/http/compras.go`, `reposicion.go`, `rutas.go` | modif. | `pedido_id` en entrada/salida de compras; 3 rutas de pedidos; registro |
| `backend/internal/catalogo/adaptadores/http/pagos_pendientes.go` | nuevo | 6 rutas `/api/pagos-pendientes*` |
| `backend/internal/compras_ia/servicio/boleta.go`, `adaptadores/http/boleta.go`, `adaptadores/catalogo/boleta.go` | modif. | `pedido_id` de la compra de boleta (RF-41) hasta `RegistrarCompraConAlertas`; `estadoCompra` da 409 a los códigos de pedido |
| `backend/internal/shared/permisos/rutas.go` + `permisos_test.go` | modif. | Las 9 rutas nuevas en `Vedadas` |
| `docs/decisiones/NNNN-agenda-pagos-pendientes-recepcion.md` | nuevo (F6) | ADR: tabla de pagos pendientes (`PAGADO` final; revertir = crear otro pendiente; tope ±365 defensivo), vínculo compra-pedido, entregas parciales, aviso (número con `reservar.py`) |
| `docs/propuestas/NNNN-pago-pendiente-proveedor-7-2.md` | nuevo (F6) | Propuesta aclaratoria: suma `PAGO_PENDIENTE_PROVEEDOR` a 7.2 y a la lista de registros (número con `reservar.py`) |
| `CHANGELOG.md`, `docs/tareas/FRONTEND-PENDIENTE.md`, `docs/ideas.md` | modif. (F6–F7) | Cambio visible; pantalla diferida; idea «corregir el vínculo compra-pedido después de guardar» |

## Diseño
- **Módulo:** `catalogo` (ya es dueño de `PROVEEDOR`, `COMPRA` y `PEDIDO_PROVEEDOR`; el pago pendiente no mueve caja, así que no va a `contabilidad`). Sin puertos externos, sin outbox, sin WebSocket, sin red.
- **Datos (`0049_agenda_proveedores.sql`, provisoria):**
  - `ALTER TABLE compra ADD COLUMN pedido_id INTEGER REFERENCES pedido_proveedor (id)` (nulo en las compras viejas; `ADD COLUMN` no dispara `compra_sin_update`, precedente 0040). Índice `compra_pedido ON compra (pedido_id) WHERE pedido_id IS NOT NULL`. El vínculo se fija **al crear la compra** y nunca cambia (`compra` sigue sin `UPDATE`).
  - Trigger `compra_pedido_valido BEFORE INSERT ON compra WHEN NEW.pedido_id IS NOT NULL AND NOT EXISTS (pedido con ese id, mismo proveedor_id y estado 'ENVIADO')` → `RAISE(ABORT)` (defensa en la base; el servicio valida antes con mensajes propios).
  - Trigger `pedido_proveedor_anular_sin_compras BEFORE UPDATE ON pedido_proveedor WHEN NEW.estado = 'ANULADO' AND EXISTS (compra con ese pedido_id)` → `RAISE(ABORT)`.
  - `pago_pendiente_proveedor(id, proveedor_id FK, usuario_id FK, concepto TEXT 1..120, monto_centavos INTEGER CHECK 1..MaxImporte, vence TEXT GLOB 'AAAA-MM-DD' (día local), estado CHECK ('PENDIENTE','PAGADO','ANULADO'), cerrado_por_usuario_id FK NULL, cerrado_en TEXT UTC NULL, clave_solicitud TEXT NOT NULL UNIQUE, created_at)` STRICT; CHECK por estado (`PENDIENTE` sin cierre; finales con ambos). Índice `(estado, vence, id)`. Triggers: `_sin_reemplazo`, `_sin_delete` (siempre), `_transiciones` (solo `PENDIENTE→PAGADO|ANULADO` y solo cambian `estado`, `cerrado_por_usuario_id`, `cerrado_en`; finales inmutables).
- **Estados:** `PEDIDO_PROVEEDOR.estado` es columna simple (7.2): implementa `ENVIADO→RECIBIDO|ANULADO` (ya abiertas en 0047, con `cerrado_en`). Entregas parciales: el pedido sigue `ENVIADO` y admite varias compras hasta que el Dueño lo cierra; nunca se cierra solo. Con alguna compra vinculada solo se puede marcar `RECIBIDO` (anular da `409 pedido_con_compras`). El pago pendiente es otra columna simple; 7.4 no cambia.
- **Comparación (solo lectura):** por producto, `pedido` = `pedido_proveedor_item.cantidad_milesimas`; `recibido` = Σ `compra_item.cantidad_milesimas` de las compras con ese `pedido_id` (unidades en milésimas en ambos; el pack solo informa). `faltante = max(pedido−recibido, 0)`, `sobrante = max(recibido−pedido, 0)`. Situación: `COMPLETO`, `FALTA` (recibido 0), `DE_MENOS`, `DE_MAS`, `NO_PEDIDO`. Orden: ítems del pedido por id y después los no pedidos por primer `compra_item.id`. Sin importes. No escribe nada.
- **Vínculo compra-pedido:** una compra, un pedido opcional; pedido `ENVIADO` y del mismo proveedor. Idempotencia (ADR 0022): la clave se busca **antes** de validar `pedido_id`; misma clave y mismo `pedido_id` → 200 con la primera compra aunque el pedido ya esté cerrado; misma clave con otro `pedido_id` → `409 solicitud_repetida`.
- **Pagos pendientes:** alta idempotente con `clave_solicitud`, buscada antes de validar `vence` y proveedor (misma clave y mismos datos → 200 con el primero; otros datos → 409, como ADR 0062). Repetido: si ya hay uno `PENDIENTE` con igual proveedor, monto y `vence` → `409 pago_repetido`, salvo `aceptar_repetido: true` (patrón de `aceptar_numero_repetido`). `PAGADO` y `ANULADO` son finales: revertir = crear otro pendiente. Marcar pagado **solo cambia el estado**: no mueve caja (el efectivo sale aparte con `Y`, RN-22) ni toca compras. `vence` entre hoy−365 y hoy+365 (día local AR; validación defensiva). Sin PIN y sin `LOG_AUDITORIA` (RN-21 no lo lista; la fila guarda quién cargó, quién cerró y cuándo), igual que los pedidos (propuesta 0028).
- **Aviso:** `SituacionPago` con el día local de `America/Argentina/Buenos_Aires`: `vence < hoy` → `PAGO_PROVEEDOR_VENCIDO` (`grave`); `vence = hoy` o `hoy+1` → `PAGO_PROVEEDOR_POR_VENCER` (`advertencia`); después, sin aviso. Mismo formato de aviso que salud (`codigo`, `nivel`, `texto`, `datos`), en ruta propia solo Dueño (ver «Para el Dueño delegado»).
- **Frontend:** diferido (ver «Pantalla diferida»).

## Contrato de la API
Todas exigen sesión (`pos_sesion`) y son **solo Dueño**: Cajero `403 sin_permiso` («Esto lo puede hacer solo el Dueño.»). Sin PIN. Importes `*_centavos`, cantidades `*_milesimas`, instantes RFC 3339 UTC, `vence` y `fecha` `AAAA-MM-DD` local. Errores comunes: `400 datos_invalidos` («Ese número no es válido.», «Los datos enviados no son válidos.»), `404 no_existe` («Eso no existe.»), `409 falta_dueno`, `500 error_interno` («Algo falló. Probá de nuevo.»).
- **`PagoPendiente`:** `{id, proveedor_id, proveedor_nombre, concepto, monto_centavos, vence, estado, situacion|null ("VENCIDO"|"VENCE_HOY"|"VENCE_MANANA"|"AL_DIA"; null si no está PENDIENTE), dias_para_vencer|null (negativo si venció), usuario_id, usuario_nombre, cerrado_por_usuario_id|null, cerrado_en|null, created_at}`.
- **`Aviso`:** `{codigo, nivel ("advertencia"|"grave"), texto, datos:{pago_pendiente_id, proveedor_id, proveedor_nombre, concepto, monto_centavos, vence, dias_para_vencer}}`. Textos: «Venció el pago a <Proveedor>: $ 150.000,00 (<concepto>)», «Vence hoy el pago a …», «Vence mañana el pago a …».

| Ruta | Pide | Devuelve | Errores específicos (código y mensaje) |
| :--- | :--- | :--- | :--- |
| `POST /api/compras` (cambia) | campo nuevo opcional `pedido_id` (int o `null`) | igual que hoy + `pedido_id\|null` (también en `GET /api/compras` y `/{id}`); `200` con la primera compra si la clave ya se usó con el mismo `pedido_id` | `409 solicitud_repetida` «Esa carga ya se hizo con otros datos. Actualizá la pantalla.» (misma clave, otro `pedido_id`); `400 datos_invalidos` «Ese pedido no existe.»; `409 pedido_no_enviado` «Ese pedido todavía no se envió.»; `409 pedido_cerrado` «Ese pedido ya está cerrado.»; `409 pedido_otro_proveedor` «Ese pedido es de otro proveedor.» |
| `POST /api/compras/boleta/confirmar` (cambia) | campo nuevo opcional `pedido_id` | igual que hoy + `compra.pedido_id`; misma regla de clave | los mismos cinco de arriba |
| `GET /api/pedidos/{id}/comparacion` | — | `200 {pedido_id, proveedor_id, proveedor_nombre, estado, enviado_en, cerrado_en\|null, compras:[{id, fecha, numero_comprobante\|null, origen, total_centavos}], renglones:[{producto_id, descripcion, pedido_milesimas, recibido_milesimas, faltante_milesimas, sobrante_milesimas, situacion}], resumen:{completos, faltan, de_menos, de_mas, no_pedidos}}` | `200` en `ENVIADO` y `RECIBIDO`; `404 no_existe`; `409 pedido_no_enviado` (`BORRADOR`); `409 pedido_anulado` «Ese pedido está anulado.» (`ANULADO`, que nunca tiene compras) |
| `POST /api/pedidos/{id}/recibido` | vacío o `{}` | `200` con `Pedido` (T-PC6-02) en `RECIBIDO` y `cerrado_en` | `404`; `409 pedido_no_enviado`; `409 pedido_cerrado` |
| `POST /api/pedidos/{id}/anular` | vacío o `{}` | `200` con `Pedido` en `ANULADO` | `404`; `409 pedido_no_enviado`; `409 pedido_cerrado`; `409 pedido_con_compras` «Ese pedido ya tiene compras: marcalo como recibido.» |
| `GET /api/pagos-pendientes` | query opc.: `estado` (def. `PENDIENTE`), `proveedor_id`, `limite` (1–500, def. 100) | `200 [PagoPendiente]`; `PENDIENTE` por `vence, id` ascendente; finales por `cerrado_en, id` descendente | `400` «Elegí un estado válido.» |
| `POST /api/pagos-pendientes` | `{clave_solicitud, proveedor_id, concepto, monto_centavos, vence, aceptar_repetido}` (el último opcional, def. `false`) | `201 PagoPendiente`; `200` si la clave ya se usó con los mismos datos | `400` «Falta la clave de la solicitud.», «Escribí el concepto (hasta 120 letras).», «El monto tiene que ser mayor que cero.», «El monto es demasiado grande.», «La fecha de vencimiento no es válida.» (formato o fuera de ±365 días); `404 no_existe` (proveedor); `409 padre_inactivo` «El proveedor está dado de baja.»; `409 solicitud_repetida` «Esa carga ya se hizo con otros datos. Actualizá la pantalla.»; `409 pago_repetido` «Ya anotaste un pago igual a ese proveedor. ¿Lo cargo igual?» |
| `GET /api/pagos-pendientes/{id}` | — | `200 PagoPendiente` | `404` |
| `POST /api/pagos-pendientes/{id}/pagado` | vacío o `{}` | `200 PagoPendiente` en `PAGADO` | `404`; `409 pago_cerrado` «Ese pago ya está cerrado.» |
| `POST /api/pagos-pendientes/{id}/anular` | vacío o `{}` | `200 PagoPendiente` en `ANULADO` | `404`; `409 pago_cerrado` |
| `GET /api/pagos-pendientes/avisos` | — | `200 {avisos:[Aviso]}`; graves primero, después `vence, id` | — |
- **Eventos de WebSocket:** ninguno. La agenda se arma con `GET /api/proveedores` (teléfono, `dias_visita`), `GET /api/pedidos?estado=ENVIADO&proveedor_id=` y `GET /api/pagos-pendientes?proveedor_id=`.

## Pantalla diferida (solo en modo backend)
- Vista «Agenda de proveedores» (dentro de «Reposición y proveedores»): por proveedor, teléfono, días de visita, pedidos enviados abiertos, pagos pendientes con alta, «Pagado» y «Anular»; botón «Armar pedido» (reposición filtrada + `POST /api/pedidos`). Aviso de pagos visible para el Dueño. En el formulario de compra (manual y boleta): selector de pedido `ENVIADO` del proveedor y, tras guardar, tabla pedido contra recibido; botones «Recibido» y «Anular pedido». Playwright diferido: `@PC-6` HU-14 «Faltantes al recibir la compra», CP-71 y el aviso de mañana.

## Plan de pruebas
Tanda 1 — dominio y migración:
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCompararPedido_FaltantesHU14_CP71` | tabla | RF-90, CP-71, @PC-6 HU-14 «Faltantes al recibir la compra» (36/12 vs 30 → faltan 6 y 12; 20+10 sumadas; no pedido; de más; completo; pesable en milésimas) | `catalogo/dominio/comparacion_pedido_test.go` |
| `TestPagoPendiente_Validaciones` | tabla | RF-43, RNF-12 (concepto, monto 0/negativo/>Max, vence formato y ±365) | `catalogo/dominio/pago_pendiente_test.go` |
| `TestAvisosPagos_VenceMananaRF43` | tabla | RF-43 *Acepta* (ayer → grave; hoy y mañana → advertencia; pasado mañana, `PAGADO` y `ANULADO` → nada; orden; texto con `FormatearPantalla`) | `catalogo/dominio/pago_pendiente_test.go` |
| `TestMigracion0049_CompraPedidoYPagosPendientes` | migración | RF-90, RF-43, RNF-14 (compras viejas con `pedido_id` nulo; trigger rechaza pedido `BORRADOR`/`RECIBIDO`/de otro proveedor; trigger rechaza anular un pedido con compras; `UPDATE compra SET pedido_id` sigue rechazado; CHECKs, transiciones, sin `DELETE` ni `INSERT OR REPLACE` del pago) | `backend/migrations/agenda_proveedores_test.go` |
| `TestEsquema_TablasStrict` | migración | RNF-14 (`pago_pendiente_proveedor`) | `backend/migrations/esquema_test.go` |

Tanda 2 — integración SQLite, HTTP y permisos:
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCompraConPedido_VinculoRF90` | integración | RF-90, RF-65, ADR 0022 (vínculo; 4 errores; misma clave devuelve la primera aunque el pedido ya esté cerrado; misma clave con otro pedido → `solicitud_repetida`; sin pedido igual que antes) | `catalogo/servicio/recepcion_test.go` |
| `TestComparacion_NoCambiaCostosPreciosNiStock_CP71` | integración | CP-71, HU-14 «costos solo por lo cargado» (costo de yerba cambia por la compra, azúcar no; `producto`, precios, `historial_precio` y stock iguales antes y después de comparar) | `catalogo/servicio/recepcion_test.go` |
| `TestCerrarPedido_RecibidoYAnulado` | integración | RF-90 (`cerrado_en`; doble cierre y `BORRADOR` → error; pedido cerrado no admite compras; anular con compras → `pedido_con_compras` en servicio y trigger; comparación 200 en `ENVIADO`/`RECIBIDO`, 409 en `BORRADOR`/`ANULADO`) | `catalogo/servicio/recepcion_test.go` |
| `TestPagosPendientes_CicloEIdempotencia_RF43` | integración | RF-43 (alta, clave repetida igual/distinta antes de validar `vence`, `pago_repetido` y `aceptar_repetido`, pagar, anular, listar y orden; no toca `movimiento_caja`) | `catalogo/servicio/pagos_pendientes_test.go` |
| `TestHTTP_FaltantesAlRecibirLaCompra_HU14_CP71` | HTTP+SQLite | @PC-6 HU-14, CP-71 (pedido enviado → compra con `pedido_id` → comparación; segunda compra suma; `pedido_id` en la salida) | `catalogo/adaptadores/http/recepcion_test.go` |
| `TestHTTP_PagoQueVenceMananaApareceEnAvisos_RF43` | HTTP+SQLite | RF-43 *Acepta* (reloj falso; borde de medianoche local: 02:59Z vs 03:00Z) | `catalogo/adaptadores/http/pagos_pendientes_test.go` |
| `TestBoletaConfirmada_ConPedido_RF90` | HTTP (IA falsa) | RF-90, RF-41 (`pedido_id` en la compra de boleta; `409` con pedido cerrado; misma clave con pedido ya cerrado → `200` con la primera; misma clave con otro pedido → `409 solicitud_repetida`) | `cmd/server/boletas_test.go` |
| `TestVedadas_AgendaProveedores` + `TestHTTP_Cajero403_AgendaProveedores` | unitaria + HTTP | RN-21 (9 rutas vedadas; Cajero 403, Dueño accede) | `shared/permisos/permisos_test.go`, `catalogo/adaptadores/http/pagos_pendientes_test.go` |

## Verificación
- `make test`, `make lint` y **`make test-e2e` entera** (cambian la entrada y la respuesta de `POST /api/compras` y `/api/compras/boleta/confirmar`, rutas que ya existían; el cambio es aditivo). [Persona]: ninguna.

## Decisiones
- ADR: `NNNN-agenda-pagos-pendientes-recepcion.md` (número con `reservar.py` al aprobar). Dependencias nuevas: ninguna. Zonas calientes: ninguna. Migración: `0049_agenda_proveedores` (provisoria; la definitiva la pone `carril.sh integrar`).

## Ajustes por el abogado del diablo
1. Idempotencia primero: en compras (manual y boleta) y pagos pendientes la clave se busca antes de validar `pedido_id` o `vence`; repetir con el pedido ya cerrado devuelve 200 con la primera compra.
2. Misma clave con otro `pedido_id` → `409 solicitud_repetida`. Corregir el vínculo después de guardar queda fuera (`compra` es de solo agregado; va a `docs/ideas.md` en F6).
3. Anular un pedido con compras → `409 pedido_con_compras` (servicio y trigger); solo se marca `RECIBIDO`. Comparación: 200 en `ENVIADO`/`RECIBIDO`, 409 en `BORRADOR`/`ANULADO`.
4. Pago repetido (`PENDIENTE` con igual proveedor, monto y `vence`) → `409 pago_repetido`, salvo `aceptar_repetido: true`. En el ADR: `PAGADO` es final, revertir = otro pendiente, el tope ±365 es defensivo.
5. F6 suma CHANGELOG, FRONTEND-PENDIENTE, ADR y la propuesta aclaratoria a 7.2 (tabla en la lista de registros).

## Para el Dueño delegado
1. **Entidad nueva `PAGO_PENDIENTE_PROVEEDOR` (no está en 7.2).** RF-43 ya la pide («pagos pendientes»), así que no es requisito nuevo sino un hueco del modelo. Recomiendo **ADR ahora (no bloquea)** y una **propuesta aclaratoria** que la sume a 7.2 y a la lista de registros, como se hizo con las tablas de Drive y de lecturas de boletas (propuestas 0036 y 0038, después de implementarlas). Si preferís propuesta antes de programar, se para solo esa parte (motivo G); vínculo y comparación no dependen de ella.
2. **Aviso en ruta propia y no en `/api/salud/avisos`.** RF-75 es una lista cerrada de avisos de salud; esa ruta la ve el Cajero y alimenta la previa y el Cierre Z. Meter montos a proveedores ahí los mostraría al Cajero y cambiaría el Z. Mismo formato, para que la pantalla los junte. Alternativa: sumarlos a salud sin montos.
3. Sin PIN ni auditoría al marcar pagado o anular (RN-21 no lo lista); no mueve caja.
4. Pedido: entregas parciales siguen `ENVIADO`; se cierra a mano. Una compra, un pedido opcional del mismo proveedor.

## Revisores previstos
`revisor-alcance`, `verificador`, `revisor-datos` (migración, `ADD COLUMN` sobre registro, triggers), `revisor-dinero` (`monto_centavos`, formato), `revisor-seguridad` (`shared/permisos`), `revisor-pruebas` (riesgo alto), `revisor-rendimiento` (`SUM` sobre `compra_item` y listados nuevos).

## Fuera de alcance
- Pagar el pendiente desde caja con `Y` o vincularlo a `movimiento_caja`; agenda con «visita hoy» (`dias_visita` es texto libre); vista previa de la comparación antes de guardar la compra; cierre automático del pedido; RF-36/RF-45 (T-PC6-05), tablero (T-PC6-06), stock (T-PC6-04), IA (T-PC6-09); `frontend/`.

## Riesgos
- `ADD COLUMN` en `compra` con triggers de solo agregado: probado en la migración y contra `esquema_test.go`.
- Trigger `compra_pedido_valido` y validación del servicio deben dar el mismo resultado: el servicio valida primero dentro de la misma transacción de escritura (una sola conexión).
- Borde de medianoche local en el aviso: prueba con reloj falso.
- Alternativas descartadas: editar `compra.pedido_id` después de guardar (rompe solo agregado); derivar los pendientes de las compras (no todas se pagan a plazo); aviso dentro de salud (ver punto 2); cierre automático (rompe CP-71).
