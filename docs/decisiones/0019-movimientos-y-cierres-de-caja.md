# 0019 — Movimientos de caja, arqueo ciego, flujo F2/Z, cierres X/Z e impresos de caja

- Estado: aceptada (2026-12-06)
- Tarea: T-PC1-18
- Requisitos: RF-20, RF-50, RF-69, RN-13, RN-15, RN-21, RN-22, RNF-03, CP-15 (retiro), CP-45, HU-06 (parcial), HU-18 (@PC-1), HU-20 (@PC-1), sec. 5 y 11.1

## Contexto
Con la apertura de turno (`caja_turno`, ADR 0011), el efectivo esperado inicial (`EfectivoEsperadoTurno`, ADR 0016) y la impresora ESC/POS con ventana corta (`CajonAperturaPedida` y outbox, ADR 0018) ya implementados, faltaba incorporar los movimientos de efectivo (`R` retiro, `Alt+I` ingreso y `Y` pago a proveedor), la declaración ciega (`F2`), los cierres `X` y `Z` y la reimpresión `F6`.

Al diseñar la tarea surgieron restricciones que el documento maestro dejaba abiertas o requerían precisión técnica:
- `caja_turno` (migración `0005`) exige que `esperado_efectivo_centavos`, `contado_efectivo_centavos` y `diferencia_centavos` sean `NULL` mientras el turno está `ABIERTO`.
- `contabilidad` no puede importar `catalogo` (`TestContabilidad_NoImportaCatalogo`).
- Entre que el operador consulta `F2` / paso 1 del `Z` y confirma el cierre puede entrar un cobro en curso o un movimiento desde otra petición.
- `caja_turno` no tiene una columna propia para la cantidad de tickets en espera al momento de cerrar, aunque esa cifra debe mantenerse congelada si los tickets se cobran en turnos posteriores (`F6` / reimpresión).
- `RF-39` y `CLAUDE.md` limitaban el pulso del cajón a cobros en efectivo (y `G` en T-PC1-19), pero los movimientos `R`, `Alt+I` y `Y` operan sobre el cajón físico.
- El catálogo de atajos (`config/atajos.json` / `shared/atajos/catalogo.go`) describía `Z` como `"Cierre Z (cierre + backup)"`, pero el backup al cierre recién entra en T-PC1-25.

Decisiones del Dueño (2026-12-06, `docs/tareas/T-PC1-18/ESTADO.md`): `R`, `Alt+I` y `Y` abren el cajón (propuesta al maestro y actualización de `CLAUDE.md` al aprobarla); `F2` no guarda nada hasta confirmar el `Z`; `X` y `Z` imprimen totales por concepto + detalle de movimientos (propuesta a 11.1); alta rápida de proveedor dentro del modal `Y`.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Flujo `F2` y `Z` | `F2` y paso 1 de `Z` llaman a `PreviaZ` (solo lectura, sin guardar ni auditar); `Z` confirma en una transacción de escritura con `CerrarZ` | Tabla separada de declaraciones previas o exigir `F2` antes de `Z` | Mantiene el modelo 7.2 sin tablas extra y evita inconsistencias entre una declaración vieja y movimientos posteriores |
| Carrera entre vista previa y confirmación de `Z` | `CerrarZ` recibe `esperado_visto_centavos` y responde `409 esperado_cambio` si el esperado cambió dentro de la tx de cierre | Cerrar con el último esperado silenciosamente o bloquear otros endpoints durante el modal | El cajero no puede confirmar a ciegas un cierre cuya diferencia cambió; vuelve al paso 2 con el resumen recalculado |
| Eventos de outbox de caja | Reutilizar `CajonAperturaPedida` (payload con `movimiento_id`, 60 s) y agregar `CajaImpresionPedida` (120 s) con manejador `caja` y `FuenteCaja` | Guardar el resumen completo en el payload o imprimir desde `contabilidad` | Mantiene el outbox liviano, evita acoplar formatos al evento y respeta la arquitectura hexagonal |
| Lectura de `proveedor` desde `contabilidad` | El adaptador SQLite de contabilidad consulta la tabla `proveedor` en solo lectura (como ya hace con `producto` para Más usados) | Crear un puerto de proveedores entre `contabilidad` y `catalogo` | Reutiliza el precedente del módulo sin importar `catalogo` (`TestContabilidad_NoImportaCatalogo` intacto) |
| Arqueo ciego en `Cierre X` y movimientos | `Cierre X` devuelve e imprime totales y movimientos sin `esperado`, `contado` ni `diferencia`; `R`/`Y` no validan tope contra el esperado | Mostrar esperado en `X` o rechazar `R`/`Y` si superan el esperado | Protege el arqueo ciego antes de la declaración (`F2`/`Z`) |
| Número de Cierre Z | Usar el `id` de `caja_turno` (`CIERRE Z Nº {turno_id}`) | Secuencia separada solo para turnos cerrados | Un único turno abierto a la vez y sin huecos de numeración artificiales; coincide directo con la base |
| Integridad del cierre en SQLite | Trigger `caja_turno_cierre_valido` en `0008_movimiento_caja.sql` (`BEFORE UPDATE` a `CERRADO`) | Validar solo en Go | Garantiza en la base que `esperado`, `contado` y `diferencia = contado − esperado` siempre sean coherentes y no nulos |
| Tickets en espera al cerrar (para `F6`) | Guardar `pausadas` en `detalle_json` de la auditoría `CIERRE_Z` (en la misma tx) y leerlo con `PausadasAlCerrar` | Agregar columna nueva a `caja_turno` o contar `Pausada` en vivo al reimprimir | Evita salir del modelo 7.2 y congela el número exacto al cerrar aunque después se cobren esos tickets |
| Texto de `Z` en ayuda `H` | Mostrar `"Cierre Z"` hasta T-PC1-25 | Dejar `"Cierre Z (cierre + backup)"` | No prometer en pantalla una función (backup al cierre) que todavía no está implementada |

