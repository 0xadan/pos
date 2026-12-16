# Plan — T-PC6-13 Pendientes menores de PC-3, PC-4 y PC-5

Estado: **borrador** | Modo: backend (§12.2) | Riesgo: **alto** (§6)

## Resumen (lo que ve el Dueño)
«Quitar fondo» pasa a ser exclusivo del Dueño (Cajero recibe 403) y suma tope diario configurable (`config/ia.json`, defecto 30). Además se cierran los hallazgos MENOR de las auditorías PC-3, PC-4 y PC-5: unificación de cálculo de piso/costo estimado y textos de ofertas, cliente único de Gemini, `ZonaAR()` común, caché de «más vendidos», `sha256Checksum` en Drive, ajustes en conciliación del contador, contratos entre módulos, migración de cierres de esquema y partición de archivos grandes. Se prueba en Go; pantallas y `frontend/e2e/` quedan diferidos.

## Archivos
| Archivo | Tanda | N/M | Para qué |
| :--- | :---: | :---: | :--- |
| `backend/migrations/NNNN_pendientes_menores.sql` + `*_test.go` | T1 | N | `foto_quitar_fondo_uso`, trigger `venta` INSERT, índices `cuit_rubro` y `dispositivo` |
| `shared/reloj/reloj.go`, `shared/operador/operador.go` | T1 | M | `ZonaAR()` único (con `tzdata`) y `RolDueno`/`RolCajero` |
| `shared/dinero/dinero.go`, `testdata/dinero/piso_costo.json` | T1 | M/N | `MargenRequerido` único y vector compartido con `CostoPorMargen` |
| `ofertas/dominio/{piso,cartel,publicacion,porcentaje}.go` | T1 | M | Usar `dinero.CostoPorMargen`/`MargenRequerido`; helpers texto/vigencia inclusiva |
| `pos/dominio/rentabilidad*.go`, `catalogo/dominio/importador*.go` | T1 | M/N | Unificar margen requerido; partir `rentabilidad.go` (3) e `importador.go` (2) |
| `fiscal/dominio/{homologacion,nota_credito,conciliacion,tope}.go`, `cortes/wsfe.go` | T1 | N/M | Mover `Llamada` a dominio, `BloqueoNC`, `ZonaAR()`, `doble_comprobante`/`cuit_distinto` |
| `fiscal/servicio/{homologacion,emision,contingencia*,nota_credito*,condiciones,manejador,facturacion,tope,conciliacion}.go` | T1 | M/N | `AdoptarEnTx`, `publicarEmision`, sin error crudo en `condiciones`, `ResumenTopesAl`, sin CSV vacío, partir `contingencia.go` (3), doc + test R7 |
| `config/ia.json`, `compras_ia/dominio/errores.go`, `servicio/{config,servicio,fondo,boleta*,asistente}.go`, `sqlite/fondo_usos.go`, `http/fondo.go` | T2 | M/N | `foto_quitar_fondo_por_dia` (30), uso diario solo agregado (`429 tope_quitar_fondo`), `ZonaAR()`, partir `boleta.go` (2) |
| `compras_ia/adaptadores/gemini/{gemini,fondo,boleta,conversador}.go`, `herramientas/herramientas.go` | T2 | M | `(*Cliente).enviar` único para header `x-goog-api-key` y `ZonaAR()` |
| `shared/permisos/{rutas,permisos,fotos_test,permisos_test}.go` | T2 | M | Pasar `quitar-fondo` a `Vedadas` (`403 sin_permiso`) y `operador.RolCajero` |
| `shared/usuarios/{http,operador,servicio,respuesta}.go` | T2 | M | `NombreDe`, `TraducirErrorPIN` común, `operador.Rol*` |
| `backups/{dominio/*,servicio/*,adaptadores/sqlite/repositorio.go}` | T2 | M | Estados a `dominio`, `ErrNoExiste` del repo, `subidor.go` valida `SHA256` sin `appProperties` |
| `catalogo/servicio/{sinonimos,compras}.go`, `hardware/dominio/ticket.go`, `ofertas/{servicio/*,adaptadores/sqlite/repositorio.go}` | T2 | M | `masVendidos` TTL 1 h fuera de mutex; `ZonaAR()`; `CambiarEstado` con `desde` y `RowsAffected` |
| `pos/servicio/{cobro,cobro_qr,cobro_point,cobro_transferencia,ticket*,pin,informe}.go`, `pos/adaptadores/http/informe_control.go` | T2 | M/N | `iniciarIntegrado` común, UUID en manual `cobro.go`, partir `ticket.go` (2), `ZonaAR()`, `TraducirErrorPIN` |
| `pagos/{servicio/*,dominio/comision.go,adaptadores/mercadopago/pagos.go}`, `contabilidad/{servicio/*,dominio/*}` | T2 | M/N | `ControlLimiteMP` en `Nuevo`, partir `clientes.go` (3), `ZonaAR()`, `TraducirErrorPIN` |
| `cmd/server/{main,llmclave,salud,combos,rentabilidad}.go` + `*_test.go`, `fiscal/servicio/servicio.go` | T2 | M/N | Cablear usos fondo, `cargarJSON[T]`, `CertificadosActivos`/`ContarAlertasCAE` en fiscal, limpiar `cfgQR`/`t.Skip`, pruebas de contrato |
| `scripts/persona/`, `docs/propuestas/PPPP-*.md`, `docs/decisiones/{0034,0039,0047}.md`, `CLAUDE.md`, `AGENTS.md`, `.agents/skills/arca-wsfev1/`, `docs/tareas/{T-PC5-05,T-PC5-10,AUDITORIA-PC-*,FRONTEND-PENDIENTE}.md`, `docs/ideas.md`, `CHANGELOG.md` | F6 | N/M | Scripts MP fuera de `T-PC2-02`, docs/skills/ADRs al día, propuesta 7.2, anotar auditorías y pantallas diferidas |

