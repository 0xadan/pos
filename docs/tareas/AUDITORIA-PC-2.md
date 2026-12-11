# Auditoría de etapa — PC-2 (Mercado Pago)

- **Fecha:** 2026-12-11 · **Base:** `17cb7ad` (cierre PC-1) → `41d8fe6` (main) · 40 commits, 189 archivos, +31 250 / −752.
- **Alcance:** T-PC2-01 a T-PC2-09 (cuentas MP, QR estático, poller por cuenta y 429, transferencias, Point, mixtos y vínculo manual, medición, cobros recibidos), más un repaso de todo el outbox y de las operaciones externas.
- **Verificado sin hallazgos:** el dominio no importa adaptadores (`*/dominio` solo usa `shared/{dinero,cuit,registro}`); ningún `servicio` importa `adaptadores`; `pos` llega a `pagos` solo por `pos/adaptadores/pagos` y por la interfaz `CoordinadorCuentaMP`; los puertos `CuentasMP`, `OrdenesMP`, `PagosMP` y `TerminalTarjeta` (Point) tienen adaptador real y falso; los manejadores HTTP son finos (`pos/adaptadores/http/cobro_qr.go` 157 líneas); `external_reference = venta-{id}-{n}` y la clave UUID por intento (`pagos/dominio/intento.go:72`, `pagos/servicio/intentos.go:89`); la cancelación usa UUIDv5 del intento; `Consultar` va antes de reintentar en Point; el `UNIQUE` del pago externo y del cobro recibido funciona; el orden de candados es siempre intento → cuenta (`poller_qr.go:344/384`, `cobro_qr.go:563/572`, `cobro_point.go:151/160`); el repartidor y los manejadores de hardware del outbox no cambiaron en la etapa y son idempotentes (`Aplicar` va en la misma transacción que `PROCESADO`); no hay `float` en `pagos` ni en `pos`; el recargo usa el vector compartido `testdata/dinero/recargo_cuotas.json`; `payments/search` pagina; CHANGELOG cita T-PC2-01..09; los ADR 0029–0036 coinciden con `mercadopago-orders`, `maquinas-estados` y `outbox-idempotente`.

## auditor-etapa — PC-2
Veredicto: CAMBIOS REQUERIDOS (0 BLOQUEANTE · 4 IMPORTANTE · 12 MENOR)

### Data race pedido (evaluación)
- [IMPORTANTE] ~~H1~~ **CORREGIDO 2026-12-11 (`corregir/pc-2-1`; `atomic.Pointer` en la prueba, `go test -race ./internal/pagos/...` en verde, `-count=5` del poller en verde)** H1 `backend/internal/pagos/servicio/cobros_recibidos_test.go:475` (escritura `e.cfg = …`) contra `:175` (cierre `return e.cfg`, que el poller lee en otra goroutine desde `cobros_recibidos.go:76` ← `:507` ← `:538`). `go test -race` falla de forma reproducible (2/2 corridas). **Es solo de la prueba:** en producción la config se lee con `atomic.Pointer` (`cmd/server/main.go:199-200,300`), así que no hay carrera real. Sigue siendo IMPORTANTE porque `-race` es la compuerta que usan las verificaciones (T-PC2-08 corrió `-race TestSerieQR`) y hoy `go test -race ./...` sale en rojo. Regla: CLAUDE.md "Definición de terminado" (pruebas en verde). Propuesta: guardar la config del entorno en `atomic.Pointer[dominio.ConfigCobrosRecibidos]` (igual que `main.go`) o detrás de un `sync.Mutex`; sumar `go test -race ./internal/pagos/... ./internal/pos/...` a la verificación de cierre.

