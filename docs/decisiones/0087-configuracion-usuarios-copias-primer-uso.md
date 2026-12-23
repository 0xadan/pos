# 0087 — Límite de fiado por defecto, permisos del cajero, copias desde la pantalla y primer uso

- Estado: aceptada (2026-12-23; decisiones de reglas del Dueño delegado). Texto del maestro: propuesta 0074, sin aplicar.
- Origen: `docs/tareas/BACKEND-PENDIENTE.md`; completa los ADR 0006, 0051, 0063 y 0083
- Requisitos: RF-25, RF-26, RF-71, RF-74, RN-07, RN-21
- Migraciones: 0072 (`ajuste_sistema`), 0073 (permisos en `usuario`), 0074 (copia sin turno en `backup`)

## Límite de fiado por defecto
Es el valor que se copia a cada cliente **nuevo** cuando no se manda otro. No cambia a los que ya existen; sin valor, como antes. Cambiarlo pide PIN y se audita.

## Permisos del cajero
- Tres, por usuario, apagados por defecto: descuento manual, abrir el cajón (`G`) y devolución (incluye la de seña y envase sin ticket, y la NC que emite la devolución).
- Se leen en el backend en cada acción, y otra vez dentro de la transacción. La pantalla nunca los manda. Con permiso no se pide PIN; queda auditado con el cajero, sin `autorizado_por` y con `por_permiso`.
- **Límite:** una devolución que deja la venta `Anulada` sigue pidiendo PIN (anular no lo abre ningún permiso).
- Un PIN escrito se verifica igual, con o sin permiso.

## Desbloquear
PIN del Dueño, auditado (`USUARIO_DESBLOQUEADO`). Ese PIN se verifica como siempre: con un cajero operando, los errores cuentan contra él. Si el bloqueado es quien opera, primero entra el Dueño.

## Hacer copia ahora
Mismo paquete y misma cola que el Cierre Z, con la frase cargada; una a la vez; con la caja abierta también. Si falla no queda anotada. En `backup`, `turno_id` es nulo y `origen` es `MANUAL`.

## Recuperar una copia
- Dos pasos: `preparar` (PIN aunque el Dueño esté verificado, y la frase) descifra en una carpeta temporal, revisa y dice qué se pierde; `confirmar` (PIN y `VOLVER`) deja `restauracion-pendiente.json` (0600) y apaga el servidor en orden. `pos.service` tiene `Restart=always`: vuelve solo y la instala antes de abrir la base y de leer la configuración.
- La instalación es la misma función que usa `pos-server restaurar-backup` (pausa de la facturación del ADR 0083, rollback, auditoría).
- Se revisa al preparar: archivo igual al anotado, frase, versión del programa, entorno de ARCA y configuración legible. Al preparar, confirmar y arrancar: sin turno abierto, sin cobro sin terminar y sin comprobante a medio mandar a ARCA; y al confirmar y arrancar, que no se pierda más de lo mostrado.
- Ante cualquier falla queda la base que estaba. Un corte a mitad de la instalación se deshace en el arranque siguiente y no se reintenta.
- La frase no se guarda ni se registra. La copia descifrada vive como mucho 10 minutos sin confirmar; la marca vale 15.
- `restaurar-backup` y `actualizar-guardia` anulan cualquier pedido pendiente.
- **Límites:** solo copias de la carpeta local anotadas en la base (después de restaurar, las más nuevas que la copia ya no figuran: para esas, el comando). El PIN, la frase, los equipos emparejados y la conexión con Drive vuelven a los de la copia. Con la base dañada el servidor no arranca: se sigue por el comando. Fuera de systemd (desarrollo) el servidor se apaga y hay que levantarlo.

## Primer uso y primer PIN
- `terminado` si se terminó la guía, hay una venta o `comercio.json` tiene algún dato; cuando se deduce, se guarda en `ajuste_sistema`. Los datos del local cargados en el paso 1 ya la dan por terminada si la pantalla se recarga. El `config/comercio.json` del repositorio trae datos: una instalación que lo copie no muestra la guía.
- `POST /api/dueno/pin` es la única escritura sin sesión (sin PIN no se puede emparejar). Solo mientras el Dueño no tiene PIN, comprobado dentro de la transacción; después, 409 siempre. Rigen `127.0.0.1` y el control de origen.
