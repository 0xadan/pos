# Rendimiento al cierre de PC-4 (rama `corregir/pc-4-e2e`, `8261a96`, 2026-12-15)

Máquina de desarrollo (Ryzen 5 5500U, SSD, sin HDD), `taskset -c 0` (1 núcleo). **Con carga ajena**: load average 4,5 a 8 en 12 núcleos durante toda la corrida (otros carriles); los absolutos son pesimistas e irregulares (p90 y máximos saltan), los órdenes de magnitud sirven. No reemplaza la medición en la PC del local (HDD, CPU de entrada). Harness en copia en `/tmp/perf4` (no toca el repo): `nuevoEntornoCobro` real (migraciones 0001-0040, servicios y repos reales, adaptadores falsos), 4.000 productos con código de barras sembrados por SQL, ofertas reales creadas con `ofertas/servicio`. Sin `ANALYZE` (producción no lo corre).

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Escaneo completo (`EscanearCodigo`: producto, ticket, ofertas, COMMIT), 4.000 productos, 0 ofertas, ticket 1 a 50 ítems | mediana 15 ms (p90 16) | < 300 ms | harness, 1 núcleo, 50 escaneos |
| ídem con 10 ofertas vigentes | 17 ms (p90 23) | < 300 ms | ídem |
| ídem con 40 ofertas vigentes (mitad cruzadas) | 25 ms (p90 29, máx 47) | < 300 ms | ídem; ~0,25 ms por oferta vigente |
| Búsqueda backend, 4.000 productos y 5.000 códigos, por nombre ("yerba mate", "cafe arcor") | 4,6 a 6 ms | < 50 ms | `BenchmarkBuscarProductos_RNF01` con 4000/5000 en una copia, 1 núcleo, 100-200x |
| ídem artículo con prefijo "779" (los 5.000 códigos coinciden) | 30 ms | < 50 ms | ídem |
| ídem artículo "7" (peor caso, un dígito) | 30 a 45 ms (dos corridas) | < 50 ms | ídem; margen < 2x |
| ídem referencia "1" / "7" | 18-20 ms / 0,3 ms | < 50 ms | ídem |
| `GET /api/clientes/deudores` (RF-86), 200 deudores x 40 movimientos (8.000 filas) | 61 ms (máx 68) | sin presupuesto propio; informe | `Servicio.ListarDeudores`, 1 núcleo, 15 corridas |
| ídem 1.000 deudores x 100 movimientos (100.000 filas) | 872 ms (máx 1,05 s) | ídem | ídem; lineal (~8 µs por movimiento) |
| Informe de control (`EventosControl`), 300.000 filas de auditoría | ~115 ms (SCAN) | informe | `sqlite3` CLI, 18.000 filas devueltas; EXPLAIN: `SCAN a` + `TEMP B-TREE` |
| Arranque (proceso a `/salud` OK), base vacía con 73 migraciones | 244 ms | pocos segundos | binario real, adaptadores falsos, 1 núcleo |
| Backend en reposo | RSS 26,1 MB (HWM 26,1), 6 hilos, 23 ticks de CPU en 20 s (incluye el arranque) | <= 100 MB | binario real, `/proc` |
| Proceso de prueba con 4.000 productos, 40 ofertas y ticket de 50 ítems | VmHWM 31,8 MB | <= 100 MB | `/proc/self/status` del test (cota alta; no es el server) |
| Abrir caja / Alt+T / tope fiscal (PC-3) | sin cambios en PC-4 | ver PC-3 | no re-medido |

EXPLAIN (base migrada): `ListarDeudores` usa `cliente_activo_nombre` + `movimiento_cc_cliente_fecha` (sin SCAN de tabla grande, solo `TEMP B-TREE` de GROUP/ORDER); `MovimientosParaAntiguedad` usa índice cubridor; `EventosFacturacion`, `Omitidos` usan `outbox_abiertos` y `outbox_cierres`; ofertas: `oferta_estado`, `oferta_item_producto`. Sin SCAN en el camino de escaneo.