## Decisión
1. **Migración `backend/migrations/0008_movimiento_caja.sql`.**
   - Crea `movimiento_caja` (`STRICT`) con las columnas del modelo 7.2 (`id`, `turno_id`, `usuario_id`, `tipo` en `RETIRO | PAGO_PROVEEDOR | GASTO | INGRESO`, `proveedor_id`, `monto_centavos` entre `1` y `10000000000`, `concepto` de 1 a 80 caracteres o `NULL`, `fecha_hora`, `created_at`), índice `(turno_id, tipo)`, checks de integridad (`proveedor_id` obligatorio si y solo si `PAGO_PROVEEDOR`; `concepto` obligatorio en `INGRESO`), triggers de solo agregado (`sin_reemplazo`, `sin_update`, `sin_delete`) y `movimiento_caja_turno_abierto`.
   - Agrega el trigger `caja_turno_cierre_valido` sobre `caja_turno` (`BEFORE UPDATE` cuando `OLD.estado = 'ABIERTO'` y `NEW.estado = 'CERRADO'`): exige los tres importes no nulos, `contado_efectivo_centavos` entre `0` y `10000000000` y `diferencia_centavos = contado_efectivo_centavos - esperado_efectivo_centavos` (se admite `esperado_efectivo_centavos < 0`).
2. **Fórmula del esperado (RN-22) y conteo por turno de pago.**
   - `CalcularEsperado` (en `contabilidad/dominio`) suma: fondo fijo + ventas en efectivo (neto de vuelto) + cobros de cuenta corriente en efectivo + ingresos − retiros − pagos a proveedores − gastos + devoluciones en efectivo (negativas en `PAGO`).
   - Las ventas y los totales por medio de `ResumenTurno` se calculan por `PAGO.turno_id` (`estado = 'APROBADO'`, `venta_id IS NOT NULL`, `created_at <= hasta`), no por `venta.turno_id`. Un ticket puesto en espera (`Pausada`) en un turno y cobrado con `Q` en el siguiente cuenta en el turno donde se cobra (CP-45). `GASTO` se contempla en la tabla y en la fórmula, aunque la API no admite cargarlo en esta tarea.
3. **Flujo `F2` / `Z` y protección `esperado_visto`.**
   - `PreviaZ(contado)` (`POST /api/caja/turno/cierre-z/previa`) corre en lectura, valida `0 <= contado <= MaxImporteCentavos` y devuelve resumen, esperado y diferencia sin guardar ni auditar. `F2` cierra al salir; `Z` pasa a confirmación («¿Cerrar la caja? Después hay que abrirla con F.»).
   - `CerrarZ(contado, esperado_visto)` (`POST /api/caja/turno/cierre-z`) ejecuta en **una sola transacción de escritura**: valida contado, exige dispositivo de sesión y turno abierto, verifica ausencia de bloqueos (`ContarBloqueosCierre`: ventas `EnCurso` con ítems activos o `EsperandoPago`, `409 ticket_en_curso`), recalcula `ResumenTurno` y esperado, y si `esperado != esperado_visto` devuelve `ErrEsperadoCambio` (`409 esperado_cambio`) para que el frontend recargue la vista previa sin cerrar. Si coincide, actualiza `caja_turno` a `CERRADO`, audita `CIERRE_Z` (con `pausadas`) y publica `CajaImpresionPedida` (`CIERRE_Z`). Los tickets en `Pausada` no se modifican.
   - El número del Cierre Z es `turno_id` (`CIERRE Z Nº <id>`). El punto de enganche del backup local al confirmar el Z (T-PC1-25) queda señalado en `contabilidad/servicio/cierres.go`, sin ejecutarse todavía.
