# 0029 — Cuentas de cobro conectadas a Mercado Pago: puerto `CuentasMP`, `POS_MP`, token cifrado por cuenta, migración 0014 y salida de red

- Estado: aceptada (2026-12-08); el punto 7 (salida de red) queda reemplazado por ADR 0030 (2026-12-09)
- Tarea: T-PC2-02
- Requisitos: RF-07 (parte PC-2), RF-46, RF-77, RN-15, RN-16, RN-21, RNF-04, RNF-07, RNF-08, RNF-12, HU-16, CP-39

## Contexto
T-PC1-23 dejó las cuentas de cobro en modo `MANUAL` (ADR 0024) y la columna `token_cifrado` y las de `mp_*` ya existían en `cuenta_cobro` (migración 0013), sin uso. T-PC2-01 validó con una prueba real que las transferencias al CVU aparecen en Mercado Pago en segundos (ADR 0002), así que hace falta conectar cada cuenta con su token para que el POS pueda consultar y, en tareas siguientes, cobrar.

Esta tarea solo conecta y verifica la cuenta. No crea órdenes ni QR, no hay poller ni outbox nuevo, y no se prende `mp_integracion_enabled`. Hay que fijar: qué adaptador sirve al puerto y cómo se elige, dónde vive el token, qué cambia el esquema, qué reglas aplican al conectar, y a qué host sale el backend.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Cliente de MP | `net/http` propio, sin SDK, con los endpoints de lectura | SDK oficial de Mercado Pago | El SDK es una dependencia nueva que no fue aprobada, y esta tarea solo lee; el stack dice "sin dependencias nuevas" para integraciones |
| Token | Cifrado (AES-256-GCM, clave de datos) con un AAD propio por cuenta: `pagos.mp_token:cuenta=<id>` | Cifrado con la clave sin atar a la cuenta | Un token copiado a otra fila no se puede descifrar: el AAD queda atado a la cuenta |
| Sucursal y caja | Se listan de Mercado Pago y se elige una | Crearlas desde el POS | Crear sucursal o caja desde el POS queda fuera de alcance; la guía de T-PC2-01 las crea en MP |
| Esquema | Migración `0014`: solo índice único parcial y triggers, sin columnas nuevas | Columnas nuevas o tablas de estado | `0013` ya tiene las columnas; los triggers dejan que la base rechace datos incompletos aunque una ruta falle |
| Selección del adaptador | Variable `POS_MP`: `mercadopago` (por defecto) o `falso` | Compilar un adaptador u otro | Igual que `POS_EAN`, `POS_IMPRESORA` y `POS_TERMINAL`: en desarrollo y e2e no sale red |

## Decisión
1. **Puerto `CuentasMP`** en `pagos/dominio` con `VerificarToken`, `ListarSucursales` y `ListarCajas`. El token viaja como `registro.Secreto`. Adaptadores: `pagos/adaptadores/mercadopago` (real, `net/http`, URL base configurable, timeout 5 s) y `pagos/adaptadores/falso` (determinista según el prefijo del token: `TEST-centinela-*`).
2. **`POS_MP`**: `mercadopago` por defecto; `falso` en `make dev`, en `make test-e2e` (`frontend/e2e/servidor.sh`) y en las pruebas. Cualquier otro valor falla al arrancar.
3. **Token por cuenta**: `token_cifrado` con AES-256-GCM, clave de datos (RNF-04), propósito `pagos.mp_token` y AAD `pagos.mp_token:cuenta=<id>`. Nunca en claro, ni en logs, ni en la API, ni en la auditoría.
4. **Migración `0014_cuentas_cobro_mp.sql`** (solo agrega): índice único parcial `mp_user_id` sobre cuentas `MP` activas, y triggers `BEFORE INSERT/UPDATE` que rechazan una cuenta `MP` sin token o sin `mp_user_id`, un `mp_external_pos_id` sin `mp_store_id`, y un `mp_user_id` repetido en una activa. Los triggers van también para que `OR REPLACE` no borre otra cuenta al chocar con el índice.
5. **Reglas aprobadas por el Dueño (2026-12-08)**:
   - La sucursal y la caja se eligen de la lista que trae el token. No se crean desde el POS.
   - Una cuenta `MANUAL` con token pasa a `MP` conservando su id e historial, y sigue admitiendo cobro manual.
