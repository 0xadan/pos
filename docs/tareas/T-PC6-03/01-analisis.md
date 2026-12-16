# Análisis — T-PC6-03 Agenda de proveedores

## Tarea (del plan)
> Pagos pendientes con vencimiento y aviso (RF-43); pedido desde la agenda, vínculo con la compra y comparación con lo recibido (RF-90). Acepta: un pago pendiente que vence mañana aparece en los avisos, y «Faltantes al recibir la compra» (CP-71).

Marcas: ninguna. Modo `backend` (hay parte de backend; la pantalla queda diferida).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-43 | «Agenda de proveedores y pagos pendientes» (Could, PC-6). Una sola línea; el maestro no define campos ni reglas | total: agenda (proveedor + `dias_visita` + teléfono + pendientes) y pagos pendientes con vencimiento y aviso |
| RF-90 | Pedido desde reposición **o agenda**; envío `wa.me`; `ENVIADO` inmutable; al cargar la compra (RF-65/RF-41) se elige el pedido y se ve pedido contra recibido (faltantes, de menos/de más, no pedidos); solo informa | **falta**: «pedido desde la agenda» (el CRUD ya existe), vínculo `compra.pedido_id`, comparación, `ENVIADO→RECIBIDO/ANULADO` |
| RF-65 / RF-41 | Compra manual / de boleta (ya hechas, T-PC1-21 y T-PC5-09) | se les suma `pedido_id` opcional |
| RN-21 | Auditoría/PIN | pedido sin PIN (prop. 0028); el pago pendiente: ver hueco 3 |
| CP-71 | Pedido contra recibido (Borde) | total |
| RNF-12/14/15 | centavos, tablas STRICT/solo agregado, offline | aplican |

Del maestro 7.2: `COMPRA.pedido_id FK "NULL si la compra no viene de un pedido"` y `PEDIDO_PROVEEDOR ||--o{ COMPRA : se_recibe_en` ya están dibujados. **No existe** entidad de pago pendiente en 7.2 (solo `MOVIMIENTO_CAJA` tipo `PAGO_PROVEEDOR` con `proveedor_id`, ya pagado en efectivo por `Y`). Estados `PEDIDO_PROVEEDOR`: columna simple, 7.4 no cambia.

### Qué ya cubrió T-PC6-02 (no duplicar)
- Migración `backend/migrations/0047_pedidos_proveedor.sql`: `pedido_proveedor` y `pedido_proveedor_item` STRICT; triggers con `ENVIADO→RECIBIDO|ANULADO` ya abierto para esta tarea (CHECK exige `cerrado_en` en final).
- `catalogo`: `servicio/reposicion.go`, `dominio/reposicion.go`, `adaptadores/sqlite/reposicion.go`, `adaptadores/http/reposicion.go`; rutas `GET /api/reposicion`, `GET|POST /api/pedidos`, `GET|PUT /api/pedidos/{id}`, `POST /api/pedidos/{id}/descartar|enviar` (solo Dueño, `permisos.Vedadas`). `POST /api/pedidos` ya acepta un proveedor y sus productos a mano → «desde la agenda» es casi solo pantalla; falta, a lo sumo, sugerir ítems por proveedor sin ventana (hueco 5).
- `shared/whatsapp`; ADR 0064 (cita T-PC6-03 para `RECIBIDO`/`ANULADO` y `COMPRA.pedido_id`).
- Compras: tabla `compra` (0011, de solo agregado, **sin** `pedido_id`; `origen` MANUAL|BOLETA_IA), `compra_item` (con índice `compra_item_producto`), `catalogo/servicio/compras.go` (`RegistrarCompra`, `PedidoCompra`), rutas `/api/compras*`.
- Proveedores: `proveedor` (0002, ya tiene `telefono`, `contacto`, `dias_visita`, `notas`), rutas `/api/proveedores*`.
- Pago a proveedor `Y`: `movimiento_caja` (0008) con `proveedor_id`; `contabilidad` (efectivo, RN-22).
- Avisos: único mecanismo hoy es salud (RF-75): `contabilidad/dominio/salud.go` (`Aviso{Codigo,Nivel,Texto,Datos}`), `servicio/salud.go` (`Avisos()`, puertos `FuenteBackups`/`FuenteFiscal`/`Disco`, cableado en `cmd/server/salud.go`), ruta `GET /api/salud/avisos` (permitida a sesión, no vedada). No hay endpoint de avisos de vencimientos (eso es T-PC6-05).