4. **Cierre X sin esperado y movimientos sin tope.**
   - `CierreX(imprimir, hasta)` (`POST /api/caja/turno/cierre-x`) audita `CIERRE_X` (`{turno_id, hasta, impreso}`) y devuelve el `ResumenTurno` **sin** `esperado`, `contado` ni `diferencia`. Si `imprimir` es verdadero, publica `CajaImpresionPedida` (`CIERRE_X`) con ese mismo `hasta`.
   - `RegistrarMovimiento` (`POST /api/caja/movimientos`) no valida contra el esperado para no revelar el saldo al cajero (arqueo ciego). Un movimiento erróneo se compensa con un movimiento contrario (tabla de solo agregado).
5. **Reimpresión `F6` y tickets en espera congelados.**
   - `GET /api/caja/cierres?limite=10` lista los turnos `CERRADO` más recientes primero. `POST /api/caja/cierres/{turno_id}/reimprimir` funciona con o sin turno abierto, audita `CIERRE_REIMPRESO` y publica `CajaImpresionPedida` (`CIERRE_Z`, `reimpresion: true`).
   - Para un turno cerrado, `ImpresionCierre` toma los importes congelados en `caja_turno` y lee la cantidad de tickets en espera que había al cerrar desde `detalle_json.pausadas` de la auditoría `CIERRE_Z` (`PausadasAlCerrar`).
6. **Outbox, hardware y proveedor.**
   - En una misma transacción de escritura, `RegistrarMovimiento` inserta el movimiento, audita (`RETIRO_CAJA`, `INGRESO_CAJA` o `PAGO_PROVEEDOR`, sin PIN) y publica `CajonAperturaPedida` (`{movimiento_id, dispositivo_id, vence_en}` con ventana de **60 s**) antes de `CajaImpresionPedida` (`{tipo: "MOVIMIENTO", movimiento_id, movimiento_tipo, turno_id, dispositivo_id, vence_en}` con ventana de **120 s**). Tras el commit llama a `Despertar()`.
   - `hardware` reutiliza el manejador de `CajonAperturaPedida` (aceptando `movimiento_id` además de `venta_id`, reintento solo con `ErrNoEnviado`) y suma el manejador `Caja()` para `CajaImpresionPedida` con la misma política de ventana corta (120 s, dedup en memoria por evento, aviso WS con `objeto: "caja"` y mensajes diferenciados para retiro, ingreso, pago a proveedor, Cierre X y Cierre Z Nº N). `FuenteCaja` en `hardware/adaptadores/contabilidad` provee los datos sin acoplar `contabilidad` a formatos ESC/POS.
   - `contabilidad/adaptadores/sqlite` lee `proveedor` (solo lectura) para `ProveedorActivo` y `ListarMovimientosTurno` (`JOIN proveedor`).
   - `hardware/dominio` suma `ComponerMovimiento` (11.1) y `ComponerCierre` (propuesta `0010`), usando singular/plural en el aviso de tickets en espera y «REIMPRESIÓN» centrada y en negrita cuando `Reimpresion == true`.
7. **Pantalla, proveedor rápido y ayuda `H`.**
   - Las teclas `R`, `Alt+I`, `Y`, `F2`, `X`, `Z` y `F6` quedan habilitadas en `ACCIONES_IMPLEMENTADAS` (`frontend/src/teclado/acciones.ts`). `F6` en el modal de cobro en efectivo sigue siendo el billete rápido de `$2.000`. Todos los modales nuevos son tipo `'ignorar'` para el lector de códigos (RN-15) y mueven el foco adentro del diálogo al abrir.
   - En `Y`, **Nuevo proveedor** crea el proveedor vía `POST /api/proveedores` (API existente de `catalogo`) y lo deja seleccionado.
   - La descripción de `cierre_z` en `backend/internal/shared/atajos/catalogo.go` y `testdata/teclado/catalogo.json` pasa a `"Cierre Z"` hasta T-PC1-25.

