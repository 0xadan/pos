# Implementación — T-AND2-04 Vender sin sistema

## Hecho: backend (tandas 1 a 3)
- Migración 0138, dominio y servicio de `pos`: revisar, pasar, avisar pendientes y aviso del Cierre.
- `pagos`: espera, unión y duda `venta_sin_sistema`. `transferencias-a-elegir` trae `sin_sistema`.
- `contabilidad` y papel del cierre: renglón `sin_sistema` del resumen (`null` si no hubo).
- Fiado con la fecha de la venta. Textos del motivo y de la auditoría en el frontend.
- ADR 0149, propuesta 0178 (maestro v3.54), reglas y `docs/sistema/`.

Pruebas: `backend/cmd/server/contingencia_test.go`, `contingencia_cobros_test.go`, `contingencia_cierre_test.go`,
`pos/dominio/contingencia_test.go`, `hardware/dominio/cierre_test.go` y `frontend/src/lib/cobroVentaSinSistema.test.ts`.

## Falta, en orden
1. **Láminas.** Celular en `docs/diseno/android/04h-pantallas.html`: quién vende, vender y cobrar, ventas guardadas, marcar por error,
   pasar a la caja y pasos del Point. PC: avisos y renglón del Cierre, y venta sin cobro en «Elegir transferencia».
2. **Tanda 4, celular.** Motor `backend/internal/pos/dominio/ofertas*.go` a TypeScript en `frontend/src/celular/lib/ofertas/`, con vectores
   generados por Go; `lib/ventaSinSistema.ts`; `lib/ventasIDB.ts` (base `pos-ventas`, que la baja no borra: CP-122);
   `stores/sinSistema.svelte.ts`; las vistas. La copia de datos suma los nombres del Dueño y los Cajeros, sin PIN ni Encargados.
   La hora de la venta es la de abrir «Cobrar». El id `celular` lo genera la app una sola vez y no cambia al vincular de nuevo.
3. **Tanda 4, PC.** `components/cierre/` y `pendientes/ElegirTransferencia.svelte`.
4. **Tanda 5.** `frontend/e2e/celular-sin-sistema.spec.ts`: HU-24, CP-109, CP-112, CP-120 y CP-121.
5. **F4.** Revisores sobre todo el diff desde el commit base; el backend todavía no lo miró ninguno.
6. **F5 a F7.** `make test`, `make lint`, `make test-e2e`; CHANGELOG; `PARA-EL-DUENO.md` (QR suelto con un pago chico, Point sin
   vincular, celular real); plan y cierre.

## Para mirar en F4
- Una venta sin unir frena por 7 días los cobros del mismo monto de cualquier cuenta, también después de elegir «Ninguna de estas».
- La factura de un pago que espera se vuelve a mirar una vez por minuto (`EsperaTransferencia`).
- `pos` lee `caja_turno` y `dispositivo` por SQL directo; está anotado en `cruces_tablas_test.go`.

## Suites al cerrar la fase (2026-12-30)
- `make test-go`, `make test-frontend` y `make lint`: en verde. No se corrieron `make test` entero ni las e2e.
- `TestCrearBackupCLI_DejaLaFraseCargada` falló una vez y pasó en 12 repeticiones y en la suite siguiente. Busca el PIN «7391» dentro de
  la auditoría, que guarda el nombre del archivo de la copia: lo más probable es que ese número haya caído en el nombre. No es de
  esta tarea y no se tocó.
