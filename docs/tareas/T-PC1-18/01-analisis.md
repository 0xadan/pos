# Análisis — T-PC1-18 Caja: movimientos y cierres

## Tarea (del plan)
> Retiro `R`, ingreso `Alt+I`, pago a proveedores `Y`, arqueo ciego `F2`, Cierre `X` y `Z`, reimpresión de cierres `F6`, efectivo esperado según RN-22, tickets internos (11.1), tickets en espera que pasan al turno siguiente (RF-20, RF-50, RF-69).
> *Acepta:* CP-15 (parte de retiro), CP-45, escenarios `@PC-1` de HU-18 ("Ingreso de valores") y HU-20, y un Cierre Z con diferencia calculada.

Marcas: ninguna ([Persona] no; [Bloquea] no).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-20 | Apertura (fondo fijo), movimientos, pago a proveedores, arqueo ciego y cierre discriminado por medio y cuenta. No se vende sin turno (la caja ofrece `F`). Tickets en espera sobreviven al Z y pasan al turno siguiente, con aviso en el cierre. Fórmula en RN-22. | Todo menos la apertura (hecha en T-PC1-09). "Por cuenta" solo para lo que existe hoy (efectivo, fiado, cobros CC); cuentas de cobro y lote → T-PC1-23. |
| RF-50 | Sangría (`R`) con ticket interno y descuento en arqueo. | Total. |
| RF-69 | Ingreso de valores (`Alt+I`) con concepto. | Total. |
| RN-22 | Esperado = fondo + efectivo de ventas (neto de vuelto; incluye seña y envase) + cobros CC en efectivo + ingresos − retiros − pagos a proveedores − gastos − devoluciones en efectivo. Demás medios por cuenta; tarjeta Manual por lote. | Sumar ingresos, retiros, pagos a proveedores (y gastos, que por ahora no tienen forma de cargarse) a la consulta que ya existe (T-PC1-15: fondo + ventas + CC + devoluciones). Congelar esperado, contado y diferencia en `CAJA_TURNO` al Z. Por cuenta/lote → T-PC1-23. |
| RN-21 | Retiro, pago a proveedor e ingreso: auditoría sin PIN. Cierre X y Z: auditoría sin PIN. Reimpresión de cierre: auditoría sin PIN. | Las 5 acciones de esta tarea (R, Y, Alt+I, X/Z, F6). F2 no figura en la tabla. |
| 11.1 | Ticket interno de retiro, ingreso o pago a proveedor: tipo, monto, concepto o proveedor, operador, fecha y hora. | Total. El contenido impreso de los cierres X/Z **no está en 11.1** (hueco 3). |
| RN-15 | Lecturas del lector en "los demás modales": se ignoran con sonido de error ("Cerrá esta ventana antes de escanear."). Sin turno: "Abrí la caja con F antes de escanear.". | Los modales nuevos (R, Y, Alt+I, F2, X, Z, F6) no tienen campo de código → ignoran la lectura. |
| Sección 5 | `R`, `Y`, `F2`, `X`, `Z`, `F6` (en Escaneo; en el modal de efectivo es billete $2.000), `Alt+I`. | Habilitarlas en la caja y en la ayuda `H`. Ya están en `config/atajos.json` (`retiro`, `pago_proveedores`, `declaracion_caja`, `cierre_x`, `cierre_z`, `reimprimir_cierres`, `ingreso_valores`). |
| RNF-03 | Cierre sin internet. | Todo offline. |
| RN-07 | Al confirmar el Z: backup cifrado local. | **Fuera** (T-PC1-25 agrega el `VACUUM INTO` al Z). Esta tarea no debe prometer backup en pantalla. |