## Consecuencias
- Quedan 28 archivos golden nuevos en `testdata/escpos/` (`retiro`, `ingreso`, `pago-proveedor`, `cierre-x`, `cierre-z-faltante`, `cierre-z-sobrante`, `cierre-z-reimpresion` en 42 y 48 columnas, `.bin` y `.txt`), manteniendo intactos los 16 golden de T-PC1-17.
- Se agregan seis acciones de auditoría en `contabilidad/servicio.Acciones()` (`RETIRO_CAJA`, `INGRESO_CAJA`, `PAGO_PROVEEDOR`, `CIERRE_X`, `CIERRE_Z`, `CIERRE_REIMPRESO`), todas sin PIN (RN-21).
- Propuestas al documento maestro (sin editarlo): `0009` (ampliar RF-39 para abrir el cajón en `R`, `Alt+I` y `Y`) y `0010` (contenido impreso de los Cierres X y Z y marca «REIMPRESIÓN» en 11.1).
- Cambios en `CLAUDE.md`: **ninguno en esta tarea**; cuando el Dueño apruebe la propuesta `0009`, se actualiza la regla del cajón en `CLAUDE.md` y se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.

### Riesgos aceptados
- **Nombre de proveedor al reimprimir.** Como `contabilidad` lee el nombre de `proveedor` al imprimir o reimprimir, si se renombra un proveedor después de un turno cerrado, una reimpresión `F6` mostrará el nombre vigente. Se acepta como compromiso para evitar duplicar nombres en `movimiento_caja` fuera del modelo 7.2.
- **Doble envío de un movimiento.** Ya no se acepta: ver «Clave por envío» (2026-12-25).
- **Impresión de más tras un reinicio.** Mismo riesgo aceptado de ADR 0018: la deduplicación del manejador `caja` vive en memoria dentro de la ventana de 120 s.

## Clave por envío (2026-12-25, M6 de la auditoría, aprobado por el Dueño)
Bloquear el botón mientras se envía no cubre la respuesta perdida: si el servidor guardaba el movimiento y se caía antes de contestar, el reintento registraba otro. Se usa la regla del ADR 0062:
1. `movimiento_caja.clave_solicitud` (migración `0111_movimiento_caja_clave`): única, de 1 a 100 caracteres ASCII visibles; `NULL` solo en los movimientos anteriores. `POST /api/caja/movimientos` la exige: sin ella, `400` «Falta la clave de la solicitud.».
2. La clave se busca al empezar la transacción, antes de mirar turno y proveedor. **Mismos datos** (tipo, monto, concepto y proveedor): `200` con el primer movimiento, sin otro pulso de cajón ni otro impreso, aunque el turno ya esté cerrado. **Otros datos:** `409 clave_repetida`, sin escribir nada.
3. La pantalla guarda la clave y lo cargado antes de mandar (`lib/movimientoPendiente.ts`, uno por tipo) y los suelta cuando hay respuesta. Sin respuesta avisa «No sabemos si se registró…» y, aunque se cierre la ventana, el próximo envío de ese tipo usa esa clave. Al reabrir no reenvía sola: el movimiento abre el cajón, así que lo confirma la persona.
4. En un pago a proveedor se guarda también el pago de la agenda elegido, con su importe: al saberse que entró, se marca pagado aunque la lista de pendientes no haya cargado. Si se elige otro proveedor, el aviso nombra al del pago sin respuesta y el botón no dice «Reintentar».
5. La columna no está en 7.2 del documento maestro: propuesta `0137`, a la espera del Dueño.

## Cómo se revierte
1. Agregar una migración posterior que elimine `movimiento_caja` y `caja_turno_cierre_valido` (sin editar `0008_movimiento_caja.sql` si ya se aplicó en una base real).
2. En `backend/`: quitar las rutas y handlers de `contabilidad/adaptadores/http/caja.go`, los métodos de movimientos y cierres en `contabilidad/{dominio,servicio,adaptadores/sqlite}`, el manejador `Caja` y `FuenteCaja` en `hardware/`, el cableado en `cmd/server/main.go` y los golden nuevos de `testdata/escpos/`.
3. En `frontend/`: quitar `lib/cajaApi.ts`, `lib/cierre.ts`, `lib/proveedores.ts`, los seis modales/resúmenes de caja, el objeto `'caja'` del store de impresora y volver las 7 acciones a «Próximamente» en `teclado/caja.ts` y `acciones.ts`.
4. Si solo se revierte una propuesta, ajustar `RegistrarMovimiento` para no publicar `CajonAperturaPedida` (si se rechazara `0009`) o el formato en `hardware/dominio/cierre.go` (si cambiara `0010`).
