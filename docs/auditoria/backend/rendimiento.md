# Auditoría del backend: rendimiento (RNF-01 y RNF-02) — 2026-12-26

Veredicto: CAMBIOS REQUERIDOS. El camino de escaneo, búsqueda y cobro está bien. Lo que se degrada con los meses son los cobros recibidos de Mercado Pago, los informes largos, la copia del Cierre Z y algunas búsquedas en el outbox.

## Cómo se midió

- Base temporal propia en el scratchpad, con las migraciones del repo y 2 años inventados: 108.000 ventas (150 por día), 540.000 ítems, 108.000 pagos, 324.000 eventos de outbox, 54.000 comprobantes, 21.600 cobros recibidos (la mitad unidos a una venta y 15 sueltos por día), 4.000 productos. Pesa 149 MB. Los volúmenes son una suposición; no salen del local.
- Las funciones reales (repositorio y servicio, con modernc) corridas desde una copia del backend, con `taskset -c 0` y `CPUQuota=50%` en un Ryzen 5 5500U. No se tocó el repo ni `.dev-data`.
- Estas mediciones no reemplazan la medición en la PC real del local (i5-4210U, 4 GB) de la validación final.
- `EXPLAIN QUERY PLAN` sobre 679 consultas extraídas del código; 49 armadas en partes no se pudieron explicar así.

## Hallazgos

### REN-001 — Saber por qué un cobro está dudoso cuesta unos 85 ms por cobro, y se repite uno por uno
- Gravedad: Alto
- Módulo y archivos: `backend/internal/pagos/adaptadores/sqlite/cobros_sugerencias.go:40`; `pagos/servicio/facturas_cierre.go:174` y `:300`; `pagos/servicio/cobros_recibidos.go:225`, `:227` y `:893`
- Regla que rompe: RNF-01 (consultas SQLite < 10 ms)
- Qué pasa: `dudasDe` hace unas 8 consultas por cobro. `VentaConOtroMonto` busca por `cuenta_cobro_id` y filtra la hora después, así que recorre todos los pagos de esa cuenta: 95 ms. Con 90 cobros sueltos, el Cierre Z tardó 8,3 s dentro de la transacción de escritura (la vista previa, 7,7 s). La lista de Cobros recibidos hace lo mismo con cada cobro «A revisar» (hasta 200 o 500, más 200 viejos): con 50 sin resolver serían unos 4 s por cada relectura (cuenta, no medición).
- Cómo se comprobó: corrida de `VistaPreviaCierre` y `PedirFacturasDelCierre`; medición aparte de cada consulta; `EXPLAIN` = `SEARCH p USING INDEX pago_cuenta_cobro (cuenta_cobro_id=?)`.
- Por qué podría ser falso: en un día normal son unos 15 cobros nuevos (cerca de 1,3 s en el Z). Empeora con la historia y con los «A revisar» que no se resuelven.
- Arreglo sugerido: índice de `pago` por cuenta y fecha; leer una sola vez para toda la lista lo que hoy se consulta por cobro.
- Esfuerzo: S (índice) / M (en lote)

### REN-002 — Los cobros recibidos sin facturar se acumulan para siempre y se leen todos cada vez
- Gravedad: Alto
- Módulo y archivos: `backend/internal/pagos/servicio/cobros_recibidos.go:216-219`; `pagos/servicio/facturas_cierre.go:129`; `pagos/adaptadores/sqlite/cobros_recibidos.go` (`ListarPendientesAntesDe`, `listarCobros`); `frontend/src/stores/cobrosRecibidos.svelte.ts:162` (quién la llama)
- Regla que rompe: RNF-01; checklist «listados con límite; nada carga una tabla de registro entera»
- Qué pasa: un cobro queda en `Recibido` si la cuenta tiene la facturación apagada (lo de fábrica), y también si ya se unió a una venta (solo se le pone `pago_id`). Con 10.800 sueltos, pedir la lista con límite 200 o menos devolvió **10.825 filas**: 300 a 380 ms y 39 MB por pedido, sin contar el JSON ni la pantalla. La pantalla la relee después de cada cobro de la caja mientras haya algo sin resolver. El Cierre Z y su vista previa leen todos los `Recibido` (también los unidos): 580 a 700 ms y 97 MB, dentro de la transacción del Z. `cobro_recibido` no tiene índice por estado.
- Cómo se comprobó: corrida de `ListarCobrosRecibidos(0, "", 50)` y del plan del cierre; cadena `cobroCaja.svelte.ts:211` → `releerTrasCobro` → `GET /api/cobros-recibidos` → `ListarPendientesAntesDe` sin límite.
- Por qué podría ser falso: que los pendientes vengan todos está decidido (RF-80, ADR 0114), y la pantalla dibuja solo un tramo (`TablaCobros.svelte:68`). El ADR no contempla el tamaño. Solo pasa si hay cuentas con «Ver los cobros».
- Arreglo sugerido: topear los pendientes viejos y dar un total aparte; que el plan del cierre pida solo los sueltos sin factura; índice parcial `(estado, fecha_pago) WHERE pago_id IS NULL`.
- Esfuerzo: M

