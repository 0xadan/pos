# Plan — T-PC2-07 Aprobación manual y pagos mixtos digitales

Estado: **borrador**

## Resumen (lo que ve el Dueño)
La caja podrá cobrar ventas mixtas combinando hasta 5 medios (incluidos QR, Transferencia y Point integrados en tramos parciales, e incluso repitiendo un mismo medio digital en distinta cuenta de cobro), aprobar manualmente cualquiera de ellos sin trabar la caja y vincular automáticamente el pago real que aparezca después en Mercado Pago (QR, Point y transferencias en `COBRO_RECIBIDO`) sin duplicar `PAGO` ni `outbox`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/pagos/adaptadores/sqlite/intentos.go` | modif. | Generaliza `VincularPagoManual` por medio; `PagoExternoUsado` contempla intentos `Aprobado`; suma `IntentosDeVenta` e `IntentoAprobadoPorPagoID`. |
| `backend/internal/pagos/adaptadores/sqlite/cobros_recibidos.go` | modif. | Busca `PAGO` `TRANSFERENCIA` manual sin `id_externo` en ventana `RN-03`, vincula `pago.id_externo` + `cobro_recibido.pago_id` o pasa a `ARevisar`. |
| `backend/internal/pagos/servicio/{servicio,intentos,cobros_recibidos}.go` | modif. | Expone métodos de vínculo/intentos, inyecta `ventanaTransferencia` y resuelve vínculo 1:1 vs `ARevisar` (2+) en `ConsultarCobrosCuenta`. |
| `backend/internal/contabilidad/dominio/clientes.go` | modif. | En `ValidarCobroVenta` admite máx. 5 tramos y repetir medio digital si difiere `CuentaCobroID` (sin repetir `EFECTIVO`, `FIADO` ni `(medio, cuenta)`). |
| `backend/internal/pos/dominio/cobro.go` | modif. | Aplica regla de repetición por `(medio, cuenta)` y máx. 5 en `ValidarCobroConCuentas`, acumula montos y agrega `ValidarCobroRestante`. |
| `backend/internal/pos/servicio/{servicio,cobro}.go` | modif. | Orquesta cobro parcial/final en `CobrarTicket` (con múltiples tarjetas/recargos y bloqueo de cancelación/edición con tramos aprobados). |
| `backend/internal/pos/servicio/{cobro_qr,seguidor_qr,cobro_transferencia,cobro_point}.go` | modif. | Quita tope por total; guarda tramos `Aprobado` hasta completar total; `Timeout` + `PasadoManual` y vínculo D6/D1 en Point/QR. |
| `backend/internal/pos/adaptadores/{pagos/qr,contabilidad/adaptador}.go` | modif. | Expone nuevos métodos de `PagosQR` y soporta múltiples integrados en `RegistrarCobroVenta` (quita `len(tramos)==1`). |
| `backend/internal/pos/adaptadores/http/{ticket,cobro_qr}.go` | modif. | Expone `pagos_parciales` y `restante_centavos` en `GET /api/caja/ticket` y `GET /api/caja/ticket/cobro-qr`. |
| `backend/cmd/server/main.go` | modif. | Pasa la `transferencia_ventana` vigente a `svcPagos` para el vínculo en `COBRO_RECIBIDO`. |
| `frontend/src/lib/{cobro,ticket,cobroQR,cobrosRecibidos}.ts` | modif. | Espeja máx. 5 y unicidad `(medio, cuenta)`, parsea `pagos_parciales`/`restante_centavos` y excluye vinculados del panel caja. |
| `frontend/src/components/{ModalCobro,EsperaQR,EsperaTransferencia,EsperaPoint,PanelCobrosRecibidos}.svelte` | modif. | Lista dinámica de tramos (repetir digital en otra cuenta, integrados en mixto, resumen ya cobrado/restante, saldo parcial en espera). |
| `frontend/src/views/{CajaPC,CobrosRecibidos}.svelte` | modif. | Reabre `ModalCobro` al aprobar tramo parcial (`c.parcial`), bloquea edición/cancelación con cobros previos y muestra badge vinculado. |

## Diseño
- **Módulos:** `pagos` (persistencia de intentos, vínculo manual y `COBRO_RECIBIDO`), `contabilidad` (`ValidarCobroVenta` por `(medio, cuenta)`), `pos` (orquestación secuencial, cierre y API) y `cmd/server` (cableado de `transferencia_ventana`).
- **Puertos y adaptadores:** Sin puertos externos nuevos ni librerías fuera de `CLAUDE.md`. `POS_MP=falso` sigue usando los adaptadores falsos existentes (`OrdeneMP`, `PagosMP`, `TerminalPoint`). Se amplían los puertos internos `pos/servicio.PagosQR` y `pagos/servicio.Repositorio`.
- **Datos y migraciones:** **Sin migración nueva** (las tablas `0006`, `0007`, `0015` y `0016` ya cubren el diseño y no se editan migraciones aplicadas). `intento_cobro` admite múltiples filas `Aprobado` por venta (`intento_abierto_venta` y `intento_abierto_cuenta` solo filtran `Creado`, `EsperandoPago`, `Timeout`); `pago_inmutable` (`0007`) habilita anotar `id_externo` una vez sobre `aprobado_manual = 1`; `cobro_recibido_inmutable` (`0016`) habilita anotar `pago_id` una vez.
- **Estados (7.4):** Sin estados ni transiciones nuevas:
  - *Tramos integrados secuenciales:* Al iniciar el 1.º tramo integrado, `Venta` pasa `EnCurso → EsperandoPago`. Cada tramo integrado aprobado guarda su `INTENTO_COBRO` en `Aprobado` (con datos finales en `respuesta_json`, incluidos `pago_id`, `id_externo` y datos de tarjeta Point) y si `cubierto < total_final_centavos` la venta **permanece `EsperandoPago`** (lo que bloquea automáticamente edición/supr/pausa/cancelación `F11` en `ticketEditable` y el `Cierre Z` en `ContarBloqueosCierre`, evitando perder dinero ya cobrado). Si el 2.º+ intento falla/vence/se cancela/pasa a manual, `volverATicket` solo vuelve `EsperandoPago → EnCurso` si no hay intentos `Aprobado` previos; si los hay, mantiene `EsperandoPago` para completar el resto con Efectivo, Manual u otro medio. Recién cuando `cubierto == total_final_centavos` se ejecuta en una transacción: todos los `PAGO`s (integrados previos `aprobado_manual=0` + tramo(s) final(es)), `Venta → Confirmada` (`EvConfirmarIntegrado`) y **un solo evento `VentaConfirmada` en `outbox`** (con `AbrirCajon` solo si hay tramo `EFECTIVO`).
  - *Recargo de cuotas Point en mixto:* `IniciarCobroPoint` valida `monto_base <= restante` y crea el intento por `base + recargo` sin tocar `item_venta` (`ADR 0034`). Al aprobar (`processed`), `cobradoPoint` inserta el ítem `AJUSTE` y actualiza `venta.total_final_centavos` en `EsperandoPago` (`ActualizarTotalesEnCobro`). Así `restante = total_final_centavos - sum(aprobados)` y `SUM(pagos) == total_final_centavos` cierran exactos tanto si Point fue el 1.º tramo como el último.
  - *Unicidad e idempotencia ante pagos parciales:* `PagoExternoUsado` consulta tanto `pago(id_externo)` como `intento_cobro` en `Aprobado` (`$.id_externo` / `$.pago_id`), impidiendo que un tramo parcial ya aprobado (incluso `TRANSFERENCIA`) se reutilice en otra venta (`RN-12`) o entre como `COBRO_RECIBIDO` sin venta mientras espera el último tramo.
  - *Vínculo posterior unificado (`QR`, `Point` y `Transferencia` / `COBRO_RECIBIDO`):*
    - **QR / Point (`PasadoManual` en `Timeout`):** En `PasarCobroQRAManual` y `pasarPointAManual` (tras `Consultar` obligatorio `RN-14`), si no hubo respuesta ni orden cerrada en MP (`err != nil || o.Resultado == ""`), el intento pasa a `Timeout` con `pasado_manual: true` en `respuesta_json` (y `CobroQRActual` devuelve `nil` para no reabrir la espera tras F5). Si luego MP informa `processed`: con venta aún sin confirmar (`EnCurso`, `Pausada`, o `EsperandoPago` con `pasado_manual`), emite D6 `sin_cobrar` ("El cliente ya pagó $X..."); con venta ya confirmada, `VincularPagoManual` anota `id_externo` sobre el `PAGO` `aprobado_manual=1` coincidente en `(venta, cuenta, medio, monto)` (y si `CobrarTicket` corre tras D6, vincula y cierra `Timeout → Aprobado` en el acto); si no coincide (p. ej. cerró en Efectivo), emite D1 `sin_venta` auditado.
    - **Transferencia manual (`ConsultarCobrosCuenta`):** Al llegar un ingreso `Recibido` (`TRANSFERENCIA_CVU` / `ENVIO_MP`) no usado en `pago` ni de orden de caja, busca `PAGO`s `TRANSFERENCIA`, `aprobado_manual=1`, `id_externo IS NULL`, `estado='APROBADO'`, igual cuenta y monto en la ventana `RN-03` (`[pago.created_at - antes, pago.created_at + despues]` o ventana del intento manual de esa venta). **1 candidato exacto** (y sin otro ingreso del mismo lote compitiendo) → actualiza `pago.id_externo` y guarda `cobro_recibido` con `pago_id` (sin duplicar `PAGO` ni `outbox` ni disparar alarma de cobro sin venta). **2+ candidatos ambiguos** (o competencia en lote) → deja/pasa `cobro_recibido` a `ARevisar` (`RN-23.3`). **0 candidatos** → sigue flujo normal `Recibido`.
- **API:** Mismos endpoints (`POST /api/caja/ticket/cobrar`, `POST /api/caja/ticket/cobro-{qr,transferencia,point}`, `GET /api/caja/ticket`, `GET /api/caja/ticket/cobro-qr`, WS `cobro_qr` con `parcial` y `restante_centavos` opcionales usando `omitempty` para preservar `testdata/ws/cobro_qr.json`). Importes enteros `*_centavos`.
- **Frontend:** `ModalCobro.svelte` reemplaza los escalares por lista `tramosEditables` (máx. 5 total descontando `pagosParciales`), mantiene intactos los selectores/botones actuales cuando hay 1 tramo (`!enMixto`) y habilita repetir medio digital en otra cuenta, iniciar tramo integrado dentro de un mixto o pasarlo a Manual (`Confirmar a mano` / por tramo). `CajaPC.svelte` guarda el borrador del tramo restante mientras corre un tramo integrado parcial y reabre `ModalCobro` al llegar `parcial: true`.

## Decisiones
- ADR necesario: `docs/decisiones/0035-pagos-mixtos-y-vinculo-manual.md` (documenta mixtos secuenciales en `EsperandoPago`, repetición por `(medio, cuenta)`, `PasadoManual` en `Timeout` para Point/QR y criterio 1:1 vs `ARevisar` en `COBRO_RECIBIDO`). Sin cambios en `CLAUDE.md`.
- Propuestas al documento maestro: nota aclaratoria opcional sobre `RN-23.3` (vínculo 1:1 de transferencia manual vs `ARevisar` ante ambigüedad, en línea con `CU-01` Excepciones), sin editar `docs/analisis-funcional.md`.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-pagos, revisor-dinero, revisor-datos, revisor-seguridad, revisor-caja, verificador

## Fuera de alcance
- Facturación ARCA por cada `PAGO` digital en ventas mixtas (`CP-07`, `CP-35`, `HU-08`) y facturación automática de `COBRO_RECIBIDO` (`RF-81`) → PC-3 (`T-PC3-04`, `T-PC3-11`).
- Pedido de PIN al Cajero en `COBRO_DIGITAL_MANUAL` (`RN-21`) → PC-4 (`T-PC4-06`).
- Medición de 50 cobros QR seguidos y cierre de etapa PC-2 → `T-PC2-08`.
- Distinción en pantalla de caja entre `401/403` y "sin conexión" (anotado en ADR 0032).

## Riesgos
- **Bloqueo permanente si un cliente abandona un pago parcial:** Al impedir `F11` con ≥ 1 tramo `Aprobado` para no perder dinero ya acreditado, el cierre requiere completar el resto (p. ej. Efectivo o Manual) y luego, si corresponde, registrar una devolución (`RF-33`).
- **Ventana `RN-03` tras pasar a Manual en Transferencia:** Si el cajero pasó > `antes_min` en espera antes de confirmar a mano, usar `pago.created_at` puro no alcanzaría `p.Creado`; se mitiga incluyendo también la ventana del `INTENTO_COBRO` de transferencia de esa venta.
- **Ambigüedad en `COBRO_RECIBIDO` con múltiples ingresos idénticos:** Dos transferencias simultáneas de igual monto podrían enlazar arbitrariamente la primera con el único `PAGO` manual; se mitiga detectando colisión dentro del lote y enviando a `ARevisar`.
- **Regresión en `testdata/ws/cobro_qr.json` o E2E de cobro simple:** Se mitiga manteniendo `omitempty` en campos nuevos de `CobroQR` y conservando botones/testids exactos en `!enMixto`.

## Plan de pruebas
Sin red real (`POS_MP=falso`), sin `time.Sleep` (reloj falso) y SQLite en `t.TempDir()`. Montos en centavos y casos borde (5 vs 6 tramos, recargo en 1.º/último tramo, F5 tras manual).

**Tanda 1 — Dominio (Go tabla + Vitest lógica)**
| Prueba | Cubre | Qué verifica | Archivo |
| :--- | :--- | :--- | :--- |
| `TestValidarCobroVenta_MixtoDigitalPorCuenta` | RF-06, RF-08, RN-04, RN-12 | 5 tramos OK, 6 error; repite digital si difiere `CuentaCobroID`; rechaza repetir `EFECTIVO`, `FIADO` o `(medio, cuenta)` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestValidarCobroConCuentas_MixtoYRestante` | RF-06, RF-53, RN-04, RN-08 | `ValidarCobroConCuentas` y `ValidarCobroRestante` con parciales previos y acumulados | `backend/internal/pos/dominio/cobro_test.go` |
| `cobro.ts`: mixtos por cuenta y restante | RF-06, RF-08, RF-53, RN-04 | Máx. 5 total, unicidad `(medio, cuenta)` y restante tras `pagos_parciales` | `frontend/src/lib/cobro.test.ts` |
| `ticket.ts` y `cobrosRecibidos.ts`: parseo y filtro | RF-06, RF-80, RN-23 | Parsea `pagos_parciales`/`restante_centavos`; `filtrarCobrosPanel` excluye `pagoId != null` | `frontend/src/lib/{ticket,cobrosRecibidos}.test.ts` |