### Escenarios de la etapa en curso
- `@PC-1` HU-18 "Ingreso de valores": turno con fondo $20.000; `Alt+I` $10.000 concepto "Cambio del banco" → esperado $30.000 y el movimiento figura en el Cierre X. Se verifica con prueba de servicio/integración (esperado) + contenido del X (API e impreso falso) + E2E del modal.
- `@PC-1` HU-20 "Proveedor usado en el pago a proveedores": alta "Distribuidora Sur" (hueco 5: dónde se da de alta), `Y` $40.000 → esperado baja $40.000 y el pago figura en el Cierre X **con el proveedor**.
- `@PC-1` HU-06 "Aumento, sangría y Cierre Z" — **solo la parte de esta tarea** (retiro con `R` + `F2` + `Z`: el arqueo descuenta el retiro). Aumento/historial/etiquetas → T-PC1-20; backup → T-PC1-25. No está en el *Acepta*; conviene citarlo parcial en la prueba de retiro + Z.

### Casos de prueba del criterio *Acepta*
- CP-15 (parte retiro) — con turno abierto, un retiro descuenta del arqueo (esperado baja el monto). La parte de merma → T-PC5-07.
- CP-45 — con 1 ticket en espera, el Cierre Z avisa; tras abrir el turno siguiente, el ticket aparece en `Q` y se puede retomar y cobrar.
- "Cierre Z con diferencia calculada" — turno con ventas en efectivo (con vuelto), cobro CC, ingreso, retiro y pago a proveedor; se declara un contado distinto del esperado; el Z deja `CAJA_TURNO` en `CERRADO` con `esperado_efectivo_centavos`, `contado_efectivo_centavos` y `diferencia_centavos` correctos y audita el cierre.

### Reglas de CLAUDE.md que aplican
- **Centavos `int64`**: montos de movimientos, esperado, contado y diferencia. Sin redondeo (no hay cálculos de precio).
- **Outbox / impresora**: los tickets internos y los cierres impresos salen por evento en el outbox en la misma transacción del movimiento/cierre; nunca imprimir dentro de la transacción. Manejadores idempotentes (al menos una vez). Ventana corta de ADR 0018 si aplica (hueco 9).
- **Solo agregado**: `MOVIMIENTO_CAJA` (registro), `CAJA_TURNO` (ya con triggers: `CERRADO` final; columnas de cierre `NULL` mientras está `ABIERTO`), auditoría, outbox. No hay borrado ni edición de movimientos (hueco 11).
- **Auditoría RN-21** sin PIN para R, Y, Alt+I, X, Z y reimpresión de cierre.
- **Teclado RN-15**: letras como comandos solo en Escaneo; modales nuevos ignoran el lector con sonido de error; `F6` = reimpresión solo en Escaneo (en el modal de efectivo sigue siendo billete).
- **Offline primero**: movimientos y cierres sin internet.
- **Cajón**: CLAUDE.md y RF-39 dicen que el pulso sale solo cuando el cobro incluye efectivo o con `G` → choca con retiro/ingreso/pago (hueco 1).
- **Migraciones solo hacia adelante**: `MOVIMIENTO_CAJA` va en una migración nueva (0008); no se edita la 0005.
- **Arquitectura**: `contabilidad` no importa `catalogo` (`TestContabilidad_NoImportaCatalogo`); el nombre del proveedor tiene que llegar por un puerto (lo resuelve el arquitecto).
- **Ayuda `H` y CHANGELOG** actualizados.
- **No editar el documento maestro**: el contenido de los cierres impresos (y cualquier cambio a RF-39/11.1) va como propuesta.

