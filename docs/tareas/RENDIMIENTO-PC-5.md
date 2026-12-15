# Rendimiento al cierre de PC-5 (rama `cierre/PC-5-final`, `334734d`, 2026-12-15)

Máquina de desarrollo (Ryzen 5 5500U, SSD), `taskset -c 0` (1 núcleo). Load average 2,0 a 3,2 durante la corrida (menos que en PC-4: 4,5 a 8). No reemplaza la medición en la PC del local (HDD, CPU de entrada). Copia del backend en `$TMPDIR` (el repo no se tocó). Base migrada (0001–0045) con 3 años de historia, sin `ANALYZE`: 330.000 ventas y 990.000 ítems; 330.000 pagos (148.500 digitales); 148.500 comprobantes con CAE; 150.000 cobros recibidos; 4.006 productos.

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Búsqueda tolerante (de fábrica), 4.000 productos y 5.000 códigos: «yerva mate» / «galetitas arcor» | 11,2 a 12,2 ms | < 50 ms | `BenchmarkBusquedaTolerante_RNF01`, 1 núcleo, 100x, 2 corridas |
| ídem artículo «7» (peor caso) | 14,2 a 14,8 ms | < 50 ms | ídem; margen 3,4x |
| `BenchmarkBuscarProductos_RNF01` (nombre / «779» / «7» / ref «1» / ref «7») | 5,5 / 7,5 / 7,4–7,9 / 5,2 / 0,14 ms | < 50 ms | ídem, 100x |
| Primera búsqueda de cada turno (recalcula «más vendidos», 30 días: 9.900 ventas, 30.000 ítems) | 44 a 46 ms (las siguientes: 6 ms) | < 50 ms | `BuscarProductos` con turno nuevo, base de 990.000 ítems |
| `MasVendidos` solo (SQL), 30 días | 38 ms (máx 40) | informe | repo, 7 corridas |
| Escaneo completo (`EscanearCodigo`), 4.000 productos, ticket de 1 a 50 ítems, 0 ofertas | mediana 7,3 ms (p90 8,2, máx 9,3) | < 300 ms | `nuevoEntornoCobro` real, 50 escaneos |
| Conciliación mensual (T-PC5-08), 3 años de historia, un mes de ~4.050 pagos | 318 / 320 / 335 ms (2026-11, 2025-06, 2024-03) | informe a pedido | `Conciliador.Conciliar`, mediana de 7 |
| ídem con los 3 índices de H17 (copia de la base) | 165 / 172 / 176 ms | informe a pedido | `pago(created_at)`, `comprobante_fiscal(fecha_cbte)`, `cobro_recibido(fecha_pago)` + `ANALYZE` |
| Rentabilidad neta de un mes (9.900 ventas, 30.000 ítems) | 401 ms (p90 414) | informe | `Servicio.Rentabilidad`, 7 corridas |
| Mapa de productos, 30 / 60 días | 415 / 723 ms | informe | `Servicio.MapaProductos` |
| Arranque (proceso a `/salud` OK), primer arranque con base vacía | 488 a 517 ms | pocos segundos | binario real, adaptadores falsos (PC-4: 244 ms) |
| Arranque con la base de 330.000 ventas ya creada | 73 ms | pocos segundos | ídem |
| Backend en reposo | RSS 29,4 MB, 7 hilos | <= 100 MB | `/proc` (PC-4: 26,1 MB); con la base grande, 27,9 MB |

EXPLAIN de la conciliación (sin índices nuevos): `SCAN` de `pago` y de `comprobante_fiscal`; `cobro_recibido` por el índice cubridor `cobro_recibido_cuenta_fecha`, que empieza por cuenta y no filtra por fecha. Con los 3 índices pasan a `SEARCH ... USING INDEX`. Rentabilidad: `venta_estado_fecha`, `pago_venta`, `pago_movimiento_cc`, sin SCAN de tablas grandes. El camino de escaneo no cambió en PC-5 (el diff solo toca `Solapadas` al crear una oferta).

## Hallazgos
- Sin BLOQUEANTES: ningún presupuesto de RNF-01 ni RNF-02 se incumple.
- [MENOR] M1 (H17): la conciliación hace SCAN y crece con la historia (~320 ms con 3 años en SSD; en el HDD en frío, 1–2 s). Es un informe mensual a pedido. Los 3 índices la bajan a ~170 ms. No hace falta antes de instalar; migración barata si se espera más historia.
- [MENOR] M2 (T-PC5-11): la primera búsqueda de cada turno recalcula «más vendidos» y llega a 44–46 ms contra 50 ms (una vez por turno; las demás, 6 ms). En una CPU 2x más lenta lo pasa. Remedio posible: calcularlo al abrir el turno en segundo plano o acotar la consulta a un índice por producto (une con H18).
- [MENOR] M3 (T-PC5-06/07): rentabilidad de un mes ~0,4 s, mapa de 30 días ~0,4 s y de 60 días ~0,7 s; lineal en ventas, sin SCAN. En el local, 1–2 s; no es caja.
- [MENOR] M4: primer arranque ~500 ms (45 migraciones, secretos y Dueño); con la base creada, 73 ms. Sin impacto.
- [MENOR] M5 (heredados, a medir en la PC del local): I1 de PC-4 (artículo «7»: ahora 7,4 ms sin carga), I2 de PC-4 (`ListarDeudores` sin paginar), informe de control con SCAN, COMMIT con `synchronous=FULL` en HDD, RSS con 4.000 productos y ticket de 50 ítems en el servidor real, tamaño del build del frontend.
- H11 de la auditoría queda cumplido: la búsqueda tolerante de fábrica da 11–15 ms con 4.000 productos y 5.000 códigos (margen 3–4x).
