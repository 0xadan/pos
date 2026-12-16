
## Tanda 1 — servicios (qa-pruebas)
Solo archivos `*_test.go`; sin tocar producción. Comando: `go test ./internal/pos/servicio ./internal/fiscal/servicio -run TestFallas -count=1` → ambos **verdes**, 22 s de reloj (pos 20 s, fiscal 7 s; el grueso es armar cada entorno, y el bloqueo espera `busy_timeout` 5 s).

| Prueba | Cubre | Resultado |
| :--- | :--- | :--- |
| `pos/servicio/fallas_caida_test.go` `TestFallas_AprobadoDuranteLaCaida/{QR,Point}` | RNF-08 RNF-13 RN-12 CP-22 (§1 b′) | verde: efectivo → `cobro_en_curso`, 1 PAGO con `id_externo`, 1 `VentaConfirmada`, Point 1 AJUSTE, repetir no agrega |
| `fallas_disco_test.go` `TestFallas_DiscoLleno_SinVentaAMedias` | RNF-14 (§5) | verde: error «disk is full», venta `EnCurso`, pagos/outbox/auditoría/ítems iguales, con lugar sale 1 vez, reenvío → `ErrTicketVacioCobro` |
| `fallas_disco_test.go` `TestFallas_RegistroPago_DiscoLlenoYBloqueo/{QR,Point}/{DiscoLleno,Bloqueo}` | RNF-14 RN-12 (§5, §6) | verde: `seguir()` falla, intento abierto, 0 PAGO, efectivo rechazado; al liberar 1 PAGO y un 2.º `seguir()` no agrega |
| `pos/servicio/fallas_reloj_test.go` `TestFallas_RelojCorrido_Ventas` (−2 h, +1 día), `TestFallas_RelojAdelantado_TicketVencidoVentaIntacta` | RNF-15 ADR 0018 (§7) | verde: `fecha_hora` = reloj, sin duplicados, evento pendiente hasta que el reloj llega; ticket vencido (>120 s) descartado, venta intacta |
| `fiscal/servicio/fallas_reloj_test.go` `_Atrasado`, `_SaltoAdelanteVenceTA` | RN-10 RN-19 ADR 0039 RF-09 (§7) | verde: 10016 → `RechazadaARCA` sin número, 0 en vuelo, sin huecos; TA vencido pide uno nuevo y reemitir no genera 2.º CAE |
| `fiscal/servicio/fallas_corte_test.go` (3 pruebas) | RN-10 RNF-13 (§4) | verde |
| `backups/servicio/arranque_test.go` `TestAnotarZSinBackup` (9 casos) | RN-07 RF-75 (§8 b) | **rojo esperado**: el paquete de pruebas no compila: `e.svc.AnotarZSinBackup undefined`. Con un stub temporal (ya borrado) los 9 casos pasaron, así que la tabla es coherente |

### Matriz de ventanas fiscales (§4) → prueba
| Ventana | Prueba | Estado |
| :--- | :--- | :--- |
| Evento `EN_PROCESO` sin comprobante (facturación) | `TestFallas_CorteFiscal_FacturacionEnProcesoSinComprobante_RN10` | nueva |
| Número reservado sin envío | `TestFallas_CorteFiscal_NumeroReservadoSinEnvio_RN10` (pánico dentro de `SolicitarCAE` antes del interno; 0 solicitudes; mismo número) | nueva |
| Envío marcado sin respuesta | `TestEmitir_RespuestaPerdidaRecuperaCAE`, `TestManejador_ReinicioConRespuestaPerdidaCP24`, `TestCien_CortesOutboxCeroDuplicados` | existente |
| CAE guardado y evento sin `PROCESADO` | `TestFallas_CorteFiscal_CAEGuardadoEventoSinProcesar_RN10` (la reentrega no llama a ARCA ni a WSAA) | nueva |

### Notas para el revisor
- Disco lleno: la base se llena con filas `evento='Relleno'` (PROCESADO) en `outbox` hasta `SQLITE_FULL`; las cuentas excluyen ese evento. Así el cobro necesita una página nueva y falla de verdad (sin ese relleno una venta chica cabe en páginas con lugar y no falla).
- Bloqueo: `BEGIN EXCLUSIVE` en otra conexión; el efectivo se rechaza con `cobro_en_curso` también con la base bloqueada (la rama de rechazo lee, no escribe).
- Un error real del sistema: **ninguno encontrado** en esta tanda; no hubo pruebas rojas por motivos del sistema.
- `AnotarZSinBackup(ctx) error` se asumió como método de `*Servicio` (§8 b). Caso no probado por ambigüedad del plan: un Z viejo sin fila con un turno abierto posterior (se toma «último turno cerrado»; la tabla solo prueba el turno abierto solo).