### Arquitectura y duplicación
- [IMPORTANTE] **CORREGIDO** H2 `backend/internal/pos/servicio/cobro_qr.go:188-210` define el JSON de `intento_cobro.respuesta_json` (`id_externo`, `aviso`, `pasado_manual`…), pero `pagos` lo consulta por nombre de clave en SQL: `pagos/adaptadores/sqlite/intentos.go:66` (`$.aviso`), `:149` y `pagos/adaptadores/sqlite/cobros_recibidos.go:289` (`$.id_externo`). Es un contrato implícito entre dos módulos sobre una tabla de `pagos`: si `pos` renombra un campo, `PagoExternoUsado` deja de ver pagos usados y se rompe la defensa de RN-12 sin que falle la compilación (ADR 0036 ya registró un caso: el número JSON contra texto nunca coincidía). Regla: CLAUDE.md "Arquitectura (hexagonal)" y "Un pago externo, una venta". Propuesta: mover las claves que lee SQL a constantes de `pagos/dominio` (o a una columna `id_externo` en una migración nueva) y sumar una prueba de contrato que escriba con `pos` y lea con `pagos`.
- [MENOR] H3 `pos/servicio/cobro_qr.go:502-582`, `cobro_point.go:52-169` y `cobro_transferencia.go:71-140` repiten el mismo esqueleto: `ventaDelTramo` → validar → `iniciarPagoIntegrado` → crear intento → tomar el candado del intento dentro de la transacción y soltarlo si se reintenta → tomar el candado de la cuenta → primer envío. La lógica de candados es delicada y está copiada tres veces. Regla: CLAUDE.md "Idempotencia" (nunca reintentar a ciegas). Propuesta: un `iniciarIntegrado(ctx, coincide, preparar, enviar)` común.
- [MENOR] H4 `pagos/servicio/cobros_recibidos.go:83-88`: `limite()` crea `s.limiteMP` sin sincronizar si no se configuró. En producción siempre se configura (`main.go:299`), pero con dos goroutines sería una carrera y además los dos pollers dejarían de compartir el candado. Regla: ADR 0033 (candado compartido). Propuesta: exigir `ConControlLimiteMP` en `Nuevo` o crearlo en el constructor.

### Código muerto
- [MENOR] H5 `pagos/adaptadores/mercadopago/point.go:232` (`Devolver`, `POST /v1/orders/{id}/refund`) y su falso `falso/point.go:322` no tienen ningún llamador: `pagos/servicio` nunca llama a `point.Devolver`. Regla: rol auditor, código muerto; ADR 0034 punto 34. Propuesta: anotar en el plan qué tarea lo usa (devolución de un cobro Point) o marcarlo como reservado en el ADR.
- [MENOR] H6 `docs/tareas/T-PC2-02/listar_movimientos.py` y `clasificar_movimientos.py` están versionados, aunque la revisión de T-PC2-04 dice "no entran en el commit". No tienen secretos (el token se pide con `getpass`). Regla: CLAUDE.md "Secretos" (scripts contra la API real fuera del repo). Propuesta: moverlos a `scripts/persona/` con un README, o quitarlos.
- [MENOR] H7 `backend/cmd/server/caja_test.go:243`: `t.Skip("pendiente migración 0006_ventas.sql")` ya no puede ocurrir, porque `0006_ventas.sql` existe. Propuesta: borrar la guarda `hayItemVenta` (`:194-199`).

### Outbox e idempotencia (todo el árbol)
- [MENOR] H8 `pos/servicio/cobro.go:229`: `ClaveIdempotencia: fmt.Sprintf("venta-%d-manual", preID)` usa el id de venta como clave de `TerminalTarjeta.Cobrar`. Hoy no hace daño (Manual y falsa no salen a la red; Point usa la UUID del intento), pero cuando Payway (PC-6) se conecte por `ConTerminal`, un segundo intento de la misma venta reusaría la clave. Regla: CLAUDE.md "Idempotencia" ("Nunca usar el id de venta como clave"). Propuesta: crear un `INTENTO_COBRO` también para la tarjeta por terminal y usar su UUID, o dejar una aserción que impida usar ese camino con una terminal remota.