### Escenarios de la etapa en curso (@PC-6)
- HU-14 «Faltantes al recibir la compra» — pedido `ENVIADO` 36 yerba + 12 azúcar; compra con 30 yerba eligiendo ese pedido → faltan 6 yerba y 12 azúcar; costos solo por lo cargado.
- HU-14 «Pedido al proveedor desde la reposición» y «Reposición por rotación»: ya cubiertos por T-PC6-02 (pantalla diferida).
- Fuera: «Compra a revisar desde foto» (@PC-6, T-PC6-09); HU-15 (T-PC6-05/06). No hay escenario Gherkin de pagos pendientes: el criterio es el *Acepta* del plan.

### Casos de prueba del criterio *Acepta*
- **CP-71** (Borde): pedido ENVIADO yerba 36 + azúcar 12; compra A con yerba 20, compra B con yerba 10, ambas con `pedido_id` = ese pedido. Comparación suma ambas: pedido 36/recibido 30/faltan 6 yerba; azúcar 12/0/faltan 12; un producto recibido y no pedido (ej. fideos) aparece aparte («no pedido»). Antes y después de comparar: `producto.costo`, precio, `historial_precio` y stock sin cambios (la comparación es lectura pura). Cantidades de más → «de más». Compras de otro proveedor no se pueden vincular.
- *Acepta* 1: pago pendiente con vencimiento mañana → aparece en los avisos (el de hoy/vencido, también; el de pasado mañana, según ventana: hueco 2).

### Reglas de CLAUDE.md que aplican
- Centavos `int64`, cantidades en milésimas; fechas en UTC, día local AR para vencimientos. Migración nueva (nunca editar 0011/0047); número vía `scripts/agentes/reservar.py`.
- Registros de solo agregado: `compra` no admite UPDATE, así que `pedido_id` va en la creación de la compra; el pedido pasa a `RECIBIDO` sin tocar la compra. Un pago pendiente que se salda no se borra: cambia de estado.
- Offline (todo local), sin red. Permisos: pedidos solo Dueño; agenda/pagos pendientes: definir (hueco 4); rutas nuevas en `permisos` y su prueba.
- Un pedido por vínculo idempotente: `compra.clave_solicitud` (ADR 0022) ya protege el alta; sumar pruebas de doble envío.
- Pruebas citan ID (`// RF-90`, `// CP-71`); CHANGELOG, ADR (el prop. 0028 pide ADR de «vínculo con compras, entregas parciales»), `FRONTEND-PENDIENTE.md`.

## Backend vs Pantalla diferida
- **Backend:** (1) migración: `compra.pedido_id` (nullable, FK, índice) y tabla de pagos pendientes (hueco 1); (2) `RegistrarCompra` acepta `pedido_id` opcional (mismo proveedor, pedido `ENVIADO`; compra manual y de boleta); (3) `GET /api/pedidos/{id}/comparacion` (pedido/recibido/diferencia por producto, «no pedidos», compras vinculadas); (4) cierre del pedido: `POST /api/pedidos/{id}/recibido` y `/anular` (`cerrado_en`), o `RECIBIDO` automático (hueco 6); (5) CRUD de pagos pendientes + marcar pagado + listado con vencimientos; (6) aviso «pago vence mañana/vencido» expuesto con el mecanismo de avisos (hueco 2); (7) `GET /api/agenda/proveedores` (proveedor, `dias_visita`, teléfono válido, pedidos abiertos, pendientes).
- **Pantalla diferida:** vista «Reposición y proveedores» (agenda), selector de pedido en el formulario de compra con tabla de faltantes, panel de pendientes y aviso visible. Anotar en `FRONTEND-PENDIENTE.md`; Playwright de «Faltantes al recibir la compra».