## Hallazgos
- Sin BLOQUEANTES: ningún presupuesto de RNF-01 ni RNF-02 se incumple.
- [IMPORTANTE] I1: la búsqueda por artículo con un prefijo muy corto (un dígito, o "779") con 4.000 productos y 5.000 códigos tarda 30 a 45 ms en 1 núcleo con la máquina cargada, a menos de 2x del presupuesto de 50 ms del backend (RNF-01). Las búsquedas reales por nombre quedan en 5 ms. En una CPU 2x más lenta el peor caso lo pasa. Remedio posible (no lo apliqué): exigir un mínimo de 2 o 3 caracteres o tope de filas antes de materializarlas; lo decide quien implemente.
- [IMPORTANTE] I2: `ListarDeudores` (`contabilidad/adaptadores/sqlite/clientes.go`, `contabilidad/servicio/clientes.go:256`) carga todos los deudores con todo su historial de `movimiento_cc` (`MovimientosParaAntiguedad`, `IN (...)`) sin límite ni paginado y calcula la antigüedad en memoria: lineal, 61 ms con 8.000 filas y ~0,9 s con 100.000, en 1 núcleo; en la PC del local con HDD en frío, peor. No está en el camino de caja, pero el checklist pide listados acotados. Remedio posible: paginar, o acumular por tramos en SQL sin traer las filas.
- [MENOR] M1: ofertas en el escaneo (T-PC5-01): cada escaneo lee, dentro de la transacción de escritura, todas las ofertas ACTIVA con sus ítems (aunque no estén vigentes) y hace una consulta de ítems por oferta vigente (más `ParaCaja`, 2 consultas, por cada oferta ya presente en el ticket): es el N+1 que el checklist señala. Cuesta ~0,25 ms por oferta (+10 ms con 40), muy lejos de los 300 ms; con 100 ofertas vigentes serían ~25-30 ms. Si la lista crece, cachear las vigentes (invalidar al crear/finalizar) o resolver los ítems en una consulta.
- [MENOR] M2: `EventosControl` (informe de control, RF-76) hace SCAN de `log_auditoria`, que no tiene índice por `accion` ni `fecha_hora` y nunca se borra (~115 ms con 300.000 filas; unos años de uso). Se corre a pedido. Un índice `(accion, fecha_hora)` lo resolvería (migración nueva; no la propuse).
- [MENOR] M3: heredado de PC-3, no cambió: `EventoEmisionAbierto` y `topeDeComprobante` (cobro de cuenta) usan `json_extract(payload_json...)` y hacen SCAN de `outbox`; solo contingencia y worker fiscal, no caja.
- [MENOR] M4: sigue sin medirse el RSS del binario real con 4.000 productos y un ticket de 50 ítems (cota del proceso de prueba: 32 MB), los COMMIT con `synchronous=FULL` en HDD, el reposo con Drive conectado y el tamaño del build del frontend (PC-4 se cerró en modo backend). Medir en la validación final en la PC del local.

Medido sin problemas: arranque 244 ms; reposo 26 MB (PC-3: 25 MB).

## Pasada completa con pantallas (2026-12-18)

Rama `cierre/PC-4`, `80f8614d`. Máquina de desarrollo (Ryzen 5 5500U, SSD), `taskset -c 0` (1 núcleo), **sin carga ajena** (load average 0,1 a 1,3; la medición de 2026-12-15 estaba cargada, por eso los absolutos de hoy son menores). Pruebas y harness en una copia en `$TMPDIR` (el repo no se tocó): `nuevoEntornoCobro` real con 4.000 productos y códigos sembrados por SQL, y el binario real (`CGO_ENABLED=0`, `-s -w`, interfaz embebida) con adaptadores falsos, base migrada con 4.006 productos y 4.000 códigos, sin `ANALYZE`. No reemplaza la medición en la PC del local (HDD, CPU de entrada).

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Escaneo completo (`EscanearCodigo`), 4.000 productos, tickets de 1 a 50 ítems | mediana 7,5 ms (p90 8,1, máx 27,6) (15 ms el 15/12, con carga) | < 300 ms | harness, 400 escaneos |
| ídem por HTTP (`POST /api/caja/ticket/escanear`), 250 escaneos | mediana 8,9 ms (p90 9,8, máx 16,5) | < 300 ms | binario real, 5 tickets de 50 |
| Cobro en efectivo de un ticket de 50 ítems | 8,9 ms en el servicio; 9 a 11,4 ms por HTTP (5 tickets) | < 300 ms | ídem |
| Búsqueda backend por nombre («yerba mate») / «cafe arcor» | 15,4 / 14,6 ms (5 y 4,6 a 6 el 15/12) | < 50 ms | `BenchmarkBuscarProductos_RNF01` con 4.000/5.000 (el archivo siembra 2.000/2.500; lo subí en la copia), 100x, 2 corridas |
| ídem artículo «779» (coinciden los 5.000 códigos) | 14,3 a 20,0 ms (30 el 15/12) | < 50 ms | ídem |
| **R1** ídem artículo «7» (un dígito) | **13,0 ms** en las 2 corridas (30 a 45 el 15/12) | < 50 ms | ídem |
| ídem referencia «1» / «7» | 8,9 a 10,0 / 0,15 ms | < 50 ms | ídem |
| Búsqueda tolerante (de fábrica): «yerva mate» / «galetitas arcor» / «7» | 15,6 / 12,2 a 14,3 / 13,1 a 14,3 ms | < 50 ms | `BenchmarkBusquedaTolerante_RNF01`, 4.000/5.000, 100x |
| Búsqueda por HTTP, 3 textos (20 KB de respuesta con 4.006 productos) | 17 a 24 ms | < 50 ms | binario real, `GET /api/caja/busqueda`, 6 pedidos por texto |
| **R2** `ListarDeudores`, 200 deudores x 40 movimientos (8.000 filas) | mediana 51 ms (máx 57) (61 el 15/12) | < 300 ms | `Servicio.ListarDeudores(orden=antiguedad)`, 1 núcleo, 15 corridas |
| **R2** ídem 1.000 deudores x 100 movimientos (100.000 filas) | **mediana 484 ms (máx 495)** (872 el 15/12) | < 300 ms | ídem; lineal (~4,8 µs por movimiento; llega a 300 ms cerca de 62.000 filas) |
| Arranque (proceso a `/salud`), base ya migrada con 4.006 productos | 85 a 105 ms | pocos segundos | binario real, 1 núcleo, `curl` cada 10 ms |
| Arranque con base nueva (migraciones 0001 en adelante, la primera vez) | 0,8 s | pocos segundos | ídem, incluye clave de datos y migraciones |
| RSS en reposo con 4.006 productos (tras arrancar y precalentar) | 32,2 MB (HWM 32,2) (26,1 el 15/12 con base vacía) | <= 100 MB | `/proc/<pid>/status` del binario real |
| RSS tras búsquedas, 150 a 250 escaneos, 50 ítems y 1 cobro de 50 ítems | 34,7 a 36,3 MB (HWM 36,5) | <= 100 MB | ídem |
| **Pico de RSS al emparejar un dispositivo con el PIN (Argon2id) y abrir el turno** | **HWM 71,7 MB** (una corrida con 250 escaneos, 5 cobros y emparejar + apertura); emparejar solo suma 20 MB (35 a 55,7 MB) y no baja en 30 s | <= 100 MB | ídem; margen 1,4x |
| CPU en reposo (caja abierta, nada pendiente) | 4 ticks en 30 s | sin trabajo ocioso | `/proc/<pid>/stat` |
| Tamaño del build | `frontend/dist` 3,78 MB (JS 1,67 MB, 476 KB comprimido; letras de carteles 2,4 MB de TTF; Inter 48 KB); binario 24,8 MB; `pnpm build` 5,6 s | sin presupuesto | `pnpm build`, `du`, `go build` |

