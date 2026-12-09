# Plan — T-PC2-09 Cobros recibidos

Estado: **aprobado** (2026-12-09)

## Resumen (lo que ve el Dueño)
El Dueño marca qué cuentas de Mercado Pago monitorear (y si suena aviso en cada una) desde Configuración. Mientras la PC está prendida, el sistema consulta cada 30–60 s las transferencias al CVU y envíos MP→MP entrantes sin venta, los muestra en un panel en la pantalla principal (con cuenta de origen, filtro, resalte y sonido sin interrumpir cobros) y en una pantalla completa **Cobros recibidos**; sin internet conserva lo ya guardado y la hora de la última consulta.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0016_cobros_recibidos.sql` | nuevo | `cobro_recibido` (solo agregado, 7.4), `cobro_recibido_consulta` (offline/última consulta) y `ver_cobros`/`sonido_cobros` en `cuenta_cobro` |
| `backend/migrations/esquema_test.go`, `cuentas_mp_test.go`, `cobros_recibidos_test.go` | modif. / nuevo | Tablas STRICT (`TestEsquema_TablasStrict`), acotar 0014 a `<= "0014"` y restricciones SQL de `0016` |
| `backend/internal/pagos/dominio/cobro_recibido.go` | nuevo | `CobroRecibido`, máquina de estados 7.4 (`Aplicar`, `Valido`), `ClasificarPagoRecibido` (RN-23.1) y `ConfigCobrosRecibidos` |
| `backend/internal/pagos/dominio/pagos.go`, `entidades.go` | modif. | `ExternalReference`/`OrderID` en `PagoMP`; `VerCobros`/`SonidoCobros` en `CuentaCobro` |
| `backend/internal/pagos/adaptadores/mercadopago/pagos.go` | modif. | Leer `external_reference` y `order.id` en `GET /v1/payments/search` (sin `payer`) |
| `backend/internal/pagos/adaptadores/falso/pagos.go` | modif. | Simular cobros recibidos deterministas por prefijo (`-recibidos`, `-corte`) cuando `MontoSimulado == 0` |
| `backend/internal/pagos/adaptadores/sqlite/cobros_recibidos.go`, `repositorio.go`, `token.go` | nuevo / modif. | Persistencia de `cobro_recibido`, estado de consulta offline, flags de cuenta (`QuitarMP` apaga `ver_cobros`) |
| `backend/internal/pagos/servicio/limite_mp.go`, `cobros_recibidos.go`, `mercadopago.go`, `servicio.go` | nuevo / modif. | `ControlLimiteMP` (429 + lock por cuenta), poller periódico, `ConfigurarCobrosCuenta` (PIN/RN-21), listado y refresco |
| `backend/internal/pos/adaptadores/pagos/qr.go`, `pos/servicio/poller_qr.go` | modif. | Coordinar 429 y candado por cuenta con `ControlLimiteMP` vía interfaz opcional `CoordinadorCuentaMP` |
| `backend/internal/pagos/adaptadores/http/cobros_recibidos.go`, `rutas.go` | nuevo / modif. | `GET /api/cobros-recibidos`, `POST .../actualizar`, `PUT /api/cuentas-cobro/{id}/cobros` y salida de cuenta |
| `config/cobros_recibidos.json`, `backend/cmd/server/configuracion.go`, `main.go` | nuevo / modif. | Sección `cobros_recibidos` (`intervalo_s` 30–60, aplica al instante) y goroutine del poller con apagado ordenado |
| `frontend/src/lib/cobrosRecibidos.ts`, `stores/cobrosRecibidos.svelte.ts` | nuevo | Parseo, filtro, deduplicación, estado offline, regla de sonido/resalte (sin sonar en modal de cobro) y WS |
| `frontend/src/lib/cuentasApi.ts`, `configuracionApi.ts`, `stores/conexion.svelte.ts`, `ruta.svelte.ts`, `App.svelte` | modif. | Tipos/endpoints nuevos, despacho WS y ruta `#/cobros-recibidos` |
| `frontend/src/components/PanelCobrosRecibidos.svelte`, `views/CajaPC.svelte`, `views/CobrosRecibidos.svelte` | nuevo / modif. | Panel en Caja (columna derecha / sin turno con cuentas marcadas), vista completa y navegación gráfica |
| `frontend/src/components/configuracion/CuentasCobro.svelte`, `ConfigCobrosRecibidos.svelte`, `views/Configuracion.svelte` | modif. / nuevo | Toggles `ver_cobros`/`sonido_cobros` por cuenta MP e intervalo 30–60 s (con PIN RN-21) |
| `frontend/e2e/ayudas.ts`, `frontend/e2e/cobros-recibidos.spec.ts` | modif. / nuevo | Helper `contarTonosOk` y e2e de panel, `CP-51`, modal abierto, salidas descartadas y offline |