## Diseño
- **Módulos y puertos:** sin puertos externos nuevos. `compras_ia/servicio` agrega puerto `RegistroUsosQuitarFondo`; `fiscal/dominio` define `Llamada`/`Corte`/`Op` (corta el import de `fiscal/servicio` → `cortes`, PC-3 H4).
- **Datos (`NNNN_pendientes_menores.sql`, provisoria):** tabla `foto_quitar_fondo_uso (id, producto_id FK, usuario_id FK, dispositivo_id FK NULL, created_at TEXT UTC)` con índice `(created_at)` y triggers solo agregado (`_sin_reemplazo`, `_sin_update`, `_sin_delete`). Suma `venta_receptor_forma_insert BEFORE INSERT ON venta` (0021), índice `cuit_rubro_rubro(rubro_id)` (T-PC3-05) e índice parcial `dispositivo_operador(operador_usuario_id)` (T-PC4-02).
- **Estados (7.4) / Outbox:** sin estados nuevos. `ofertas` exige `estado = desde` y `RowsAffected == 1` en `CambiarEstado`; `cmd/server` agrega prueba de contrato de constantes de eventos del outbox (PC-3 H7).
- **Destino de hallazgos:**
  - **Quitar fondo (Dueño + tope):** T1 (tabla + config) + T2 (`Vedadas` + registro uso antes del LLM).
  - **PC-3 (vía PC-4 H14):** H4/H5/H6/H9/H12 (`contingencia.go`)/H13 (`T-PC3-04` R7, `T-PC3-05`) en T1; H7/H8/H13 (`T-PC3-11` D2, `PC-2` H3/H4/H8/H16) en T2; H10/H13 (`PC-2` H5/H6/H11) en F6; H15 diferido a `frontend/e2e/`.
  - **PC-4:** H7a/H13 (`importador.go`) en T1; H6/H7b-c/H8/H10/H12a/H13 (`clientes.go`, `ticket.go`; `main.go` acotado) en T2; H11 en propuesta F6; H12b diferido a `PARA-EL-DUENO.md`; H14 `[Persona]`/`frontend` diferidos.
  - **PC-5:** H4/H5/H7 (`ZonaAR`)/H12 (`rentabilidad.go`)/H19a-d/H20 en T1; H6/H7 (`cargarJSON`)/H10/H12 (`boleta.go`)/H18 en T2; H8a-b/H9 en F6; H3 (`T-PC5-05`/`07`) revisado en F4; H8c/H11/H13 ya cubiertos/diferidos; H12 (`asistente.go` 584, `ofertas.go` 591) descartado (< 600 líneas); H17 diferido (`ideas.md` R2); H19e descartado (ADR 0056 #8); H19f descartado (inalcanzable por API, 409); H22 diferido a `frontend/e2e/`.
- **Frontend:** diferido (ver «Pantalla diferida»). Carriles: 1 migración provisoria, 1 propuesta (`PPPP`), 0 ADRs; sin zonas calientes web.

## Contrato de la API
Ninguna otra ruta, cuerpo, respuesta ni evento de WebSocket cambia respecto de su contrato vigente.

| Ruta | Pide | Devuelve | Errores (código y mensaje) | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/productos/{id}/foto/quitar-fondo` | Sin cuerpo | `200 {foto_url, formato:"png", ancho, alto}` | Suma `403 sin_permiso` «Esto lo puede hacer solo el Dueño.»; `429 tope_quitar_fondo` «Llegaste al tope de fondos quitados de hoy. Probá mañana.». Mantiene `400/404/409/502/503` | Solo Dueño (`Vedadas`), sin PIN ni `DuenoVerificado` |
| `GET /api/fiscal/conciliacion` y `.../exportacion/paquete` | Igual (`mes`, `cuit`) | Igual (tope del mes; ZIP omite `comprobantes--AAAA-MM.csv`) | `inconsistencias[].tipo` suma `doble_comprobante` («El pago tiene más de un comprobante vigente.», `comprobantes`) y `cuit_distinto` («El comprobante pertenece a otro CUIT que la cuenta del pago.», `comprobantes`) | Igual (Dueño) |

## Pantalla diferida (solo en modo backend)
- Actualizar en `docs/tareas/FRONTEND-PENDIENTE.md`: `T-PC5-04` (ocultar/deshabilitar «Quitar fondo» al Cajero y manejar `403 sin_permiso` / `429 tope_quitar_fondo`) y `T-PC5-08` (etiquetas `doble_comprobante` y `cuit_distinto`).
- Siguen diferidos a `modo: diseno`/`frontend`: partición de `CajaPC.svelte` (PC-4 H13), pantallas pendientes PC-4/PC-5 y limpieza de `frontend/e2e/` (PC-3 H15, PC-5 H22).

## Plan de pruebas
| Tanda | Prueba | Tipo | Cubre | Archivo |
| :---: | :--- | :--- | :--- | :--- |
| T1 | `TestMigracionNNNN_PendientesMenores` | integración SQLite | Trigger `venta_receptor_forma_insert`, `foto_quitar_fondo_uso` solo agregado, índices `cuit_rubro_rubro` y `dispositivo_operador` (RF-56, T-PC3-05, T-PC4-02) | `backend/migrations/pendientes_menores_test.go` |
| T1 | `TestZonaAR_Unica` | tabla Go | `shared/reloj.ZonaAR()` único con `tzdata` (PC-5 H7) | `backend/internal/shared/reloj/reloj_test.go` |
| T1 | `TestPisoCosto_VectorCompartido` | vector JSON | Borde `1_000` ctvs, `3333` pb→`750`, margen `150`, `cumple_piso` idéntico RN-25/RN-17 (PC-5 H4) | `testdata/dinero/piso_costo.json` + `shared/dinero/dinero_test.go`, `ofertas/dominio/piso_test.go`, `pos/dominio/ofertas_test.go` |
| T1 | `TestCartelYPublicacion_VigenciaYNegativo` | tabla Go | `hasta` `00:00` AR (`03:00:00Z`) y `-1250` pb→`"-12,5 %"` en cartel y publicación (PC-5 H5) | `backend/internal/ofertas/dominio/{cartel,publicacion}_test.go` |
| T1 | `TestParticionesT1_RentabilidadImportador` | tabla Go | Regresión 1:1 tras partir `rentabilidad.go` e `importador.go` (PC-4 H13, PC-5 H12) | `backend/internal/{pos,catalogo}/dominio/*_test.go` |
| T1 | `TestFiscal_AdoptarEnTxYBloqueoNC` | integración / tabla | `Emisor.AdoptarEnTx`, `BloqueoNC` y `Llamada` en dominio sin importar `cortes` (PC-3 H4/H5/H6) | `backend/internal/fiscal/{dominio/nota_credito,servicio/homologacion}_test.go` |
| T1 | `TestConciliacion_Bordes24hDoblesCUITyTope` | tabla / integración | `24h` vs `24h+1ms` (`pendiente_vencido`), `doble_comprobante`, `cuit_distinto`, sin CSV vacío en ZIP, `ResumenTopesAl` del mes RN-16/RN-19 (PC-5 H19a-d/H20) | `backend/internal/fiscal/{dominio,servicio,adaptadores/http}/conciliacion_test.go` |
| T1 | `TestFacturacion_SinCUITWarnYCondiciones` | integración Go | Sin CUIT deja `Warn` 1 vez sin bucle (`T-PC3-04 R7`); `Emisor`→`Condiciones.Disparar` (`T-PC3-05`); log código sin error crudo WSFE (PC-3 H9) | `backend/internal/fiscal/servicio/{facturacion,emision,condiciones}_test.go` |
| T1 | `TestContingencia_Particion` | tabla / integración | Regresión 1:1 tras partir `contingencia.go` en 3 archivos (PC-3 H12) | `backend/internal/fiscal/servicio/contingencia_test.go` |
| T2 | `TestConfigIA_FotoQuitarFondoPorDia` | tabla Go | `foto_quitar_fondo_por_dia` ausente→30; `null`/`0`/`501`→error al cargar RF-56/RNF-06 | `backend/internal/compras_ia/servicio/config_test.go` |
| T2 | `TestFondo_TopeDiarioYCorteZonaAR` | integración SQLite | Valida antes de `RegistrarUso` (`ya_sin_fondo`/`sin_foto`/`quitando_fondo` no suman; error LLM sí); corte `02:59:59Z`/`03:00:00Z`; `429` RF-56/RNF-06 | `backend/internal/compras_ia/{servicio/fondo,adaptadores/sqlite/fondo_usos}_test.go` |
| T2 | `TestPermisosFotos_QuitarFondoSoloDueno` | tabla Go | Actualizar `TestFotosPermitidasAlCajero`, `TestFotosCajeroBinarioIntacto`, `TestVedadas_ListaFijaDeRutasCriticas` (`quitar-fondo`→`403`; `/foto` ok) RF-26/RF-56 | `backend/internal/shared/permisos/{fotos,permisos}_test.go` |
| T2 | `TestRun_FotosQuitarFondo_PermisosYTope` | integración HTTP | `POST .../foto/quitar-fondo`: `403 sin_permiso` (Cajero) y `429 tope_quitar_fondo` (Dueño) RF-26/RF-56 | `backend/cmd/server/fotos_test.go` |
| T2 | `TestGemini_ClienteUnicoYHeader` | `httptest` Go | `SugerirCategorias`, `QuitarFondo`, `LeerBoleta` y `Turno`: header `x-goog-api-key`, sin clave/cuerpo en logs/URL (PC-5 H6) | `backend/internal/compras_ia/adaptadores/gemini/gemini_test.go` |
| T2 | `TestOfertas_LogSinPINYCambiarEstado` | integración `-race` | `slog` a `bytes.Buffer` en oferta bajo piso con PIN (sin PIN en log); `CambiarEstado` concurrente con `desde` viejo falla (PC-5 H10) | `backend/internal/ofertas/servicio/{ofertas,ofertas_carrera}_test.go` |
| T2 | `TestCatalogo_MasVendidosTTL_Concurrencia` | integración `-race` | `reloj.Falso` tras >1 h recalcula `MasVendidos` en el mismo turno sin race RF-87 (PC-5 H18) | `backend/internal/catalogo/servicio/sinonimos_test.go` |
| T2 | `TestSubidorDrive_SHA256VacioConsultaYRechaza` | integración Go | `SHA256==""` con `AppProperties["sha256"]` consulta `Obtener`; si vuelve vacío→`ErrRechazado` RF-25/RN-07 (PC-4 H12a) | `backend/internal/backups/servicio/subidor_test.go` |
| T2 | `TestBackupsYUsuarios_EstadosYPINComun` | tabla / integración | Estados en `backups/dominio`, `ErrNoExiste` repo, `TraducirErrorPIN`/`NombreDe`/`RolCajero` (PC-4 H6/H7c/H8) | `backend/internal/{backups/dominio/subida,backups/adaptadores/sqlite/cierre,shared/usuarios/servicio}_test.go` |
| T2 | `TestCobro_ManualUUIDDistintosEIntegrado` | integración Go | Dos llamadas manuales a `TerminalTarjeta` reciben `ClaveIdempotencia` UUID distintas (nunca `venta-{id}-manual`); `iniciarIntegrado` (PC-2 H3/H8) | `backend/internal/pos/servicio/cobro_test.go` |
| T2 | `TestPagos_ConfigCobrosSinRubroYLimiteMP` | integración Go | `ConfigurarFacturacionCobros` activa sin rubro si ya tiene uno guardado (`T-PC3-11 D2`); `ControlLimiteMP` en `Nuevo` (PC-2 H4) | `backend/internal/pagos/servicio/{facturacion_cobros,mercadopago}_test.go` |
| T2 | `TestParticionesT2_BoletaTicketClientes` | tabla / integración | Regresión 1:1 tras partir `boleta.go`, `ticket.go` y `clientes.go` (PC-4 H13, PC-5 H12) | `backend/internal/{compras_ia,pos,contabilidad}/servicio/*_test.go` |
| T2 | `TestContratos_OutboxAuditoriaSaludJSON` | contrato Go | Constantes eventos outbox (PC-3 H7), acciones informe control (PC-4 H7b), estados `backups` en `salud.go` RF-75 (PC-4 H6), `cargarJSON[T]` (PC-5 H7) | `backend/cmd/server/{contratos,salud}_test.go` |

## Verificación
- `make test`, `make lint`, `make test-e2e` (**aplica**: cambia permiso de ruta existente y respuesta de conciliación), `guardarrailes.py --base <base>`, `trazabilidad.py --tarea T-PC6-13`.
- Criterio manual / `[Persona]`: sin pantalla; pasos `[Persona]` previos siguen diferidos a Validación física final.

## Decisiones
- **Huecos (opción conservadora, confirmar en Parada 1):** (1) `foto_quitar_fondo_por_dia` opcional en `config/ia.json` (defecto 30, 1–500); (2) tabla solo agregado `foto_quitar_fondo_uso` consultada por día `reloj.ZonaAR()`; (3) consumen tope los pedidos que llegan al LLM tras validar foto/`ya_sin_fondo` (`429 tope_quitar_fondo`); (4) solo `permisos.Vedadas`, sin `DuenoVerificado`; (5) alinear `CLAUDE.md` «Red» a ADR 0031 (`Retry-After` 2–120 s) y sumar `dispositivo_operador` en la migración.
- **Partición de archivos:** se parten `contingencia.go`, `rentabilidad.go`, `importador.go`, `boleta.go`, `clientes.go` y `ticket.go` (1:1, sin cambiar comportamiento); `main.go` queda acotado a `cargarJSON[T]` (`< 800` líneas, evita conflictos con carriles `T-PC6-*`); `asistente.go` (584) y `ofertas.go` (591) no se parten (`< 600` líneas).
- **ADR / Propuesta / Deps:** sin ADR nuevos ni dependencias nuevas. Propuesta `PPPP-pendientes-modelo-7-2.md` para `foto_quitar_fondo_uso`, `cobro_recibido.comision_real_centavos`, `merma_consumo.{dispositivo_id,costo_real}`, `dispositivo.operador_usuario_id` y `nota_turno.{creada_por,hecha_por,dispositivo_id}` (sin editar `analisis-funcional.md`).

## Revisores previstos
`revisor-alcance`, `verificador`, `revisor-dinero`, `revisor-datos`, `revisor-pagos`, `revisor-fiscal`, `revisor-seguridad`, `revisor-pruebas` (sin `revisor-caja` ni `disenador`, §12.2; incluye revisión F4 pendiente de `T-PC5-05` y `T-PC5-07` por PC-5 H3).

## Fuera de alcance
- `frontend/`, `frontend/e2e/` (PC-3 H15, PC-5 H22, `CajaPC.svelte`), corridas reales `[Persona]` e índices de conciliación (PC-5 H17, diferido R2).

## Riesgos
- **Alto (§6):** toca `shared/dinero`, cobro (`pos`/`pagos`), `fiscal`, migración y `permisos`/`gemini`/`slog`. Mitigación: tandas separadas (T1 puro/migración/fiscal → T2 servicios/HTTP/contratos), particiones sin cambios lógicos y vector compartido en `testdata/dinero/`.

## Ajustes de la Parada 1 (ronda 1: Dueño delegado `CAMBIOS` + abogado del diablo)
Mandan sobre lo de arriba cuando chocan.

**Huecos decididos (Dueño delegado):** 1a (`foto_quitar_fondo_por_dia`, defecto 30, 1–500); 2a (tabla solo agregado `foto_quitar_fondo_uso`); 3a (cuentan los pedidos que llegan al LLM; `429 tope_quitar_fondo`); 4a (solo `Vedadas`, sin PIN); 5a (se conserva ADR 0031; `CLAUDE.md` «Red» solo aclara el texto).

**Recortes:**
- PC-2 H3 (`iniciarIntegrado`): **descartado** con motivo en la auditoría (reescribe candados de cobro sin corregir un error; riesgo de regresión).
- PC-2 H8: **guarda, no UUID.** El camino de `cobro.go` que arma la clave sin `INTENTO_COBRO` rechaza toda terminal que no sea Manual (o la falsa); prueba de la guarda y prueba de que `UNIQUE(cuenta, lote, cupón)` sigue frenando el doble registro. Se borra `TestCobro_ManualUUIDDistintosEIntegrado`.
- Particiones: `contingencia.go`, `rentabilidad.go` y `boleta.go` **descartadas** (< 800 líneas, criterio del auditor). `importador.go`, `clientes.go` y `ticket.go` **descartadas en esta tarea** (motivo: hay hasta 4 carriles tocando el backend a la vez y un movimiento puro de 1.000 líneas es el peor caso de conflicto; no corrige ningún error); quedan anotadas en la auditoría para después de la corrida. `main.go` solo recibe `cargarJSON[T]`.
- Propuesta `PPPP`: solo `foto_quitar_fondo_uso` y `dispositivo.operador_usuario_id` (lo demás ya está en el maestro por 0036/0038).

**Precisiones:**
- PC-5 H4 (Dueño delegado, opción conservadora del abogado del diablo): el costo estimado unificado (`dinero.CostoEstimado`) redondea **hacia arriba**, como hoy el piso; así ninguna oferta que hoy pide PIN deja de pedirlo. La rentabilidad adopta ese criterio (puede subir 1 centavo el costo estimado en el borde: anotado en CHANGELOG). Vector compartido con el caso de borde (precio 1000, 3333 pb → 751) y prueba de que `cumple_piso` coincide entre simulador y resultado. `MargenRequerido` ya redondea hacia arriba en los dos lados.
- PC-5 H19a/b: «Precisión» en ADR 0056 #3 con el lugar de `doble_comprobante` y `cuit_distinto` en la prioridad (una inconsistencia por pago); prueba de que CP-68 sigue dando exactamente cinco.
- Migración: trigger `venta_receptor_forma_insert` con la misma condición que `venta_receptor_forma` de 0021 (sin editar 0021); prueba: INSERT sin receptor pasa, con receptor válido pasa, incompleto aborta; además corren los inserts de `fiscaltest`. Número con `reservar.py`.
- Tope de «Quitar fondo»: contar e insertar el uso en **una transacción de escritura corta, confirmada antes** de llamar a Gemini; prueba `-race` con dos productos distintos y tope 1 → exactamente un 200 y un 429. El `429 tope_quitar_fondo` no pasa por la espera de 429 de Mercado Pago.
- `CambiarEstado` de ofertas con `desde`: `RowsAffected == 0` → `transicion_invalida` (409), se deshace la transacción entera (cero filas `OFERTA_BAJO_PISO`); la prueba lo afirma.
- `ZonaAR()` en conciliación conserva el respaldo `FixedZone(-3)`; prueba del borde `03:00:00Z` sobre `Mes` y el día.
