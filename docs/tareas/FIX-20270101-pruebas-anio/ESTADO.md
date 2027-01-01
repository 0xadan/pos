# FIX-20270101-pruebas-anio — Pruebas que dependían del año en curso

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno |
| Commit base | 5d11671a |

Apareció el 2027-01-01, en medio de T-NUE-159 (corrida delegada, `docs/tareas/DELEGADO-20261231.md`). La app muestra el año cuando la fecha no es del año en curso; varias pruebas usaban fechas fijas de 2026 con el reloj real y esperaban el texto sin año. No es un defecto de la app: solo se tocan pruebas.

## Hecho
- Vitest (qa-pruebas): reloj fijo de `Date` en 2026, textos esperados iguales, en `components/ModalInformeControl.test.ts`, `views/FacturacionPendiente.tanda86.test.ts`, `lib/conciliacionVista.test.ts`, `lib/mermasVista.test.ts`, `components/mermas/ModalMermas.test.ts`, `lib/auditoriaVista.test.ts`; en `lib/tanda10Plata.test.ts` se pasa `ahora`. Vitest entero en verde (8.705).

- e2e (qa-pruebas): fallaban tres specs (`/tmp/pos-suites-1000/20270101-002806-…`), corregidas con `page.clock.setFixedTime` solo en la prueba afectada y sin cambiar los textos esperados: `clientes-anular-cobro.spec.ts` (2026-12-28), `conciliacion-diseno.spec.ts` (2026-12-18) y `control-diseno.spec.ts` (2026-12-18). Corrida de las tres más `gestion-diseno-b`: 26 en verde.
- Sin riesgo: `gestion-diseno-b.spec.ts` compara solo el prefijo dd/mm; `ofertas.spec.ts:155` e `importes-largos.spec.ts:130` no afirman fechas en ese tramo; `configuracion-backup-drive` ya fija el reloj.
- Go: el backend entero corrió sin fallas por el año (tanda 2a de T-NUE-159).
- Nota: `caja-espera.spec.ts:679` espera «24/01 19:10» y no depende del año porque `formatearHoraEspera` (`src/lib/espera.ts`) nunca lo muestra, a diferencia de las otras pantallas. Anotado en `docs/ideas.md`.

## Segunda tanda (e2e entera del 2027-01-01 01:39: 15 fallas de 1.210, `/tmp/pos-suites-1000/20270101-013916-make-test-e2e-xtn63yat.log`)
- En enero (y en julio) la caja le muestra al Dueño «Recategorización hasta el 5 de febrero» en la banda de avisos; tapa los avisos que esperan `aviso-retiro`, `caja-diseno-almacen-estados`, `caja-diseno-estados` (4), `notas-turno`, `salud-diseno` y `salud` (3).
- La app escribe a propósito el día y el mes sin cero («1/1»); `compras-agenda`, `publicar` y `cobro-fiado-diseno` pedían dos dígitos.
- `lotes-tarjeta`: fechas de 2026 que ahora llevan año.
- Corregido (qa-pruebas), sin tocar la app: ayudante `sinRecordatorioTope` en `frontend/e2e/ayudas.ts` (anula solo el campo `recordatorio` de `GET /api/fiscal/tope`), en el `beforeEach` de `aviso-retiro`, `caja-diseno-almacen-estados`, `caja-diseno-estados`, `notas-turno`, `salud` y `salud-diseno`; `fiscal-tope.spec.ts` sigue probando el recordatorio con respuesta simulada. `\d{1,2}` en `compras-agenda` (154, 415, 429), `publicar` (172) y `cobro-fiado-diseno` (46). Reloj fijo en la prueba de importes de `lotes-tarjeta`. Corrida de las 11 specs: 63 en verde (`/tmp/pos-suites-1000/20270101-015741-…0nrwk753.log`).
- Para el Dueño (no es de esta corrección): con el recordatorio de recategorización activo (enero, julio y los primeros días de febrero y agosto) la banda de la caja lo muestra antes que los avisos de salud, incluido el grave de backup, hasta tocar «Entendido». Anotado en `docs/ideas.md`.
- Verificación: Vitest entero en verde (8.720) y e2e entera en verde (1.212, `/tmp/pos-suites-1000/20270101-020033-make-test-e2e-7cxhgtbf.log`), corridas junto con T-NUE-159.
