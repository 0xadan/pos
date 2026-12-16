# T-PC6-11 · Pruebas de fallas — Análisis de requisitos

Modo backend. La tarea tiene parte de backend completa; no hay pantalla diferida.

## 1. Entrada del plan (PLAN línea 242)
Pruebas de integración que cortan el proceso (`kill -9`) a mitad de: (a) una venta, (b) un cobro abierto, (c) la entrega del outbox; simulan disco lleno, base bloqueada y reloj corrido; restauración automática de un backup en carpeta limpia. Errores que aparezcan: se corrigen aquí, con su prueba. **No agrega funciones.**
*Acepta:* tras cada corte no hay venta a medio confirmar, ningún pago ni comprobante duplicado y el outbox entrega lo pendiente una sola vez en su efecto; el backup restaurado abre y sus totales coinciden con el original.
Dependencias hechas: T-PC6-14 (frase guardada, ADR 0063) y T-PC6-15 (clave de idempotencia de `Alt+W`). Nada que adelantar.

## 2. Requisitos en alcance
- **RNF-11** Recuperación: «Restaurar en PC nueva en < 15 minutos con el último backup y la frase del Dueño».
- **RNF-13** Idempotencia: clave en toda operación externa y consulta antes de reintentar (ARCA `FECompConsultar`, MP `X-Idempotency-Key`, terminales `Consultar`).
- **RNF-14** Durabilidad: `synchronous=FULL`, una conexión de escritura y un pool de lectura.
- **RN-07** Backup al Cierre Z: `VACUUM INTO`, empaquetado, cifrado, copia local, Drive en cola.
- **RN-10** Una cola por CUIT + PV; antes de reintentar se consulta si el número ya tiene CAE.
- **RN-12** Pago externo de uso único: `UNIQUE` sobre ID externo; tarjeta Manual (cuenta, lote, cupón).
- Citados indirectos (sección 10, riesgos): «Corte de luz: pérdida de las últimas ventas -> UPS + `synchronous=FULL`». RNF-08 (outbox al menos una vez, huérfanos EN_PROCESO vuelven a PENDIENTE). RNF-15 (reloj NTP, UTC).
- ADR 0005 (base/outbox), ADR 0039 (emisión: un número en vuelo, guardado antes de enviar), ADR 0063 (frase guardada).

## 3. CP y escenarios relacionados
- **CP-30** «Corte de luz con tickets en espera… Al reiniciar, ambos siguen en `Q`» (Borde).
- **CP-44** «Restaurar en otra PC… < 15 min con las mismas ventas; sin la frase no se puede abrir».
- **CP-19** «Cierre Z + backup… restauración de prueba exitosa».
- **CP-22** timeout de terminal: `Consultar` recupera, sin segundo cobro. **CP-24** respuesta ARCA perdida: `FECompConsultar` recupera CAE, sin duplicados. **CP-36** QR vencido: referencia y clave nuevas. **CP-48** una sola factura «aunque se reinicie». **CP-33** vuelta atrás sin pérdida de datos.
- Gherkin: no hay escenario `@PC-6` de recuperación (los `@PC-6` son HU-14 y HU-15: reposición y panel). Se cumplen los escenarios de recuperación de etapas previas ya cerrados (HU-03 espera, HU-06 backup) y se refuerzan con corte real. La tarea no suma escenarios.
- Criterio de cierre PC-6 (sección 9): «todos los RF de la fase PC cerrados: versión PC completa». Esta tarea es del cierre de etapa, no de un RF.

## 4. Fuera de alcance
- Funciones nuevas, pantallas, teclas, ADR de diseño nuevo (salvo corrección de bug que lo exija).
- UPS/NUT real y apagado ordenado (T-PC6-17, instalador). Prueba real con corte de luz y la impresora: [Persona], no entra en `make test`.
- Homologación/producción de ARCA (T-PC6-16, runbook). Drive real, MP real, ARCA real: nunca (CLAUDE.md, pruebas).
- Rendimiento de restauración < 15 min medido en la PC del local (piloto, T-PC6-08); aquí solo que restaura y coincide.
- Escenarios y pantallas de etapas posteriores (AND).

