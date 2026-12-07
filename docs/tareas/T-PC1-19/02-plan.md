# Plan — T-PC1-19 Ajustes, devoluciones y anulaciones

Estado: **aprobado**

## Resumen (lo que ve el Dueño)
Desde la caja se pueden aplicar recargos (`E`) y descuentos (`D`, con PIN) por ítem o al total, agregar señas y envases al ticket (y devolverlos si no hay ticket), abrir el cajón sin venta (`G`, con PIN) y consultar/devolver ventas desde `Alt+T` (efectivo o ajuste CC) con auditoría RN-21 completa. Se prueba por dominio, SQLite, API HTTP y flujo Playwright en caja, más una prueba integral de la tabla RN-21.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0009_devoluciones.sql` | nuevo | Tabla `devolucion` (`STRICT`, solo agregado, `tipo` VENTA/SENA/ENVASE) |
| `backend/internal/pos/dominio/{ajustes,devolucion}.go` | nuevo | Reglas `E`/`D`, `SENA`/`ENVASE`, prorrateo y validaciones de devolución |
| `backend/internal/pos/dominio/{ticket,errores}.go` | modif. | Anular `AJUSTE` vinculados en `Supr`, `PINRequerido` con mensaje propio |
| `backend/internal/pos/servicio/{ajustes,devolucion,cajon}.go` | nuevo | Casos de uso: ajustes, señas/envases, devoluciones y cajón `G` |
| `backend/internal/pos/servicio/{servicio,ticket,eventos}.go` | modif. | Puerto `RegistradorDevoluciones`, acciones RN-21, cascada `Supr`, `DevolucionID` |
| `backend/internal/pos/adaptadores/sqlite/{repositorio,devoluciones}.go` | modif./nuevo | Queries de ventas/devoluciones, update `devuelto_milesimas` y estado |
| `backend/internal/pos/adaptadores/{contabilidad,falso}/*` | modif. | Implementa `RegistradorDevoluciones` real y doble programable |
| `backend/internal/pos/adaptadores/http/{rutas,ajustes,devoluciones}.go` | modif./nuevo | Endpoints HTTP de ajustes, señas/envases, `G` y devoluciones |
| `backend/internal/contabilidad/{dominio,servicio,adaptadores/sqlite}/clientes.go` | modif. | `RegistrarDevolucionEnTx` (`PAGO` negativo en turno actual y `MOVIMIENTO_CC` `AJUSTE`) |
| `backend/internal/hardware/servicio/manejadores.go` | modif. | Campo `DevolucionID` opcional en payload de `CajonAperturaPedida` para log |
| `frontend/src/teclado/{acciones,caja}.ts` | modif. | Habilita `E`, `D`, `G`, `Alt+T` y acciones de modal |
| `frontend/src/lib/{ticket,devolucionesApi}.ts` | modif./nuevo | Clientes HTTP de ajustes, señas/envases, cajón y devoluciones |
| `frontend/src/stores/ticket.svelte.ts` | modif. | Acciones de ajuste y seña/envase en el ticket en curso |
| `frontend/src/components/{ModalAjuste,ModalAbrirCajon,ModalConsultarVentas,ModalSenaEnvase}.svelte` | nuevo | Modales de `E`/`D`, PIN `G`, `Alt+T` mínimo y señas/envases |
| `frontend/src/views/CajaPC.svelte` | modif. | Botones rápidos seña/envase, render `AJUSTE`/`SENA`/`ENVASE`, modales |

## Diseño
- **Módulos y puertos:** `pos` orquesta ticket, `AJUSTE`, `SENA`/`ENVASE`, `DEVOLUCION` y apertura `G`; `contabilidad` persiste `PAGO` negativo y `MOVIMIENTO_CC` `AJUSTE` vía puerto `pos/servicio.RegistradorDevoluciones` (doble en `pos/adaptadores/falso`); `hardware` consume `CajonAperturaPedida`. `pos/dominio` solo importa `shared/dinero`.
- **Datos (`0009_devoluciones.sql`):**
  - `devolucion` (`STRICT`): `id`, `venta_id` (nullable solo si `tipo IN ('SENA','ENVASE')`), `tipo` (`'VENTA'|'SENA'|'ENVASE'`, **ADR 0020**), `usuario_id`, `autorizado_por`, `motivo` (1..500), `total` (0/1), `monto_centavos` (`1..MaxImporteCentavos`), `fecha_hora`, `created_at` (UTC ms); `CHECK ((tipo = 'VENTA') = (venta_id IS NOT NULL))`, `CHECK (tipo = 'VENTA' OR total = 1)`.
  - Índices: `devolucion_venta(venta_id) WHERE venta_id IS NOT NULL`, `devolucion_fecha(fecha_hora, id)`.
  - Triggers solo agregado: `devolucion_sin_reemplazo`, `devolucion_sin_update`, `devolucion_sin_delete`.
  - Triggers existentes (`0006`): actualizar `item_venta.devuelto_milesimas` **antes** de `UPDATE venta SET estado` (`item_venta_solo_curso`), y `UPDATE venta SET estado = ? WHERE id = ? AND estado = ?` sin tocar `fecha_hora`/`motivo_cancelacion` (`venta_estado_final`).
- **Estados (7.4):** `Confirmada → DevueltaParcial`, `DevueltaParcial → DevueltaParcial`, `Confirmada → Anulada`, `DevueltaParcial → Anulada` vía `EstadoVenta.Aplicar` + 1 fila afectada.
- **Outbox / WS:** `G` y devoluciones con efectivo publican `CajonAperturaPedida` (ventana 60 s, `Despertar()` tras commit); avisos WS `impresora` (`objeto: "cajon"`).
- **API HTTP:**
  - `POST /api/caja/ticket/ajustes` `{tipo:"RECARGO"|"DESCUENTO", alcance:"TOTAL"|"ITEM", item_id?, modo:"IMPORTE"|"PORCENTAJE", valor, descripcion?, pin?}` → `200 {"venta"}` (`D` PIN + `DESCUENTO_MANUAL`; `E` sin PIN + `RECARGO_MANUAL`).
  - `POST /api/caja/ticket/senas-envases` `{tipo:"SENA"|"ENVASE", monto_centavos, cantidad?, descripcion?}` → `200 {"venta"}`.
  - `POST /api/caja/cajon/abrir` `{pin}` → `202 {"abierto":true}` (con o sin turno, `CAJON_ABIERTO`, pulso 60 s).
  - `GET /api/ventas?numero_ticket=&limite=` → `200 {"ventas":[...]}` y `GET /api/ventas/{id}` → `200 {"venta","pagos","devoluciones","remanente_centavos","medios_remanentes","items_devolvibles"}`.
  - `POST /api/ventas/{id}/devoluciones` `{motivo, total, items:[{item_id,cantidad_milesimas}], tramos?, pin}` → `201 {"devolucion","venta","abrir_cajon"}`.
  - `POST /api/caja/senas-envases/devolucion` `{tipo:"SENA"|"ENVASE", monto_centavos, motivo, pin}` → `201 {"devolucion","abrir_cajon":true}`.
- **Reglas clave:**
  - **PIN fuera de tx:** en `D`, `G` y devoluciones se pre-valida en lectura, `s.pin.VerificarDueno` fuera de SQLite, y dentro de `EnTransaccion` se re-verifica estado/totales (`ErrTicketModificado`/`ErrTransicionInvalida`).
  - **`Supr` y `AJUSTE`:** `E`/`D` bloquean neto de ítem `<= 0` y `total_final_centavos <= 0`. `Supr` que borra/decrementa ítem con ajuste propio anula en 0 sus `AJUSTE` vinculados (y globales si queda sin ítems no-ajuste); rechaza si el total restante quedaría `<= 0`.
  - **Prorrateo de devoluciones:** ajustes por ítem + `dinero.Prorratear(ajustes_totales, netos_items)`; parcial usa diferencia acumulativa `Acum(D+Δ) - Acum(D)`; total usa `total_final - ya_devuelto`. Efectivo imputa `PAGO` negativo al **turno abierto actual**; fiado registra `MOVIMIENTO_CC` `AJUSTE` negativo (`nota = motivo`) sin cajón; mixto reparte sin exceder lo cobrado por medio.
  - **Señas/envases sin ticket:** `DEVOLUCION` (`tipo: SENA|ENVASE`, `venta_id: NULL`) + `PAGO` negativo `EFECTIVO` en turno actual + pulso 60 s + PIN + `DEVOLUCION_REGISTRADA`; impacta `RN-22` sin afectar ventas.
- **Frontend:** habilita `E`, `D`, `G`, `Alt+T` en `ACCIONES_IMPLEMENTADAS` (`H` automático); botones rápidos `+ Seña`, `+ Envase` y `Devolver seña/envase`; modales nuevos con `TipoModal = 'ignorar'` (`RN-15`, `esDeRafaga`).

## Plan de pruebas

### Tanda 1 — Dominio Go (tablas)
| Prueba | Tipo | Cubre | Archivo | Foco / casos borde |
| :--- | :--- | :--- | :--- | :--- |
| `TestAjuste_PorcentajeImporteYSenas` | tabla Go | `RN-08`, `RF-35` | `backend/internal/pos/dominio/ajustes_test.go` | `E`/`D` en `$` y `%`, por ítem/total, rechazo neto o `total <= 0`, `SENA`/`ENVASE` |
| `TestTicket_SuprCascadaAjustes` | tabla Go | `RN-08`, `HU-17` | `backend/internal/pos/dominio/ticket_test.go` | `Supr` anula `AJUSTE` vinculados (y globales sin ítems); rechaza `total <= 0` |
| `TestDevolucion_ProrrateoYLimites` | tabla Go | `RF-33`, `RN-08`, `CP-41` | `backend/internal/pos/dominio/devolucion_test.go` | `Acum(D+Δ)-Acum(D)` con ajuste previo, total `final-devuelto`, parcial neto `<= 0`, transiciones 7.4 |

### Tanda 2 — Integración SQLite, servicio, HTTP y RN-21
| Prueba | Tipo | Cubre | Archivo | Foco / casos borde |
| :--- | :--- | :--- | :--- | :--- |
| `TestMigracion0009_Devoluciones` | integración SQLite | `RF-33`, `RF-35` | `backend/migrations/devoluciones_test.go` | `STRICT`, `CHECK` `tipo`/`venta_id`/`total=1` y triggers solo agregado |
| `TestAjustesYSenas_Servicio` | integración SQLite | `RF-35`, `RN-08`, `RN-21` | `backend/internal/pos/servicio/ajustes_test.go` | `D` con PIN (`DESCUENTO_MANUAL`) vs `E` sin PIN (`RECARGO_MANUAL`), `SENA`/`ENVASE`, `Supr` cascada, `ErrTicketModificado` |
| `TestDevolucion_EfectivoFiadoYTurno` | integración SQLite | `RF-33`, `RN-08`, `RN-22`, `HU-17`, `CP-41` | `backend/internal/pos/servicio/devolucion_test.go` | `CP-41` ($10.000→$3.000), `HU-17` fiado (`MOVIMIENTO_CC` `AJUSTE` sin cajón), `RN-22` turno actual sobre venta de turno cerrado, mixto, offline |
| `TestDevolucion_SenaEnvaseSinTicket` | integración SQLite | `RF-35`, `RN-22`, `HU-17` | `backend/internal/pos/servicio/devolucion_test.go` | `SENA`/`ENVASE` con/sin ticket en arqueo `RN-22` y pulso `CajonAperturaPedida` 60 s |
| `TestCajon_AbrirSinVenta_PIN` | integración SQLite | `RN-21`, `RF-39` | `backend/internal/pos/servicio/cajon_test.go` | `G` con y sin turno, PIN fuera de tx, `CajonAperturaPedida` + `CAJON_ABIERTO` + `FakeImpresora` |
| `TestSQLite_DevolucionesYContabilidad` | integración SQLite | `RF-33`, `RN-22`, `HU-17` | `backend/internal/pos/adaptadores/sqlite/devoluciones_test.go`, `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go` | orden triggers `0006` (`devuelto_milesimas` antes de `venta.estado`), `PAGO` negativo y `AJUSTE` CC |
| `TestHTTP_AjustesDevolucionesCajon` | integración HTTP | `RF-33`, `RF-35`, `RN-21` | `backend/internal/pos/adaptadores/http/devoluciones_test.go` | `ajustes`, `senas-envases`, `cajon/abrir`, `GET /api/ventas`, `devoluciones` (200/201/202/400/403/409) |
| `TestRN21_TablaCompletaPC1_19` | integración app | `RF-46`, `RN-21` | `backend/cmd/server/rn21_test.go` | toda la tabla RN-21 hasta T-PC1-19: PIN sí/no y fila en `LOG_AUDITORIA` |

### Tanda 3 — Pantalla (Vitest y Playwright)
| Prueba | Tipo | Cubre | Archivo | Foco / casos borde |
| :--- | :--- | :--- | :--- | :--- |
| `teclado: E/D/G/Alt+T, H y RN-15` | Vitest | `RF-27`, `RN-15` | `frontend/src/teclado/{caja,mapa,lector}.test.ts` | `E`/`D`/`G`/`Alt+T` habilitados, ayuda `H`, modales en `'ignorar'` + `esDeRafaga` con sonido de error |
| `e2e: ajustes, devoluciones, G y señas` | Playwright | `RF-33`, `RF-35`, `RN-08`, `RN-21`, `HU-17`, `CP-41` | `frontend/e2e/ajustes-devoluciones.spec.ts` | `HU-17`/`CP-41` efectivo y fiado, `E`/`D` + `Supr`, `G` con PIN, seña/envase con y sin ticket |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/guardarrailes.py --base 1ca7f391e0bc620bf23b4a1f6e324be271bf2d18`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-19`.
- Criterio manual: abrir `Alt+T`, devolver ítem con motivo y PIN verificando cajón/arqueo; anular venta fiada verificando `AJUSTE` CC; probar `E`, `D` + `Supr`, `G`, seña/envase en ticket y devolución sin ticket.

## Decisiones
- ADR `0020-ajustes-devoluciones-senas-cajon.md` (`devolucion.tipo` + `venta_id` nullable, prorrateo acumulativo, cascada `Supr` sin `DELETE`, `G` sin exigir turno).
- Propuesta `0011` al documento maestro (`devolucion.tipo`/`venta_id` nullable en RF-35 y `G` sin turno abierto).
- Dependencias nuevas: ninguna.

## Revisores previstos
`revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-pagos`, `revisor-seguridad`, `revisor-caja`, `verificador`.

## Fuera de alcance
- `Alt+T` completo (rango fechas, reimprimir cualquier venta) e informe `Alt+Z` → T-PC1-22.
- Devolución de medios digitales manuales y cuotas → T-PC1-23.
- Nota de Crédito C y bloqueo `PendienteCAE` → PC-3 (`T-PC3-07/08`).
- Sesión Cajero (`CP-20`) y tablero `RF-76`/`HU-15` → PC-4 / PC-6.

## Riesgos
- `UPDATE venta SET estado = 'Anulada'` antes de `UPDATE item_venta SET devuelto_milesimas` falla por `item_venta_solo_curso` → orden estricto en tx.
- Parcial de ítem con neto prorrateado `<= 0` → bloquear parcial y exigir devolución total.
- `VerificarDueno` dentro de `EnTransaccion` bloquea SQLite → siempre verificar PIN afuera y re-chequear versión en tx.
