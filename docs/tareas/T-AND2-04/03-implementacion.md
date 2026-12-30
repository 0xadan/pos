# Implementación — T-AND2-04 Vender sin sistema

## Hecho: backend (tandas 1 a 3)
- Migración 0138, dominio y servicio de `pos`: revisar, pasar, avisar pendientes y aviso del Cierre.
- `pagos`: espera, unión y duda `venta_sin_sistema`. `transferencias-a-elegir` trae `sin_sistema`.
- `contabilidad` y papel del cierre: renglón `sin_sistema` del resumen (`null` si no hubo).
- Fiado con la fecha de la venta. Textos del motivo y de la auditoría en el frontend.
- ADR 0149, propuesta 0178 (maestro v3.54), reglas y `docs/sistema/`.

Pruebas: `backend/cmd/server/contingencia_test.go`, `contingencia_cobros_test.go`, `contingencia_cierre_test.go`,
`pos/dominio/contingencia_test.go`, `hardware/dominio/cierre_test.go` y `frontend/src/lib/cobroVentaSinSistema.test.ts`.

## Hecho: pantallas (tandas 4 y 5)
- Celular: `vistas/SinSistema`, `QuienVende`, `CobrarSinSistema`, `VentaGuardada`, `VentasGuardadas` y `PasarCaja`; `lib/rutaSinSistema`
  (cuándo se ve y cuándo se pasa de una venta a la otra), `lib/pasarSinSistema` (qué dice cada venta) y `lib/textoSinSistema`.
- PC: bloque «Ventas sin sistema» en `ResumenCierre`, avisos en `ModalDeclaracion` (`lib/ventasEnCelulares`) y textos en
  `ElegirTransferencia` (`textosElegir`).
- Backend: `revisar` suma `exceso_centavos`, que pide la lámina.
- Pruebas: Vitest de cada pieza y `frontend/e2e/celular-sin-sistema.spec.ts`.

Desvíos:
- La lámina muestra el alias de la cuenta al cobrar. RF-24 dice qué se guarda de una cuenta (nombre, medios y rubro): sin alias.
- Si vuelve la conexión con un ticket a medias, la venta sigue siendo de quien la empezó, no de quien tiene la sesión.
- «Ninguno de estos» dice «Sin cobro elegido», y se puede volver a elegir.

## Correcciones de F4 (ronda 1)
- Backend: `cmd/server/contingencia_revision_test.go`, `pagos/dominio/sin_sistema_test.go`, `pagos/adaptadores/sqlite/plan_sin_sistema_test.go`,
  más casos en `pos/dominio/contingencia_test.go` y `migrations/ventas_sin_sistema_test.go`. Migración 0139, propuesta 0179.
- Doce mutaciones a mano sobre esas reglas (huella, disputas, bordes, marcadas por error, receptor, Z viejo): las doce mueren.
- El punto 9 no dejó un hueco: la tarjeta facturada en la terminal equivocada la frena `pago_anotado` (probado).

Menores que quedan como están: el aviso de «precio distinto» no mira packs ni ofertas; el recordatorio del Point sale solo en «Listo»;
cancelar una venta sin sistema no pide motivo.

## Para mirar en F4
- `superaLimite` tomaba el límite de fiado 0 como tope; ahora es «sin límite» (`TestSinSistema_FiadoSinLimite`). Confirmarlo con la caja.
- La marca `mandada` se guarda antes de mandar el lote: mientras no se sepa si entró, la venta no se puede marcar por error.
- Una venta sin unir frena por 7 días los cobros del mismo monto de cualquier cuenta, también después de elegir «Ninguna de estas».
- La factura de un pago que espera se vuelve a mirar una vez por minuto (`EsperaTransferencia`).
- `pos` lee `caja_turno` y `dispositivo` por SQL directo; está anotado en `cruces_tablas_test.go`.

## Suites al cerrar la fase (2026-12-30)
- `make test-go`, `make test-frontend` y `make lint`: en verde. No se corrieron `make test` entero ni las e2e.
- `TestCrearBackupCLI_DejaLaFraseCargada` falló una vez y pasó en 12 repeticiones y en la suite siguiente. Busca el PIN «7391» dentro de
  la auditoría, que guarda el nombre del archivo de la copia: lo más probable es que ese número haya caído en el nombre. No es de
  esta tarea y no se tocó.