## 5. Reglas de CLAUDE.md que aplican
- Pruebas solo con adaptadores falsos o `httptest` (`POS_ARCA=falso`, `POS_MP=falso`, `POS_DRIVE=falso`, `POS_IMPRESORA=falso`); transporte solo-loopback en `cmd/server`.
- Idempotencia: ARCA guarda número antes de `FECAESolicitar`; MP `external_reference = venta-{id}-{intento}` y clave = UUID del intento; `Consultar` antes de reintentar; nunca reintentar a ciegas.
- Un pago externo, una venta (`UNIQUE`); una factura por pago digital; un número en vuelo por CUIT+PV+tipo.
- Outbox al menos una vez, manejadores idempotentes; nunca llamar a ARCA/impresora dentro de la transacción de la venta.
- Registros de solo agregado: no borrar para «limpiar» tras un corte.
- Secretos fuera de logs y repositorio; clave de datos `0600`; frase solo cifra backups (ADR 0063).
- Dinero en centavos `int64`; fechas UTC; tests con tmp en memoria (`tmp-rapido.sh`), pero la prueba de `kill -9` necesita **archivo real** (`POS_TMP_DISCO=1` o carpeta propia).
- Cada requisito con prueba que cite su ID (`// RNF-14`); CHANGELOG si hay corrección visible.

## 6. Qué ya existe (no duplicar; extender)
Recuperación y outbox:
- `backend/internal/shared/outbox/reinicio_test.go` `TestReinicio_AlMenosUnaVezEfectoUnaVez`: corte por cierre de base y contexto cancelado, efecto local y externo (simulado en proceso, **no** `kill -9`).
- `backend/internal/shared/outbox/outbox_test.go` `TestRecuperarHuerfanos`; `backend/cmd/server/main_test.go` `TestRunRecuperaHuerfanos`.
- `backend/cmd/server/cobro_test.go` `TestRun_CobroEfectivoFiadoMixto_Y_OutboxReinicio`; `cierre_test.go` `TestCajaCierre_ReinicioConOutboxPendiente`; `caja_test.go` `TestRun_TurnoSobreviveReinicio`.
- Tickets/espera: `backend/internal/pos/servicio/espera_test.go` `TestEspera_CorteDeLuz_CP30`; `cmd/server/venta_test.go` `TestRun_Espera_HU03_Y_ReinicioCP30`, `TestRun_TicketCP01_CP02_AuditoriaSupr_Y_Reinicio`.
- Cobros abiertos: `pos/servicio/cobro_qr_test.go` `TestCobroQR_Reinicio_RNF08`; `serie_qr_test.go` `TestSerieQR_429YReinicioProcessed_RNF08`; `cobro_point_test.go` `TestCobroPoint_TimeoutRecuperable_CP22`; `cobro_transferencia_test.go` `TestCandidatas_Persistidas_Reinicio_RF77`; `cmd/server/main_qr_test.go` `TestSeguidor_Reinicio_RetomaAbiertos_ConIntegracionApagada`.
- Fiscal: `fiscal/servicio/emision_test.go` `TestEmitir_RespuestaPerdidaRecuperaCAE`; `manejador_test.go` `TestManejador_ReinicioConRespuestaPerdidaCP24`; `homologacion_cien_test.go` `TestCien_CortesOutboxCeroDuplicados`; `fiscal/adaptadores/cortes/wsfe_test.go` (cortes de red simulados); `ta_test.go` `TestTASobreviveReinicio_RF09_RNF04`.
Base bloqueada / durabilidad:
- `shared/db/base_test.go` (pragmas WAL, `synchronous=FULL`, `busy_timeout=5000`); `pos/servicio/serie_qr_test.go` `TestSerieQR_ConcurrenteSinBusy` (0 SQLITE_BUSY con carga); `cmd/server/duenopin_test.go` (b34, `dueno-pin` con servidor levantado).
Backup / restauración:
- `backend/cmd/server/actualizacion_test.go` `TestRestaurarBackup_VolverAtrasYPCNueva` (PC nueva sin `pos.db` ni clave, `--volver-atras` con -wal/-shm; compara una venta); `TestActualizarGuardia_RollbackMigracionFallida_CP33`; `frase_backup_test.go` `TestRestaurarBackup_AvisaQueFraseRige`.
- `backend/internal/backups/paquete_test.go` `TestCrearYRestaurarBackup`, `paquete_frase_test.go` `TestCrearConClave_SeRestauraConLaFrase`/`TestRestaurar_BackupAnterior`; `backups/servicio/restauracion_test.go` `TestRestauracionDePrueba_ConArchivoDelFalso_CP19`; `subidor_test.go` `TestSubidor_ReinicioANivelSubida`, `TestSubidor_DriveLleno_ErrorHastaReintentar` (cuota de Drive, no disco local).
Reloj: `shared/reloj` con reloj falso (203 archivos de prueba lo usan para avanzar el tiempo); no hay prueba de reloj que **retrocede**.