## Diseño
- **Módulos:** `pagos` (entidad, máquina 7.4, clasificación, repo, poller periódico, coordinador 429, HTTP); `pos` (delega control 429/lock de cuenta al coordinador compartido); `shared/configuracion` + `cmd/server` (sección `cobros_recibidos` y lifecycle del poller); `frontend` (lógica pura, store, vistas y config).
- **Puertos y adaptadores:** reutiliza `PagosMP` (`mercadopago.Cliente` / `falso.PagosMP`); nuevo puerto `AvisadorCobros` en `pagos/servicio` (`tiemporeal.Difusor` en prod, espía en tests); interfaz opcional `CoordinadorCuentaMP` en `pos/servicio` (`pos/adaptadores/pagos`).
- **Datos (`0016_cobros_recibidos.sql`):**
  - `cobro_recibido` (`STRICT`, solo agregado: triggers `_sin_delete`, `_sin_reemplazo`, `_inmutable`, `_transicion`): `id`, `cuenta_cobro_id` FK, `id_externo` TEXT `UNIQUE` (`mp:<id>`), `monto_centavos > 0`, `fecha_pago` UTC, `tipo` (`TRANSFERENCIA_CVU` | `ENVIO_MP` | `OTRO_INGRESO`), `estado` (`Recibido` | `ARevisar` | `AFacturar` | `NoEsVenta`), `pago_id` FK NULL (`UNIQUE` parcial), `e2e_fin` TEXT NULL (6 chars COELSA), `created_at` UTC.
  - `cobro_recibido_consulta` (`STRICT`): `cuenta_cobro_id` PK FK, `ultima_consulta_en` UTC NULL (último éxito, persiste al reiniciar/offline), `ultimo_intento_en` UTC, `estado_consulta` (`OK` | `SIN_CONEXION` | `TOKEN_RECHAZADO`).
  - `cuenta_cobro`: suma `ver_cobros` (INTEGER 0/1, default 0) y `sonido_cobros` (INTEGER 0/1, default 1); sin columnas fiscales de PC-3. Índice `intento_cobro_order` sobre `intento_cobro(mp_order_id)`.
- **Estados (`7.4`):** `EstadoCobroRecibido` en `pagos/dominio/cobro_recibido.go` con los 4 estados y 6 transiciones del diagrama 7.4 (`Recibido` ↔ `ARevisar` / `AFacturar` / `NoEsVenta`; `NoEsVenta → ARevisar`). En PC-2 solo se ejecutan `[*] → Recibido` y `Recibido → ARevisar` (`EvCobroNoCumpleRN23`).
- **Clasificación (RN-23.1) y deduplicación:** descarta `status != "approved"`, `status_detail != "accredited"`, `monto <= 0`, salidas (`collector_id != 0 && collector_id != mp_user_id`), pagos ya en `pago(id_externo)`, pagos de órdenes de caja (`intento_cobro.external_reference` o `mp_order_id`) y ya presentes en `cobro_recibido(id_externo)`. Clasifica `account_fund` + `bank_transfer` + `cvu` → `TRANSFERENCIA_CVU` (`Recibido`); `money_transfer` con `collector_id == mp_user_id` → `ENVIO_MP` (`Recibido`); otros ingresos con `collector_id == mp_user_id` → `OTRO_INGRESO` (`ARevisar`). Nunca lee ni expone `payer`.
- **Poller, 429 y WS:** `ControlLimiteMP` comparte espera ante 429 (ADR 0031) y lock por cuenta entre `pollerQR` (2 s, cobros abiertos) y `CorrerPollerCobros` (tick 1 s, consulta cada `intervalo_s` 30–60 s para cuentas MP activas con `ver_cobros = 1`; ventana `[max(ahora-24h, ultima_consulta_en-5m), ahora]`). Al activar `ver_cobros = 1` despierta el poller para esa cuenta. Emite WS `cobros_recibidos_nuevos` y `cobros_recibidos_estado`.
- **Outbox:** no aplica en PC-2 (facturación automática queda para T-PC3-11).
- **API HTTP:**
  - `GET /api/cobros-recibidos?cuenta_cobro_id=&estado=&limite=` → `200 {"cobros":[...], "cuentas":[...]}` (`operacion_id` string para no perder precisión JS, `monto_centavos` int64).
  - `POST /api/cobros-recibidos/actualizar` → `200` (consulta cuentas marcadas respetando 429).
  - `PUT /api/cuentas-cobro/{id}/cobros` (`{"ver_cobros","sonido_cobros","pin"}`) → `200 {"cuenta","sin_cambios"}` (PIN + auditoría `CONFIGURACION_CAMBIADA`).
  - `PUT /api/configuracion/cobros_recibidos` (`{"huella","pin","valores":{"intervalo_s":30..60}}`) → aplica al instante.
