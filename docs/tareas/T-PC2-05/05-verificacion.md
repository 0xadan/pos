# Verificación — T-PC2-05 Transferencias automáticas

Commit base: `c24b743` · Verificado sobre: working tree (HEAD `c24b743` + cambios sin commit) · 2026-12-09

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 71 paquetes ok, 0 fallas · Vitest: 49 archivos, 1588 pruebas ok |
| `make lint` | ✅ vet, staticcheck (normal y e2e), eslint, svelte-check 645 archivos, 0 errores |
| `make test-e2e` | ✅ 158 pasaron, 0 fallas (10,4 min) · 7/7 de `transferencia-automatica.spec.ts` |
| `guardarrailes.py --base c24b743` | ✅ 41 archivos · 0 errores · 1 aviso |
| `trazabilidad.py --tarea T-PC2-05` | ✅ cubiertos 4/4 (RN-03, RN-12, CP-06, CP-21) |

Aviso (no bloquea): `adaptadores/sqlite/intentos_test.go:29` usa `venta-{medio}` como referencia, sin el formato `venta-{id}-{intento}` de RN-03. Conviene corregir el dato de prueba.
Servidores e2e cerrados al terminar.

## Definición de terminado
- [x] *Acepta* CP-06 y CP-21: `TestCobroTransferencia_DosIguales_ExigeElegir_CP06`, `TestCobroTransferencia_PagoUsado_NoSeOfrece_CP21`; e2e CP06/CP21 en verde.
- [x] Gherkin @PC-2: `frontend/e2e/transferencia-automatica.spec.ts`, 7 escenarios.
- [x] RF/CP citados por pruebas: `trazabilidad.py` 4/4.
- [x] Dominio de tabla: `backend/internal/pagos/dominio/transferencias_test.go` (7 pruebas).
- [x] Adaptadores falsos y HTTP: `falso/pagos_test.go`, `mercadopago/pagos_test.go` (httptest; `cliente_test.go` solo compara la URL constante).
- [x] `make test`, `make lint`, `make test-e2e` en verde.
- [x] Centavos int64, sin float en `transferencias.go`, `pagos.go`, `mercadopago/pagos.go`.
- [x] Confirmar en transacción con outbox: `TestConfirmarTransferencia_UnaTransaccion_Outbox`; `UNIQUE pago_id_externo` (migración 0007).
- [x] Sin cajón en transferencia: e2e CP06.
- [x] Backend en 127.0.0.1: `backend/internal/shared/config/config.go`.
- [x] Sin migración nueva; registros solo de agregado.
- [~] RN-21/PIN: la tarea no agrega acciones de RN-21. N/A con motivo.
- [x] Documento maestro sin cambios (`git status`).
- [ ] PENDIENTE F6 (no es falla): CHANGELOG; ADR 0032 y nota en ADR 0002; `CLAUDE.md` y `AGENTS.md`; ayuda `H` si corresponde; aviso para T-PC2-07 (pasar a Manual con candidata deja el pago sin `mp:<id>`); `06-cierre.md`.

## Criterio *Acepta* — prueba manual para el Dueño
Opción A, sin Mercado Pago real (`make dev`, `POS_MP=falso`, token `TEST-transf-una-…`):
1. Abrí una venta de $13.000. Cobro → Transferencia → cuenta de prueba → «Esperar transferencia (Enter)».
2. A los ~10 s aparece una tarjeta con $13.000. Confirmala: cierra la venta sin abrir el cajón (CP-06).
3. Repetí con `TEST-transf-doble-…`: dos tarjetas iguales; no cierra sola; elegí una con mouse o ↑/↓ + Enter.
4. Una venta nueva de $13.000 en la misma cuenta no ofrece la transferencia ya usada (CP-21).
Opción B (optativa, solo el Dueño): transferencia real al CVU por el monto exacto y verla en la tarjeta.
Debería ver: una tarjeta por transferencia, nunca dos cierres solos, nunca una transferencia reutilizada.

## [Persona] pendiente
- Ninguno. La opción B es optativa.

## Veredicto
**LISTO PARA CERRAR** en código y pruebas: 0 bloqueantes. Antes de F7 falta solo la documentación de F6.