## Tanda 1 — cmd/server (qa-pruebas)
Solo `*_test.go`, sin tocar producción. `go vet ./cmd/server` limpio. `go test ./cmd/server -run TestFallas -count=1`: **28 s de reloj** (compilar el binario ~8 s una sola vez; Kill9 ~16 s en paralelo, Z ~4 s, resto 2–6 s). Dentro del presupuesto de 40 s.

| Prueba (archivo) | Cubre | Resultado |
| :--- | :--- | :--- |
| `TestFallas_Kill9_AMitadDeVenta/semilla_{1,2,3}` (`fallas_proceso_test.go`) | RNF-14 RN-10 RN-12 CP-30 | verde: SIGKILL tras k∈[3,8] respuestas + 0–20 ms; invariantes con el proceso muerto y tras rearrancar; 2xx ≤ confirmadas ≤ cobros enviados; 1 comprobante por pago QR |
| `TestFallas_Kill9_CobroAbierto/{QR,Point}` | RNF-13 RN-12 CP-22 CP-36 | verde: EsperandoPago + 1 intento abierto + 0 PAGO; efectivo → 409 `cobro_en_curso`; el seguidor cierra el viejo; el intento nuevo trae claves distintas; 1 venta, 1 PAGO |
| `TestFallas_Kill9_OutboxEntregando` | RNF-08 RN-13 ADR 0018 | verde: FIFO llena → evento `EN_PROCESO` confirmado por SQL → kill → rearranque; cada ticket sale 1 o 2 veces |
| `TestFallas_BaseBloqueada` (`fallas_bloqueo_test.go`) | RNF-14 RN-12 CP-30 | verde: cobro falla a los ≥4,5 s con 5xx sin jerga; GET ticket responde; al soltar confirma; reenvío → 4xx sin crear nada |
| `TestFallas_RestaurarCierreZEnCarpetaLimpia` (`fallas_restaurar_test.go`) | RNF-11 RN-07 CP-19 CP-44 | verde: efectivo, fiado, QR con factura, cobro de cuenta y devolución; totales iguales; arranca, drena, invariantes y totales otra vez |
| `TestFallas_CorteEntreZYBackup` (`fallas_backup_z_test.go`) | RN-07 RF-75 CP-19 (§8 b) | **rojo esperado**, por aserción (`backups ... = []; quiero exactamente 1 FALLIDO con error fallo_crear`, `fallas_backup_z_test.go:107`). Sin referenciar el arreglo: compila hoy |

### Decisiones y límites
- Archivos extra (untagged): `binario_compartido_test.go` (binario único; `TestMain` lo borra; `compilarSinTag` lo usa), `fallas_ayudas_test.go` (cliente HTTP sin `t.Fatal` y armado fiscal/cuenta/cliente), `fallas_invariantes_test.go` (`verificarInvariantes`, `totalesBase`, `totalesBaseHasta`).
- Subproceso: entorno desde cero, `POS_*=falso`, proxies a `127.0.0.1:1`, matado en `t.Cleanup`; se exigen por el log de arranque `consulta EAN`, `Drive`, `Mercado Pago`, `ARCA` (y `wsaa`/`wsfe` sin URL) en falso, `terminal tarjeta` manual/falso e `impresora` dentro de la carpeta (o la FIFO); el fiscal, además, por `GET /api/fiscal/cuits`.
- §8 b: el corte se siembra por SQL (se saca la fila de `backup` y el `.posbkp` tras un Z real, recreando el trigger), porque armar el servicio de contabilidad fuera de `run` era desproporcionado.
- Pagos digitales: se usa **QR manual** de la cuenta del CUIT (como la jornada StarPOS); Transferencia/Tarjeta Manual no se probaron aparte.
- Invariante `EN_PROCESO` después del drenaje excluye `ComprobanteEmisionPedida` (WSFE falso olvida numeración al reiniciar; §3 del plan).
- Segundo `comparar de outbox` de la restauración ignora `PLUBalanzaExportacionPedida`: cada arranque pide una exportación de PLU (`conectarBalanza`); el restaurado arrancó una vez más. No es error del sistema.
- Carrera tolerada en `Kill9_CobroAbierto`: el seguidor corre desde el arranque; si resolvió el intento viejo antes del pedido, el efectivo con 200 es legítimo y la prueba lo acepta (termina ahí). Observado 1 vez en ~6 corridas (Point).
- Sin error real del sistema distinto de §8 b.