### Contra la medición del 2026-12-15
- Sin BLOQUEANTES: ningún presupuesto de RNF-01 ni RNF-02 se incumple en el camino de caja. Todo mejora o queda igual (la máquina estaba cargada el 15/12; el código del escaneo y la búsqueda no cambió de forma relevante).
- R1 (I1): **cerrado de hecho**. Búsqueda por artículo «7» en 13 ms contra 30 a 45 ms; peor caso medido 20 ms (margen 2,5x). Con una CPU 2x más lenta sigue bajo 50 ms. Sin cambios de código en PC-4: lo que cambió es la carga de la máquina más el trabajo de PC-5 y PC-6 en la búsqueda; si el local da más de 25 ms en el peor caso, reabrir.
- R2 (I2): **sigue abierto**, `ListarDeudores` no se paginó ni se acumula en SQL. Con 8.000 filas (200 deudores) 51 ms; con 100.000 filas 484 ms, sobre los 300 ms de este chequeo, y en HDD en frío será peor. Es el listado de la pantalla de deudores, no el camino de caja, y 100.000 movimientos corresponden a muchos años de fiado de más de 1.000 clientes: IMPORTANTE, no bloqueante. Remedio posible: acumular los tramos en SQL o paginar.
- [IMPORTANTE] N1 (nuevo): el pico de RSS del backend llegó a 71,7 MB al emparejar un dispositivo (verificación del PIN con Argon2id) y abrir el turno, con la base de 4.000 productos; el reposo es 32 MB y el ticket de 50 ítems suma menos de 4 MB. Sigue bajo los 100 MB de RNF-02 pero con margen de 1,4x (menos del doble), y Go no devuelve el pico enseguida (RSS 55,7 MB 30 s después). Pasa pocas veces (emparejar, PIN del Dueño); vigilar si se suman más verificaciones en paralelo o parámetros de Argon2 mayores (`ParametrosFrase`, 64 MiB). Medir el pico en la PC real.
- [MENOR] M1 a M3 de la medición anterior (ofertas por escaneo, SCAN de `log_auditoria`, `json_extract` sobre `outbox`): sin cambios, no se volvieron a medir. M2 ya tiene el índice `log_auditoria(fecha_hora)` en la lista de PC-6.
- [MENOR] M4 (parcial): ya está medido el RSS del binario real con 4.000 productos y un ticket de 50 ítems, el arranque y el tamaño del build. Sigue sin medirse: `COMMIT` con `synchronous=FULL` en HDD, el reposo con Drive conectado y el comportamiento de las pantallas (renderizado de listas largas y trabajo por tecla en el navegador, que no se midió en esta pasada). Todo eso, en la validación final en la PC del local.