## Migración
Sí (próxima libre tras 0066/…; verificar con `reservar.py`): `ALTER TABLE` no sirve en una tabla con triggers de solo agregado sin cuidado: agregar la columna `pedido_id` con `ALTER TABLE compra ADD COLUMN` y su índice, comprobando que los triggers `compra_sin_update` no la bloqueen; más la tabla de pagos pendientes (STRICT).

## Fuera de alcance
- Avisos de vencimiento de mercadería y precios viejos (RF-36/RF-45) → T-PC6-05; tablero de auditoría → T-PC6-06; stock → T-PC6-04; compra «a revisar» por IA y reposición IA → T-PC6-09; `frontend/`.
- Pagar el pendiente desde caja (`Y`) automáticamente: no está pedido (hueco 3).

## Dependencias
- Usa: T-PC6-02 (pedidos, triggers abiertos), T-PC1-21 y T-PC5-09 (compras), T-PC1 (`proveedor`, `Y`), T-PC4 (salud RF-75).
- Deja: `RECIBIDO`/`ANULADO` operativos y comparación para T-PC6-09.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | RF-43 no define qué es un «pago pendiente» (sin entidad en 7.2): campos y origen | a) tabla propia `pago_pendiente_proveedor` (proveedor, concepto, monto, fecha de vencimiento, nota, estado PENDIENTE/PAGADO, pagado_en, usuario) cargada a mano; b) derivar del total de las compras; c) solo recordatorio sin monto | a, mínima; **requiere aprobación del Dueño: agrega entidad al maestro 7.2** (proponer cambio) | sí (decisión de modelo) |
| 2 | «Aviso»: ¿en qué mecanismo y con qué ventana? Hoy solo hay `/api/salud/avisos` | a) nuevo código `PAGO_PROVEEDOR_POR_VENCER` (advertencia: vence hoy o mañana; grave: vencido) en salud/avisos; b) endpoint propio `/api/agenda/avisos` | a, ventana ≤ 1 día (cumple *Acepta*), umbral en `config/` si hace falta; día local AR | no |
| 3 | ¿Marcar pagado exige PIN, mueve efectivo (`Y`) o audita? | a) solo cambia estado, auditado, sin PIN ni caja; b) lo vincula con un `PAGO_PROVEEDOR` de caja; c) PIN | a (el efectivo se registra aparte con `Y`; evita doble descuento RN-22) | no |
| 4 | ¿Quién ve la agenda y los pendientes? | a) solo Dueño (como pedidos); b) Cajero lectura | a | no |
| 5 | «Pedido desde la agenda»: ¿sugiere ítems? | a) borrador vacío o con los productos del proveedor y último pack, sin cantidades por ventas; b) solo reusar `POST /api/pedidos` | b en backend (la pantalla elige productos); sin ruta nueva | no |
| 6 | Cierre del pedido: entregas parciales | a) siguen `ENVIADO` mientras haya compras vinculadas; el Dueño lo cierra a mano (`RECIBIDO`) o lo anula; b) cierre automático al cubrir todo | a (CP-71 suma dos compras; automático rompería parciales) | no |
| 7 | Vínculo de compra: ¿varios pedidos por compra / compra de pedido ya `RECIBIDO`? | a) una compra, un pedido opcional; solo `ENVIADO`; mismo proveedor; 409 si no | a | no |
| 8 | Comparación: unidad (pack vs unidades) | a) en milésimas de unidad (`cantidad_milesimas`, pack solo informativo); b) en bultos | a, igual que `compra_item`/pedido | no |
| 9 | Texto de «Faltantes» / formatos de fecha de vencimiento (AAAA-MM-DD) y tope de monto | a) mensajes cortos propios; vencimiento no anterior a hoy-365d | a | no |

## Riesgos
- Migración con tablas de solo agregado (`compra`): el `ADD COLUMN` debe probarse contra triggers y el esquema (`esquema_test.go`).
- Entidad de pago pendiente no está en el maestro: sin aprobación del Dueño habría que frenar esa parte (la de pedido/compra/comparación no depende).
- Riesgo probable: alto (migración + dinero).
