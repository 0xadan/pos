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
