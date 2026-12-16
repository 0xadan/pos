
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
