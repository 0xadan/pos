# Rendimiento al cierre de PC-2 (main, 2026-12-11)

Máquina de desarrollo (Ryzen 5 5500U, SSD/NVMe, sin HDD). Todo con `taskset -c 0` (1 núcleo, sin tope de frecuencia), sin otra carga. No reemplaza la medición en la PC del local (HDD, CPU de entrada).

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Búsqueda por nombre, backend (4.000 productos) | 2,1-2,4 ms (nombre); 8-14 ms (código parcial «779», «7») | < 50 ms | `go test -bench BuscarProductos_RNF01`, 1 núcleo |
| Arranque con base vacía | 133 ms hasta responder | unos segundos | binario `make build`-like, datos temporales |
| RSS backend en reposo (migrado) | 21,9 MB (22,4 MB tras 30 s), 0,3 % CPU | <= 100 MB | `/proc/<pid>/status` |
| RSS con 4.000 productos + ticket de 50 ítems | NO MEDIDO (ver hallazgo M1) | <= 100 MB | |
| cobrosSinVinculo, 10.000 cobros/intentos, ~5 pendientes, con 0017 | 9,9 mediana | < 10 ms consulta | harness `TestMedicionIndices` + variante propia (copia en /tmp), 20 corridas |
| ídem sin 0017 | 85 ms | | ídem, 0017 vaciada en la copia |
| cobrosSinVinculo, 10.000 filas, todas pendientes (sintético) | 68,6 ms con 0017 / 112 s sin 0017 (1 corrida) | | `POS_MEDIR=1` |
| pagosPendientes, 10.000 ventas (20.000 pagos), ~5 pendientes | 11,1 ms (con y sin 0017) | < 10 ms | variante propia |
| pagosPendientes, todas pendientes (10.000 filas) | 87 ms (con y sin 0017) | | `POS_MEDIR=1` |
| PagoExternoUsado, id inexistente, 10.000 | 0,065 ms con 0017 / 15,2 ms sin 0017 | < 10 ms | `POS_MEDIR=1` |
| Con 50 filas (las tres) | 0,06-0,6 ms con 0017 (cobrosSinVinculo 3,6 ms sin 0017) | | `POS_MEDIR=1` |
| Frontend `frontend/dist` (puede estar desactualizado) | JS 560 KB, CSS 29 KB | sin presupuesto | `du` |

EXPLAIN con 0017: `intento_cobro_id_externo` se usa en las 3 consultas, sin SCAN de `intento_cobro`; `pago_id_externo` cubre el chequeo de `pago`. El índice funciona y es lo que quita el caso cuadrático (112 s -> 69 ms) y el SCAN de PagoExternoUsado.

## Hallazgos
- IMPORTANTE I1: `pagosPendientes` usa `pago_cuenta_cobro` (cuenta_cobro_id) y filtra medio/aprobado_manual/estado/id_externo fila por fila. Con 20.000 pagos de la cuenta tarda 11 ms aun con 5 pendientes, sobre el presupuesto de 10 ms de RNF-01, y en un HDD con CPU de entrada será peor. El costo crece con la historia de la cuenta, no con lo pendiente. 0017 no lo toca. Un índice parcial (`WHERE medio='TRANSFERENCIA' AND aprobado_manual=1 AND id_externo IS NULL AND estado='APROBADO'`) lo dejaría en función de lo pendiente. No lo apliqué (no modifico código).
- IMPORTANTE I2: `cobrosSinVinculo` queda en 9,9 ms con 10.000 cobros de una cuenta (~5 pendientes), al límite. Recorre `cobro_recibido_cuenta_fecha` por cuenta y filtra `pago_id IS NULL AND estado IN (...)`. Mismo remedio posible: índice parcial por (cuenta_cobro_id, id) `WHERE pago_id IS NULL AND estado IN ('Recibido','ARevisar')`. Ambas se invocan en la conciliación del poller de cobros recibidos (cada 30-60 s, fuera del camino de escaneo y cobro), por eso no es BLOQUEANTE. Corrección del Dueño delegado: `cobrosSinVinculo` también corre al cerrar una venta con transferencia confirmada a mano (RF-77, RN-23.3; `pos/servicio/cobro_parcial.go:384` → `VincularTransferenciaManual`). Con volumen real de un almacén (unos pocos cientos de transferencias al año) hoy no pasa de 1 ms; el riesgo aparece a varios años o con importaciones grandes.
- MENOR M1: no medí RSS con 4.000 productos y ticket de 50 ítems: no hay arnés de carga por API sin sesión/PIN. Solo reposo (22 MB, margen 4,5x). Hay que medirlo en la validación final con `scripts/interfaz/medir-ram.sh` y la caja abierta. Indicio: la búsqueda asigna ~1 MB por consulta en el peor caso (código parcial).
- MENOR M2: búsqueda por código parcial de 1-3 dígitos cuesta 8-14 ms y 21.000 asignaciones por consulta (devuelve muchas filas); bien dentro de 50 ms, pero sin margen de 2x en un HDD/CPU lenta si el pico fuera 4x.
- MENOR M3: sembrar 10.000 filas toma ~35 s (solo la preparación del harness, no el producto).
- Sin BLOQUEANTES. No medido: escritura con `synchronous=FULL` en HDD (cantidad de COMMIT por escaneo/cobro), tiempos en el HDD del local, UI con 4.000 productos en pantalla.
