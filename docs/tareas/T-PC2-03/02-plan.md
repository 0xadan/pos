# Plan: T-PC2-03 Intentos de cobro y QR estático (aprobado)

Con `mp_integracion_enabled` y cuenta MP con caja, `3` por el total crea una orden en la caja; el cliente escanea el QR impreso.
Espera con cuenta regresiva y botones Cancelar cobro (Esc), Verificar ahora, Pasar a Manual (solo si MP no contesta).

## Archivos
| Tanda | Archivo | Para qué |
| :--- | :--- | :--- |
| 1 | `backend/internal/pagos/dominio/intento.go` (N) | Estados y transiciones, `ReferenciaExterna`, mapeo status MP, clave de cancelación |
| 1 | `backend/internal/pagos/dominio/ordenes.go` (N) | Puerto `OrdenesMP` y errores tipados |
| 1 | `backend/internal/shared/dinero/` (M si falta) | Centavos ↔ "1234.50" sin float |
| 2 | `backend/migrations/0015_intento_cobro.sql` (N) | Tabla, índices, triggers |
| 2 | `pagos/adaptadores/{sqlite/intentos,mercadopago/ordenes,falso/ordenes}.go` (N) | Repositorio, real (5 s, sin redirecciones), falso por prefijo de token y reloj |
| 2 | `pos/servicio/{cobro_qr,seguidor_qr}.go` (N) | Iniciar/verificar/cancelar/Manual/confirmar; consulta cada 2 s, recuperación, WS |
| 2 | `pos/servicio/ticket*.go` (M) | Con venta `EsperandoPago` no se toca el ticket ni se abre otro |
| 2 | `pagos/servicio/mercadopago.go` (M) | No cambiar caja ni quitar MP con intento abierto |
| 2 | `pos/adaptadores/http/{cobro_qr.go,rutas.go}`, `shared/flags/catalogo.go`, `cmd/server/` | Endpoints; flag y vencimiento (mín. 30 s) editables; cableado |
| 3 | `frontend/src/components/cobro/EsperandoQR.svelte`, `lib/cobroQR.ts` (+test) (N) | Vista y lógica separadas |
| 3 | `ModalCobro.svelte`, `lib/cajaApi.ts`, `stores/ticket.svelte.ts`, `teclado/`, ayuda `H` (M) | `3` integrado o manual, WS, reabrir espera, lector ignorado |
| 3 | `frontend/e2e/cobro-qr.spec.ts` (N) | CP-05 y CP-36 |
| Docs | `docs/decisiones/0030-*.md`, `docs/propuestas/0018-qr-estatico.md`, `CLAUDE.md`, `CHANGELOG.md` | ADR, propuesta, regla Red |

## Diseño
- Puerto: `CrearOrdenQR`, `ConsultarOrden`, `CancelarOrden`. Errores: sin conexión (red/5xx/429/timeout), token rechazado, orden rechazada, clave usada, bloqueada, ya cancelada.
- Cuerpo determinista rearmado desde el intento (vencimiento = `PT{vence_en − created_at}S`): misma clave, mismo cuerpo.
- Clave de cancelación: UUIDv5 de `idempotency_key`+"cancel" (stdlib), sin columna.
- `intento_cobro`: columnas de 7.2 más `imprimir`. `UNIQUE(venta_id,numero)`; un abierto (`Creado|EsperandoPago|Timeout`) por venta y por cuenta.
  Triggers: sin DELETE, campos inmutables salvo estado/respuesta/mp_order_id (una vez), finales no cambian, transiciones 7.4.
  `pago.intento_cobro_id` apunta a un intento de la misma venta.
- Intento: Creado→EsperandoPago|Rechazado|Timeout; EsperandoPago→Aprobado|Vencido|Cancelado|Rechazado(refunded)|Timeout; Timeout→Aprobado|Cancelado.
  `created` o desconocido = pendiente.
- Flujo: tx1 (venta `EsperandoPago` + intento `Creado`) → POST fuera de tx → tx2. Sin respuesta: hasta 3 reintentos iguales, luego Timeout.
- Cancelar: POST cancel y siempre GET; `processed` confirma; bloqueada = "El cliente está pagando, esperá".
- Confirmar (una tx, idempotente): venta, PAGO QR (`mp:PAY…` único), intento Aprobado, outbox `VentaConfirmada`. Monto distinto: no confirma, Timeout. No abre cajón.
- Reinicio: el seguidor retoma abiertos (`Creado` repite POST); la pantalla reabre la espera. Cierre Z ya bloquea.
- Manual sin internet: tras 3 consultas fallidas o Timeout; intento queda Timeout, venta vuelve a EnCurso; no se abre otro QR en esa caja.
  Aviso: "Mercado Pago no responde. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja."
  Al volver internet: cancelar, consultar, resolver (D1).
- API: `POST|GET /api/caja/ticket/cobro-qr`, `POST …/verificar|cancelar|manual`; WS `cobro_qr`; 409 en conflictos.

## Decisiones a aprobar
- D1 Pago tardío tras Manual: si coincide con PAGO QR manual (cuenta y monto) se vincula el id; si no, aviso "Entró un pago QR de $X sin venta: devolvelo desde MP" y auditoría.
- D2 Transiciones nuevas `Creado→Rechazado` y `Creado→Timeout` (no `Creado→Cancelado`).
- D3 Columna `imprimir` en `INTENTO_COBRO`.
- D4 `refunded` → Rechazado, "El pago fue devuelto".
- D5 Con intento abierto no se cambia la caja ni se quita MP de la cuenta.

## Revisores
alcance, verificador, pagos, datos, dinero, seguridad, caja.