**Tanda 2 — Integración (Go SQLite + HTTP + adaptadores falsos)**
| Prueba | Cubre | Qué verifica | Archivo |
| :--- | :--- | :--- | :--- |
| `TestVincularPagoManual_Y_PagoExternoUsado` | CU-01, RN-12, *Acepta 1* | `VincularPagoManual` por medio (`QR`/`TRANSFERENCIA`/`TARJETA`); `PagoExternoUsado` incluye `intento_cobro` `Aprobado` | `backend/internal/pagos/adaptadores/sqlite/intentos_test.go` |
| `TestConsultarCobrosCuenta_VinculoYColision` | RF-80, RN-03, RN-23, *Acepta 1* | 1 candidato en ventana `RN-03` (o del intento manual) vincula `pago.id_externo` + `cobro_recibido.pago_id`; 2+ o colisión en lote → `ARevisar` | `backend/internal/pagos/adaptadores/sqlite/cobros_recibidos_test.go`, `backend/internal/pagos/servicio/cobros_recibidos_test.go` |
| `TestCobroMixto_QREfectivo_CajonUnico` | RF-06, RF-08, RN-04, RN-22, *Acepta 2* | QR integrado + Efectivo confirma 2 `PAGO`s (`id_externo` + efectivo), 1 `outbox` y cajón abierto 1 vez | `backend/internal/pos/servicio/cobro_qr_test.go` |
| `TestCobroMixto_DosDigitales_Y_PointRecargo` | RF-06, RF-08, RF-53, RN-04, RN-08 | `QR A + QR B` y `QR + Point` (1.º o último tramo) con `AJUSTE` y `total_final_centavos` exactos | `backend/internal/pos/servicio/{cobro_qr,cobro_point}_test.go` |
| `TestCobroParcial_BloqueosEdicionYCierre` | RF-06, 7.4, CP-39 | Parcial `Aprobado` en `EsperandoPago` bloquea edición/Supr/pausa/F11/`Cierre Z`; fallo del 2.º tramo mantiene `EsperandoPago` | `backend/internal/pos/servicio/{cobro_qr,cobro}_test.go` |
| `TestQRyPoint_ManualYRecuperacionTardia` | RF-53, RF-77, CU-01, RN-14, RN-21, CP-22 | `Consultar` obligatorio → `Timeout` (`pasado_manual`, F5 sin espera); `processed` posterior → D6, vínculo sin duplicar o D1; audita manual | `backend/internal/pos/servicio/{cobro_point,seguidor_qr}_test.go` |
| `TestTransfManual_DeteccionSinDuplicar` | RF-08, RF-77, RF-80, RN-03, RN-12, RN-21, RN-23, *Acepta 1*, CP-06, CP-21 | Transferencia aprobada a mano (audita `COBRO_DIGITAL_MANUAL`) + detección en `COBRO_RECIBIDO` deja 1 `PAGO` y 1 `outbox` | `backend/internal/pos/servicio/cobro_transferencia_test.go` |
| `TestHTTP_WS_MixtosYRetrocompatibilidad` | RF-06, RF-08, CP-05, CP-36 | `GET /ticket`, `GET /cobro-qr` (`pagos_parciales`, `restante_centavos`) y golden `testdata/ws/cobro_qr.json` | `backend/internal/pos/adaptadores/http/{ticket,cobro_qr}_test.go` |