## Tanda 2 — arreglo Z sin backup

- `backups/servicio/arranque.go`: `AnotarZSinBackup(ctx)`. Toma el último turno CERRADO (orden `cierre DESC, id DESC`, aunque haya un turno abierto posterior); si no tiene fila en `backup`, llama a `RegistrarBackup(turno, "", errCorteZ, false)` → FALLIDO / `fallo_crear`. Idempotente (si ya hay fila, no hace nada); si el repositorio falla devuelve el error sin fila.
- Puerto `Repositorio.UltimoZSinBackup` (solo lectura) y su implementación en `adaptadores/sqlite/repositorio.go`. Sin migraciones, rutas, estados ni dependencias.
- `cmd/server/main.go`: llamada tras `RecuperarHuerfanos`, antes de escuchar; si falla, `slog.Error` y arranca igual.
- Prueba agregada en `arranque_test.go`: «Z viejo sin fila y un turno abierto posterior: se anota el Z». Sin cambios a las pruebas existentes.

## Ronda 1 — A1 y D2
- A1: la aserción nueva en `TestFallas_RestaurarCierreZEnCarpetaLimpia` (sin FALLIDO nuevo ni `BACKUP_NO_CREADO` tras arrancar sobre lo restaurado) falló de verdad: el VACUUM INTO del Z es anterior a su fila de backup, así que el Z restaurado no tenía fila y `AnotarZSinBackup` lo anotaba.
- Arreglo mínimo (solo lectura, sin migración/ruta/estado): `UltimoZSinBackup` (repositorio sqlite) no devuelve el turno si hay una fila `RESTAURAR_BACKUP` en `log_auditoria` con `fecha_hora >= cierre` del turno. Elegida sobre «registrar la fila del backup restaurado» porque esa función no existe y habría que escribir en la base restaurada.
- El corte real sigue detectado (un Z posterior a la restauración no queda tapado). Tabla de `arranque_test.go`: casos «restaurado después del cierre: nada» y «restauración anterior al cierre: se anota».
- D2: `AnotarZSinBackup` loguea su propia línea (Warn, con `turno`); `RegistrarBackup` ya no emite «no se pudo crear el backup local» cuando el error es `errCorteZ`. `BackupCierreZ` sin cambios.

## Ronda 1 — cmd/server
- P1/P3/F4 (`fallas_invariantes_test.go`): 0 intentos abiertos en ventas confirmadas; ≤1 abierto por venta (ya lo impide el índice `intento_abierto_venta`, se repite por si cambia); PAGO con intento → intento Aprobado, misma venta, mismo monto; intento Aprobado solo en venta confirmada o `EsperandoPago` (cobro parcial, estado intermedio legítimo); ≤1 `ComprobanteEmisionPedida` por `comprobante_id`.
- F3: `outboxDrenado` y el invariante drenado exigen 0 `EN_PROCESO` de cualquier evento (la exclusión de la emisión fiscal quedó solo para `PENDIENTE`); el invariante muestrea hasta 10 s porque un reintento de la emisión pasa un instante por `EN_PROCESO` (un huérfano no sale solo). Sin esa tolerancia, semilla_2 fallaba por un EN_PROCESO transitorio.
- P2: en Point un 200 en efectivo es Fatal; en QR con 200 se exige 1 intento Vencido/Cancelado, 0 PAGO de intento, 1 PAGO efectivo y CP-36 con otra venta (`exigirClavesNuevas`: n≥2 y claves/referencias todas distintas). Límite: la base no guarda cuándo se cerró el intento, así que «cierre antes de la confirmación» se afirma por estado final y ausencia de PAGO, no por timestamps.
- S1: `entornoDesdeCero(t, env)` corta si el llamador trae POS_ARCA/MP/DRIVE/EAN/LLM/TERMINAL ≠ falso. S2: al terminar cada subproceso se revisa su log contra el PIN (formas `"pin":"…"`, `pin=…`; el número suelto no, son 4 dígitos) y la frase.
- T3: la prueba dependía legítimamente de `RecuperarHuerfanos`: cada arranque publica `PLUBalanzaExportacionPedida` y apagar enseguida lo deja `EN_PROCESO`. Ahora espera el drenaje antes de cada `apagar`; con `RecuperarHuerfanos` quitado de `main.go` (vía `-overlay`) pasa.
- D3: DROP/DELETE/CREATE TRIGGER en una transacción. T4: `Kill9_OutboxEntregando` tarda 1,3–4 s solo (los 44 s eran carga/compilación); topes subidos (escucha 60 s, drenaje 60/90 s, FIFO 30 s), sin sleeps nuevos.
- Tiempos `TestFallas` completo: 21 s (Kill9_AMitadDeVenta 5 s por semilla en paralelo, CobroAbierto 2 s, BaseBloqueada 6 s, Z 2,7 s). `go vet ./cmd/server` limpio; todo en verde.

