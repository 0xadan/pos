# Verificación — T-PC2-03

Commit base: `2867d53` · Sobre: working tree (sin commitear) · Fecha: 2026-12-09
## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 70 paquetes ok · Vitest: 48 archivos, 1536 pruebas, 0 fallas |
| `make lint` | ✅ vet, staticcheck, build sin CGO, eslint, svelte-check (0 avisos) |
| `make test-e2e` | ✅ 148 pasaron, 0 fallas (7,4 min) |
| `guardarrailes.py --base 2867d53` | ✅ 73 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-03` | ✅ RF-08, RN-03, CU-01, CP-05, CP-36 · 5/5 |
| `go test -count=3 ./...` | ✅ 0 fallas en esta corrida |

Intermitentes Go, **preexistentes** (también fallan en la base):
- `…RollbackMigracionFallida_CP33`: rama 2/20; base 2/20.
- `…Y_OutboxReinicio`: rama 1/20 y 1/100; base 0/20 y 1/100. Detecta el PIN `7391` en stderr (ver veredicto).

## Definición de terminado
- [x] *Acepta* (CP-05, CP-36, falso): `pos/servicio/cobro_qr_test.go`, `cobro-qr.spec.ts`. Real: [Persona].
- [x] Gherkin `@PC-2`: `cobro-qr.spec.ts` en verde. RF/CP citados: 5/5.
- [x] Dominio y adaptadores falsos; MP real no se usa (`POS_MP=falso` en `Makefile` y `e2e/servidor.sh`).
- [x] `make test`, `make lint`, `make test-e2e` en verde.
- [x] Centavos: sin `float` en el código nuevo. Idempotencia por intento (CP-36).
- [x] Sin internet: `cobroQR_manual`. RN-21: `PAGO_QR_NO_COINCIDE` y `COBRO_QR_SIN_CONFIRMAR` asertadas.
- [x] Solo agregado (`0015`, 5 triggers). Backend en `127.0.0.1` (`shared/config/config.go:16`).
- [x] `config/atajos.json` y documento maestro sin cambios. `CHANGELOG.md` con la entrada (línea 12).
- [ ] **Ningún secreto en logs: no cumplido.** El PIN sale en el stderr del servidor.
- [ ] Efectos por outbox idempotentes: sin prueba puntual aquí (solo revisión de datos).
- [ ] F6, no fallas: ayuda `H` (confirmar), ADR 0030, regla Red de `CLAUDE.md`, CHANGELOG final, `06-cierre.md`.

## Criterio *Acepta* — manual, modo falso
1. `make dev`; abrir `http://127.0.0.1:5173/`.
2. Configuración → Opciones: `mp_integracion_enabled` prendido. Cuenta de cobro con caja.
3. Caja: cargar un producto y tocar `3` («Cobrar con QR (Enter)»). Debería ver la espera con el monto.
4. Completar el pago simulado del falso (como CP-05 en `cobro-qr.spec.ts`). Debería ver la venta confirmada sola, con sonido.
5. Cancelar (Esc) o dejar vencer (mín. 30 s): «El cobro se canceló» / «El cobro venció.»; «Generar otro QR» crea orden nueva.

## [Persona] pendiente — Mercado Pago real, montos chicos
Backend sin `POS_MP` (pasos 2 a 4 de `docs/tareas/T-PC2-02/05-verificacion.md`), cuenta con caja real.
- a) Cobrar QR, cancelar sin pagar: no queda orden abierta en MP.
- b) Dos ventas en la misma caja: la segunda no abre otra orden con la primera abierta.
- c) Dejar vencer una orden: «Generar otro QR» usa referencia y clave nuevas.
- d) Pagar con el celular: venta confirmada sola. Anotar el ID de pago (`PAY…`) y compararlo con el intento.
- Revisar que el token no aparezca en la terminal ni en `./.dev-data`.

## Veredicto
**NO LISTO**. Falta:
1. Secreto en logs (PIN en stderr, 1/100 también en la base): volver a F3 para cortarlo aquí, o aceptarlo y abrir tarea aparte.
2. [Persona]: prueba con MP real.
3. F6 (no son fallas): ADR 0030, regla Red, CHANGELOG final, `06-cierre.md`.
