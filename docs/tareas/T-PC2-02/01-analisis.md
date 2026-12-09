# Análisis — T-PC2-02 Cuentas de cobro MP

*Acepta:* alta de cuenta con token verificado; el token nunca aparece en logs ni en la API.
Marcas: ninguna propia. Arrastra de T-PC2-01 el Paso 3 de `persona.md` (sucursal y caja v2, [Persona]).

## En alcance
- RF-07 (parte PC-2): token y `mp_user_id`, `mp_store_id`, `mp_external_pos_id`.
- RNF-04: token cifrado (AES-256-GCM, clave de datos), nunca en logs ni API.
- RNF-07/08: puerto de Mercado Pago con adaptador real y falso (solo verificación de cuenta).
- RN-21, RF-46: alta, cambio, reemplazo y quita del token con PIN y auditoría.
- RN-16: una cuenta con cobros no cambia de CUIT. RF-77: el modo Manual no se rompe.
- Doc 7.2 y §11: `CUENTA_COBRO` en Configuración, por API y pantalla (ADR 0028).

## Escenarios y pruebas
- Sin escenarios `@PC-2` ni CP propios. HU-16 / CP-39 no se deben romper.
- Pruebas: token válido queda cifrado con `mp_user_id`; token rechazado o sin respuesta da error corto; el token no aparece en respuestas, logs, errores ni auditoría.

## Código actual
- `cuenta_cobro` ya tiene las cuatro columnas (migración 0013); el repositorio no las usa.
- `ValidarCuentaCobro` (`pagos/dominio/entidades.go:92`) y `pos/dominio/cobro.go:324` solo admiten `MANUAL`.
- Existen `/api/cuentas-cobro`, `CuentasCobro.svelte` y `shared/cifrado`. No hay variable para elegir el adaptador de MP.

## Fuera de alcance
- Órdenes y QR (T-PC2-03), poller (04), transferencias (05), Point y `terminal_id` (06), aprobación manual (07), `CUIT_RUBRO` (PC-3), Payway (PC-6).

## Huecos y preguntas (recomendación)
Bloqueantes:
1. Sucursal y caja: las crea el Dueño con la guía y el POS pide los datos (alternativa: listarlas y elegir).
2. La cuenta `MANUAL` con token pasa a `MP` (mismo id e historial) y sigue admitiendo cobro manual.

Con valor por defecto, a confirmar en el plan:
3. `mp_user_id` se obtiene al verificar.
4. Sin conexión no se guarda el token; el resto de la cuenta sí.
5. Sucursal y caja opcionales; sin ellas no sirve para QR (se avisa).
6. Validarlas contra MP si la API lo permite.
7. `mp_integracion_enabled` sigue apagado hasta T-PC2-03.
8. Token de solo escritura, con Reemplazar y Quitar (vuelve a `MANUAL`).
9. Rechazar un token de otro `mp_user_id` si la cuenta tiene cobros.
10. No repetir la misma cuenta MP en dos cuentas activas.
11. Si MP informa el CUIT y no coincide: avisar sin bloquear.
12. Mensajes cortos y botón "Verificar de nuevo".

## Riesgos
- Fuga del token por errores HTTP, logs, auditoría o estado del frontend.
- Romper el cobro Manual al admitir el tipo `MP`.
- La verificación va fuera de la transacción.
- El ADR debe asentar la salida de red a Mercado Pago.

## API de Mercado Pago (investigador-apis, 2026-12-08)
- Token: `GET api.mercadopago.com/users/me` → `id` = `mp_user_id` (respaldo: SDK oficial; sin página de referencia). 401/403 = token inválido; red, 429 y 5xx = no se pudo verificar.
- Sucursales: `GET /users/{user_id}/stores/search` (`results[]`). Cajas: `GET /v2/pos?external_id=` (`data[]`, trae `store_id`, `user_id`, `config.qr.operating_mode`).
- Orders usa `external_pos_id` = `external_id` de la caja (alfanumérico, hasta 40).
- Sin confirmar: que el modo `pdv` sea obligatorio para QR dinámico (tratar como aviso).
- No verificado: que `/users/me` informe el CUIT (hueco 11).
- Fuentes: mercadopago.com.ar/developers, referencias de stores/search, pos/search-pos y orders/create-order.
