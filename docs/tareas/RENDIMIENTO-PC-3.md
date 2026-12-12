# Rendimiento al cierre de PC-3 (main `ff52d3b`, 2026-12-12)

Máquina de desarrollo (Ryzen 5 5500U, SSD/NVMe, sin HDD), `taskset -c 0` (1 núcleo), sin otra carga. No reemplaza la medición en la PC del local (HDD, CPU de entrada). Harness en copia en /tmp (no toca el repo): base migrada con las 32 migraciones, 20.000 facturas C (+300 NC, ~1.000 pendientes/rechazadas) repartidas en 400 días (~18.000 dentro de la ventana de 12 meses), 2 CUIT, `request_xml`/`response_xml` de ~2,5 KB por fila (~100 MB de base). Para sembrar se quitaron los triggers de `comprobante_fiscal` y las FK en la copia; los índices son los reales. 30 corridas, mediana. Sin `ANALYZE` (producción no lo corre).

| medida | valor | presupuesto | cómo se midió |
|---|---|---|---|
| Acumulado del tope por CUIT (`FacturadoPorCuit`, único costo pesado de abrir el cobro), 20.000 cbtes/12 meses, filas con XML | 109 ms (p90 111) | < 300 ms todo el abrir cobro | harness, repo real, 1 núcleo |
| ídem con filas sin XML (sintético) | 62 ms | | ídem |
| ídem con índice cubridor (prueba en la copia) | 43 ms | | índice parcial `(fecha_cbte,cuit,tipo_cbte,estado,monto_centavos,cbte_asociado_id)` |
| `ListarPendientes` (contingencia, 20 abiertos de 20.300) | 0,34 ms | < 10 ms | harness; usa `comprobante_fiscal_abiertos` |
| `ListarComprobantesVenta` (Alt+T, por venta) | 0,2-0,3 ms | < 10 ms | harness; `comprobante_fiscal_venta` |
| `yaTieneComprobante` por `pago_id` (worker de facturación, 2 veces por evento) | 20 ms (SCAN) / 0,04 ms con `AND estado <> 'Descartado'` | < 10 ms | harness; 2,8 ms con filas sin XML |
| Abrir cobro consulta ARCA | no (solo base local) | no | lectura de `aptitud_cobro.go` y `tope.go` |
| Confirmar venta con pago digital, transacción de la venta | 1 COMMIT (venta + pagos + outbox `VentaConfirmada`) | commits cortos | lectura de `cobro.go:277-545`; NO medido en HDD |
| Cadena fiscal posterior (outbox, fuera de la venta) | ~8-10 COMMIT por factura (2 por evento, emisión con 3 o más) | espera de CAE 10 s | lectura; estimación, NO medido |
| Backend en reposo, base vacía, workers/pollers activos | RSS 25,1 MB (25,8 MB a 60 s), 0,15 % CPU (9 ticks/60 s), 6 hilos | <= 100 MB | binario real con adaptadores falsos, `taskset -c 0`, /proc |
| Tickers | outbox 1 s, QR 2 s (solo con intento abierto), cobros recibidos 30-60 s, ping WS | sin trabajo en reposo | grep `NewTicker` + CPU medida |
| Frontend (`vite build`) | JS 661 KB (gzip 185 KB), CSS 31,5 KB; un solo chunk, avisa > 500 kB | sin presupuesto | `pnpm exec vite build`; PC-2 fue 560 KB |
| RSS con 4.000 productos + ticket de 50 ítems | NO MEDIDO (sigue M1 de PC-2) | <= 100 MB | |

EXPLAIN: `FacturadoPorCuit` usa `comprobante_fiscal_tope` (rango de `fecha_cbte`) y `comprobante_fiscal_tope_sin_fecha`, sin SCAN de tabla (con `ANALYZE` el planner elige SCAN, pero producción no lo corre). Los listados de PC-3 (abiertos, por venta, por cobro recibido, NC por asociado) usan índice. Única excepción: `WHERE pago_id = ? AND tipo_cbte = 11` sin `estado` no puede usar el índice parcial `comprobante_fiscal_pago` y hace SCAN.

## Hallazgos
- [IMPORTANTE] I1: abrir el cobro recalcula el acumulado del tope recorriendo todos los comprobantes de la ventana de 12 meses (`FacturadoPorCuit`, `fiscal/adaptadores/sqlite/tope.go`, vía `AptitudCobro` -> `SugerenciaTope`). Es lineal (~3 µs/fila livianas, ~6 µs con XML): 109 ms con 20.000 comprobantes en 1 núcleo del Ryzen, menos de 3x de margen contra los 300 ms. Una CPU 3x más lenta lo pasa (~330 ms) y con el HDD en frío cada fila es una lectura aleatoria de una fila grande (por el XML). Con un volumen típico (unos miles al año) son pocos ms; el riesgo es el caso de 20.000. Remedios posibles (no los apliqué): un índice cubridor bajó a 43 ms en la copia; o un acumulado incremental por CUIT que se invalida al emitir.
- [MENOR] M1: `yaTieneComprobante` (`fiscal/servicio/facturacion.go:284`) filtra `pago_id = ? AND tipo_cbte = 11` sin `estado <> 'Descartado'` y hace SCAN de `comprobante_fiscal`: 20 ms por llamada con 20.000 filas con XML, dos veces por evento (la segunda dentro de la transacción de escritura). No está en el camino de la venta, pero retiene el escritor ~40 ms por factura y crece con la historia. Con el predicado del índice baja a 0,04 ms; cambiarlo altera la semántica (hoy cuenta también los Descartados), así que lo decide quien implemente.
- [MENOR] M2: el JS del frontend creció de 560 a 661 KB en un solo chunk. Va embebido en `127.0.0.1`, sin red; el costo es el parseo al abrir la ventana. Conviene `import()` perezoso de las pantallas de configuración/fiscales si sigue creciendo.
- [MENOR] M3: sigue sin medirse el RSS con 4.000 productos y ticket de 50 ítems (M1 de PC-2) ni los COMMIT con `synchronous=FULL` en HDD (venta digital: 1 en la venta y ~8-10 en segundo plano; a 10-20 ms cada uno en HDD son ~100-200 ms, dentro de los 10 s de espera del CAE). Medir ambos en la validación final en la PC del local.
- Sin BLOQUEANTES. Reposo con workers fiscales: 25 MB y 0,15 % de CPU (PC-2: 22 MB). No medido: reposo con CUIT reales activos, caché de página en frío en HDD.
