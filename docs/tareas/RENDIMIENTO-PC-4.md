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
