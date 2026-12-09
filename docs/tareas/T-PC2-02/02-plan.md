# Plan — T-PC2-02 Cuentas de cobro MP

Estado: **borrador**

## Resumen
Configuración → Cuentas de cobro → **Conectar Mercado Pago** (token y PIN). Se verifica, se guarda `mp_user_id` y el token cifrado; la cuenta pasa a `MP` y sigue cobrando en Manual. Sucursal y caja se eligen de listas. Botones: Verificar de nuevo, Reemplazar token, Quitar.

## Archivos
| Archivo (en `backend/`, salvo aclaración) | Para qué |
| :--- | :--- |
| `migrations/0014_cuentas_cobro_mp.sql` | Índice único de `mp_user_id` (activas MP); triggers: MP exige token y `mp_user_id`, caja exige sucursal. Sin columnas nuevas |
| `internal/pagos/dominio/mercadopago.go` (nuevo), `entidades.go`, `errores.go` | Puerto `CuentasMP`, tipos, tipo `MP`, errores |
| `internal/pagos/adaptadores/mercadopago/cliente.go` (nuevo) | Real con `net/http`, URL base configurable, timeout 5 s, errores sin token ni cuerpo |
| `internal/pagos/adaptadores/falso/mercadopago.go` (nuevo) | Falso determinista según prefijo del token |
| `internal/pagos/adaptadores/sqlite/token.go` (nuevo), `repositorio.go` | Token cifrado (propósito `pagos.mp_token`) y columnas MP |
| `internal/pagos/servicio/mercadopago.go` (nuevo) | Conectar, verificar, listar sucursales y cajas, elegir caja, quitar |
| `internal/pagos/adaptadores/http/mercadopago.go` (nuevo), `rutas.go` | Rutas; salida con `mp_*` y `tiene_token` |
| `internal/shared/config/config.go`, `cmd/server/main.go` | `POS_MP` = `mercadopago` (defecto) o `falso` |
| `Makefile`, `frontend/e2e/servidor.sh` | `POS_MP=falso` |
| `internal/pos/dominio/cobro.go`, `frontend/src/lib/cobro.ts` | El cobro Manual admite cuentas `MANUAL` y `MP` |
| `frontend/src/lib/cuentasMP.ts` (nuevo), `cuentasApi.ts` | Llamadas y estado |
| `frontend/src/components/configuracion/ConexionMP.svelte` (nuevo), `CuentasCobro.svelte` | Modal y estado por cuenta |
| `docs/decisiones/0029-*.md`, `CLAUDE.md`, `CHANGELOG.md` | ADR, regla Red, `POS_MP` |

## Diseño
- Puerto: `VerificarToken`, `ListarSucursales`, `ListarCajas`; token como `registro.Secreto`. 401/403 → rechazado; red, 429, 5xx → sin conexión.
- Conectar: verificar fuera de la transacción → controles (otro `mp_user_id` con cobros, cuenta MP repetida) → PIN → una transacción: token cifrado, `mp_user_id`, `tipo=MP`, auditoría. Revalidar la cuenta dentro. Con otro `mp_user_id` se limpian sucursal y caja.
- Caja: se vuelve a consultar con el token guardado; debe ser de esa sucursal y usuario. Opcional (aviso: no sirve para QR). Modo distinto de `pdv`: aviso.
- Quitar: `MANUAL`; borra token, sucursal y caja; conserva `mp_user_id`. Dar de baja la cuenta conserva el token.
- CUIT informado distinto: aviso, sin bloquear.
- Auditoría `CONFIGURACION_CAMBIADA` (`mp_conectada`, `mp_token_reemplazado`, `mp_caja_elegida`, `mp_quitada`), nunca con el token.
- API: `POST {id}/mp`, `POST {id}/mp/verificar` (sin PIN), `GET {id}/mp/sucursales`, `GET {id}/mp/cajas`, `PUT {id}/mp/caja`, `POST {id}/mp/quitar`, bajo `/api/cuentas-cobro`, con origen protegido y sesión.
- UI: token en campo password que se borra al enviar o cerrar; operable con mouse; el lector se ignora con sonido (RN-15).
- `mp_integracion_enabled` sigue apagado. Sin estados nuevos, sin outbox, sin dependencias nuevas.
- A confirmar en tanda 2 en la referencia oficial: host de `/users/me` y endpoint de cajas.

- Reactivar una cuenta cuya cuenta de MP ya está en otra activa: se rechaza con "Esa cuenta de Mercado Pago ya está conectada en otra." (prueba en tanda 2).
- El cliente real no sigue redirecciones con el token; el alta y la edición comunes no pueden fijar `MP` ni campos `mp_*`.

## Tandas de F3
1. Dominio, puerto, falso, migración, `POS_MP`.
2. Adaptador real (`httptest`), repositorio con cifrado, servicio.
3. HTTP, cableado, cobro Manual con cuenta MP (Go y `cobro.ts`).
4. Pantalla y e2e.

## Revisores
alcance, seguridad, datos, pagos, caja; verificador.

## Fuera de alcance
Órdenes, QR e `INTENTO_COBRO` (03), poller (04), transferencias (05), Point (06), aprobación manual (07), crear sucursal o caja desde el POS, `CUIT_RUBRO`, Payway, prender el flag.

## Plan de pruebas
Rutas Go desde `backend/internal/` (salvo `migrations/`). Token centinela `TEST-centinela-*`; nunca `APP_USR-`, red real ni `/var/lib/pos`. Base y clave en `t.TempDir()`, `Reloj` falso.