## Fuera de alcance (y quién lo hace)
- Backup al Cierre Z (RN-07, RF-25 local) → T-PC1-25.
- Aumento masivo, historial y etiquetas de HU-06 → T-PC1-20.
- Devoluciones en efectivo, señas y envases (ya entran a la fórmula por `PAGO`; los genera) → T-PC1-19. `G` abrir cajón → T-PC1-19.
- Arqueo por cuenta de cobro, transferencia/QR/tarjeta Manual y conciliación por lote → T-PC1-23.
- Merma (CP-15 segunda mitad) → T-PC5-07 (RF-51).
- Pantalla de ABM de proveedores completa y compras → T-PC1-21 (según hueco 5).
- Informe de ventas por día/medio (`Alt+Z`) y consulta `Alt+T` → T-PC1-22.
- Avisos de salud en el Z (RF-75) y resumen por WhatsApp (RF-58) → PC-4.
- Usuario Cajero (arqueo ciego "de verdad" frente a otro operador, `U`) → T-PC4-02.
- Agenda de pagos a proveedores (RF-43) → T-PC6-03.

## Dependencias
- Tareas previas que esta usa:
  - T-PC1-09: `CAJA_TURNO` con columnas de cierre en `NULL`, un solo turno `ABIERTO`, trigger `CERRADO` final, `ExigirTurnoAbierto`, `F` fondo fijo.
  - T-PC1-14: tickets en espera. `ListarPausadas` filtra por dispositivo y **no** por turno → ya "pasan" al turno siguiente; `Q` exige turno abierto. Ojo: `venta.turno_id` es inmutable (trigger `venta_inmutable_identidad`): un ticket pausado en el turno 1 y cobrado en el 2 conserva `turno_id = 1`, pero su `PAGO` va al turno 2 (cobro usa `ExigirTurnoAbierto`). El arqueo suma por `PAGO.turno_id` (correcto). Cualquier "ventas del turno" en X/Z debería contarse por pagos/confirmación, no por `venta.turno_id` (hueco 12).
  - T-PC1-15: `GET /api/caja/turno/efectivo-esperado` y `Repositorio.EfectivoEsperadoTurno` (fondo + ventas + CC + devoluciones), separado de `GET /api/caja/turno` para no romper el arqueo ciego (ADR 0016). Hoy el frontend lo tiene en `clientesApi.obtenerEfectivoEsperado` (verificar que no se muestre en la caja).
  - T-PC1-16: `PAGO` `EFECTIVO` neto de vuelto + `vuelto_centavos` (RN-22), estado `APROBADO`.
  - T-PC1-17: puerto `Impresora`, PC858, outbox con repartidor y manejadores idempotentes, avisos por WS, golden files. El compositor actual es solo del ticket de venta (`hardware/dominio/ticket.go`): hacen falta formatos nuevos (ticket interno, cierre X/Z).
  - T-PC1-05: `PROVEEDOR` y su API (`/api/proveedores` alta/baja/modificación/reactivar). **No hay pantalla de proveedores en el frontend.**
  - T-PC1-04: verificación de PIN (no se usa: ninguna acción de esta tarea pide PIN).
- Lo que deja preparado para:
  - T-PC1-19: devoluciones en efectivo y señas/envases ya entran en el esperado y deberían aparecer en X/Z.
  - T-PC1-22: datos de turnos cerrados para informes.
  - T-PC1-23: cierre "por medio y cuenta" extensible a cuentas y lotes.
  - T-PC1-25: punto de enganche del backup al confirmar el Z.
  - T-PC1-28 (piloto): "arqueo diario sin diferencias atribuibles al sistema" depende de esta tarea.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Se abre el cajón al registrar un retiro (`R`), un ingreso (`Alt+I`) o un pago a proveedor (`Y`)? CLAUDE.md y RF-39 dicen que el pulso sale solo con cobro en efectivo o con `G` (que pide PIN y llega en T-PC1-19). Sin abrir el cajón no se puede sacar/meter la plata. | a) Sí, abren el cajón junto con el ticket interno (requiere propuesta para ampliar RF-39 y actualizar CLAUDE.md). b) No; se usa `G` con PIN o la llave del cajón. c) Solo retiro y pago a proveedor (salida de plata); el ingreso también, igual que a). | a | **sí** |
