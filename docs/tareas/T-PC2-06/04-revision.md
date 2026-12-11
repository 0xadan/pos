# Revisión — T-PC2-06 MP Point

## Ronda 1
- `revisor-alcance`: **APROBADO** (1 MENOR: `03-implementacion.md` menciona `stores/cobroQR.svelte.ts` no tocado; se corrige en F6).
- `revisor-seguridad`: **APROBADO** (sin hallazgos).
- `revisor-dinero`: **APROBADO** (sin hallazgos).
- `revisor-datos`: **APROBADO** (sin hallazgos).
- `revisor-caja`: **APROBADO** (1 MENOR: `.catch` en `listarTerminalesMP` de `ConexionMP.svelte`; anotado).
- `revisor-pagos`: **CAMBIOS REQUERIDOS** (2 IMPORTANTE, 1 MENOR):
  1. `[IMPORTANTE]` `backend/internal/pos/servicio/cobro_point.go:470-479` — `fallarPoint` transiciona `Creado -> Timeout -> Vencido`, pero 7.4/`0015` solo permiten `Timeout -> Aprobado | Cancelado`. Pasar por `EsperandoPago` (o directo a `Rechazado`) cuando `estadoActual == Creado`.
  2. `[IMPORTANTE]` `backend/internal/pos/servicio/cobro_point.go:229-264` — Si `IniciarCobroPoint` recibe `429` (`Creado` sin `OrdenID`), un rechazo definitivo posterior con `primero == false` o un vencimiento pasado `VenceEn + margenVencida` deja el intento en `Timeout` reenviando `POST /v1/orders` sin cerrar. Cerrar a `Rechazado`/`Cancelado` y devolver venta a `EnCurso`.
  3. `[MENOR]` `backend/internal/pagos/adaptadores/mercadopago/point.go:119-134` y `cobro_point.go:493-564` — Parsear `Amount` de `Transactions.Payments[0]` con `dinero.ParsearPuntoExacto` y verificar `o.MontoCentavos == i.MontoCentavos` en `cobradoPoint` cuando venga informado.

## Ronda 2
- `revisor-pagos`: **APROBADO** (los 2 IMPORTANTE y el MENOR resueltos y cubiertos con pruebas; `go test ./...` y `go vet ./...` en verde).
- Resultado final F4: **6/6 revisores APROBADO**.
