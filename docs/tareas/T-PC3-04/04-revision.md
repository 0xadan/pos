# Revisión F4 — T-PC3-04 (ronda 1, 2026-12-11)

Revisores: alcance, fiscal, datos, pagos, dinero, caja, pruebas (mutación a mano, 30 mutantes, 6 sobrevivieron), seguridad. Ninguno marcó BLOQUEANTE salvo alcance (fila 1). Todos leyeron el código; ninguno corrió e2e.

## Pendientes a corregir (ronda de correcciones, próxima iteración)
| # | Sev. | Origen | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| 1 | BLOQUEANTE | alcance, caja(8), fiscal | Cobro integrado con parte efectivo/fiado y `C` (`pos/servicio/cobro_parcial.go:351` `confirmarIntegrado`) no resuelve `CuitFactura`; el manejador fiscal descarta la `C` sin aviso. Fiscal/caja lo ven inocuo si el tramo integrado es 100 % digital; alcance dice que con mixtos no. Decidir: resolver el CUIT con `cuitFacturaDelCobro` también ahí. | corregido (defensivo: en el camino integrado la parte efectivo/fiado hoy es siempre 0, el CUIT se resuelve igual; sin prueba de caso real porque no se alcanza) |
| 2 | IMPORTANTE | fiscal 4, dinero, pagos 2, alcance | `facturacion.go:~199` con `CUIT==""` hace `Warn` y cierra el evento: con `C` el fiado ya nació `facturado=1` sin factura. Hacer fallar/esperar el evento en vez de cerrarlo; y `cuitFacturaDelCobro` con error si hay `C` con parte>0 y sin puerto. | corregido (C sin CUIT y cobro CC sin CUIT fallan y reintentan; el pago digital de cuenta sin CUIT sigue con Warn; `cuitFacturaDelCobro` da `ErrSinCuitFacturable` con parte>0 y sin puerto) |
| 3 | IMPORTANTE | datos 1 | `MarcarCargoFacturado` (`contabilidad/adaptadores/sqlite/imputaciones.go:~105`) no verifica filas afectadas = 1. | corregido |
| 4 | IMPORTANTE | fiscal 2 | `fiscal/dominio/politica.go:63` receptor con IVA 5 fijo; el plan dice leer `arca_condicion_iva_receptor_default`. | corregido (`NuevaPoliticaConReceptor`, default 5) |
| 5 | IMPORTANTE | fiscal 3 | CUIT inexistente/inactivo (`ErrNoRows`) se trata como «falta PV» y reintenta eterno (`facturacion.go:203-209`). Distinguir o dejar en el ADR. | corregido (error claro «el CUIT … no está dado de alta»; reintenta sin tope, ver con ADR 0040) |
| 6 | IMPORTANTE | pagos 1 | `Alt+W` digital sin idempotencia ante reintento (dos `PAGO`). Clave por envío o riesgo aceptado en ADR 0040. | decidir (propongo: riesgo aceptado en ADR, a `docs/ideas.md`) |
| 7 | IMPORTANTE | alcance 2, seguridad 2, pagos 6 | `Alt+W` digital Manual sin PIN para Cajero (dec. 1 del delegado). RN-21 pide PIN solo si el operador es Cajero y hoy siempre es el Dueño: anotar `// TODO PC-4` y en ADR. | solo documentar |
| 8 | IMPORTANTE | fiscal 1 | Decisión 8 (devolución sin NC ni bloqueo) contradice el maestro 7.4 (venta con comprobante `PendienteCAE` no se devuelve). Registrar como desvío en ADR 0040 y como requisito de T-PC3-07. | solo documentar |
| 9 | IMPORTANTE | caja 1,2,3 | (a) `Alt+W` digital cierra el modal sin aviso: mostrar `avisoCaja` «Cobro anotado…». (b) limpiar `cuitsFactura` en `establecerVenta`. (c) selector de CUIT sin prueba ni foco: enfocar el `select` y probar con 2 CUIT. | corregido (frontend: aviso «Cobro anotado.» en Alt+W digital, `cuitsFactura` limpio en `establecerVenta`, foco en el selector; pruebas Vitest y e2e con 2 CUIT simulados) |
| 10 | IMPORTANTE | pruebas 1–5 | Mutantes vivos: guard `parte<=0` con solo digitales y 2 CUIT; `AlternarFactura` con cobro abierto (`factura_tras_cobro`); reentrega de `C` tras `Descartado`; `errPuntoVentaCambio`; `planCC` con abono mixto CARGO + SALDO_INICIAL (monto del comprobante). Agregar las 5 pruebas. | corregido (5 pruebas + dos extras en `facturacion_ronda1_test.go` y `factura_manual_ronda1_test.go`) |
| 11 | IMPORTANTE | alcance 4,5 | F6 sin hacer: ADR 0040, propuesta 0029, CHANGELOG, línea en CLAUDE.md, encabezado «borrador v1» de `02-plan.md`. El ADR debe cubrir: `facturado=1` es intención, no prueba de factura; índice único de 0020 falla si ya hubiera dos `C` por venta; subprueba cambiada de 0019; `cuit_factura` solo en payload; desvíos 5 y 8; abonos viejos regularizados `facturable=0`; PIN en PC-4; QR/Point en `Alt+W` a ideas. | F6 |
| 12 | IMPORTANTE (e2e) | verificación | `e2e/caja-modos.spec.ts:427` esperaba «Desde PC-3» en `alternar_factura`; ahora está habilitada. Prueba corregida (cambio a propósito). | corregido, sin recorrer |

