# Implementación — T-PC2-02

## Tanda 1: pruebas en rojo
Dominio, falso, `POS_MP` y migración 0014 (símbolos sin definir). Cambio en prueba previa: "tipo MP no habilitado en PC-1" pasa a "tipo MP sin mp_user_id".

## Tanda 1: implementación
Hecho: puerto `CuentasMP`, tipos, tipo `MP` y errores; `falso.CuentasMP`; migración 0014 (índice único y triggers, también contra `OR REPLACE`); `Config.MP`/`POS_MP`; `POS_MP=falso` en `Makefile` y `e2e/servidor.sh`. El alta y la edición comunes rechazan `MP` y `mp_*` (`soloManual`).

Pendiente para QA/orquestador: `TestCargarDefaults` y `TestCargarAnulaciones` (`config_test.go`) esperan la `Config` sin `MP`; falta `MP: config.MPReal` en lo esperado. No se tocaron.

Para tanda 2: el repositorio todavía no lee ni escribe `mp_*`; la edición común de una cuenta ya conectada tiene que conservar tipo y `mp_*` (hoy `soloManual` la rechazaría con tipo `MP`).
- Orquestador: se agregó `MP` a lo esperado en `TestCargarDefaults` y `TestCargarAnulaciones`.
- Orquestador: la prueba CP-33 usaba 0014 como migración rota; pasa a 0015.
- `TestActualizarGuardia_RollbackMigracionFallida_CP33/N+1_deja_ErrBaseMasNueva` falló una vez y pasó en 2 corridas completas siguientes: posible prueba intermitente, previa a la tarea.

## Tanda 2: pruebas en rojo
Cliente real, token cifrado y servicio (contratos en la cabecera de cada archivo).

## Tanda 2: implementación
Hecho: cliente real (`adaptadores/mercadopago/cliente.go`), `adaptadores/sqlite/token.go` y columnas `mp_*`, `servicio/mercadopago.go`, errores nuevos. La edición común conserva tipo y `mp_*`. `make test` y `make lint` en verde.

Desvíos:
- `GET /v2/pos` corregido según la referencia oficial (verificada): `paging` + `data[]`, modo en `config.qr.operating_mode`, `limit` 30 con `offset`. Reemplaza el "supuesto sin confirmar". Fixtures de `cliente_test.go` corregidos y caso paginado agregado (autorizado). Sucursales también se paginan; más de 20 páginas da error, no lista cortada.
- `Repositorio.GuardarCajaMP` (no estaba en el contrato).
- Verificar, listar y elegir caja exigen cuenta activa; quitar también se admite en una cuenta dada de baja.
- "Verificar de nuevo" avisa sin caja y CUIT distinto, no el modo de la caja.

Para tanda 3: cablear `ConCifrador` y `ConMercadoPago` en `main.go`. Un token que no se puede descifrar devuelve error técnico (se resuelve con "Reemplazar token").

## Tanda 3: pruebas en rojo
Rutas HTTP, cableado y cobro Manual con cuenta `MP`. Cambios en pruebas previas: la cuenta `MP` deja de ser el caso rechazado; `entorno()` fija `POS_MP=falso`; `nuevaAPIPagos` admite opciones.

## Tanda 3: implementación
Hecho: las 6 rutas (`pagos/adaptadores/http/mercadopago.go`), salida con `mp_*` y `tiene_token`, cableado en `main.go` (cifrador y `POS_MP`), cobro Manual con cuentas `MANUAL` y `MP` (`pos/dominio/cobro.go`, `cobro.ts`). `make test` y `make lint` en verde; `make test-e2e` queda para la tanda 4.

Notas:
- `tiene_token` se deriva de `tipo = MP` (los triggers de 0014 exigen token y quitar lo borra).
- El mensaje de tipo no admitido en el cobro no cambió.

## Tanda 4: pruebas en rojo
`src/lib/cuentasMP.test.ts` y `e2e/cuentas-mp.spec.ts` (el cobro a mano ya pasaba).

## Tanda 4: implementación
Hecho: `lib/cuentasMP.ts`, `cuentasApi.ts` (`mp*`, `tieneToken`), `ConexionMP.svelte`, `CuentasCobro.svelte`. El campo del token no se enlaza al estado y se vacía al enviar; el lector lo resuelve el oyente que ya tenía Configuración (RN-15). `make test`, `make lint` y `make test-e2e` (135) en verde.

Cambio en una prueba: `cuentas-mp.spec.ts` usaba el EAN 7798001023031, que `caja-cobro.spec.ts` carga con otro precio (fallaba al correr juntas); pasa a 7798001023045.

Pendiente del plan: ADR 0029, `CLAUDE.md` (regla Red, `POS_MP`) y `CHANGELOG.md`.