## Fuera de alcance
Poller/429 (04), transferencias (05, 09), Point (06), Aprobar manualmente, mixtos y vínculo manual (07), visor (PC-5), fiscal (PC-3), imprimir el QR de la caja desde el POS (se baja una vez de MP).

## Riesgos
Orders estático sin probar en real [Persona]; sin orden, el QR impreso puede no servir para cobrar a mano; `PAY…` vs número de `/v1/payments` sin confirmar; restaurar backup puede repetir referencia (intento Rechazado).

## Plan de pruebas
Falso/`httptest`, SQLite en `t.TempDir()`, `Reloj` falso, ticks del seguidor a mano y carreras con barreras (sin `Sleep`).

| T | Prueba | Cubre | Tipo |
| :- | :--- | :--- | :--- |
| 1 | Transiciones válidas e inválidas, finales fijos (D2); status MP: `processed`, vencida, cancelada, `refunded` (D4), `created`/desconocido = pendiente | RF-08, RN-03, 7.4 | tabla |
| 1 | `venta-{id}-{n}`; clave de cancelación estable y distinta de la del intento; centavos ↔ "1234.50" (ida y vuelta, rechaza 3 decimales) | RN-03, RNF-12, CP-36 | tabla |
| 2 | Migración: un abierto por venta y por cuenta, `UNIQUE(venta_id,numero)`, sin DELETE, inmutables, `mp_order_id` una vez, pago de otra venta rechazado | RN-03, RN-12 | integración |
| 2 | Adaptador real: `mode: static`, mismo cuerpo y clave al repetir, token solo en encabezado y nunca en logs, 5 s, sin redirecciones, cada error tipado | RF-07, RNF-04 | httptest |
| 2 | Feliz: intento guardado antes del POST, `processed` confirma venta + PAGO `mp:PAY…` + intento + outbox en una tx, sin cajón | CP-05, RF-08 | integración |
| 2 | Vencido → intento 2 con referencia y clave nuevas; queda un solo PAGO | CP-36 | integración |
| 2 | Idempotencia: doble "Iniciar" = un intento; POST sin respuesta repite igual (3) → Timeout; Verificar + seguidor a la vez confirman una vez; `processed` repetido no duplica outbox | RN-03, RNF-08 | integración, `-race` |
| 2 | Uso único: el mismo `PAY…` en otra venta se rechaza sin confirmar nada; monto distinto → Timeout | RN-12 | integración |
| 2 | Carreras cancelar/pago: `processed` antes del cancel, entre cancel y GET, al vencer; bloqueada; ya cancelada; GET caído → sigue abierto | RN-03, CP-36 | tabla + integración |
| 2 | Reinicio en `Creado` (con y sin orden en MP: repite mismo POST), `EsperandoPago` (pagado mientras estaba apagado) y `Timeout`; fallo en tx2 no deja venta a medias | RNF-08 | proceso (reabrir base) |
| 2 | Manual tras 3 fallos: venta `EnCurso`, sin otro QR en la caja; pago tardío vincula o avisa y audita, una sola vez (D1) | RF-77, D1 | integración |
| 2 | Venta `EsperandoPago`: no se agrega, quita, abre otro ticket ni cierra Z; no se cambia caja ni se quita MP (D5) | RN-03, RN-15 | integración |
| 2 | API: 409, WS `cobro_qr`, integrado solo con flag + caja y por el total; vencimiento < 30 s rechazado; cambio con PIN | RF-08, 10.5, RN-21 | HTTP |
| 3 | `cobroQR`: cuenta regresiva, botones por estado, Manual solo si MP no contesta, evento WS atrasado de otro intento ignorado | RF-08 | Vitest |
| 3 | Esperando: `Esc` cancela, letras sin efecto, lector ignorado con sonido de error | RN-15 | Vitest |
| 3 | `3` con mouse → espera → aprobado con sonido; recargar reabre la espera | CP-05, RF-31, ADR 0028 | Playwright |
| 3 | Vence → "Generar otro QR" → paga el 2; sin conexión → Pasar a Manual | CP-36, RF-77 | Playwright |
| 1-3 | HU-16 sin cambiar aserciones (`cobro_test.go`, `cobro.test.ts`, `caja-cobro.spec.ts`, `cuentas-mp.spec.ts`); flag apagado = manual; encendido, "Confirmar a mano" | HU-16, CP-39, RF-77 | regresión |

El falso de la tanda 2 elige por prefijo de token: `TEST-qr-vence-` (nunca paga), `TEST-qr-caido-` (conecta, órdenes sin respuesta); otro `TEST-` paga a los 10 s.

### Comandos
- T1: `cd backend && go test ./internal/pagos/... ./internal/shared/dinero/...`
- T2: `cd backend && go test -race ./internal/pagos/... ./internal/pos/... ./cmd/server`
- T3: `cd frontend && pnpm vitest run src/lib/cobroQR.test.ts`; `make test-e2e`
- Cierre: `make test && make test-e2e && make lint`

### Cómo lo prueba el Dueño a mano (`make dev`, ya usa `POS_MP=falso`; PIN con `make dev-pin`)
1. Conectar una cuenta con `TEST-prueba`, elegir caja y activar la integración en Configuración (vencimiento 30 s).
2. Cargar un producto, `3`: aparece la espera; a los 10 s suena y confirma, sin pulso de cajón.
3. Otra venta, `Esc` antes de los 10 s: vuelve al ticket sin cobro. Repetir y recargar la página: reabre la espera.
4. Token `TEST-qr-vence-1`: esperar 30 s, "Generar otro QR", cancelar.
5. Token `TEST-qr-caido-1`: "Pasar a Manual", ver el aviso y cobrar a mano.
