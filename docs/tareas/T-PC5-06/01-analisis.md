# Análisis — T-PC5-06 Ranking, rentabilidad neta y mapa de productos

## Tarea (del plan)
> Ganancia real y estimada, ajustes prorrateados, comisiones de cobro por cuenta y medio, y clasificación Estrella / Gancho / Inmovilizado / A revisar (RF-22, RN-17, RN-08, RN-26). *Acepta:* el ranking distingue ganancia real de estimada y suma igual que el informe de ventas; CP-66, CP-67 y escenarios `@PC-5` de HU-12.

Marcas: ninguna. Modo backend (nivel 4). Tiene parte de backend completa; la pantalla va a `FRONTEND-PENDIENTE.md`.

## En alcance (Backend)
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-22 | Ranking (unidades, monto, ganancia real/estimada), rentabilidad neta, mapa 30/60 días | total (API + dominio) |
| RN-26 | Comisión por cuenta y medio en pb (Tarjeta por cuotas, sin fila = la de 1 pago); filas con vigencia; real de MP si ya viene en la respuesta, si no estimada `monto×pb/10000` (`shared/dinero`); suma por venta; prorrateo; neta = ajustado − costo − comisión; CC y cobros recibidos = total aparte; sin comisión cargada = cero y se avisa | total |
| RN-17 | Ganancia y comisión marcadas real/estimada por producto | total |
| RN-08 | Prorrateo proporcional al importe ajustado; truncado a cero, resto al ítem mayor; suma exacta | reutilizar el del informe |
| RN-06 | Pesables: importe de la línea tal cual | sin cambios |
| 7.3 / informe | Excluir `SENA` y `ENVASE`; las devoluciones restan en su fecha | igual que `ArmarInforme` |
| Mapa (≈l.300) | A revisar (neta < 0, prioridad) > Estrella > Gancho > Inmovilizado > sin clasificar; frecuencia = tickets distintos (RF-63); umbrales en `config/rentabilidad.json` | total |
| RF-07/RF-53 | `cuenta_cobro` es la base de las comisiones; carga de tarifas por API | cargar/listar tarifas |

### Escenarios de la etapa (`@PC-5`, HU-12)
- "La rentabilidad neta descuenta la comisión": Yerba $10.000, costo $7.000, QR 99 pb → ganancia $3.000, neta $2.901, comisión «estimada».
- "Mapa de productos": una sola categoría por producto; neta negativa → «A revisar».
- Fuera: "Boleta de compra" (T-PC5-09) y "Pre-cierre del mes" (T-PC5-08).

### CP del criterio *Acepta*
- CP-66: venta mixta efectivo+QR 99+tarjeta 3 cuotas 1.500 pb con descuento total; comisión = suma de los pagos digitales; partes exactas; comisión real de MP se usa y figura «real».
- CP-67: un producto de cada categoría + uno de neta negativa → «A revisar»; dos corridas iguales; cambiar la comisión hoy no cambia ventas anteriores.
- Más: el ranking suma igual que `GET /api/informes/ventas` (mismo período y mismas ventas/devoluciones).

### Reglas de CLAUDE.md que aplican
- Centavos `int64`, pb, milésimas; redondeo solo en `shared/dinero`; sin `float`.
- Tablas de registro de solo agregado (tarifas = filas nuevas con vigencia; nunca UPDATE/DELETE).
- Hexagonal: lectura en `pos` (como `informe.go`) o nuevo servicio de lectura; el dominio no importa adaptadores.
- Migración nueva (última 0038; reservar número con `reservar.py`); nunca editar las aplicadas.
- Config en `config/rentabilidad.json` (copia vigente en `/var/lib/pos/config/`).
- RN-21: cambiar comisiones es acción de configuración; decidir si se audita/pide PIN (hueco 6).
- Todo expuesto por API (Android reutiliza). Pruebas con `POS_MP=falso`/`httptest`; cada prueba cita su ID.
- Mensajes en español rioplatense; `CHANGELOG`; ADR si cambia el modelo de datos.

## Qué existe hoy (verificado)
- `GET /api/informes/ventas[.csv]` y `/imprimir` (`pos/adaptadores/http/informe.go`, `sqlite/informe.go`, `dominio.ArmarInforme`): monto por producto/rubro con ajustes prorrateados; sin costo ni ganancia ni comisión. Estilo: `desde`/`hasta` `AAAA-MM-DD`, JSON con centavos `int64`, 400 `datos_invalidos`.
- `item_venta` ya guarda `costo_unitario_centavos` y `costo_estimado` (0006); `producto.margen_estimado_pb` (0002).
- `pago` tiene `medio`, `cuenta_cobro_id`, `cuotas`, `monto_centavos`, `movimiento_cc_id`/`devolucion_id`. **No existe** columna de comisión, tabla de tarifas ni lectura de `fee` de MP (grep vacío en `pagos`/`pos`).
- No existe `config/rentabilidad.json` ni ranking de rentabilidad. Stock (RF-19) no existe (PC-6).

## Fuera de alcance
- Pantalla de ranking/mapa/tarifas → `FRONTEND-PENDIENTE.md`.
- Herramienta `rentabilidad` del asistente → T-PC5-10 (la lee, no recalcula; esta tarea deja un servicio con salida estable).
- Combos y resultado de ofertas (RF-85) → T-PC5-12 (usa esta rentabilidad real/estimada).
- Boletas IA y costos → T-PC5-09; exportación/pre-cierre → T-PC5-08; stock y capital parado → PC-6 (RF-19).
- Factura/impresión del ranking (no pedido).