### Archivos que crecieron de más (top 10 sin pruebas)
`CajaPC.svelte` 2590 · `ModalCobro.svelte` 1641 · `catalogo/dominio/importador.go` 1330 · `Clientes.svelte` 836 · `pos/servicio/ticket.go` 830 · `lib/ticket.ts` 772 · `ModalConsultarVentas.svelte` 755 · `pos/dominio/ticket.go` 741 · `pos/servicio/cobro_qr.go` 708 · `pagos/servicio/servicio.go` 656. Los que más cambiaron en la etapa: `ModalCobro.svelte` (+617/−528), `CajaPC.svelte` (+521), `cobro_qr.go`, `cobro_parcial.go` (627) y `cobros_recibidos.go` (604), todos nuevos.
- [IMPORTANTE] H9 `frontend/src/views/CajaPC.svelte:1-1815`: 1815 líneas de script y 84 funciones. `ModalCobro.svelte:1-847`: 847 líneas de script y 47 funciones. Mezclan la lógica (estado del cobro, WebSocket, teclas) con la vista, y PC-3 (fiscal) entra justo por ahí. Regla: CLAUDE.md "Interfaz gráfica" (capa visual separada de la lógica para el rediseño en Claude Design, ADR 0028). Propuesta: sacar de `CajaPC` un store `stores/cobroCaja.svelte.ts` (QR, Point, transferencia, mixto) y `teclado/caja` puro con Vitest; partir `ModalCobro` en `TramosCobro.svelte`, `SelectorCuenta.svelte` y la lógica a `lib/cobro.ts`.
- [MENOR] H10 `catalogo/dominio/importador.go` (1330, de PC-1): partirlo en lectura CSV, mapeo y validación.

### Documentación contra código
- [MENOR] H11 `pagos/servicio/limite_mp.go:94` acota `Retry-After` a 2–120 s (ADR 0031 punto 27), mientras CLAUDE.md "Red" dice "espera … acotada a lo que pida Mercado Pago … sin consultar antes". Si Mercado Pago pide más de 120 s, el POS consulta antes de tiempo. Propuesta: el Dueño elige. Si vale el ADR, se ajusta la redacción de CLAUDE.md ("hasta 120 s"); si no, se respeta `Retry-After` hasta el tope de 24 h.

### Pendientes
- [IMPORTANTE] ~~H12~~ (a)–(d) corregidos en `corregir/pc-2-3`; (e) pasa a las correcciones del cajero. Menores anotados en `04-revision.md` que nadie retomó. Varios pisan PC-3 (facturar por pago):
  (a) T-PC2-07 #13 `pos/servicio/cobro_transferencia.go:333`: con `cubierto > total`, la transacción falla en cada vuelta del poller (bucle de error en el log);
  (b) T-PC2-07: un vínculo fallido solo deja `slog.Warn` (`cobro_parcial.go:389,430`), sin auditoría ni aviso al Dueño;
  (c) T-PC2-07: `cancelarYConsultarPoint` (`cobro_point.go:340`) no tiene tope de reintentos (solo lo frena el 429);
  (d) T-PC2-05 #11: un 401/403 se ve como "sin conexión" y el poller de caja sigue consultando cada 2 s;
  (e) T-PC2-06: `ConexionMP.svelte:75` hace `.catch(() => [])` y un error al listar terminales se ve como "no hay terminales".
  Regla: CLAUDE.md "Auditoría" (b), "Red" (c, d) y "Mensajes al usuario" (e). Propuesta: una tarea de corrección con (a)–(d) y pruebas.
- [MENOR] H13 Pasos [Persona] acumulados (opcionales, no bloquean): T-PC2-01 paso 3 (sucursal y caja en las cuentas definitivas), T-PC2-07 (mixto real), T-PC2-08 (50 cobros QR reales, `persona.md`); T-PC1-17 (impresora real) fue descartado. T-PC2-08 sigue sin tildar hasta el OK del Dueño.
- No hay `TODO` ni `FIXME` en `backend/` ni en `frontend/src`. Pruebas salteadas: solo por entorno (root, FIFO, `POS_MEDIR`) y H7.

