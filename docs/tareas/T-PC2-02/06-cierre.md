# Cierre — T-PC2-02 Cuentas de cobro MP

## Qué se hizo
- Puerto `CuentasMP` (`pagos/dominio/mercadopago.go`) con adaptador real (`pagos/adaptadores/mercadopago`, `net/http`, sin SDK, 5 s, sin seguir redirecciones) y falso (`pagos/adaptadores/falso`). Variable `POS_MP` (`mercadopago` por defecto, `falso` en `make dev`, e2e y pruebas).
- Migración `0014_cuentas_cobro_mp.sql` (solo agrega): índice único de `mp_user_id` en cuentas MP activas y triggers que rechazan datos de MP incompletos o repetidos.
- Token cifrado por cuenta (AES-256-GCM, propósito `pagos.mp_token`, AAD `pagos.mp_token:cuenta=<id>`).
- Servicio y rutas `/api/cuentas-cobro/{id}/mp…` (conectar, verificar, sucursales, cajas, elegir caja, quitar). PIN en conectar, reemplazar, elegir caja y quitar; auditoría `CONFIGURACION_CAMBIADA` sin token.
- Cobro Manual admite cuentas `MANUAL` y `MP` (Transferencia, QR y Tarjeta, sin internet).
- Pantalla: `ConexionMP.svelte` (modal, campo password que se vacía, lector ignorado con sonido) y `CuentasCobro.svelte` (estado por cuenta y botones Verificar de nuevo, Reemplazar token, Quitar).
- Documentación: ADR `docs/decisiones/0029-cuentas-cobro-mercado-pago.md` (con su fila en el índice), `CLAUDE.md` (Stack: `POS_MP`; regla Red: salida a `api.mercadopago.com`; `make dev` con `POS_MP=falso`) y `CHANGELOG.md`. `generar.py --check` en verde.
- Verificación (05): `make test`, `make lint` y `make test-e2e` (138) en verde, con `guardarrailes` y trazabilidad OK.
- Revisión de caja, ronda 1: se corrigieron los puntos (Alt+V, foco del diálogo, AAD por cuenta, control de filas, quitar en cuentas de baja). Re-revisión aprobada.

## Qué quedó fuera
- Órdenes, QR e `INTENTO_COBRO` → T-PC2-03; poller → T-PC2-04; transferencias automáticas → T-PC2-05; Point y `terminal_id` → T-PC2-06; aprobación manual → T-PC2-07.
- Crear sucursal o caja desde el POS; `CUIT_RUBRO` (PC-3); Payway (PC-6).
- Prender `mp_integracion_enabled` (sigue apagado).
- Sin teclas nuevas: `config/atajos.json`, `frontend/src/teclado` y la ayuda `H` no cambian.

## Pendiente (no es de esta tarea)
- **Cobros sin ticket** (pedido del Dueño, ver `docs/tareas/T-PC2-02/ESTADO.md`): ver en el POS los cobros que entran a la cuenta de la verdulería sin ticket, para confirmar si llegó un pago, y facturarlos automáticamente con nota de crédito. La propuesta al documento maestro está **pendiente**: no se redactó en esta tarea. Falta aclarar el uso del otro CUIT y su redacción en `docs/propuestas/`, con la aprobación del Dueño.
- Supuestos de la API de MP sin probar con token real: ver la sección "Supuestos sin probar" del ADR 0029.

## Entrada de CHANGELOG
```markdown
- T-PC2-02: ya podés conectar cada cuenta de cobro con **Mercado Pago** desde **Configuración → Cuentas de cobro**: pegás el token y el PIN del Dueño, el sistema lo verifica y la cuenta queda conectada.
  - **Sucursal y caja:** se eligen de listas que trae Mercado Pago. Tenés que crearlas antes en la app de MP (la guía es la de T-PC2-01). Sin caja, la cuenta no sirve para QR y la pantalla te lo avisa.
  - **Botones de la cuenta:** **Verificar de nuevo** (si no hay internet, avisa y la cuenta sigue conectada), **Reemplazar token** y **Quitar Mercado Pago** (la cuenta vuelve a Manual).
  - **Token seguro:** se guarda cifrado, no queda a la vista en la pantalla ni en los registros, y el campo se vacía al enviar.
  - **Sigue funcionando el cobro a mano:** las cuentas conectadas cobran por Transferencia, QR y Tarjeta en modo Manual, sin internet, como antes. Todavía no cobran solas con Mercado Pago: eso llega en las próximas tareas de la etapa.
  - No se puede cambiar el usuario de Mercado Pago de una cuenta que ya tiene cobros, ni repetir la misma cuenta de MP en dos cuentas activas.
```
(Entrada completa en `CHANGELOG.md`, sección «Sin publicar».)

## Mensaje de commit propuesto
```text
T-PC2-02: cuentas de cobro conectadas a Mercado Pago
```

Los `.py` de `docs/tareas/T-PC2-02/` (`clasificar_movimientos.py`, `listar_movimientos.py`) quedan fuera del commit.

## Pasos [Persona]
1. Paso 3 de `docs/tareas/T-PC2-01/persona.md` (arrastre): crear sucursal y caja v2 en cada cuenta MP real del local.
2. Prueba manual del criterio *Acepta* con token real. Es la única comprobación contra la API real. Comandos en `docs/tareas/T-PC2-02/05-verificacion.md` (pasos 1 a 7): backend sin `POS_MP` contra `./.dev-data` (no sirve `make dev`, que fuerza `POS_MP=falso`) y la interfaz con `pnpm dev`.

## Aprobación
- Dueño aprobó: 2026-12-08 · Commit: `T-PC2-02: cuentas de cobro conectadas a Mercado Pago`