6. **Reglas de la tarea** (plan aprobado):
   - Conectar, reemplazar token, elegir caja y quitar piden el PIN del Dueño (RN-21). Verificar y listar no lo piden.
   - La verificación va fuera de la transacción. Con el token verificado se revalidan los controles dentro de la transacción de escritura; si cambió algo, se rechaza.
   - Respuesta 401 o 403: token rechazado, no se guarda nada. Red, 429, 5xx, timeout o JSON inválido: sin conexión, no se guarda nada. El resto de la cuenta se puede editar sin conexión (RF-77).
   - Un `mp_user_id` distinto al guardado se rechaza si la cuenta tiene cobros (RN-16). Sin cobros, cambia el usuario y se limpian sucursal y caja.
   - Una cuenta MP repetida en otra cuenta activa se rechaza con "Esa cuenta de Mercado Pago ya está conectada en otra."
   - Si MP informa un CUIT distinto al de la cuenta, se avisa y no se bloquea.
   - Una caja de otra sucursal o usuario se rechaza. Una caja en modo distinto de `pdv` solo avisa, y sin caja se avisa que no sirve para QR.
   - Quitar vuelve la cuenta a `MANUAL`, borra token, sucursal y caja, y conserva `mp_user_id`. Dar de baja la cuenta conserva el token.
   - Auditoría `CONFIGURACION_CAMBIADA` con `mp_conectada`, `mp_token_reemplazado`, `mp_caja_elegida` o `mp_quitada`. Nunca con el token.
   - El alta y la edición comunes no pueden fijar el tipo `MP` ni los campos `mp_*`.
   - Sin estados nuevos en las máquinas de la sección 7.4, sin outbox y sin dependencias nuevas.
7. **Salida de red**: el backend llama a `https://api.mercadopago.com` solo cuando el Dueño conecta, verifica, lista o elige caja, o quita una cuenta. Envía únicamente el token en `Authorization`, no sigue redirecciones (para no reenviar el token a otro host), corta a los 5 s y lista como máximo 20 páginas de 30 (si hay más, da error, no una lista cortada). No hay consulta en segundo plano. Las pruebas automáticas usan `httptest` y `POS_MP=falso`; nunca la API real.

## Supuestos sin probar contra la API real
Todo esto sale de la referencia oficial (verificada al implementar) y de los fixtures de `cliente_test.go`. Ninguna prueba automática llamó a Mercado Pago de verdad.
- `GET /users/me` devuelve `id` (el `mp_user_id`). Sin respaldo en el SDK, porque no lo usamos.
- `GET /users/me` informa el CUIT en `identification` (tipo `CUIT`). No verificado: si no lo informa, el aviso de CUIT no sale y no bloquea nada.
- `GET /users/{id}/stores/search` y `GET /v2/pos` (con `paging`, `data[]` y `config.qr.operating_mode`) responden como en la referencia. La prueba con token real la hace el Dueño (`docs/tareas/T-PC2-02/05-verificacion.md`).
- Que el modo `pdv` sea obligatorio para el QR dinámico: no confirmado. Se trata como aviso, no como bloqueo.

## Consecuencias
- `CLAUDE.md`: se agrega `POS_MP` al Stack, se agrega Mercado Pago a la regla **Red** (la única consulta externa de datos ya no es solo Open Food Facts), y `make dev` aclara que usa `POS_MP=falso`.
- La prueba con token real no se hace con `make dev` (que fuerza `POS_MP=falso`): se levanta el backend a mano, sin `POS_MP`, con los mismos datos de `./.dev-data` (comandos en `05-verificacion.md`).
- Los triggers de 0014 son la última defensa: un token que no se puede descifrar devuelve error técnico y se resuelve con "Reemplazar token".
- `tiene_token` se deriva de `tipo = MP`.
- Cambios en el documento maestro: ninguno.

## Cómo se revierte
- Para una cuenta: **Quitar Mercado Pago** (vuelve a `MANUAL`, borra token, sucursal y caja).
- Para el programa: `POS_MP=falso` deja el puerto falso; el cobro Manual no cambia.
- Para el esquema: las migraciones son solo hacia adelante (RF-74). Quitar los triggers y el índice va en una migración nueva, no editando la `0014`. Las columnas quedan con sus datos.
