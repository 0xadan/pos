# Plan — T-PC1-18 Caja: movimientos y cierres

Estado: **borrador**

## Resumen (lo que ve el Dueño)
Con la caja abierta: `R` registra un retiro, `Alt+I` un ingreso (con concepto) e `Y` un pago a proveedor (se elige de la lista o se da de alta ahí mismo con el nombre). Los tres abren el cajón e imprimen un ticket interno. `F2` pide el efectivo contado y muestra esperado y diferencia sin guardar nada. `X` muestra el Cierre X (movimientos y totales, sin el esperado) y lo imprime con `Enter`. `Z` pide el contado, muestra la diferencia, confirma, cierra el turno, imprime el Cierre Z y avisa si quedan tickets en espera (pasan al turno siguiente). `F6` reimprime uno de los últimos Z con la línea "REIMPRESIÓN". Todo sin internet. Se prueba con impresora falsa, golden files y Playwright.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0008_movimiento_caja.sql` | N | `movimiento_caja` (7.2) de solo agregado y trigger de cierre válido sobre `caja_turno` (ver Datos) |
| `backend/migrations/movimiento_caja_test.go` | N | Pruebas de esquema (las escribe qa) |
| `backend/internal/contabilidad/dominio/movimiento.go` | N | `TipoMovimiento` (`RETIRO`, `PAGO_PROVEEDOR`, `GASTO`, `INGRESO`), `MovimientoCaja`, `ValidarMovimiento` (monto 1..`dinero.MaxImporteCentavos`; concepto recortado ≤ 80, obligatorio en `INGRESO`; proveedor obligatorio solo en `PAGO_PROVEEDOR`; `GASTO` no se acepta por API en esta tarea) |
| `…/contabilidad/dominio/cierre.go` | N | `ComponentesEsperado` y `CalcularEsperado` (RN-22, puro); `ResumenTurno` (fondo, ventas por medio, cantidad de ventas, cobros CC en efectivo, ingresos/retiros/pagos/gastos con detalle, devoluciones, esperado); `Diferencia(contado, esperado) = contado − esperado` |
| `…/contabilidad/dominio/clientes.go` | M | `EfectivoEsperadoTurno` suma `IngresosCentavos`, `RetirosCentavos`, `PagosProveedorCentavos`, `GastosCentavos`; el total sale de `CalcularEsperado` |
| `…/contabilidad/dominio/errores.go` | M | `ErrMontoInvalido`, `ErrConceptoInvalido`, `ErrProveedorInvalido` (no existe o de baja), `ErrTicketEnCurso`, `ErrContadoInvalido`, `ErrEsperadoCambio`, `ErrCierreNoExiste` |
| `…/contabilidad/servicio/eventos.go` | N | Nombres y payloads de `CajonAperturaPedida` (mismo nombre que pos/hardware) y `CajaImpresionPedida`; ventanas 60 s / 120 s |
| `…/contabilidad/servicio/movimientos.go` | N | `RegistrarMovimiento`: una tx con turno abierto → validar → proveedor activo → insertar → auditar → publicar pulso y ticket interno; después `Despertar` |
| `…/contabilidad/servicio/cierres.go` | N | `CierreX`, `PreviaZ` (F2 y paso 1 del Z), `CerrarZ`, `ListarCierres`, `ReimprimirCierre`, `ResumenDeTurno` (para la fuente de hardware) |
| `…/contabilidad/servicio/servicio.go` | M | Acciones de auditoría nuevas, métodos nuevos del puerto `Repositorio`, puerto `PublicadorOutbox` inyectado con `ConOutbox(pub)` (no rompe `NuevoConFlags`) |
| `…/contabilidad/adaptadores/sqlite/movimientos.go` | N | `InsertarMovimiento`, `ProveedorActivo` (lectura de `proveedor`, solo lectura, como `producto` en Más usados), `ListarMovimientosTurno` (con nombre del proveedor por JOIN) |
| `…/contabilidad/adaptadores/sqlite/cierres.go` | N | `ResumenTurno(turnoID, hasta)`, `CerrarTurno` (UPDATE a `CERRADO` con los tres importes y `cierre`), `ContarBloqueosCierre` (ventas `EnCurso` con ítems activos o `EsperandoPago`), `ContarPausadas`, `ListarCerrados(limite)` |
| `…/contabilidad/adaptadores/sqlite/clientes.go` | M | `EfectivoEsperadoTurno` reutiliza la suma de movimientos |
| `…/contabilidad/adaptadores/http/caja.go`, `rutas.go` | N/M | Endpoints de movimientos y cierres (ver API) y traducción de errores |
| `…/contabilidad/adaptadores/falso/` | M | Doble del publicador para pruebas de servicio si hace falta |
| `backend/internal/hardware/dominio/interno.go` | N | `DatosMovimiento` y `ComponerMovimiento(d, columnas)`: "RETIRO DE CAJA" / "INGRESO A CAJA" / "PAGO A PROVEEDOR", monto, concepto o proveedor, operador, fecha y hora Buenos Aires (11.1) |
| `…/hardware/dominio/cierre.go` | N | `DatosCierre` y `ComponerCierre(d, columnas)`: contenido de X/Z de la propuesta 0010, "REIMPRESIÓN" si corresponde |
| `…/hardware/dominio/ticket.go` | M | Solo si hace falta exportar dentro del paquete los ayudantes (`dosColumnas`, `encabezadoComercio`, formato de importe y fecha); sin cambiar el ticket de venta (golden actuales intactos) |
| `…/hardware/servicio/puertos.go` | M | Puerto `FuenteCaja` (`DatosMovimiento(ctx, id)`, `DatosCierre(ctx, turnoID, hasta *time.Time)`); `ObjetoCaja = "caja"` |
| `…/hardware/servicio/manejadores.go` | M | Tercer manejador `caja` para `CajaImpresionPedida` con la misma política que el ticket (reintenta dentro de la ventana, dedup en memoria); `pedido` suma `tipo`, `movimiento_id`, `turno_id`, `hasta` (opcionales); mensajes de aviso para objeto `caja` |
| `…/hardware/adaptadores/contabilidad/fuente.go` | N | `FuenteCaja` sobre `contabilidad/servicio` (como `adaptadores/pos/fuente.go`) |
| `…/hardware/hardware.go` | M | `Registrar` suma `CajaImpresionPedida` |
| `backend/cmd/server/main.go` | M | `svcContabilidad.ConOutbox(cola)`, fuente de caja en `hwservicio.Dependencias` |
| `testdata/escpos/*.bin` (+ `testdata/README.md`) | N/M | Golden: retiro, ingreso, pago a proveedor, cierre X, cierre Z con sobrante y con faltante, reimpresión de Z (42 y 48 col.) |
| `frontend/src/lib/cajaApi.ts` | N | Cliente de movimientos, X, previa Z, Z, lista de cierres y reimpresión; importes `*_centavos` |
| `frontend/src/lib/proveedores.ts` | N | `listarActivos()` y `crear(nombre)` sobre la API existente de catálogo |
| `frontend/src/components/ModalMovimientoCaja.svelte` | N | `R` ("Retiro de caja") y `Alt+I` ("Ingreso a caja"): monto y concepto |
| `…/components/ModalPagoProveedor.svelte` | N | `Y` ("Pago a proveedor"): filtro y lista de activos, "Nuevo proveedor" (solo nombre), monto y concepto |
| `…/components/ModalDeclaracion.svelte` | N | `F2` ("Declaración de caja") y `Z` ("Cierre Z"): contado → resumen con esperado y diferencia; en Z, confirmación |
| `…/components/ResumenCierre.svelte` | N | Tabla de totales y detalle, compartida por X y Z |
| `…/components/ModalCierreX.svelte` | N | `X` ("Cierre X"): resumen sin esperado; `Enter` imprime, `Esc` cierra |
| `…/components/ModalReimprimirCierre.svelte` | N | `F6` ("Reimprimir cierre"): últimos 10 Z, flechas y `Enter` |
| `frontend/src/teclado/caja.ts`, `acciones.ts` | M | Decisiones nuevas en Escaneo; `retiro`, `pago_proveedores`, `ingreso_valores`, `declaracion_caja`, `cierre_x`, `cierre_z`, `reimprimir_cierres` en `ACCIONES_IMPLEMENTADAS` |
| `frontend/src/views/CajaPC.svelte` | M | Abre los modales; tras el Z refresca el turno y muestra el aviso de tickets en espera |
| `frontend/src/lib/impresora.ts`, `stores/impresora.svelte.ts`, `components/AvisoImpresora.svelte` | M | Objeto de aviso `caja` |
| `frontend/e2e/caja-cierre.spec.ts` | N | Flujos de punta a punta (los define qa) |
| `docs/decisiones/0019-movimientos-y-cierres-de-caja.md`, `docs/decisiones/README.md` | N/M | ADR |
| `docs/propuestas/0009-cajon-en-movimientos-de-caja.md`, `0010-contenido-cierres-x-z.md`, `README.md` | N/M | Propuestas al maestro |
| `CHANGELOG.md`, `CLAUDE.md` | M | Cambios visibles; línea del cajón (cuando el Dueño apruebe la 0009) |

## Diseño
- **Módulos:** `contabilidad` es dueño de movimientos, esperado, cierres, auditoría y de publicar los eventos; `hardware` compone e imprime; `catalogo` no cambia (la alta rápida usa su API). `pos` no cambia salvo verificar que retomar y cobrar un ticket pausado no exija `venta.turno_id` = turno abierto (CP-45).
- **Proveedor sin importar `catalogo`:** el adaptador SQLite de contabilidad lee `proveedor` (solo lectura) para validar que esté activo y para el nombre en el X/Z, igual que ya lee `producto` para Más usados. `TestContabilidad_NoImportaCatalogo` sigue en verde. El nombre se lee al imprimir (si se renombra, la reimpresión muestra el nombre nuevo; riesgo aceptado).
- **Puertos y adaptadores:** `FuenteCaja` (hardware) con adaptador real sobre contabilidad y doble en pruebas; `PublicadorOutbox` (contabilidad) real = `outbox.Outbox`. Impresora: los adaptadores existentes (`usblp` / `FakeImpresora`).
- **Datos — migración `0008_movimiento_caja.sql`:**
  - `movimiento_caja` con las columnas de 7.2 (`id`, `turno_id` NOT NULL, `usuario_id` NOT NULL, `tipo` CHECK en los 4 valores, `proveedor_id` NULL, `monto_centavos` CHECK 1..10000000000, `concepto` NULL con largo ≤ 80, `fecha_hora`) + `created_at` (regla de 7.2 para registros). CHECK: `proveedor_id` NOT NULL si y solo si `PAGO_PROVEEDOR`; `concepto` NOT NULL en `INGRESO`. `STRICT`. Índice `(turno_id, tipo)`.
  - Triggers: `sin_reemplazo`, `sin_update`, `sin_delete` (solo agregado) y `movimiento_caja_turno_abierto` (BEFORE INSERT: rechaza si el turno no está `ABIERTO`).
  - `caja_turno` **no suma columnas**: las de cierre ya existen (0005) y la 0005 no se edita. Se agrega el trigger `caja_turno_cierre_valido` (BEFORE UPDATE a `CERRADO`): exige los tres importes no nulos, `contado` en 0..máximo y `diferencia = contado − esperado`.
  - Sin columnas fuera de 7.2 → no requiere ADR de datos. El número del Cierre Z es el `id` del turno.
- **Estados (7.4):** ninguna transición de venta, intento de cobro ni comprobante. `CAJA_TURNO` `ABIERTO → CERRADO` (ya previsto en 0005).
- **Esperado (RN-22):** fondo + efectivo de ventas (neto de vuelto) + cobros CC en efectivo + ingresos − retiros − pagos a proveedores − gastos + devoluciones (ya negativas en `PAGO`, como hoy). Todo por `PAGO.turno_id` y `movimiento_caja.turno_id` (un ticket pausado cuenta en el turno donde se cobró). Cálculo en el dominio, sumas en SQL.
- **Movimientos (`R`, `Alt+I`, `Y`):** una tx de escritura: `ExigirTurnoAbierto` → `ValidarMovimiento` → proveedor activo (si `Y`) → operador (`DuenoConPIN`, como hoy) → `InsertarMovimiento` → auditoría → `CajonAperturaPedida` (`vence_en` = ahora + 60 s) → `CajaImpresionPedida` tipo `MOVIMIENTO` (`vence_en` = ahora + 120 s). Commit y `Despertar`. Sin tope contra el esperado (no rompe el arqueo ciego).
- **Cierre X:** `CierreX(imprimir, hasta)` lee `ResumenTurno(turno, hasta)` en una tx de escritura (para auditar), audita `CIERRE_X` con `{turno_id, hasta, impreso}` y, si `imprimir`, publica `CajaImpresionPedida` tipo `CIERRE_X` con ese `hasta` (la impresión coincide con lo que se vio). La respuesta **no** trae esperado ni diferencia.
- **F2 / previa Z:** `PreviaZ(contado)` en lectura: valida contado (0..máximo), devuelve resumen + esperado + diferencia. No guarda ni audita (F2 no está en RN-21).
- **Cierre Z:** `CerrarZ(contado, esperado_visto)` en **una** tx de escritura: turno abierto → sin venta `EnCurso` con ítems ni `EsperandoPago` (`ErrTicketEnCurso`) → resumen y esperado → si `esperado_visto` ≠ esperado, `ErrEsperadoCambio` (409, se vuelve a mostrar) → `UPDATE` a `CERRADO` con esperado, contado, diferencia y `cierre` → auditoría `CIERRE_Z` `{turno_id, esperado, contado, diferencia, pausadas}` → `CajaImpresionPedida` tipo `CIERRE_Z` (siempre). Devuelve resumen y `tickets_en_espera`. Punto de enganche del backup (T-PC1-25) documentado en el servicio, sin implementar. Las ventas `Pausada` no se tocan.
- **F6:** `ListarCierres(10)` (turnos `CERRADO`, más reciente primero) y `ReimprimirCierre(turno)`: audita `CIERRE_REIMPRESO` y publica tipo `CIERRE_Z` con `reimpresion = true` y `vence_en` = ahora + 120 s. Anda sin turno abierto. El Z impreso usa los importes congelados en `caja_turno`; el detalle se relee (un turno cerrado ya no recibe pagos ni movimientos).
- **Auditoría RN-21 (sin PIN):** `RETIRO_CAJA`, `INGRESO_CAJA`, `PAGO_PROVEEDOR` (entidad `movimiento_caja`), `CIERRE_X`, `CIERRE_Z`, `CIERRE_REIMPRESO` (entidad `caja_turno`), en la misma tx que el efecto. Se suman a `contabilidad/servicio.Acciones()`.
- **Outbox:** contabilidad publica en la tx del movimiento/cierre; nunca imprime dentro. `CajonAperturaPedida` reutiliza el manejador existente (payload con `movimiento_id` en lugar de `venta_id`; pulso solo con `ErrNoEnviado`, 60 s). `CajaImpresionPedida` = `{tipo, movimiento_id?, turno_id, hasta?, reimpresion, dispositivo_id, vence_en}`; el manejador `caja` arma los bytes con `FuenteCaja` y aplica la ventana de 120 s y la dedup en memoria de ADR 0018 (al menos una vez; riesgo aceptado: tras un reinicio puede salir un impreso de más). Payload ilegible o sin `vence_en`: descarta con Warn, nunca `ERROR`. Una prueba fija que los nombres de evento coinciden entre pos, contabilidad y hardware.
- **Avisos (WS `impresora`, objeto `caja`):** "No se imprimió el retiro. Revisá la impresora." (ídem ingreso / pago a proveedor / Cierre X); "No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir." El cajón usa los avisos que ya existen.
- **API** (bajo `ProtegerOrigen` + `sesion.Exigir`; errores `{"error":{codigo,mensaje}}`; fechas UTC):
  - `POST /api/caja/movimientos` `{tipo, monto_centavos, concepto?, proveedor_id?}` → `201 {id, tipo, monto_centavos, concepto, proveedor_id, proveedor_nombre, fecha_hora}`; sin turno `409 sin_turno`; datos `400`; proveedor inexistente o de baja `400`.
  - `POST /api/caja/turno/cierre-x` `{imprimir, hasta?}` → `200 {turno_id, hasta, resumen}` (sin esperado).
  - `POST /api/caja/turno/cierre-z/previa` `{contado_efectivo_centavos}` → `200 {resumen, esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos}`.
  - `POST /api/caja/turno/cierre-z` `{contado_efectivo_centavos, esperado_visto_centavos}` → `200 {turno_id, resumen, esperado…, contado…, diferencia…, cierre, tickets_en_espera}`; ticket en curso `409 ticket_en_curso`; esperado distinto `409 esperado_cambio`.
  - `GET /api/caja/cierres?limite=10` → `200 [{turno_id, apertura, cierre, diferencia_centavos}]`.
  - `POST /api/caja/cierres/{turno_id}/reimprimir` → `202`; inexistente o abierto `404`.
  - `GET /api/caja/turno/efectivo-esperado` sigue igual (ahora con movimientos); la caja no lo muestra.
- **Frontend:**
  - Escaneo, turno abierto: `R`, `Alt+I`, `Y`, `F2`, `X`, `Z` abren su modal; con ticket en curso se pueden usar (no lo tocan), salvo `Z`, que avisa "Cobrá, cancelá o poné en espera el ticket antes de cerrar." (el backend también lo rechaza). `F6` anda con o sin turno. Sin turno, las demás siguen el comportamiento actual. En el modal de efectivo `F6` sigue siendo el billete de $2.000.
  - Los modales nuevos no tienen campo de código: una lectura del lector se ignora con sonido de error (RN-15, mecanismo existente de "los demás modales").
  - `Z`: paso 1 contado → paso 2 resumen con esperado y "Sobrante $…" / "Faltante $…" / "Sin diferencia" → `Enter` confirma ("¿Cerrar la caja? Después hay que abrirla con F.") → aviso "Hay N tickets en espera. Pasan al turno siguiente." si N > 0. Ningún texto promete backup.
  - Ayuda `H`: las 7 acciones habilitadas; `G` sigue deshabilitada.
  - Pago a proveedor: "Nuevo proveedor" hace `POST /api/proveedores {nombre}` y lo deja elegido; un nombre repetido muestra el mensaje del backend.
- **Riesgos de alternativas descartadas:** payload con el resumen completo (acopla formatos y engorda el outbox); `F2` guardado en tabla nueva (Dueño: no guarda); que hardware lea las tablas de caja directo (rompe el módulo); puerto nuevo de proveedores entre módulos (ya hay precedente de lectura en el adaptador); clave idempotente por movimiento (columna fuera de 7.2; se cubre con el bloqueo `enviando` del frontend).

## Supuestos para confirmar
Preguntas no bloqueantes de `01-analisis.md`, resueltas con su recomendación:
1. (4) El Cierre X **no** muestra esperado ni diferencia; aparecen recién en F2/Z después de declarar. El escenario HU-18 verifica el esperado por API/servicio.
2. (6) `Z` con ticket en curso con ítems o con cobro abierto se rechaza: "Cobrá, cancelá o poné en espera el ticket antes de cerrar." Un ticket en curso vacío no bloquea.
3. (7) `R`: concepto opcional. `Y`: proveedor obligatorio y concepto opcional. `Alt+I`: concepto obligatorio (RF-69). Largo máximo 80.
4. (8) No se valida que el retiro o el pago superen el esperado (solo monto > 0 y tope).
5. (9) Ticket interno y Cierre Z siempre se imprimen; el X al apretar `Enter`; no siguen `impresion_modo`. Fallas: ventana corta de 120 s y aviso (ADR 0018).
6. (10) `F6` lista los últimos 10 Z, el más reciente primero; reimprime con "REIMPRESIÓN"; anda sin turno.
7. (11) Un movimiento mal cargado se corrige con uno contrario y concepto "Corrección"; no hay anulación.
8. (12) Una venta cuenta en el turno donde se cobró (por sus pagos).
9. (13) `F2` pide un solo importe de efectivo contado (sin grilla de billetes).
10. (14) Diferencia = contado − esperado: positivo "Sobrante", negativo "Faltante".
11. (15) La tabla acepta `GASTO` y la fórmula lo resta; en esta tarea no hay forma de cargarlo (la API lo rechaza).
12. (16) `R`, `Y`, `Alt+I`, `X` y `F2` andan con un ticket en curso sin tocarlo.
13. (17) Textos: los de la recomendación a) del hueco 17.
14. (Nuevo) Cada X consultado o impreso queda auditado como `CIERRE_X` (`impreso` en el detalle).
15. (Nuevo) El número del Cierre Z es el número de turno.

## Plan de pruebas
Datos de referencia (los del documento, para que el Dueño los reconozca):
- **HU-18:** fondo $20.000 + `Alt+I` $10.000 "Cambio del banco" → esperado $30.000.
- **HU-20:** "Distribuidora Sur", `Y` $40.000 → el esperado baja $40.000.
- **HU-06 (parcial):** `R` $50.000 → el esperado baja $50.000 al Z.
- **Z con diferencia (turno "completo"):** fondo $50.000; venta en efectivo de $1.700 pagada con $2.000 (vuelto $300); venta fiado de $2.500; cobro de cuenta corriente en efectivo de $3.000; `Alt+I` $10.000; `R` $5.000; `Y` $40.000 → esperado **$19.700** (= 50.000 + 1.700 + 3.000 + 10.000 − 5.000 − 40.000; el fiado no suma). Contado $19.500 → diferencia **−$200 (Faltante)**; contado $19.800 → **+$100 (Sobrante)**; contado $19.700 → "Sin diferencia".

Todas las pruebas usan reloj falso, `t.TempDir()`, `FakeImpresora` y adaptadores falsos; ninguna toca ARCA, MP ni `/dev/epson-pos`.

### Tanda 1 — Datos y dominio
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestMovimientoCaja_Esquema_ColumnasYChecks` | integración SQLite (migración) | 7.2, RN-22 | `backend/migrations/movimiento_caja_test.go` (N) |
| `TestMovimientoCaja_Checks_MontoTipoProveedorConcepto`: monto 0 y > 10.000.000.000 fallan; 1 y el tope pasan; tipo fuera de los 4 falla; `PAGO_PROVEEDOR` sin proveedor falla y `RETIRO` con proveedor falla; `INGRESO` sin concepto falla; concepto de 81 caracteres falla | integración SQLite | RF-50, RF-69, HU-20 | ídem |
| `TestMovimientoCaja_SoloAgregado`: `UPDATE`, `DELETE` e `INSERT OR REPLACE` rechazados | integración SQLite | regla de solo agregado | ídem |
| `TestMovimientoCaja_TurnoCerrado_RechazaInsert` (y turno inexistente) | integración SQLite | RF-20 | ídem |
| `TestCajaTurno_CierreValido`: pasar a `CERRADO` sin alguno de los tres importes falla; `diferencia ≠ contado − esperado` falla; contado negativo falla; esperado negativo con diferencia correcta pasa; `CERRADO` sigue siendo final (trigger de la 0005) | integración SQLite | RF-20, RN-22 | ídem |
| `TestMigraciones_0008_SobreBaseExistente`: base con 0001–0007 y un turno abierto con pagos → aplica la 0008 sin tocar datos | integración SQLite | migraciones solo hacia adelante | ídem |
| `TestValidarMovimiento` (tabla): monto 0, −1, 1, tope, tope+1; concepto con espacios se recorta; vacío en `INGRESO` → `ErrConceptoInvalido`; vacío en `RETIRO` y `PAGO_PROVEEDOR` OK; 80 vs 81 caracteres (con acentos y ñ: cuenta runas, no bytes); `PAGO_PROVEEDOR` sin proveedor → `ErrProveedorInvalido`; `GASTO` rechazado por la validación de entrada | tabla Go | RF-50, RF-69, HU-20, supuestos 3 y 11 | `backend/internal/contabilidad/dominio/movimiento_test.go` (N) |
| `TestCalcularEsperado_RN22` (tabla): solo fondo; HU-18 (20.000 + 10.000 = 30.000); HU-20 (−40.000); HU-06 (−50.000); turno completo = 19.700; gasto resta; devolución en efectivo (negativa en `PAGO`) resta; resultado negativo admitido (retiro mayor al esperado, supuesto 4); todo en cero | tabla Go | RN-22, CP-15 (retiro), @PC-1 HU-18, HU-20, HU-06 (parcial) | `backend/internal/contabilidad/dominio/cierre_test.go` (N) |
| `TestDiferencia_ContadoMenosEsperado` (tabla): −200 Faltante, +100 Sobrante, 0 Sin diferencia, esperado negativo | tabla Go | RF-20, supuesto 10 | ídem |
| `TestEfectivoEsperadoTurno_SumaMovimientos` (las 4 componentes nuevas entran al total vía `CalcularEsperado`) | tabla Go | RN-22 | `backend/internal/contabilidad/dominio/clientes_test.go` (M) |
| `TestComponerMovimiento` (tabla): "RETIRO DE CAJA", "INGRESO A CAJA", "PAGO A PROVEEDOR"; monto; concepto o proveedor; operador; fecha y hora en Buenos Aires desde UTC (cruce de medianoche 02:30 UTC → 23:30 del día anterior); concepto vacío no imprime su línea; corte final; sin `ESC p` en los bytes | tabla Go | 11.1, RF-50, RF-69 | `backend/internal/hardware/dominio/interno_test.go` (N) |
| `TestComponerCierre` (tabla): X sin esperado, contado ni diferencia; Z con esperado, contado, diferencia con "Sobrante"/"Faltante"/"Sin diferencia"; detalle de cada movimiento con concepto o proveedor; "Hay N tickets en espera" solo si N > 0; "CIERRE Z Nº 12" = id del turno; "REIMPRESIÓN" solo en la reimpresión; líneas largas se cortan a 42/48 sin pasarse | tabla Go | propuesta 0010, RF-20, CP-45 (aviso impreso) | `backend/internal/hardware/dominio/cierre_test.go` (N) |
| `TestGolden_Escpos` (casos nuevos): `retiro`, `ingreso` ("Cambio del banco"), `pago-proveedor` ("Distribuidora Sur"), `cierre-x`, `cierre-z-faltante` (turno completo, contado 19.500), `cierre-z-sobrante`, `cierre-z-reimpresion`, cada uno en 42 y 48 columnas; acentos y ñ por PC858. Los golden de T-PC1-17 no cambian (byte a byte) | golden ESC/POS | 11.1, propuesta 0010, CLAUDE.md (PC858) | `backend/internal/hardware/dominio/golden_test.go` (M) + `testdata/escpos/*.bin/.txt` (N) |

### Tanda 2 — Integración
Repositorio y servicio con SQLite real en `t.TempDir()`, outbox real y publicador/impresora falsos.

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestRepositorio_InsertarYListarMovimientos_ConNombreProveedor` | integración SQLite | HU-20, RF-20 | `backend/internal/contabilidad/adaptadores/sqlite/movimientos_test.go` (N) |
| `TestRepositorio_ProveedorActivo`: activo OK; de baja e inexistente → `ErrProveedorInvalido` | integración SQLite | HU-20 | ídem |
| `TestRepositorio_ResumenTurno_SumaPorPagoTurnoID`: venta pausada en el turno 1 y cobrada en el 2 cuenta en el 2 (por `PAGO.turno_id`, no por `venta.turno_id`); el fiado va a "ventas por medio" y no al esperado; `hasta` deja afuera lo posterior | integración SQLite | RN-22, supuesto 8, CP-45 | `backend/internal/contabilidad/adaptadores/sqlite/cierres_test.go` (N) |
| `TestRepositorio_ContarBloqueosCierre`: `EnCurso` con ítems activos o `EsperandoPago` bloquean; `EnCurso` vacío (o con ítems anulados) y `Pausada` no | integración SQLite | supuesto 2 | ídem |
| `TestRepositorio_ListarCerrados`: más reciente primero, límite 10, no incluye el abierto | integración SQLite | supuesto 6 | ídem |
| `TestMovimiento_Retiro_DescuentaDelEsperado_CP15` (R $50.000, @PC-1 HU-06 parcial) | integración (servicio) | CP-15 (retiro), RF-50, HU-06 | `backend/internal/contabilidad/servicio/movimientos_test.go` (N) |
| `TestMovimiento_IngresoDeValores_HU18`: fondo 20.000 + `Alt+I` 10.000 → `EfectivoEsperadoTurno` = 30.000 y el movimiento figura en `CierreX` con su concepto | integración (servicio) | @PC-1 HU-18 "Ingreso de valores", RF-69, RN-22 | ídem |
| `TestMovimiento_PagoProveedor_HU20`: alta de "Distribuidora Sur" por el repositorio de catálogo → `Y` 40.000 → esperado baja 40.000 y el X muestra el pago con el nombre del proveedor; proveedor de baja → `ErrProveedorInvalido` sin insertar nada | integración (servicio) | @PC-1 HU-20, RN-22 | ídem |
| `TestMovimiento_SinTurno_Rechaza` (y no deja auditoría, ni outbox, ni fila) | integración (servicio) | RF-20 | ídem |
| `TestMovimiento_PulsoCajonYTicketInterno` (tabla R / Y / Alt+I): en la misma tx quedan `CajonAperturaPedida` con `movimiento_id` y `vence_en` = ahora + 60 s, y `CajaImpresionPedida` tipo `MOVIMIENTO` con `vence_en` = ahora + 120 s; después `Despertar` | integración (servicio) | propuesta 0009 (RF-39), RN-13, ADR 0018 | ídem |
| `TestMovimiento_Atomicidad`: si la auditoría o el outbox fallan, no queda movimiento ni evento (rollback) | integración (servicio) | outbox, RN-21 | ídem |
| `TestMovimiento_SuperaEsperado_SeAcepta` (no revela el esperado en el error) | integración (servicio) | supuesto 4, arqueo ciego | ídem |
| `TestAuditoria_SinPIN_SeisAcciones` (tabla): `RETIRO_CAJA`, `INGRESO_CAJA`, `PAGO_PROVEEDOR` (entidad `movimiento_caja`), `CIERRE_X`, `CIERRE_Z`, `CIERRE_REIMPRESO` (entidad `caja_turno`); cada una deja una fila en `log_auditoria` con usuario, sin autorizante ni PIN pedido, con el detalle del plan; `PreviaZ` (F2) no audita; las 6 están en `Acciones()` | integración (servicio) | RN-21 | `backend/internal/contabilidad/servicio/auditoria_caja_test.go` (N) + `servicio_test.go` (M, `Acciones()`) |
| `TestCierreX_SinEsperado_ConDetalle`: el resumen no trae esperado ni diferencia; con `imprimir` publica `CajaImpresionPedida` tipo `CIERRE_X` con el mismo `hasta`; sin `imprimir` no publica; ninguno publica pulso | integración (servicio) | RF-20, supuestos 1 y 14 | `backend/internal/contabilidad/servicio/cierres_test.go` (N) |
| `TestPreviaZ_NoGuardaNiAudita` (F2): devuelve esperado y diferencia; el turno sigue `ABIERTO` con columnas de cierre `NULL`; contado −1 o > tope → `ErrContadoInvalido` | integración (servicio) | RF-20, decisión del Dueño (F2 no guarda) | ídem |
| `TestCierreZ_ConDiferenciaCalculada`: turno completo; contado 19.500 → `CAJA_TURNO` `CERRADO` con esperado 1.970.000, contado 1.950.000, diferencia −20.000 centavos y `cierre` del reloj falso; audita `CIERRE_Z`; publica `CIERRE_Z` sin pulso; también el caso sobrante | integración (servicio) | criterio "Z con diferencia calculada", RN-22, RF-20, RN-21 | ídem |
| `TestCierreZ_EsperadoCambio_409`: `PreviaZ` → cobro en efectivo de $1.700 → `CerrarZ` con el esperado viejo → `ErrEsperadoCambio`; el turno sigue `ABIERTO`, sin auditoría ni outbox; reintento con el nuevo esperado cierra | integración (servicio) | ADR 0019 (`esperado_visto`), carrera Z vs. cobro | ídem |
| `TestCierreZ_TicketEnCurso_Rechaza` (con ítems y con cobro abierto → `ErrTicketEnCurso`); ticket en curso vacío no bloquea | integración (servicio) | supuesto 2 | ídem |
| `TestCierreZ_ConTicketsEnEspera_CP45`: 1 ticket pausado → el Z devuelve `tickets_en_espera = 1`, la venta queda `Pausada` intacta y el detalle de auditoría lleva `pausadas = 1` | integración (servicio) | CP-45, RF-20 | ídem |
| `TestCierreZ_SinTurno_Rechaza` y `TestCierreZ_Doble`: el segundo Z sobre el mismo turno falla sin tocar nada | integración (servicio) | RF-20 | ídem |
| `TestReimprimirCierre_F6`: lista los últimos 10 Z; reimprime sin turno abierto; publica `CIERRE_Z` con `reimpresion = true` y `vence_en` = ahora + 120 s; audita `CIERRE_REIMPRESO`; turno abierto o inexistente → `ErrCierreNoExiste`; los importes vienen de lo congelado en `caja_turno` | integración (servicio) | supuesto 6, RN-21 | ídem |
| `TestEspera_CobrarPausadaDeTurnoAnterior_CP45`: pausar en el turno 1 → Z → `F` turno 2 → `ListarPausadas` la devuelve → retomar → cobrar en efectivo: OK; `venta.turno_id` = 1, `PAGO.turno_id` = 2; el esperado del turno 2 la incluye y el Z del turno 1 no | integración (servicio pos + contabilidad) | CP-45, RF-20, supuesto 8 | `backend/internal/pos/servicio/espera_test.go` (M) |
| `TestCaja_Manejador_Imprime` (tabla `MOVIMIENTO`, `CIERRE_X`, `CIERRE_Z`, reimpresión): arma los bytes con una `FuenteCaja` falsa y coinciden con el golden | integración (hardware) | 11.1, propuesta 0010 | `backend/internal/hardware/servicio/manejadores_test.go` (M) |
| `TestCaja_Ventana`: falla → reintenta dentro de 120 s; vencida → descarta y avisa con objeto `caja` ("No se imprimió el retiro. Revisá la impresora." / "No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir."); payload ilegible o sin `vence_en` → descarta con Warn, nunca `ERROR` | integración (hardware) | RN-13, ADR 0018 | ídem |
| `TestCaja_Idempotencia`: el mismo evento entregado dos veces imprime una sola vez (dedup en memoria) | integración (hardware) | outbox (al menos una vez), idempotencia | ídem |
| `TestCajon_PayloadMovimiento`: el manejador existente acepta `movimiento_id` en lugar de `venta_id`; pulso solo con `ErrNoEnviado` y descarte a los 60 s; una escritura parcial no reintenta | integración (hardware) | propuesta 0009, RF-39, ADR 0018 | ídem (M, junto a `TestCajon_Ventana`) |
| `TestEventos_NombresCoinciden_PosContabilidadHardware` | tabla Go | ADR 0019 | `backend/internal/hardware/hardware_test.go` (M) |
| `TestFuenteCaja_DatosMovimientoYCierre` (adaptador sobre contabilidad, SQLite real) | integración SQLite | 11.1, HU-20 (nombre del proveedor) | `backend/internal/hardware/adaptadores/contabilidad/fuente_test.go` (N) |
| `TestHTTP_Movimientos`: `201` con cuerpo; sin turno `409 sin_turno`; monto/concepto `400`; proveedor de baja `400`; `GASTO` `400`; sin sesión o con origen ajeno rechazado | integración HTTP (`httptest`) | RF-50, RF-69, HU-20 | `backend/internal/contabilidad/adaptadores/http/caja_test.go` (N) |
| `TestHTTP_Cierres`: `cierre-x` sin claves `esperado*`/`diferencia*`; `previa` `200`; `cierre-z` `200`, `409 ticket_en_curso`, `409 esperado_cambio`; `GET /api/caja/cierres`; `reimprimir` `202` / `404`; `GET /api/caja/turno` sigue sin esperado | integración HTTP | RF-20, ADR 0016/0019 | ídem |
| `TestCajaCierre_PuntaAPunta`: servidor armado como `main.go` con `FakeImpresora` → `R` deja en `impresora-falsa.bin` el pulso `ESC p` + el ticket interno; `Z` agrega el cierre sin pulso; `F6` agrega la reimpresión | integración (proceso, `cmd/server`) | propuesta 0009, 11.1, RN-21 | `backend/cmd/server/cierre_test.go` (N) |
| `TestCajaCierre_ReinicioConOutboxPendiente`: movimiento confirmado y proceso detenido antes de imprimir → al rearrancar dentro de la ventana se imprime una vez; fuera de la ventana se descarta con aviso | integración (proceso) | outbox, ADR 0018 | ídem |
| `TestCajaCierre_SinInternet` (sin red externa: ningún dial fuera de 127.0.0.1) | integración (proceso) | RNF-03 | ídem |
| `TestContabilidad_NoImportaCatalogo` (existente, debe seguir en verde) | arquitectura | hexagonal | sin cambios |

### Tanda 3 — Pantalla
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| Decisiones en Escaneo con turno: `R`, `Alt+I`, `Y`, `F2`, `X`, `Z` abren su modal; con ticket en curso también, salvo `Z` → "Cobrá, cancelá o poné en espera el ticket antes de cerrar."; `F6` anda con y sin turno; sin turno las demás siguen como hoy; en el modal de efectivo `F6` sigue siendo billete $2.000; en Búsqueda `r`, `y`, `x`, `z` escriben | Vitest | Sección 5, RN-15, supuestos 2 y 12 | `frontend/src/teclado/caja.test.ts` (M) |
| Lectura del lector en los modales nuevos (R, Y, Alt+I, F2, X, Z, F6) → ignorada con sonido de error "Cerrá esta ventana antes de escanear." | Vitest | RN-15 | `frontend/src/teclado/modos.test.ts` o `lector.test.ts` (M) |
| Ayuda `H`: las 7 acciones en `ACCIONES_IMPLEMENTADAS` y habilitadas; `G` sigue deshabilitada | Vitest | Sección 5, CLAUDE.md (ayuda) | `frontend/src/teclado/mapa.test.ts` (M) |
| Cliente de caja: cuerpos y rutas con `*_centavos`; traduce `409 esperado_cambio` y `409 ticket_en_curso`; texto de la diferencia: −20.000 → "Faltante $200", 10.000 → "Sobrante $100", 0 → "Sin diferencia" (función pura exportada, ver nota) | Vitest | RF-20, supuesto 10 | `frontend/src/lib/cajaApi.test.ts` (N) |
| Proveedores: `listarActivos()` y `crear(nombre)`; nombre repetido devuelve el mensaje del backend | Vitest | HU-20 | `frontend/src/lib/proveedores.test.ts` (N) |
| Aviso de impresora con objeto `caja` (mensaje y que no bloquea) | Vitest | RN-13, ADR 0018 | `frontend/src/stores/impresora.svelte.test.ts` (M) |
| `cierre: @PC-1 HU-18 ingreso de valores con Alt+I y figura en el Cierre X` (F $20.000 → Alt+I $10.000 "Cambio del banco" → X muestra el movimiento y no muestra "esperado"; F2 con 30.000 → "Sin diferencia") | Playwright | @PC-1 HU-18, supuesto 1 | `frontend/e2e/caja-cierre.spec.ts` (N) |
| `cierre: @PC-1 HU-20 alta rápida de Distribuidora Sur en Y y pago de $40.000` (el X muestra el proveedor; F2 refleja la baja) | Playwright | @PC-1 HU-20 | ídem |
| `cierre: CP-15 retiro con R descuenta del arqueo` (+ HU-06 parcial: R → F2 → Z) | Playwright | CP-15 (retiro), HU-06 parcial | ídem |
| `cierre: Z con diferencia calculada` (turno completo; contado $19.500 → "Faltante $200" → Enter → "¿Cerrar la caja? Después hay que abrirla con F." → la caja pide `F`; ningún texto menciona backup) | Playwright | criterio "Z con diferencia calculada" | ídem |
| `cierre: CP-45 ticket en espera pasa al turno siguiente y se cobra` (F3 → Z avisa "Hay 1 tickets en espera. Pasan al turno siguiente." → F → Q → retomar → cobrar en efectivo) | Playwright | CP-45, RF-20 | ídem |
| `cierre: Z con ticket en curso avisa y no cierra` | Playwright | supuesto 2 | ídem |
| `cierre: esperado cambiado entre F2 y Enter vuelve a mostrar el resumen` (cobro por API entre los dos pasos → 409 → resumen actualizado, el Z no se cierra hasta confirmar de nuevo) | Playwright | ADR 0019 | ídem |
| `cierre: F6 reimprime el último Z sin turno abierto` (el archivo de la impresora falsa crece) | Playwright | supuesto 6 | ídem |
| `cierre: RN-15 lector ignorado en los modales de caja y Esc vuelve a Escaneo sin tocar el ticket` | Playwright | RN-15, supuesto 12 | ídem |
| `cierre: sin peticiones externas` (todo el flujo con la red externa bloqueada) | Playwright | RNF-03 | ídem |

Notas para el arquitecto/orquestador:
- El texto "Sobrante/Faltante/Sin diferencia" del frontend conviene sacarlo a una función pura (en `cajaApi.ts` o un `lib/cierre.ts`) para probarlo con Vitest; el plan de archivos no la nombra.
- El orden de los dos eventos del movimiento (pulso antes que ticket, como en `pos`) se fija en `TestMovimiento_PulsoCajonYTicketInterno`; si el diseño prefiere otro orden, avisar antes de F3.
- "Hay 1 tickets en espera" (texto del hueco 17 con N = 1) queda feo; si el Dueño quiere singular, se ajusta la prueba.

### Comandos de verificación y criterio manual
Comandos (por tanda, después la suite completa):
- Tanda 1: `cd backend && go test ./migrations/... ./internal/contabilidad/dominio/... ./internal/hardware/dominio/...`
- Tanda 2: `cd backend && go test ./internal/contabilidad/... ./internal/hardware/... ./internal/pos/servicio/... ./cmd/server/...`
- Tanda 3: `cd frontend && pnpm vitest run src/teclado src/lib/cajaApi.test.ts src/lib/proveedores.test.ts src/stores/impresora.svelte.test.ts` y `pnpm exec playwright test e2e/caja-cierre.spec.ts`
- Cierre: `make test`, `make lint`, `make test-e2e`; `git diff --stat testdata/escpos/` solo muestra archivos nuevos (los golden de T-PC1-17 intactos).

Criterio manual para el Dueño (con `make dev`, impresora falsa):
1. `F` con $20.000; `Alt+I` $10.000 "Cambio del banco"; `F2` con $30.000 → "Sin diferencia".
2. `Y` → "Nuevo proveedor" "Distribuidora Sur" → $40.000; `X`: aparece el pago con el proveedor y **no** aparece el esperado; `Enter` imprime.
3. `R` $5.000; cada uno de los tres movimientos hace crecer `impresora-falsa.bin` (pulso + ticket interno).
4. Vender $1.700 en efectivo con $2.000; poner otro ticket en espera con `F3`.
5. `Z` con un contado menor al que corresponde: ver "Faltante $…", confirmar, ver el aviso de 1 ticket en espera; la caja pide `F`.
6. `F` de nuevo, `Q`, retomar el ticket y cobrarlo en efectivo.
7. `F6` → reimprimir el Z anterior: sale con "REIMPRESIÓN".
8. Con la red desconectada, repetir `R` y `X`: funcionan igual.
- [Persona]: ninguna propia (la impresión real de estos formatos puede sumarse a la [Persona] pendiente de T-PC1-17).

## Verificación
- `make test`, `make lint`, `make test-e2e`.
- Manual con `make dev`: abrir con `F` $20.000; `Alt+I` $10.000 "Cambio del banco"; `Y` con "Distribuidora Sur" nuevo, $40.000; `R` $5.000; vender en efectivo con vuelto; `X` y `Enter`; `F2`; `Z` con un contado distinto; ver crecer `impresora-falsa.bin` y la diferencia; dejar un ticket en espera, cerrar, abrir y retomarlo con `Q`; `F6`.
- [Persona]: ninguna propia (la impresión real de estos formatos puede sumarse a la [Persona] pendiente de T-PC1-17).

## Decisiones
- ADR 0019 (movimientos y cierres de caja): flujo F2/Z sin guardar hasta confirmar, `esperado_visto`, eventos `CajaImpresionPedida` y reutilización de `CajonAperturaPedida`, lectura de `proveedor` desde contabilidad, X sin esperado, número de Z = turno, trigger de cierre válido.
- Propuestas al documento maestro (no se edita el maestro):
  - 0009: RF-39 — el pulso también sale con retiro (`R`), ingreso (`Alt+I`) y pago a proveedor (`Y`), además del cobro con efectivo y `G`. Al aprobarse, actualizar la línea del cajón en `CLAUDE.md`.
  - 0010: 11.1 — contenido de los Cierres X y Z (encabezado, "CIERRE X" / "CIERRE Z Nº", apertura y cierre, operador, fondo, ventas por medio y cantidad, cobros CC, ingresos/retiros/pagos con concepto o proveedor, devoluciones; en Z esperado, contado, diferencia y tickets en espera; X sin esperado) y la línea "REIMPRESIÓN" en la reimpresión de cierres.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos (outbox y suma de `PAGO` en el esperado), revisor-seguridad (`cmd/server` y auditoría), revisor-caja.

## Fuera de alcance
Backup al Z (T-PC1-25); `G` y devoluciones/señas/envases (T-PC1-19); aumento, historial y etiquetas de HU-06 (T-PC1-20); ABM de proveedores y compras (T-PC1-21); informes `Alt+Z`/`Alt+T` (T-PC1-22); arqueo por cuenta y lote, medios Manual (T-PC1-23); merma (T-PC5-07); usuario Cajero (T-PC4-02); avisos de salud y WhatsApp en el Z (PC-4); agenda de pagos (T-PC6-03); carga de gastos; anulación de movimientos; reimpresión de tickets internos y de X.

## Riesgos
- Tarea grande (7 teclas, tabla, 4 formatos, 6 endpoints, E2E). Si no entra en una sesión, cortar después de la tanda 2 (backend completo) y dejar la pantalla para otra sesión, con aviso al Dueño.
- Propuestas 0009 y 0010 sin aprobar al cerrar: `CLAUDE.md` y RF-39 quedarían en conflicto con el código; el cierre de la tarea depende de esa aprobación.
- Arqueo ciego: ni la caja, ni el X, ni los errores de validación muestran el esperado antes de declarar.
- Carrera Z vs. cobro: resuelta con una sola tx de escritura y `esperado_visto`.
- Ticket en curso vacío de un turno cerrado se reutiliza en el siguiente (conserva su `turno_id`); el arqueo no se afecta porque suma por pagos.
- Doble `Enter` en un movimiento: se cubre con `enviando` en el frontend; sin clave idempotente en el backend.
- Golden nuevos: no deben cambiar los de T-PC1-17.

## Tandas de F3
1. **Datos y dominio:** migración 0008, dominio de contabilidad (validación, esperado, resumen), composición pura en `hardware/dominio` y golden.
2. **Integración:** repositorio SQLite, servicios de movimientos y cierres, auditoría, outbox, manejador `caja` y fuente, HTTP, `main.go`.
3. **Pantalla:** teclas, modales, alta rápida de proveedor, avisos, ayuda `H`, e2e; ADR, propuestas, `CHANGELOG`.