## 7. Lo que NO existe (la tarea lo agrega)
1. Ningún `kill -9` real: no hay prueba que lance el binario/proceso, lo mate con SIGKILL y reabra la base (todo es cierre ordenado o contexto cancelado).
2. Disco lleno: no hay ninguna prueba (ENOSPC al escribir la base, el backup o el ticket).
3. Base bloqueada: solo ausencia de BUSY bajo carga; falta un bloqueo externo (otra conexión con `BEGIN IMMEDIATE` retenido) y ver que se espera `busy_timeout` y se falla limpio sin venta a medias.
4. Reloj corrido (adelante y atrás, salto de día/zona) en venta, outbox, turno y TA de WSAA.
5. Restauración de backup comparando **totales** (ventas, pagos, comprobantes) contra el original, no solo una venta, con backup del Cierre Z real y carpeta limpia.
6. Invariantes post-corte (venta sin estado intermedio, sin pago/comprobante duplicado) como verificador reutilizable.

## 8. Huecos y propuesta conservadora (decide el Dueño delegado)
1. **Cómo hacer `kill -9`.** (a) subproceso del propio test (`os/exec` sobre el binario de `go build` o re-ejecución del test con variable de entorno) + `SIGKILL`; (b) puntos de corte inyectados (`panic`/`os.Exit` en un gancho); (c) copia de la base en caliente. *Recomiendo (a) con re-ejecución del test binario*: es corte real, sin tocar código de producción ni agregar ganchos. Se rechaza (b) porque agrega código de producción (sería función).
2. **Dónde cortar «a mitad».** El documento no define puntos. Recomiendo cortar en 3 momentos observables por API: durante la confirmación (ráfagas de ventas con corte aleatorio), con un cobro QR/Point abierto, y con filas `EN_PROCESO` en outbox. Sin sincronizar con partes internas.
3. **Disco lleno.** SQLite en Linux sin root: opciones (a) tmpfs de tamaño chico (`mount` pide privilegio, no sirve en CI), (b) escritor/FS falso inyectado donde ya hay puerto (backup, impresora, fotos), (c) límite `PRAGMA max_page_count` en la base. *Recomiendo (c) para la base y (b) para backup/ticket*: sin privilegios, determinista; esperado: error limpio, transacción revertida, sin venta a medias.
4. **Base bloqueada.** Recomiendo bloquear con una segunda conexión de prueba (`BEGIN EXCLUSIVE`) y verificar error en ≈`busy_timeout` y nada a medias; no cambiar el `busy_timeout` de 5 s.
5. **Reloj corrido.** El documento solo dice NTP (RNF-15) y WSAA rechaza hora desfasada; no define qué debe hacer la venta si el reloj retrocede. Recomiendo probar solo lo ya garantizado (fechas UTC, WSAA rechaza TA con hora mala y se reintenta sin duplicar, la venta no se rompe ni duplica por el salto); si el reloj atrás hace algo peor (orden roto, turno inválido), registrarlo como hallazgo y corregir lo mínimo; si requiere una regla nueva, preguntar (no inventar).
6. **«Restauración automática».** Sin definición exacta. Recomiendo: test que crea backup por el Cierre Z, restaura con `restaurar-backup` en carpeta vacía con la frase guardada/ingresada, abre la base y compara conteos y totales (ventas, pagos por medio, comprobantes, saldo de CC). No se mide los 15 min.
7. **Tiempo/estabilidad en `make test`.** Los cortes con subproceso son lentos y pueden ser inestables. Recomiendo pocas iteraciones fijas (semilla fija), etiqueta de prueba propia y que corran dentro de `make test` solo si caben en ~30 s; si no, bajo un destino aparte llamado desde `make test`.
8. **Qué hacer con un bug hallado.** Recomiendo corregirlo mínimo con su prueba en esta tarea (lo manda el plan); si el arreglo cambia un contrato, un estado o una migración, frenar y proponer (diagrama 7.4 y ADR requieren aprobación).