## Ronda 1 — servicios (qa-pruebas)
Solo `*_test.go` (`fiscal/servicio/fallas_corte_test.go`, `pos/servicio/fallas_caida_test.go`, `fallas_disco_test.go`). `go test ./internal/pos/servicio ./internal/fiscal/servicio -run TestFallas -count=1` → ambos verdes (~25 s). Producción sin cambios míos (`git diff` limpio tras cada mutación).

| Hallazgo | Cambio | Mutación aplicada | Resultado |
| :--- | :--- | :--- | :--- |
| F1 | Ventana 2 con espía de orden (`ordenWSFE`): exige `consultar` antes de `solicitar` y 1 solicitud | `emision.go`: con `Intentos==0` ir directo a `enviar` (sin `FECompConsultar`) | muere: «operaciones [solicitar]; quiero una consulta» |
| F2 | Ventana nueva `..._CAEEmitidoProcesoMuertoSinGuardar_RN10`: paso que llama a `SolicitarCAE` del falso y hace panic; `Intentos=0`; reinicio → CAE adoptado = el de ARCA, 1 solicitud, 0 nuevas, consulta previa | misma mutación | muere: «[solicitar consultar]; quiero consultar ANTES» |
| T1 | `TestFallas_EfectivoConIntentoAbierto_SinAprobado_YConAprobado` (abierto sin aprobado → `cobro_en_curso`, 0 PAGO; aprobado + abierto → ídem) | `cobro_parcial.go:218` sin `hayAbierto(intentos) ||` | muere por el subcaso «aprobado + abierto». El subcaso «sin aprobado» **no** distingue esa mutación (`!hayAprobado` ya rechaza); queda como regresión de la guarda completa |
| T2 | `TestFallas_AprobadoDuranteLaCaida_DosVueltasMismoPago`: dos Servicios (viejo y reiniciado); durante la consulta del viejo (`alConsultar`) el nuevo registra el pago; el viejo recibe «aprobada» sobre intento ya resuelto → 1 PAGO, 1 `VentaConfirmada`, 0 auditorías «no coincide» | `seguidor_qr.go:346` sin `!intentoAbierto(cur)` | muere: «transición de intento no permitida: Aprobado a Cancelado». No es equivalente: sin la guarda el pago ya usado se trata como de otra venta |
| D4 | `llenarDisco` registra en `t.Cleanup` el tope de páginas (con `context.Background()`: `t.Context()` ya está cancelado) | — | verde |

## Nota de cierre de la ronda 1 (orquestador)
- Los «rojo esperado / no compila» de la tanda 1 (`TestAnotarZSinBackup`, `TestFallas_CorteEntreZYBackup`) quedaron en verde con la tanda 2 y la ronda 1.
- Matriz fiscal §4: se suma la ventana «CAE emitido por ARCA, proceso muerto antes de guardar (Intentos=0)» → `TestFallas_CorteFiscal_CAEEmitidoProcesoMuertoSinGuardar_RN10`; la ventana 2 ahora exige consultar antes de solicitar.
- Límite conocido (D1): `AnotarZSinBackup` mira solo el último Z cerrado; un Z viejo sin fila seguido de un Z con backup queda sin anotar (alcance del plan, vuelta 2).
- Límite: el 200 en efectivo para Point tras el SIGKILL se acepta porque el TerminalPoint falso vive en memoria y tras reiniciar informa la orden como «expired» (falso/point.go, Consultar con o == nil); MP real la recordaría.