### REN-003 — Un informe de un año usa cientos de MB y tarda 8 a 10 s
- Gravedad: Medio
- Módulo y archivos: `backend/internal/pos/adaptadores/sqlite/informe.go:25`; `rentabilidad.go:40`; tope de 366 días en `pos/servicio/informe.go:13`
- Regla que rompe: RNF-02 (backend ≤ 100 MB), en un momento de uso normal de Informes
- Qué pasa: carga todas las ventas e ítems del período en memoria. Informe de ventas: 31 días, 0,4 a 0,6 s y 33 MB pedidos; 60 días, 1,0 a 1,3 s y 82 MB; 366 días (53.400 ventas), 8 s y 588 MB pedidos. Rentabilidad de 366 días: 8 a 10 s y 685 MB. El proceso llegó a **361 MB de RSS**. La PC del local tiene 4 GB.
- Cómo se comprobó: corrida de `DatosInforme` y `DatosRentabilidad` (solo la lectura; el cálculo y el JSON suman).
- Por qué podría ser falso: RNF-02 se mide con la caja y un ticket, no con informes. La caja sigue andando (otra conexión de lectura), pero compite por el único procesador lento.
- Arreglo sugerido: sumar en SQL (`GROUP BY`) o procesar por tramos.
- Esfuerzo: M

### REN-004 — La copia del Cierre Z hace esperar al cajero y sube la memoria a 157 MB
- Gravedad: Medio
- Módulo y archivos: `backend/internal/backups/paquete.go:146-186`; `contabilidad/servicio/cierres.go:379`
- Regla que rompe: RNF-02 (pico); el Z responde recién cuando termina la copia
- Qué pasa: arma el `tar.gz` entero en un `bytes.Buffer` y `Seal` hace otra copia del mismo tamaño. Con la base de 149 MB (paquete de 23 MB): **5,2 s** y RSS de 75 a **157 MB** (pico). Crece con la base.
- Cómo se comprobó: corrida de `backups.CrearConClave`, la función que usa el Z (`cmd/server/main.go:461`).
- Por qué podría ser falso: es una vez por día, fuera de la transacción del cierre (la caja no queda trabada por la base). Los datos inventados comprimen mejor que los reales: con datos reales el paquete sería más grande.
- Arreglo sugerido: comprimir a un archivo temporal y cifrar por partes (cambia el formato: pide decisión), o hacer la copia después de responder el Z.
- Esfuerzo: M

### REN-005 — Varias búsquedas en el outbox y en comprobantes recorren la tabla entera
- Gravedad: Medio
- Módulo y archivos: `hardware/adaptadores/fiscal/fuente.go:111` (dentro de un bucle, al imprimir); `fiscal/adaptadores/sqlite/contingencia.go:195`, `:309`, `:313`; `contabilidad/adaptadores/sqlite/clientes.go:514`; `shared/outbox/outbox.go:230`; `fiscal/adaptadores/sqlite/nota_credito.go:24`
- Regla que rompe: RNF-01 (consultas < 10 ms)
- Qué pasa: el outbox no se borra nunca y el índice `outbox_abiertos` (`WHERE estado <> 'PROCESADO'`) no sirve para estas condiciones. Con 324.000 eventos: 219 ms la de la impresión (por cada comprobante pendiente y por cada intento), 112 a 188 ms el reintento manual, 109 ms la de la balanza (esta corre dentro de la transacción de un cambio de precio). `LeerNC` (devolución) tarda 80 ms porque su `OR` recorre `comprobante_fiscal`.
- Cómo se comprobó: `EXPLAIN` (`SCAN outbox`) y medición de cada una.
- Arreglo sugerido: repetir en el `WHERE` la condición del índice donde corresponda, o índice por expresión sobre `comprobante_id`; separar el `OR` en dos consultas con `UNION`.
- Esfuerzo: S

