# Implementación — T-PC6-13

Modo backend, carril c4 (motor claude), F3 en cuatro tandas en paralelo con `dev-backend`, sobre el plan aprobado (`02-plan.md` § «Ajustes de la Parada 1»).

| Tanda | Qué | Archivos principales |
| :--- | :--- | :--- |
| previa | `reloj.ZonaAR()` única con `time/tzdata` (PC-5 H7) | `shared/reloj/zona.go` |
| A | `dinero.CostoEstimado` y `MargenRequerido` hacia arriba (PC-5 H4, vector `testdata/dinero/piso_costo.json`); ayudantes de porcentaje y vigencia de cartel/publicación (H5); `CambiarEstado` con `desde` y `transicion_invalida` + prueba de PIN fuera del log (H10) | `shared/dinero`, `ofertas/{dominio,servicio,adaptadores/sqlite}`, `pos/dominio/rentabilidad.go` |
| B | Migración `0050_pendientes_menores` (renumerada al integrar; tabla `foto_quitar_fondo_uso` de solo agregado, trigger `venta_receptor_forma_insert`, índices `cuit_rubro_rubro` y `dispositivo_operador`); tope `foto_quitar_fondo_por_dia` (429 `tope_quitar_fondo`), registro del uso en transacción corta antes de Gemini; `quitar-fondo` en `Vedadas`; `(*Cliente).enviar` único de Gemini (H6) | `compras_ia/**`, `shared/permisos/rutas.go`, `cmd/server/llmclave.go`, `config/ia.json` |
| C | Fiscal: tipos de cortes a dominio (PC-3 H4), `Emisor.AdoptarEnTx` (H5), `BloqueoNC`/`publicarEmision` (H6), log de condiciones IVA sin error crudo (H9), un Warn por pago sin CUIT (H13 R7), conciliación `doble_comprobante`/`cuit_distinto`/sin CSV vacío/tope del mes/borde 24 h (PC-5 H19 a–d, H20), Precisión ADR 0056 #3 | `fiscal/**` |
| D | Estados de backups en dominio + contrato (PC-4 H6), roles y `TraducirErrorPIN` (H7), `NombreDe`/`ErrBackupNoExiste`/salud fiscal (H8), limpieza (H10), sha256 de Drive (H12a), caché «más vendidos» 1 h (PC-5 H18), `cargarJSON[T]` (H7), guarda `TerminalSinIntento` (PC-2 H8), `ControlLimiteMP` en el constructor (PC-2 H4), contrato de eventos del outbox (PC-3 H7) | `backups`, `shared/{usuarios,operador,permisos/permisos.go}`, `catalogo/servicio/sinonimos.go`, `pagos`, `cmd/server/{salud,configjson,contratos_test}.go` |

## Desvíos respecto del plan
- Nombres: el adaptador es `usos_fondo.go` y el puerto `RegistroUsosFondo` (el plan decía `fondo_usos.go` / `RegistroUsosQuitarFondo`). Las pruebas tienen nombres distintos a los del plan de pruebas; la trazabilidad la dan las citas (`// RF-56`, `// PC-5 H4`…).
- La guarda de PC-2 H8 vive en `pagos/servicio.CobrarTerminal` (por donde pasa `pos` vía el puerto), no en `pos/servicio/cobro.go`.
- `TestCartel_Vigencia` caso `03:00:00Z` cambió a «al 31/12/2026» por la semántica única de `hasta` inclusiva (ADR 0054 #7).
- `CostoEstimado` redondea por magnitud (una devolución da exactamente −costo de la venta), agregado en la revisión.
- «Quitar fondo» sin registro de usos falla cerrado (`ia_no_disponible`), agregado en la revisión.
- Ninguna prueba de CP-66, CP-67, CP-58 ni CP-61 cambió de valor (condición 2 del Dueño delegado).
- Al traer main (T-PC6-01) se resolvieron conflictos aditivos en `compras_ia` (config y `Deps`); `postearInteraction` de listas pasa por `enviar`.