### Tiempos
- `make test`: **62 s** en verde (Go con caché parcial + Vitest 1660 pruebas en 2,4 s). Paquetes más lentos: `cmd/server` 26,6 s · `pos/servicio` 26,0 s · `catalogo/servicio` 15,5 s · `migrations` 9,2 s · `contabilidad/servicio` 7,9 s.
- Pruebas Go más lentas (nivel superior): `TestActualizarGuardia_RollbackMigracionFallida_CP33` 1,5 s · `TestRestaurarBackup_VolverAtrasYPCNueva` 1,3 s · `TestActualizarGuardia_ExitoYRechazos` 1,1 s · `TestE2ESemilla_NoExisteSinTag` 1,1 s · `TestCrearBackupCLI` 1,0 s.
- `make test-e2e`: **no se re-midió**, porque otro agente (cajero simulado) tenía ocupado el puerto 7171. El último registro es de T-PC2-08: 173 pruebas en 12,4 min; la más lenta conocida es `cobro-qr-serie.spec.ts` (60 s). Hay 64 `waitForTimeout` fijos en `frontend/e2e/`.
- [MENOR] H14 `go test -race ./...`: `pos/servicio` **supera el timeout de 10 min** (`panic: test timed out`, corriendo `TestSerieQR_ConcurrenteSinBusy`); `cmd/server` tarda 404 s y `catalogo/servicio` 345 s. Con eso no hay compuerta `-race` posible. Propuesta: target `make test-race` con `-timeout 30m`, acotado a `pagos/...` y `pos/...`, y `TestSerieQR_*` con `-short`.
- [MENOR] H15 `pos/servicio` suma 13 684 líneas de prueba contra 6570 de código, con `cobro_point_test.go` (1513), `cobro_transferencia_test.go` (1104) y `cobro_qr_test.go` (1055). Propuesta: helpers comunes de entorno QR/Point.
- [MENOR] H16 `cmd/server/main.go:298` llama dos veces a `configQR(features)` para armar la ventana del vínculo. Es inocuo porque `transferencia_ventana` no se edita en caliente. Propuesta: una sola variable.

## Arreglos propuestos (por riesgo)
1. ~~**H2**~~ corregido: Contrato `respuesta_json` entre `pos` y `pagos` (constantes en `pagos/dominio` + prueba de contrato; columna opcional). *Mediano.*
2. ~~**H12**~~ (a)–(d) corregido: Tarea de corrección (a)–(d): bucle `cubierto > total`, auditar vínculo fallido, tope en cancelar Point, 401/403 = token rechazado y sin más consultas. *Mediano.*
3. **H1** Carrera de la prueba del poller de cobros (`atomic.Pointer` en el entorno) + `-race` de `pagos`/`pos` en el cierre. *Chico.*
4. **H9** Partir `CajaPC.svelte` y `ModalCobro.svelte` (stores y lógica pura con Vitest) antes de PC-3. *Grande.*
5. **H8** Clave de tarjeta por terminal sin id de venta, antes de PC-6. *Chico.*
6. **H14** `make test-race` con timeout y alcance acotados. *Chico.*
7. **H3/H4** Esqueleto común de inicio integrado; `ControlLimiteMP` obligatorio. *Mediano.*
8. **H11** Alinear CLAUDE.md "Red" con ADR 0031 (decisión del Dueño). *Chico.*
9. **H5/H6/H7/H16** Limpieza (`Devolver` reservado, `.py`, skip muerto, doble `configQR`). *Chico.*
10. **H10/H15** Partir `importador.go` y los helpers de prueba de `pos/servicio`. *Mediano.*