### Tanda 1: dominio, falso, migración, `POS_MP`
| Prueba | ID | Tipo | Archivo |
| :--- | :--- | :--- | :--- |
| Tipos `MANUAL`/`MP` válidos, otro rechazado; `MP` exige `mp_user_id`; caja exige sucursal; sucursal y caja opcionales | RF-07 | tabla | `pagos/dominio/entidades_test.go` |
| Cuenta con cobros: no cambia CUIT ni `mp_user_id`; sin cobros, el nuevo `mp_user_id` limpia sucursal y caja | RN-16, RF-07 | tabla | `pagos/dominio/mercadopago_test.go` |
| Falso: válido, rechazado y sin conexión según prefijo; sucursales y cajas deterministas | RNF-07/08 | tabla | `pagos/adaptadores/falso/mercadopago_test.go` |
| 0014 sobre base con cuentas `MANUAL`: conserva datos; rechaza `MP` sin token o `mp_user_id`, caja sin sucursal y `mp_user_id` repetido en activas (inactivas no) | RF-07 | integración | `migrations/cuentas_mp_test.go` |
| `POS_MP`: defecto `mercadopago`, `falso`; otro valor falla | RNF-07 | tabla | `shared/config/config_test.go` |

### Tanda 2: adaptador real, repositorio, servicio
| Prueba | ID | Tipo | Archivo |
| :--- | :--- | :--- | :--- |
| Ruta y `Authorization`; 200; 401/403 = rechazado; 429, 5xx, red, timeout y JSON roto = sin conexión; error sin token ni cuerpo (aunque MP lo repita); no sigue redirecciones con el token a otro host | RNF-04/08 | `httptest` | `pagos/adaptadores/mercadopago/cliente_test.go` |
| Token cifrado con propósito `pagos.mp_token` (no está en claro en `.db` ni WAL); se lee tras reabrir; otro propósito falla | RNF-04 | integración | `pagos/adaptadores/sqlite/token_test.go` |
| Conectar: `MP`, mismo id e historial, `mp_user_id`, auditoría `mp_conectada` | RF-07, RN-21, RF-46 | integración | `pagos/servicio/mercadopago_test.go` |
| PIN faltante o malo, token rechazado, sin conexión: no cambia nada; el resto de la cuenta se puede editar sin conexión | RN-21, RF-77 | tabla integración | ídem |
| Otro `mp_user_id` con cobros y cuenta MP repetida: rechazo; cambio concurrente se revalida en la transacción; la verificación va fuera de ella | RN-16 | integración | ídem |
| Reemplazar y quitar (vuelve a `MANUAL`, borra token, sucursal y caja, conserva `mp_user_id`) con PIN y auditoría; baja conserva token | RN-21, RF-46 | integración | ídem |
| Caja: se reconsulta; de otra sucursal o usuario se rechaza; modo distinto de `pdv` y CUIT distinto solo avisan; `mp_caja_elegida` | RF-07 | tabla integración | ídem |
| Centinela ausente en logs (`slog` a buffer), errores y `LOG_AUDITORIA`, en éxito y en cada falla | RNF-04 | integración | ídem |

### Tanda 3: HTTP, cableado, cobro Manual
| Prueba | ID | Tipo | Archivo |
| :--- | :--- | :--- | :--- |
| Las 6 rutas: sesión, origen, PIN (verificar y listados sin PIN), códigos y mensajes cortos; salida con `mp_*` y `tiene_token`, sin token en ningún cuerpo ni log; alta y edición comunes no fijan tipo `MP` ni `mp_*` | RF-07, RNF-04, RN-21 | integración HTTP | `pagos/adaptadores/http/mercadopago_test.go` |
| Cobro Manual admite `MANUAL` y `MP`; otro tipo no | RF-77, CP-39 | tabla | `pos/dominio/cobro_test.go` |
| Transferencia y QR a mano con cuenta `MP`, sin internet (puerto que falla si lo llaman): arqueo por cuenta, sin cajón | RF-77, CP-39 | integración | `pos/servicio/cobro_test.go` |
| `cobro.ts` ofrece cuentas `MP` activas | RF-77, CP-39 | Vitest | `frontend/src/lib/cobro.test.ts` |

### Tanda 4: pantalla y e2e
| Prueba | ID | Tipo | Archivo |
| :--- | :--- | :--- | :--- |
| Estado por cuenta, avisos (sin caja: no sirve para QR) y errores; el estado no retiene el token | RF-07, RNF-04 | Vitest | `frontend/src/lib/cuentasMP.test.ts` |
| Con mouse: conectar, elegir sucursal y caja, verificar de nuevo, reemplazar, quitar; campo password vacío al enviar y al reabrir; lectura del lector ignorada | RF-07, RN-15, RN-21 | Playwright | `frontend/e2e/cuentas-mp.spec.ts` |
| Cobro Transferencia/QR con cuenta conectada | CP-39, HU-16 | Playwright | ídem |

### Verificación
Por tanda, desde `backend/`: `go test ./internal/pagos/... ./internal/pos/... ./internal/shared/config ./migrations`; desde `frontend/`: `pnpm vitest run src/lib/cuentasMP.test.ts src/lib/cobro.test.ts` y `pnpm exec playwright test cuentas-mp caja-cobro configuracion`.
Al cerrar: `make test && make test-e2e && make lint`.

### Criterio manual para el Dueño ([Persona], fuera de `make test`)
Es la única comprobación contra la API real; el token se pega solo en la pantalla.
1. Con sucursal y caja creadas (Paso 3 de `persona.md` de T-PC2-01), conectar la cuenta: queda verificada y se pueden elegir de las listas.
2. Hacer un cobro por transferencia a mano con esa cuenta: funciona igual que antes.
3. "Verificar de nuevo" sin internet: avisa en corto y la cuenta sigue conectada.
