# Verificación — T-PC2-07 Aprobación manual y pagos mixtos digitales

Commit base: `7b2c2f9` · Verificado sobre: `HEAD ab32afc` (árbol limpio) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 71 paquetes ok, 0 FAIL (18 sin pruebas). Vitest: 50 archivos, 1660 pruebas, 0 fallas. Scripts bash ok. ~57 s |
| `make lint` | ✅ go vet, staticcheck (con tag e2e), build sin CGO, eslint, svelte-check: 655 archivos, 0 errores, 0 avisos |
| `make test-e2e` | ✅ 172 passed, 0 failed, exit 0 · 11m27s |
| `guardarrailes.py --base 7b2c2f9` | ✅ 72 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-07` | ✅ CU-01 cubierto (20 archivos). Cubiertos 1/1 |
| `git diff --name-status 7b2c2f9 -- docs/analisis-funcional.md backend/migrations` | ✅ vacío |
| `git status --short` | ✅ vacío (árbol limpio) |

## Definición de terminado
- [x] Acepta y RF/CP: 1 y 2 cubiertos (ver criterio manual). RF-06, RF-08, RF-53, RF-77, RF-80, RN-03/04/08/12/14/21/23 citados en pruebas (`cobro_test.go`, `cobro_qr_test.go`, `cobro_point_test.go`, `cobro_transferencia_test.go`, `cobros_recibidos_test.go`).
- [x] Escenarios Gherkin PC-2: E2E `cobro-mixto-digital`, `cobros-recibidos`, `transferencia-automatica` en verde. Tablas de dominio: `cobro_test.go`, `cobro_recibido_test.go`.
- [x] Sistemas externos con adaptador falso: MP en `POS_MP=falso` (e2e y `make test`). Sin ARCA, sin impresora real, sin red.
- [x] Riesgo alto (dinero, idempotencia, fiscal): `revisor-pruebas` con 9 mutaciones, todas muertas tras ronda 2 (`04-revision.md`).
- [x] `make test` en verde · [x] `make lint` en verde · [x] `make test-e2e` en verde.
- [x] Centavos `int64`: recargo por tramo acumulado, `AJUSTE` con total exacto (`TestCobroMixto_DosDigitales_Y_PointRecargo`). BLOQUEANTE 1 de la revisión resuelto.
- [x] Idempotencia: doble `processed` no duplica `AJUSTE` (`TestPointRecargoMixto_Idempotente`); carrera D6/cierre (`TestPasadoManual_CarreraD6Cierre`); 1 `PAGO` por `id_externo` (`TestTransfManual_OrdenInvertido`).
- [~] Offline: cierre en Efectivo sin MP cubierto por `caja-cierre.spec.ts` y `cobro_test.go`. Prueba real sin internet: pendiente de la prueba manual del Dueño (paso 3).
- [x] Auditoría RN-21: D1 auditado en la misma transacción (`cobro_parcial.go`, `seguidor_qr.go` `auditarQR`); `TestPasadoManual_CarreraD6Cierre` lo verifica. PIN del Cajero en `COBRO_DIGITAL_MANUAL` es PC-4 (`T-PC4-06`), fuera de alcance.
- [x] Backend en `127.0.0.1`; sin red nueva; ningún secreto en repo ni logs (revisión de seguridad sin hallazgos).
- [x] Tablas de registro de solo agregado; maestro y migraciones sin cambios (diff vacío).
- [x] Ayuda de atajos: `config/atajos.json` sin cambios; no hay teclas nuevas (solo `teclado/modos.ts`, sin teclas agregadas).
- [ ] `CHANGELOG.md` con la entrada de T-PC2-07: pendiente F6 (documentador).
- [ ] ADR `docs/decisiones/0035-pagos-mixtos-y-vinculo-manual.md`: pendiente F6 (documentador). Sin cambios en `CLAUDE.md`.
- [x] Registro `docs/tareas/T-PC2-07/`: 01-analisis, 02-plan, 03-implementacion, 04-revision presentes; este informe.

## Criterio *Acepta* — prueba manual para el Dueño (`make dev`, `POS_MP=falso`)
Preparación: `make frontend-deps` (una vez) y `make dev`; abrir `http://127.0.0.1:5173/`.

1. **Acepta 1 (pago a mano y luego detectado):** cargar una venta por $X y elegir la transferencia al CVU. Aprobar el pago a mano (Pasar a Manual) y cobrar. Después entrar a `Cobros recibidos` y registrar el mismo cobro de $X con el mismo medio (o simular la detección con el falso).
   Debería ver: en la venta, 1 solo pago; en Cobros recibidos el cobro queda "A revisar · vinculado a la venta N", sin sonido. (Cómo llega la detección con `POS_MP=falso` no lo verifiqué; si no se puede, usar el backend sin `POS_MP` con una cuenta de prueba, ver T-PC2-02.)
2. **Acepta 2 (QR + efectivo):** venta por $X. Elegir QR, aprobar el tramo parcial (monto menor a $X) con `Confirmar a mano` si hace falta. Recargar la página (F5).
   Debería ver: Cobrar habilitado para el restante; elegir Efectivo por el resto y confirmar.
   Debería ver: 2 pagos (QR y EFECTIVO) en el detalle, y el cajón se abre una sola vez.
3. **Offline (RF-06):** cortar la red de la PC y repetir el paso 2 con medios Efectivo y Manual.
   Debería ver: la venta se cierra sin trabarse y el cajón abre una sola vez.
4. **Lector en el cobro:** con el modal de cobro abierto, pasar un código por el lector.
   Debería ver: se ignora con sonido de error; el ticket no cambia.

## [Persona] pendiente
- Mixto real con credenciales reales de Mercado Pago y vínculo posterior de transferencia (plan, "Verificación", `[Persona]`). Fuera de `make test`. Sin secretos en el repo.

## Veredicto
**LISTO PARA CERRAR** (sujeto a F6: CHANGELOG y ADR 0035 por el documentador) · Sin fallas en `make test`, `make lint`, `make test-e2e`, guardarrailes ni trazabilidad. Pendientes no bloqueantes: `[Persona]` real con MP y prueba offline manual del Dueño.