## Menores (corregir si es barato; si no, `docs/ideas.md`)
caja 4 (`abrirModalCobroCC` espera red antes de abrir), caja 5 (`audio.error()` en `alternarFacturaTicket` sin ítems), caja 6 (rótulo del botón con estado), caja 7 (formato), seguridad 1 (detalle de auditoría distinto a caja), datos 3/4/5/6, dinero (`>=` en imputación, mínimos), pruebas 6–8 (monto 0, comprobante sin CUIT, `C` con vuelto en integración), alcance 6/8.

## Notas
- Seguridad, datos (salvo 1), dinero: sin bloqueantes. Triggers de `imputacion_cc`, outbox en la misma transacción, `efectivo esperado` sin inflar: verificados por lectura.
- Después de corregir: ronda 2 con alcance, fiscal, pagos, pruebas y caja; luego F5.

## Ronda 2 (2026-12-11) — alcance, fiscal, pagos, pruebas, caja
Sin BLOQUEANTES. Las filas 1–5, 9, 10 y 12 se confirmaron corregidas por lectura. Mutación: 11 mutantes, 10 muertos, 1 vivo. Es la última ronda (máximo 2): lo que sigue se corrige sin otra ronda o va al ADR.

| # | Sev. | Origen | Hallazgo | Propuesta | Estado |
| :-- | :-- | :-- | :-- | :-- | :-- |
| R1 | IMPORTANTE | pruebas 10, pagos 2, fiscal | `cobro_parcial.go:335` (`cuitFacturaDelCobro` en `confirmarIntegrado`) sin prueba: mutante vivo. Hoy `parteSinPago` es siempre 0. | Prueba unitaria que fuerce `parte>0` con `C` y 2 CUIT (`ErrCuitFacturaRequerido`); si no se puede forzar, comentario «hoy inalcanzable» + ADR 0040. Además resolver el CUIT antes de abrir el intento no hace falta hoy: dejar comentario. | corregido (hoy inalcanzable: comentario en cobro_parcial.go, sin prueba) |
| R2 | IMPORTANTE | pagos 1 | Cobros digitales de `Alt+W` (pago con `movimiento_cc_id`, sin `venta_id`) no entran al cierre por medio/cuenta/lote (`contabilidad/adaptadores/sqlite/cierres.go:50,101` filtran `venta_id IS NOT NULL`). | Decidir con el Dueño delegado (motivo A): sumarlos al cierre, o limitación en ADR 0040 + `docs/ideas.md`. Propongo limitación documentada (alcance congelado; el efectivo esperado ya está bien). | corregido (decisión del Dueño delegado: opción a acotada a cuenta y lote) |
| R3 | IMPORTANTE | alcance 1, fiscal, pagos 3 | CUIT inexistente hace fallar el evento entero (no crea los comprobantes de otros CUIT de la venta); reintenta sin tope. | Desvío a ADR 0040 (hoy no se da por la base: `cuenta_cobro.cuit` obligatorio). | pendiente (ADR) |
| R4 | MENOR | alcance 2, fiscal | Comentario/mensaje dicen «inactivo» pero la consulta no filtra `activo` (bien por RN-16). | Corregir texto en `facturacion.go:~192,212`. | corregido (texto) |
| R5 | MENOR | fiscal | `arca_condicion_iva_receptor_default` sin validar (valor ≠ 5 → rechazos R). | Validar al arranque que sea 5 por ahora, o ideas.md. | corregido (arranque falla si ≠ 5; prueba) |
| R6 | MENOR | pagos 4 | `imputar` (`clientes.go:~371`): `ErrAbonoSinDeuda` saldría crudo (500). | Mapear a `DatosInvalidos`. | corregido (DatosInvalidos; prueba) |
| R7 | MENOR | pagos 5, 3 | Pago digital de cuenta sin CUIT se descarta con `Warn`; `Warn` cada 5 min sin tope. | ADR 0040. | pendiente (ADR) |
| R8 | MENOR | alcance 4, 6; pruebas | Aviso «Cobro anotado.» sin e2e de cableado; archivos `*_ronda1_test.go` (renombrar); prueba de servicio con CUIT elegido inválido. | Renombrar/fusionar si es barato; resto a ideas.md. | pendiente |
| R9 | MENOR | caja | Selector de CUIT sin valor por defecto con 2+ aptos (seguro); foco no se repite si cambia el tramo. | Sin cambio. | aceptado |

Caja: sin hallazgos importantes. Falta correr `make test-e2e` completo (F4 e2e) tras las correcciones.