- **Frontend:** `PanelCobrosRecibidos` (en columna derecha de Caja o bajo estado sin turno si hay cuentas marcadas; `tabindex="-1"`, filtro por cuenta, cuenta bien visible, resalte + `audio.ok()` por cuenta inhibido si hay modal de cobro abierto, aviso offline con última consulta, botón a `#/cobros-recibidos`); `CobrosRecibidos.svelte` (tabla completa sin `payer`, filtros, lector ignorado RN-15); controles en `CuentasCobro.svelte` y `ConfigCobrosRecibidos.svelte`.
- **Tandas de F3:** Tanda 1 (Dominio Go: migración `0016` + tests, `cobro_recibido.go` 7.4 y RN-23.1) → Tanda 2 (Integración: adaptadores MP/falso/SQLite, `ControlLimiteMP`, poller, convivencia `pos`, HTTP, `cmd/server`) → Tanda 3 (Frontend: `cobrosRecibidos.ts` Vitest, componentes/vistas Svelte, Playwright e2e).

## Plan de pruebas
| Tanda | Prueba / casos clave | Tipo | IDs | Archivo |
| :--- | :--- | :--- | :--- | :--- |
| 1 (Dominio) | Migración `0016`: `STRICT` (`esquema_test.go`), solo agregado (triggers sin DELETE/reemplazo/inmutable y transición 7.4), UK `id_externo`, defaults `ver_cobros=0`/`sonido_cobros=1` (`cuentas_mp_test.go`) e índice `intento_cobro_order` | integración | RF-80, RN-23, RF-07 | `backend/migrations/cobros_recibidos_test.go` |
| 1 (Dominio) | Máquina de estados 7.4 (`EstadoCobroRecibido`): todas las transiciones válidas (`Recibido`↔`ARevisar`/`AFacturar`/`NoEsVenta`, `NoEsVenta`→`ARevisar`) y rechazo de inválidas | tabla | RN-23, RF-80 | `backend/internal/pagos/dominio/cobro_recibido_test.go` |
| 1 (Dominio) | `ClasificarPagoRecibido`: CVU→`Recibido`, MP→MP (`money_transfer` con `collector_id`)→`Recibido`, otro ingreso→`ARevisar`; salidas (`collector_id != mp_user_id`), no acreditados (`status`/`status_detail`) y `monto <= 0` descartados | tabla | RN-23, RF-80, RNF-12 | `backend/internal/pagos/dominio/cobro_recibido_test.go` |
| 1 (Dominio) | `ConfigCobrosRecibidos`: validación de intervalo 30–60 s y bordes (`29`, `30`, `60`, `61`) | tabla | RF-80 | `backend/internal/pagos/dominio/cobro_recibidos_test.go` |
| 2 (Integración) | `mercadopago.Cliente`: parseo de `external_reference` y `order.id` en `GET /v1/payments/search`, monto exacto en centavos y sin leer/exponer `payer` | integración | RF-80, RN-23, RNF-04, RNF-12 | `backend/internal/pagos/adaptadores/mercadopago/pagos_test.go` |
| 2 (Integración) | `falso.PagosMP`: respuestas deterministas por prefijo (`-recibidos`, `-corte`) con `MontoSimulado == 0` (entrantes CVU/MP→MP, salidas y otros ingresos) | tabla | RF-80, RN-23 | `backend/internal/pagos/adaptadores/falso/pagos_test.go` |
| 2 (Integración) | SQLite cobros recibidos: idempotencia `UNIQUE(id_externo)`, exclusión de pagos en `pago` e `intento_cobro` (`external_reference`/`mp_order_id`), persistencia `ultima_consulta_en` ante offline/reinicio y `QuitarMP` apaga `ver_cobros` | integración | RF-80, RN-23, RNF-03, RNF-12, Acepta | `backend/internal/pagos/adaptadores/sqlite/cobros_recibidos_test.go` |
| 2 (Integración) | `ControlLimiteMP`: espera 429 compartida (ADR 0031) y lock por cuenta MP sin solapamiento entre poller de cobros y `pos/servicio/poller_qr` | integración | RF-80, RNF-03 | `backend/internal/pagos/servicio/cobros_recibidos_test.go`, `backend/internal/pos/servicio/poller_qr_test.go` |
| 2 (Integración) | Poller periódico: respeta intervalo 30–60 s, despierta al activar `ver_cobros`, error de red conserva `ultima_consulta_en` y emite WS `cobros_recibidos_nuevos` / `cobros_recibidos_estado` | integración | RF-80, RN-23, RNF-03, Acepta | `backend/internal/pagos/servicio/cobros_recibidos_test.go` |
| 2 (Integración) | HTTP `pagos`: `GET /api/cobros-recibidos` (filtros, sin `payer`), `POST /api/cobros-recibidos/actualizar`, `PUT /api/cuentas-cobro/{id}/cobros` con PIN (RN-21) y auditoría `CONFIGURACION_CAMBIADA` | integración | RF-80, RN-21, RNF-04, RNF-12 | `backend/internal/pagos/adaptadores/http/cobros_recibidos_test.go` |
| 2 (Integración) | Config y ciclo de vida: `PUT /api/configuracion/cobros_recibidos` (30–60 s, PIN RN-21) aplica al instante al poller en `cmd/server` | integración | RF-80, RN-21, RNF-04 | `backend/cmd/server/cobros_recibidos_test.go` |
| 3 (Frontend) | Lógica pura `cobrosRecibidos`: deduplicación por id, filtro por cuenta, resalte y sonido por cuenta, sonido inhibido con modal de cobro abierto, estado offline con hora de última consulta | Vitest | RF-80, RN-23, RNF-03, CP-51, Acepta | `frontend/src/lib/cobrosRecibidos.test.ts` |
| 3 (Frontend) | Flujo Caja (`CP-51` + *Acepta*): 2 cuentas (una con sonido y otra sin sonido), entrante aparece 1 sola vez con su cuenta, salidas descartadas y modal de cobro abierto sin sonar | Playwright | RF-80, RN-23, CP-51, Acepta | `frontend/e2e/cobros-recibidos.spec.ts` |
| 3 (Frontend) | Pantalla completa y offline: navegación a `#/cobros-recibidos` (filtro, sin `payer`, lector ignorado RN-15) y modo offline conservando cobros y última consulta | Playwright | RF-80, RN-15, RNF-03, RNF-04, Acepta | `frontend/e2e/cobros-recibidos.spec.ts` |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC2-09`.
- Criterio manual para el Dueño: marcar 2 cuentas MP en Configuración (una sin sonido), activar `POS_MP` o falso, ver que una transferencia entrante aparece 1 sola vez con su cuenta, no aparecen salidas, no suena con modal de cobro abierto y sin internet conserva los cobros y la hora de última consulta.
- [Persona]: opcional validar 1 transferencia real MP→MP (`money_transfer`) para confirmar `collector_id` y `operation_type` en producción (pendiente ADR 0002/0032).

## Decisiones (a aprobar en Parada 1)
1. **MP→MP (`money_transfer`):** aceptar `account_fund` + `money_transfer` (con `collector_id == mp_user_id`) como `Recibido`; documentar supuesto sin probar en ADR hasta verificar 1 transferencia real.
2. **Exclusión de ventas de caja:** filtrar pagos que ya estén en `pago.id_externo` o en `intento_cobro` (`external_reference` / `mp_order_id`) antes de clasificar, evitando duplicados y falsos `ARevisar` de cobros QR.
3. **Ventana inicial:** consultar últimas 24 h al iniciar / activar (y `ultima_consulta_en - 5 min` en polls sucesivos); mostrar últimos 10 en el panel de Caja.
4. **Configuración e intervalo:** `ver_cobros` y `sonido_cobros` por cuenta MP + intervalo (30–60 s) en `config/cobros_recibidos.json` (sección propia para no alterar 10.5/`features.json`), todo desde Configuración con PIN (RN-21).
5. **Atajo de teclado:** sin tecla nueva en `atajos.json` (solo botón visible, ADR 0028).
- ADR necesarios: `docs/decisiones/0033-cobros-recibidos.md` (justifica `sonido_cobros`, `e2e_fin`, `cobro_recibido_consulta`, `config/cobros_recibidos.json`, coordinador 429 y ajuste de `CLAUDE.md` → Red en F6).
- Propuestas al documento maestro: opcional sumar `sonido_cobros` y `e2e_fin` a 7.2 si el Dueño lo pide (en ADR 0033 queda documentado).
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja

## Fuera de alcance
- Facturación automática, botón **Pausar**, facturar a mano, "No es venta", NC, `RF-81`, `RN-23` pts 2/4/5/6, `CP-48` a `CP-50`, columnas fiscales en `cuenta_cobro` y `comprobante_fiscal` → `T-PC3-11`.
- Vincular cobro recibido a pago manual en caja (`pago_id`) → `T-PC2-07`.

## Riesgos
- `money_transfer` no probado aún contra MP real: si MP devolviera otro `operation_type` o `collector_id` ausente, caería en `ARevisar` hasta ajustarlo.
- 429 compartido: si una cuenta sufre 429 continuo en el poller periódico, Caja también respeta la espera y habilita Manual a los 60 s.
