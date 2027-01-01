# 0087 — Límite de fiado por defecto, permisos del cajero, copias desde la pantalla y primer uso

- Estado: aceptada (2026-12-23; decisiones de reglas del Dueño delegado). Texto del maestro: propuesta 0074, sin aplicar.
- Origen: `docs/tareas/BACKEND-PENDIENTE.md`; completa los ADR 0006, 0051, 0063 y 0083
- Requisitos: RF-25, RF-26, RF-71, RF-74, RN-07, RN-21
- Migraciones: 0072 (`ajuste_sistema`), 0073 (permisos en `usuario`), 0074 (copia sin turno en `backup`)

## Límite de fiado por defecto
Es el valor que se copia a cada cliente **nuevo** cuando no se manda otro. No cambia a los que ya existen; sin valor, como antes. Cambiarlo pide PIN y se audita.

## Permisos del cajero
- Tres, por usuario, apagados por defecto: descuento manual, abrir el cajón (`G`) y devolución de una venta (con la NC que emita). La devolución de seña o envase sin ticket queda fuera: PIN siempre.
- Se leen en el backend en cada acción, y otra vez dentro de la transacción. La pantalla nunca los manda. Con permiso no se pide PIN; queda auditado con el cajero, sin `autorizado_por` y con `por_permiso`.
- **Límite de la devolución:** sin PIN solo mientras lo devuelto de esa venta, sumando lo anterior, no pase la mitad de su total (en centavos, verificado dentro de la transacción), y nunca si la deja `Anulada`.
- Un PIN escrito se verifica igual, con o sin permiso.

## Desbloquear
PIN del Dueño, auditado (`USUARIO_DESBLOQUEADO`). Ese PIN se verifica como siempre: con un cajero operando, los errores cuentan contra él. Si el bloqueado es quien opera, primero entra el Dueño.

## Intentos de PIN
Entrar con el PIN propio no borra los fallos contra el PIN del Dueño (si no, un cajero los prueba sin fin volviendo a entrar). Los borran el PIN del Dueño bien puesto, el desbloqueo, un PIN nuevo y el fin de un bloqueo. Se sabe por la auditoría (`PIN_RECHAZADO` suma `sujeto_id`), sin migración. Mientras haya alguno pendiente, los errores propios también siguen contando.

## Hacer copia ahora
Mismo paquete y misma cola que el Cierre Z, con la frase cargada; una a la vez; con la caja abierta también. Si falla no queda anotada. Una copia a mano que no llegó a Drive no tapa el aviso de la subida fallida de un Cierre Z; sí resuelve el de un backup que no se pudo crear. En `backup`, `turno_id` es nulo y `origen` es `MANUAL`.

## Recuperar una copia
- Dos pasos: `preparar` (PIN aunque el Dueño esté verificado, y la frase) descifra en una carpeta temporal, revisa y dice qué se pierde; `confirmar` (PIN y `RECUPERAR`; antes `VOLVER`, ADR 0140) deja `restauracion-pendiente.json` (0600) y apaga el servidor en orden. `pos.service` tiene `Restart=always`: vuelve solo y la instala antes de abrir la base y de leer la configuración.
- La instalación es la misma función que usa `pos-server restaurar-backup` (pausa de la facturación del ADR 0083, rollback, auditoría).
- Se revisa al preparar: archivo igual al anotado, frase, versión del programa, entorno de ARCA y configuración legible. Al preparar, confirmar y arrancar: sin turno abierto, sin cobro sin terminar y sin comprobante a medio mandar a ARCA; y al confirmar y arrancar, que no se pierda más de lo mostrado.
- Ante cualquier falla queda la base que estaba; si falla antes de tocar nada, se descarta y se arranca igual. Un corte a mitad de la instalación se deshace en el arranque siguiente y no se reintenta. Si no se puede reponer lo apartado, no se arranca (nunca se crea una base vacía).
- El resultado, con el aviso de la facturación pausada, queda en disco antes de sacar la marca; si no se puede escribir, no se confirma.
- Una marca ilegible sin ningún `.rollback` se aparta y se sigue. Al arrancar se borran todas las copias descifradas.
- La frase no se guarda ni se registra. La copia descifrada vive como mucho 10 minutos sin confirmar; la marca vale 15.
- `restaurar-backup` y `actualizar-guardia` anulan el pedido pendiente recién después de validar (la guardia, además, con el servicio detenido).
- **Límites:** solo copias de la carpeta local anotadas en la base (después de restaurar, las más nuevas que la copia ya no figuran: para esas, el comando). El PIN, la frase, los equipos emparejados y la conexión con Drive vuelven a los de la copia. Con la base dañada el servidor no arranca: se sigue por el comando. Fuera de systemd (desarrollo) el servidor se apaga y hay que levantarlo.

## Primer uso y primer PIN
- `terminado` si se terminó la guía o hay una venta; cuando se deduce, se guarda en `ajuste_sistema`. `comercio.json` no cuenta (decisión del Dueño, 2026-12-25, M172): el instalador lo copia ya con datos y la guía no salía nunca en una instalación real. Si la pantalla se recarga antes de terminar, la guía vuelve a salir, con lo ya cargado a la vista. Una base sin ventas que nunca la terminó la muestra una vez.
- `POST /api/dueno/pin` es la única escritura sin sesión (sin PIN no se puede emparejar). Solo mientras el Dueño no tiene PIN, comprobado dentro de la transacción; después, 409 siempre. Rigen `127.0.0.1` y el control de origen.

## Conteo de PIN: límite conocido
Un intento fallido de un cajero contra el PIN del Dueño queda contando aunque después entre bien con el suyo, y sus errores propios se suman. Lo limpian un PIN del Dueño bien puesto, el desbloqueo o el fin de un bloqueo (5 minutos).

## Enmienda del 2027-01-01: la copia por terminal no borra copias viejas (FIX-20270101-copias)
- El recorte de las últimas 30 (auditoría 2026-12-26, D13) corre solo después de anotar una copia del Cierre Z o una pedida desde la pantalla. `pos-server crear-backup` **no** recorta: es lo conservador, porque quien la pide por terminal suele querer guardar algo antes de tocar la PC.
- Esa copia tampoco se anota en `backup` (solo en la auditoría). Por eso no cuenta entre las 30, ningún recorte la borra, no sube a Drive y no figura en la lista. Ocupa lugar hasta que alguien la saque a mano.
- Las reglas sobre qué se borra no cambian (`SePuedeBorrarLocal`).
- `GET /api/backups` trae `en_disco`: la fila de una copia borrada queda, y la pantalla la marca «Ya no está en la PC» sin ofrecer recuperarla.

## Enmienda del 2026-12-29: restaurar desvincula los celulares (ADR 0143)
En «Recuperar una copia» y en `restaurar-backup` y `--volver-atras`, al instalar la copia se dejan sin vincular todos los celulares. Los celulares que la copia traía tienen que volver a vincularse con un código. La auditoría cuenta cuántos fueron.