## Dependencias
- Usa: informe de ventas (PC-1/T-PC1-22), `cuenta_cobro` (T-PC1/T-PC2-02), pagos MP/Point (T-PC2), costos de línea (T-PC1), roles (T-PC4-02, pendiente).
- Deja: servicio `rentabilidad` para T-PC5-10 y T-PC5-12.
- Aviso: el plan marca anteriores sin tildar (T-PC4-*, T-PC5-01..03); `estado.py` es la guía.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | Motivo A |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Persistencia de la comisión estimada: ¿guardar al cobrar o calcular al informar con la tarifa vigente a la fecha del pago? | a) calcular al leer con tarifa vigente en `pago.created_at` b) congelar en `pago` al aprobar | a) (RN-26 dice «vigente en su fecha»; no toca el cobro) | no |
| 2 | Comisión real de MP: no se lee hoy. ¿Qué campo y qué respuesta? Orders/payments exponen `fee_details` solo si vienen en la respuesta ya recibida | a) columna `pago.comision_real_centavos` NULL, se llena solo si el JSON ya recibido la trae, sin consultas nuevas b) diferir lo «real» y marcar todo «estimada» | a) con adaptador falso que la informe; si MP no la trae, queda estimada | **sí** (depende de qué devuelve la API real; confirmar con el Dueño o prueba homologación) |
| 3 | Columnas nuevas en `pago` (tabla de registro con triggers): ¿se permite un `UPDATE` solo de la comisión real al aprobar? | a) tabla aparte `pago_comision` (solo agregado) b) columna nullable en `pago` | a) | no |
| 4 | Tarifa Tarjeta por cuotas: ¿cuotas exactas o tramos? | a) fila por cuotas exactas, fallback 1 pago (como dice RN-26) | a) | no |
| 5 | Tarifas por cuenta: ¿cómo se cargan? | a) endpoints `GET/POST /api/cuentas-cobro/{id}/comisiones` (alta = fila nueva con `vigente_desde`) | a) | no |
| 6 | ¿Cambiar comisión pide PIN/auditoría (RN-21)? RN-21 no lo lista | a) sin PIN, queda historial por las filas b) PIN y `LOG_AUDITORIA` | b) PIN (salvo Dueño verificado) y `CONFIGURACION_CAMBIADA` en la misma transacción (Dueño delegado) | no (resuelto) |
| 7 | Vigencia futura / retroactiva: ¿`vigente_desde` puede ser pasada? | a) solo desde ahora (no reescribe el pasado) b) cualquier fecha | a) | no |
| 8 | Cobros con efectivo y fiado en el ranking: sin comisión; el fiado no genera comisión hasta el cobro de cuenta (que va al total aparte) | única lectura posible | única | no |
| 9 | Pagos con devolución (pago negativo): ¿se devuelve la comisión? El documento no lo dice | a) la comisión de pagos negativos se resta proporcional (neto de devolución) b) no se toca | a) conservador: la comisión sigue el monto neto del pago, para que cuadre con el ranking de ventas netas | **sí** (dinero; el maestro calla) |
| 10 | Costo de líneas devueltas y ajustes por ítem: ganancia de devoluciones = monto devuelto − costo devuelto | seguir la regla del informe (devoluciones restan en su fecha) | la misma | no |
| 11 | Productos sin ventas pero con costo estimado: ranking incluye solo vendidos; «Inmovilizado» incluye activos sin ventas con alta > 60 días | según el maestro | según maestro; «alta» = `producto.created_at` | no |
| 12 | Ticket promedio general: ¿suma de ventas netas / tickets del período? | a) igual a `TicketPromedio` del informe | a) | no |
| 13 | «20 % superior/inferior por frecuencia»: método de corte con empates y pocos productos | a) ordenar por (tickets desc, id) y tomar `techo(N×20%)`; empates al borde se resuelven por id (determinista) b) percentil con empates juntos | a) (CP-67 exige determinismo) | **sí** (el maestro no define el corte; afecta qué ve el Dueño) |
| 14 | Margen neto de producto con importe ≤ 0 (solo devoluciones) | a) margen = 0 y no es Estrella/Gancho; si neta < 0 va a A revisar | a) | no |
| 15 | Valores iniciales de `rentabilidad.json` (margen alto 2.500, bajo 1.000, ×13.000/10.000, 60 días de alta) «los confirma el Dueño» | a) usarlos como están, marcar por confirmar | a) | **sí** (confirmación del Dueño; no bloquea el código) |
| 16 | Período 30/60: ¿parámetro `dias` o `desde`/`hasta`? | a) `dias=30|60` para el mapa; `desde`/`hasta` para ranking (igual que informes) | a) | no |
| 17 | Rutas | `GET /api/informes/rentabilidad`, `GET /api/informes/mapa-productos`, `GET/POST /api/cuentas-cobro/{id}/comisiones` | esas | no |
| 18 | Permiso: ¿el Cajero ve costos/ganancia? | a) solo Dueño (como informes de control, T-PC4-02) | a) | no |

## Riesgos
- Dinero: la suma por producto debe cerrar exacto con el informe de ventas (prueba de igualdad por período).
- Sin dato de comisión real hoy: no inventar el campo de MP (hueco 2).
- Orden de tareas: roles y permisos (T-PC4-02) pendientes pueden condicionar el hueco 18.