| 2 | Flujo de `F2` y `Z`: ¿el `Z` exige haber hecho `F2` antes? ¿Se puede repetir `F2`? Nota técnica: mientras el turno está `ABIERTO` la tabla no admite guardar el contado (CHECK de la 0005), así que un `F2` "suelto" necesita otro lugar donde guardarse. | a) `Z` abre primero la declaración (contado de efectivo) y después muestra el resumen con la diferencia y pide confirmar; `F2` solo hace lo mismo hasta antes de confirmar (un solo paso, no se guarda nada hasta el Z). b) `F2` es un paso aparte que se guarda (tabla nueva), se puede repetir y el `Z` usa la última; si no hubo `F2`, el `Z` la pide. c) `Z` sin `F2` previo se rechaza con "Primero declará la caja con F2". | a | **sí** |
| 3 | Contenido impreso del Cierre X y Z (11.1 no lo define; `F6` implica que los cierres se imprimen). | a) Encabezado del comercio, "CIERRE X" o "CIERRE Z Nº", apertura y cierre (fecha/hora), operador, fondo fijo, ventas en efectivo (neto), ventas fiado, cobros de cuenta corriente, ingresos, retiros, pagos a proveedores (cada uno con proveedor), devoluciones en efectivo, efectivo esperado; en Z además contado y diferencia, cantidad de ventas y tickets en espera que pasan. b) Solo totales por concepto, sin el detalle de cada movimiento. c) a) más el detalle de cada retiro/ingreso con su concepto. | c (propuesta al maestro para sumar el contenido a 11.1) | **sí** |
| 4 | ¿El Cierre X muestra el efectivo esperado? Si lo muestra, el arqueo deja de ser ciego para quien lo mira antes de declarar. En PC-1 el único operador es el Dueño. | a) Sí, el X muestra todo (incluido el esperado). b) El X muestra movimientos y totales por medio, pero no el esperado ni la diferencia; el esperado solo aparece en el Z tras declarar. | b | no |
| 5 | HU-20 dice "doy de alta el proveedor": hoy solo hay API, no pantalla. ¿Dónde lo da de alta el Dueño? | a) Alta rápida dentro del modal `Y` (nombre), como "Crear producto ahora"; la pantalla completa con T-PC1-21. b) Pantalla `#/proveedores` (ABM) en esta tarea. c) Solo elegir de los existentes; la prueba los crea por API y la pantalla llega en T-PC1-21. | a | **sí** (cambia el alcance) |
| 6 | ¿Qué pasa al pedir `Z` con un ticket en curso con ítems? | a) Se rechaza: "Cobrá, cancelá o poné en espera el ticket antes de cerrar". b) El Z lo pone en espera solo y lo cuenta en el aviso de tickets que pasan. | a | no |
| 7 | Concepto en `R` y en `Y`: ¿obligatorio? (En `Alt+I` sí, RF-69.) | a) `R` concepto opcional; `Y` proveedor obligatorio y concepto opcional (ej. "Fact. 0001-123"). b) Concepto obligatorio en los tres. | a | no |
| 8 | ¿Se valida que el retiro o el pago no superen el efectivo esperado? Avisarlo revela el esperado (rompe el arqueo ciego). | a) No se valida (solo monto > 0 y tope). b) Se rechaza si supera el esperado. c) Aviso no bloqueante. | a | no |
| 9 | ¿El ticket interno se imprime siempre o sigue `impresion_modo` (Siempre/Nunca/Preguntar)? ¿Y el X/Z? Si la impresora falla, ¿misma ventana corta (120 s y aviso) que el ticket de venta? | a) Ticket interno y Z siempre se imprimen; X se imprime al pedirlo (Enter imprime, Esc cierra); fallas con la misma ventana corta y aviso. b) Todo sigue `impresion_modo`. | a | no |
| 10 | `F6` Reimpresión de cierres: ¿qué cierres ofrece? ¿Anda sin turno abierto? | a) Lista de los últimos Z (más reciente primero, ej. 10), `Enter` reimprime con la línea "REIMPRESIÓN"; anda sin turno abierto (lo normal es reimprimir el Z recién hecho). b) Solo reimprime el último Z. c) a) más los X impresos del turno. | a | no |
| 11 | ¿Cómo se corrige un movimiento mal cargado? (Los registros son de solo agregado.) | a) Con un movimiento contrario (ej. un ingreso que compense un retiro de más), con concepto "Corrección". b) Anulación con PIN y auditoría (acción nueva en RN-21: requiere propuesta). | a | no |
| 12 | Un ticket pausado en un turno y cobrado en el siguiente: ¿en qué Z cuenta la venta? | a) En el turno donde se cobró (por sus pagos), aunque se haya empezado en el anterior. b) En el turno donde se empezó. | a (es lo que ya hace el arqueo) | no |
| 13 | Declaración en `F2`: ¿un total o conteo por billete (como la "Declaración de caja" de StarPOS)? | a) Un solo importe de efectivo contado. b) Grilla por denominación ($20.000, $10.000, $2.000, $1.000, $500, $200, $100, monedas) que suma el total. | a | no |
| 14 | Signo de la diferencia en pantalla e impreso. | a) Diferencia = contado − esperado: positivo "Sobrante", negativo "Faltante". b) Al revés. | a | no |
| 15 | "Gastos" están en RN-22 y en `MOVIMIENTO_CAJA.tipo` (`GASTO`) pero no hay tecla ni RF de PC-1 para cargarlos. | a) La tabla acepta `GASTO` desde ahora (evita reconstruir la tabla más adelante) y la fórmula lo resta; sin forma de cargarlo en esta tarea. b) Dejar `GASTO` afuera hasta que exista su requisito. | a | no |
| 16 | ¿`R`, `Y`, `Alt+I`, `X` y `F2` se pueden usar con un ticket en curso? | a) Sí (no tocan el ticket); el ticket sigue como estaba. b) No, solo con el ticket vacío. | a | no |
| 17 | Textos visibles: aviso de tickets en espera en el Z, confirmación del Z, títulos de los modales. | a) "Hay N tickets en espera. Pasan al turno siguiente." · "¿Cerrar la caja? Después hay que abrirla con F." · modales "Retiro de caja", "Ingreso a caja", "Pago a proveedor", "Declaración de caja", "Cierre X", "Cierre Z", "Reimprimir cierre". b) Otros que prefiera el Dueño. | a | no |