**Tanda 3 — Pantalla (Vitest + Playwright E2E)**
| Prueba | Cubre | Qué verifica | Archivo |
| :--- | :--- | :--- | :--- |
| `cobroQR.ts`: tramos, reapertura y manual | RF-06, RF-77, RN-15 | Lógica de `ModalCobro`/`CajaPC` (Vitest `node`, sin DOM): tramos editables en mixto, reapertura `parcial` y `Confirmar a mano` | `frontend/src/lib/cobroQR.test.ts` |
| E2E `QR + Efectivo` en `ModalCobro`/`CajaPC` | RF-06, RF-08, RN-04, RN-22, *Acepta 2* | Mixto QR + Efectivo → `EsperaQR` → reapertura por restante → Efectivo → 2 pagos y 1 pulso cajón | `frontend/e2e/cobro-mixto-digital.spec.ts` |
| E2E mixto dos digitales + bloqueo parcial | RF-06, RF-08, RF-53, RN-15, CP-36 | `QR A + QR B` y `QR + Point`; lector ignorado en espera/modal; ticket bloqueado con parcial aprobado | `frontend/e2e/cobro-mixto-digital.spec.ts` |
| E2E manual y vínculo en `CobrosRecibidos` | RF-77, RF-80, CU-01, RN-14, RN-21, RN-23, *Acepta 1* | `Confirmar a mano` / `Pasar a Manual`; vínculo posterior oculto en panel caja y visible con badge en `CobrosRecibidos` | `frontend/e2e/cobros-recibidos.spec.ts`, `frontend/e2e/cobro-mixto-digital.spec.ts` |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC2-07`.
- Manual (`make dev`, `POS_MP=falso`): cobrar mixto `QR + Efectivo` y `QR + Point`; aprobar transferencia/Point a mano y verificar 1 solo `PAGO` con `id_externo` tras recibir el pago.
- `[Persona]`: fuera de `make test`, validar un cobro mixto real y vínculo posterior con credenciales reales de MP (sin guardar secretos en el repo).