## Medidas

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Búsqueda por nombre, 4.000 productos | 14–22 ms | < 50 ms | `BenchmarkBuscarProductos_RNF01`, 100x, 1 núcleo al 50 % |
| Búsqueda tolerante | 30–44 ms | < 50 ms | `BenchmarkBusquedaTolerante_RNF01`, ídem. A 1 núcleo entero (PC-6): 18–25 ms. Margen justo para el i5: medir allá |
| Escaneo / cobro de 50 ítems | 8–11 ms / 10–34 ms | < 300 ms | No lo repetí: `docs/tareas/RENDIMIENTO-PC-6.md` (2026-12-16) |
| RSS con 4.000 productos y ticket de 50 | pico 73 MB | ≤ 100 MB | No lo repetí: ídem. Hubo cambios desde entonces |
| Cierre Z, plan de cobros con 90 sueltos | 8,3 s | < 10 ms por consulta | REN-001 |
| Lista de cobros recibidos con 10.800 pendientes | 300–380 ms | < 10 ms | REN-002 |
| Informe de 1 día / 60 días / 366 días | 1 ms / 1,1 s / 8 s | – | REN-003 |
| RSS tras informes de un año | 361 MB | ≤ 100 MB | REN-003 |
| Copia del Cierre Z (base de 149 MB) | 5,2 s, pico 157 MB | ≤ 100 MB | REN-004 |
| Resumen de un turno (Cierre X/Z) | 2–3 ms | < 10 ms | `ResumenTurno` |
| Mapa de productos | 17–64 ms | – | `ProductosMapa` (más la rentabilidad de 30 o 60 días) |
| Fiados facturados sin pagar | 8–11 ms | < 10 ms | `FiadosFacturadosSinPagar` |

## Revisado y bien

- Escaneo, búsqueda y ticket: sin `SCAN` de tablas que crecen. La búsqueda lee `producto` entero (unos 4.000), que no crece con la historia.
- Cierre X/Z, resumen del turno: por índices de turno.
- Consulta de ventas (`Alt+T`): la pantalla siempre manda fechas (hoy por defecto) o número de ticket: 7 ms o menos. Sin fechas tarda más de 1 s, pero la pantalla no lo pide así.
- Informes: tope de un año y sin N+1. Auditoría: paginada, y el índice de fecha que faltaba en PC-6 ya está (`0056`).
- Copia: `VACUUM INTO` en su propia conexión, fuera de la transacción del Z; no traba las escrituras.
- Pollers y workers: sin cobros abiertos solo leen. El outbox toma una transacción por segundo y por carril, sin escribir nada. Cobros recibidos respeta su intervalo y no sale si no hay cuentas marcadas.
- Outbox, tomar el próximo evento: usa el índice parcial de pendientes.
- Argon2id: 19 MB por PIN; los 64 MB de la frase no se piden en el Z.
- Pantalla de cobros: dibuja por tramos, no las 10.000 filas.

## Sospechas sin comprobar

- El aumento masivo de 4.000 productos hace varias consultas por producto dentro de una sola transacción (`catalogo/servicio/aumento.go:63`). Mientras corre, no se puede escanear. No lo medí.
- Anotar a mano una transferencia, QR o tarjeta busca cobros ya facturados por monto dentro de la transacción del cobro (`cobrosYaFacturados`), sin índice por monto, y `PagosTransferenciaManualPendientes` tardó 37 ms. Sumado podría llegar a 100 ms; lejos de los 300 ms.
- El poller de cobros recibidos confirma una transacción por consulta y cuenta (cada 30 s). Con `synchronous=FULL` son unas 2.900 escrituras forzadas por día y cuenta, aunque no llegue nada.
- Búsqueda tolerante y primera búsqueda del turno en el i5: pueden quedar cerca de los 50 ms.
- `ListarComisionesInformadas` (aviso de salud de la caja) usa `json_extract` sobre `intento_cobro`. No la medí.

## Para otros

- Pantalla: conviene que `cobrosRecibidos.releerTrasCobro` no traiga toda la lista después de cada venta (REN-002).

## No revisado

- RSS y tiempos con el servidor real levantado (se usaron los de PC-6).
- Importador de StarPOS, fotos, PDF de carteles, conciliación del mes, asistente de IA, tamaño del build del frontend.
- Las 49 consultas armadas en partes, salvo las que aparecen en las mediciones.
- Disco lleno y arranque con la base grande (el arranque se midió en PC-6: 162 ms).