## Riesgos
- **Cajón vs. RF-39/CLAUDE.md** (hueco 1): si se decide abrirlo, hace falta propuesta al maestro y actualizar CLAUDE.md antes de cerrar la tarea.
- **Contenido de los cierres fuera de 11.1** (hueco 3): requiere propuesta al documento maestro (como las 0005–0008 de T-PC1-17) y aprobación del Dueño.
- **Arqueo ciego roto por accidente**: hoy existe `GET /api/caja/turno/efectivo-esperado`; ni la caja, ni el X (según hueco 4), ni los avisos de validación (hueco 8) deberían mostrar el esperado antes de declarar.
- **Turno de un ticket retomado**: `venta.turno_id` no cambia; si el X/Z cuenta ventas por `venta.turno_id`, la venta cobrada en el turno 2 aparecería en el 1 y los totales no coincidirían con el arqueo.
- **Carrera Z vs. operación en curso**: un cobro o movimiento confirmado mientras se calcula el Z. El cálculo del esperado y el pase a `CERRADO` tienen que ir en la misma transacción de escritura.
- **`contabilidad` no puede importar `catalogo`**: el nombre del proveedor del pago y del cierre necesita un puerto.
- **Golden files nuevos** para ticket interno y cierres (42 y 48 columnas, acentos), sin impresora real.
- **Tamaño**: siete teclas, tabla nueva, cuatro formatos impresos, pantalla de cierre y E2E. Conviene planificar por tandas (movimientos + esperado → F2/Z/X → impresos + F6).
