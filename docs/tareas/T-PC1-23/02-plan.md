# Plan — T-PC1-23 Cuentas de cobro y medios en modo Manual

Estado: **aprobado** (2026-12-07)

## Resumen (lo que ve el Dueño)
En el cobro (`Espacio`) se habilitan Transferencia (`2`), QR (`3`) y Tarjeta (`4`) en modo Manual sobre cuentas asociadas a un `CUIT_MONOTRIBUTO`, además de pagos mixtos `1`–`5`, recargo por cuotas en tarjeta, devoluciones por esos medios (`Alt+T`), arqueo por cuenta en `X`/`F2`/`Z` y conciliación por lote de tarjeta al cierre `Z` (con aviso no bloqueante). También queda la API CRUD de CUITs y cuentas con PIN (`T-PC1-24` suma la pantalla).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0013_cuentas_cobro_manual.sql` | nuevo | Tablas `cuit_monotributo`, `cuenta_cobro`, `conciliacion_lote` y FK de `pago.cuenta_cobro_id` |
| `backend/internal/pagos/{dominio,servicio}/*` | nuevo | Entidades CUIT/cuenta, puerto `TerminalTarjeta`, CRUD con PIN y consultas para caja |
| `backend/internal/pagos/adaptadores/{manual,falso,sqlite,usuarios,http}/*` | nuevo | `TerminalManual`, `TerminalFalsa`, SQLite CUIT/cuentas, `VerificadorPIN` y API `/api/cuits`, `/api/cuentas-cobro` |
| `backend/internal/shared/config/config.go` | modif. | Flag `POS_TERMINAL` (`manual` \| `falso`) |
| `backend/internal/pos/{dominio,servicio}/*` | modif. | Medios `2`/`3`/`4`, recargo tarjeta `AJUSTE`, devolución manual, `COBRO_DIGITAL_MANUAL` y puerto `Pagos` |
| `backend/internal/pos/adaptadores/{pagos,http,sqlite}/*` | modif. | Puente a `pagos`, JSON de cobro/devolución y `VentaParaTicket` con datos de pago |
| `backend/internal/contabilidad/{dominio,servicio,adaptadores/sqlite,adaptadores/http}/*` | modif. | Pagos/devoluciones por cuenta y tarjeta, `ErrCuponRepetido`, arqueo por cuenta y `conciliacion_lote` |
| `backend/internal/hardware/{dominio,adaptadores}/*` | modif. | Impresión de ventas por cuenta (`X`/`Z`), lotes conciliados (`Z`/`F6`) y rótulos `2`/`3`/`4` en ticket |
| `backend/cmd/server/{main.go,inicio.go}` | modif. | Inyección de `pagos`, `TerminalTarjeta` y rutas HTTP |
| `backend/internal/modulos_test.go` | modif. | Guardarraíl hexagonal `TestPagos_DominioSinInfraestructura` y aislamiento `pos`↔`pagos` |
| `frontend/src/lib/{dinero,cuentasApi,cobro,ticket,cajaApi}.ts` | modif./nuevo | Aritmética entera `%` tarjeta (`BigInt`), cliente `/api/cuentas-cobro`, validación `1`–`5` y lotes |
| `frontend/src/teclado/caja.ts` | modif. | Atajos `2`/`3`/`4` en `ModalCobro`, aislamiento de `P` en texto y bloqueo de ráfaga (RN-15) |
| `frontend/src/components/{ModalCobro,ModalDeclaracion,ResumenCierre,ModalConsultarVentas}.svelte` | modif. | Subpaneles `2`/`3`/`4`, mixtos `1`–`5`, recargo cuotas, lotes en `F2`/`Z` y devolución manual |
| `frontend/src/views/CajaPC.svelte` | modif. | Carga de cuentas habilitadas y contexto de foco de texto en cobro |
| `config/` | sin cambios | `atajos.json` ya define `1`–`5` en fijas y `features.json` ya trae `terminales: ["manual"]` |

## Diseño
- Módulos: `pagos` (dueño de `cuit_monotributo`, `cuenta_cobro` y `TerminalTarjeta`), `pos` (vía puerto `pos/servicio.Pagos` en `pos/adaptadores/pagos`), `contabilidad` (dueño de `pago` y `conciliacion_lote`; lee `cuenta_cobro` solo lectura como con `proveedor`) y `hardware`. `pos/dominio` y `pagos/dominio` sin imports de infra/adaptadores.
- Puertos y adaptadores: `pagos/dominio.TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`); real `pagos/adaptadores/manual.TerminalManual` (síncrono, sin red); falso `pagos/adaptadores/falso.TerminalFalsa` (aprueba, rechaza, timeout/error programable). Puerto `pagos/servicio.VerificadorPIN` con `pagos/adaptadores/usuarios`.
- Datos (`0013_cuentas_cobro_manual.sql`, `STRICT`, UTC):
  - `cuit_monotributo`: PK `cuit` (11 dígitos, validado con `shared/cuit.Normalizar`), `razon_social`, columnas fiscales de 7.2 nullables para PC-3, `activo`, timestamps; triggers `sin_delete`, `sin_reemplazo`, `inmutable`, `baja_con_cuentas`.
  - `cuenta_cobro`: columnas 7.2 (`id`, `cuit FK`, `tipo`, `nombre`, `alias`, `cvu`, `mp_*`, `terminal_id`, `token_cifrado`, `activo`, timestamps) + **`admite_transferencia`, `admite_qr`, `admite_tarjeta`** (*requiere ADR y propuesta*, `CHECK suma >= 1`); índice único `nombre` activo; triggers `sin_delete`, `sin_reemplazo`, `inmutable`, `nombre_unico_update`, `cuit_activo`.
  - **`conciliacion_lote`** (*requiere ADR y propuesta*, solo agregado): `(id, turno_id FK, cuenta_cobro_id FK, lote, esperado_centavos, declarado_centavos NULL, diferencia_centavos NULL, conciliado, usuario_id FK, created_at)`, `UNIQUE(turno_id, cuenta_cobro_id, lote)`, `CHECK ((declarado IS NULL) = (diferencia IS NULL))`, `CHECK (conciliado = 0 OR declarado IS NOT NULL)`, triggers `sin_reemplazo`, `sin_update`, `sin_delete`, `turno_abierto` (se inserta en `CerrarZ` antes de pasar el turno a `CERRADO`).
  - `pago` (`0007`): índice `pago_cuenta_cobro` + triggers `BEFORE INSERT/UPDATE` de FK a `cuenta_cobro(id)`.
- Estados (7.4): Venta `EnCurso → Confirmada` (`EvConfirmarDirecto`) y `Confirmada/DevueltaParcial → DevueltaParcial/Anulada`; no hay `EsperandoPago` ni `intento_cobro` (PC-2).
- Outbox: `VentaConfirmada` (`AbrirCajon` solo si hay `EFECTIVO`), `CajonAperturaPedida` en devolución solo con efectivo y `CajaImpresionPedida` (`X`/`Z`/`F6`). Ningún llamado a `TerminalTarjeta` dentro de `EnTransaccion`.
- Recargo por cuotas `AJUSTE`, `ValidarCobro` y `ValidarDevolucion`:
  - `ValidarCobro`: la suma de `tramos[].MontoCentavos` (base sin recargo) debe igualar `v.TotalFinalCentavos`; exige cuenta activa `MANUAL` compatible con el medio, y en `TARJETA` `marca_tarjeta`, `cuotas >= 1`, `lote`, `cupon` (`ultimos4` opcional). Calcula `recargo = dinero.AplicarPorcentaje(baseTarjeta, recargo_pb)` (1 cuota = `0` por defecto, editable `>= 0`).
  - `CobrarTicket`: fuera de tx verifica PIN (si fiado sobre límite) y llama `TerminalTarjeta.Cobrar`. Dentro de la `tx` única, si `recargo > 0`, agrega `item_venta` `AJUSTE` (`ModoImporte`, `ItemAjustadoID = nil`) y actualiza `venta` **mientras sigue `EnCurso`** (triggers `0006`); luego confirma la venta, inserta `PAGO` `TARJETA` por `baseTarjeta + recargo` (RN-04; un cupón duplicado devuelve `409 ErrCuponRepetido` y revierte todo incluido el `AJUSTE`), audita `COBRO_DIGITAL_MANUAL` (sin PIN en PC-1) y publica `VentaConfirmada`.
  - `ValidarDevolucion`: habilita `2`/`3`/`4` además de `1`/`5`. `ProrratearItemsVenta` ya prorratea el `AJUSTE` global positivo entre ítems (`Sum = v.TotalFinalCentavos = Sum(Pagos)`), por lo que devoluciones totales y parciales cuadran al centavo. El reintegro digital hereda `cuenta_cobro_id` del pago original con `lote = NULL, cupon = NULL` (no choca con `pago_cupon_manual`), exige turno abierto (salvo `FIADO` puro) y no abre cajón.
- API HTTP JSON (enteros `*_centavos` / `*_pb`):
  - `GET/POST /api/cuits`, `PUT /api/cuits/{cuit}`, `POST /api/cuits/{cuit}/{baja,reactivar}` (PIN + `CONFIGURACION_CAMBIADA`).
  - `GET/POST /api/cuentas-cobro` (`?incluir_bajas=1&medio=…`), `PUT /api/cuentas-cobro/{id}`, `POST /api/cuentas-cobro/{id}/{baja,reactivar}` (PIN + `CONFIGURACION_CAMBIADA`, sin exponer `token_cifrado`).
  - `POST /api/caja/ticket/cobrar`: suma `cuenta_cobro_id`, `marca_tarjeta`, `ultimos4`, `cuotas`, `recargo_pb`, `lote`, `cupon` y devuelve `recargo_tarjeta_centavos` + `pagos[]`.
  - `GET /api/ventas/{id}` y `POST /api/ventas/{id}/devoluciones`: `medios_remanentes` y `tramos` admiten `TRANSFERENCIA`, `QR`, `TARJETA`.
  - `cierre-x`, `cierre-z/previa`, `cierre-z`: suman `ventas_por_cuenta[]` y `lotes_tarjeta[]`; `cierre-z` acepta `conciliaciones_lote[]` (no bloqueante) y devuelve `lotes_pendientes` / `lotes_con_diferencia`.
- Frontend y teclado: `ModalCobro` habilita `2`/`3`/`4` y mixtos `1`–`5`, filtra cuentas por medio, calcula recargo con `BigInt`, inhibe `P` dentro de campos de texto y bloquea el lector en todos los subpasos (RN-15). `ResumenCierre` muestra totales por cuenta; `ModalDeclaracion` suma conciliación por `(cuenta, lote)` en `F2`/`Z`.

## Plan de pruebas

### Tanda 1 — Dominio (Go tabla y vectores compartidos)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCuitCuentaCobro_Validacion` | tabla Go | RF-07, RNF-08 | `backend/internal/pagos/dominio/entidades_test.go` |
| `TestValidarCobro_ManualesYMixtos` | tabla Go | RF-06, RF-53, RF-77, RN-04, RNF-12 | `backend/internal/pos/dominio/cobro_test.go` |
| `TestRecargoCuotas_VectoresYAjuste` | tabla + JSON | RN-04, RN-08, RNF-12 | `backend/internal/pos/dominio/cobro_test.go` + `testdata/dinero/recargo_cuotas.json` |
| `TestValidarDevolucion_ManualesYProrrateo` | tabla Go | RF-33, RN-08 | `backend/internal/pos/dominio/devolucion_test.go` |
| `TestConciliacionLote_Diferencias` | tabla Go | RF-20, RN-22 | `backend/internal/contabilidad/dominio/cierre_test.go` |

*Bordes Tanda 1:* suma de tramos sin redondear cobros, recargo 1 cuota = 0 % y mitad lejos de cero en `pb`, devolución parcial con `AJUSTE` prorrateado al centavo, cuenta inactiva o incompatible con el medio, campos obligatorios de tarjeta y diferencia negativa/cero/pendiente en lote.

### Tanda 2 — Integración (SQLite temporal, HTTP, Terminal, outbox, RN-21 y golden ESC/POS)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestMigracion0013_RestriccionesYTriggers` | SQLite temp | RF-07, RN-12, RN-22 | `backend/internal/shared/db/migrar_test.go` |
| `TestPagos_TerminalManualYFalsaYCrudPIN` | int. + HTTP | RF-07, RF-46, RF-53, RN-21, RNF-08 | `backend/internal/pagos/adaptadores/{manual,falso,http}/pagos_test.go` |
| `TestCobroManual_MixtoOutboxYOffline` | int. + HTTP | RF-06, RF-46, RF-77, RN-04, RN-21, CP-39, HU-16 `@PC-1` | `backend/internal/pos/{servicio,adaptadores/http}/cobro_test.go` |
| `TestTarjetaManual_CuponUnicoYRollback` | SQLite temp | RF-53, RN-04, RN-12, RNF-13 | `backend/internal/pos/servicio/cobro_test.go`, `contabilidad/adaptadores/sqlite/ventas_test.go` |
| `TestDevolucionManual_SinChoqueUnicidad` | SQLite temp | RF-33, RN-08, RN-12 | `backend/internal/pos/servicio/devolucion_test.go` |
| `TestArqueoPorCuentaYConciliacionZ` | SQLite + HTTP | RF-20, RN-22, CP-39 | `backend/internal/contabilidad/adaptadores/{sqlite/cierres,http/turno}_test.go` |
| `TestImpresion_TicketYCierresCuentaLote` | golden ESC/POS | RF-20, RN-22, CP-39 | `backend/internal/hardware/dominio/golden_test.go`, `testdata/escpos/` |
| `TestPagos_DominioSinInfraestructura` | guardarraíl | RNF-08 | `backend/internal/modulos_test.go` |

*Bordes Tanda 2:* `409 ErrCuponRepetido` revierte `AJUSTE` y deja venta `EnCurso`; reintegro digital hereda `cuenta_cobro_id` con `lote/cupon` `NULL`; `TerminalFalsa` rechaza/timeout sin tocar `tx`; sin internet; CRUD CUIT/cuentas exige PIN y no expone `token_cifrado`.

### Tanda 3 — Pantalla (Vitest y Playwright)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `recargoCuotasYValidacionManual` | Vitest + JSON | RF-06, RF-53, RF-77, RNF-12 | `frontend/src/lib/{dinero,cobro}.test.ts` + `testdata/dinero/recargo_cuotas.json` |
| `tecladoCobroManualYLector` | Vitest | RN-15, RNF-16 | `frontend/src/teclado/caja.test.ts` |
| `cobroManualYMixto_HU16_CP39` | Playwright | RF-06, RF-77, CP-39, HU-16 `@PC-1` | `frontend/e2e/caja-cobro.spec.ts` |
| `tarjetaConciliadaEnZ_YDevolucion` | Playwright | RF-20, RF-33, RF-53, RN-04, RN-22 | `frontend/e2e/{caja-cobro,caja-cierre,ajustes-devoluciones}.spec.ts` |

*Bordes Tanda 3:* bloqueo de ráfaga (`lector_umbral_ms`) en subpasos `2`/`3`/`4`; `P` libre en inputs de marca/lote/cupón; HU-16 ($13.000 `2` sin cajón; $7.000 `1` + $13.000 `3` con cajón y arqueo) offline; tarjeta Manual (marca, cuotas, recargo, cupón, lote) conciliada en `Z` sin bloquear.

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-23`.
- Criterio manual para el Dueño: alta de CUIT y cuentas `MANUAL` por API, cobro `2`/`3`/`4` y mixto `1`+`3`, conciliación de lote en `Z`, impresos X/Z y devolución en `Alt+T`.
- [Persona]: ninguno.

## Decisiones
- ADR necesarios: `docs/decisiones/0024-cuentas-cobro-manual-recargo-lotes.md` (`cuenta_cobro.admite_*`, `conciliacion_lote`, `COBRO_DIGITAL_MANUAL`, `POS_TERMINAL`).
- Propuestas al documento maestro: `docs/propuestas/0016-cuentas-cobro-manual-conciliacion-lote.md` (7.2 `CUENTA_COBRO.admite_*` y `CONCILIACION_LOTE`, RN-21/22, 11.1).
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja.

## Fuera de alcance
- Pantalla Configuración UI para ABM de CUITs y cuentas → `T-PC1-24`.
- `INTENTO_COBRO`, `EsperandoPago`, QR dinámico, polling MP, transferencias automáticas y MP Point → `PC-2`.
- Factura C por pago digital, `CUIT_RUBRO`, tope anual, condición IVA y `C` → `PC-3`; PIN de Cajero en manual → `PC-4`; Payway → `PC-6`.
- Cobro de cuenta corriente `Alt+W` por medios digitales (sigue solo efectivo en PC-1).

## Riesgos
- **Rollback de `AJUSTE` si falla el cobro:** insertar el `AJUSTE` dentro de la misma `EnTransaccion` del cobro garantiza que un cupón duplicado (`ErrCuponRepetido`) no deje un recargo huérfano en el ticket `EnCurso`.
- **Reembolso de tarjeta con `lote`/`cupon` nulos:** los pagos negativos de devolución deben omitir `lote`/`cupon` para no chocar con `UNIQUE(cuenta_cobro_id, lote, cupon)` de `0007`.
- **Atajo `P` vs. texto en Tarjeta:** en `teclado/caja.ts` se inhibe `P` cuando el foco está en un campo de texto (`marca`/`lote`/`cupon`) para no interceptar letras al escribir.
