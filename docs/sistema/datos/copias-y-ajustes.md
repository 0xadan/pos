# Datos: copias, outbox y ajustes

El registro de las copias de seguridad, la cola de tareas y los valores sueltos del sistema. Leelo si vas a
tocar una copia, consultar la cola o guardar un ajuste nuevo. Cómo trabaja la cola está en
[Trabajo en segundo plano](../arquitectura/segundo-plano.md).

```mermaid
erDiagram
  caja_turno |o--o| backup : "se copió al cerrar"
  backup ||--o| backup_subida : "va a Drive"
```

## Copias

- **`backup`** es el registro de las copias. La del Cierre Z deja fila siempre: `CREADO`, `FALLIDO`, o
  `SIN_FRASE` si no había contraseña de copias cargada. Una hecha a mano desde la pantalla, solo si salió bien;
  la de `pos-server crear-backup` no deja fila, solo auditoría. No cambia nunca. Solo la del cierre tiene
  `turno_id`.
- **`backup_subida`** es la cola a Google Drive, separada porque sí cambia. Se reintenta sola si falló la red o
  Google. Con Drive lleno, un rechazo o el archivo cambiado queda en `ERROR` hasta que alguien la reintente.
  `SUBIDO` es final.
- **`drive_conexion`** es una sola fila con el estado de la cuenta de Drive y la carpeta. Los permisos están en
  `secreto`.

Que haya una fila `CREADO` **no asegura que el archivo exista**. En la PC quedan las últimas 30 copias y las
demás se borran del disco, salvo la previa a una actualización y las que no terminaron de subir. La fila queda.

### Qué lleva una copia

La base entera, la carpeta de configuración y la clave que abre los secretos, todo cifrado con la contraseña de
las copias. **No lleva fotos, boletas ni listas**: después de restaurar, las rutas guardadas en la base pueden
no tener archivo. La base se copia con `VACUUM INTO`, que da una foto coherente sin frenar la caja. Copiar
`pos.db` a mano no es lo mismo: puede faltarle lo último.

### Qué cambia una restauración

La base vuelve al momento de la copia y no sabe qué pasó después. Para no facturar dos veces, antes de
instalarla (`frenarFacturacion`, `backend/cmd/server/restaurarbackup_fiscal.go`):

- apaga la factura automática de los cobros recibidos, en todas las cuentas de cobro;
- deja las emisiones sin número con una fecha imposible en `outbox.proximo_intento` (`EmisionDetenida`): no
  salen hasta que alguien las destraba.

Los celulares vinculados quedan desvinculados al instalar (ADR 0143): ningún celular de la copia sigue dentro. Esto
no es de la facturación, pero va en la misma instalación.

No frena todo. Un comprobante que ya tenía número se consulta en ARCA antes de reenviarlo, y un cobro con QR o
terminal que estaba abierto solo se avisa: si ya estaba pagado, al abrir el POS se confirma y se factura.

Tampoco frena un pedido de factura que en la copia todavía no tenía comprobante (`VentaConfirmada`,
`VentaFacturacionPedida`, `CobroCCFacturacionPedida` y el `CobroRecibidoFacturacionPedida` que pidió el Dueño a mano):
sale como siempre, **aunque ya se haya emitido después de la copia** (ADR 0083, límites conocidos).

Trabaja sobre una base que puede ser de una versión vieja, sin las últimas tablas. Una tabla nueva que se
consulte ahí tiene que preguntar antes si existe.

## Outbox

**`outbox`** es la cola de lo que hay que hacer después de guardar algo. Para consultarla conviene saber:

- El evento, sus datos y la fecha no cambian. `PROCESADO` es final.
- **`PROCESADO` no siempre es «se hizo».** `ultimo_error` puede traer el código de un cierre sin hacer, o el
  error de un intento anterior que después salió bien. Que no esté vacío no alcanza: hay que comparar con el
  código.
- **`PENDIENTE` con `proximo_intento` en el año 9999** es una emisión detenida por una restauración. No sale
  sola nunca.
- `ERROR` es final: se acabaron los intentos y nada lo vuelve a tomar.
- Los datos van en `payload_json`. Hay índices sobre `pago_id` y `cobro_recibido_id` adentro de ese texto; para
  aprovecharlos, la consulta tiene que escribir la expresión igual que el índice y repetir su condición de
  `evento`.
- La tabla no se vacía: los eventos procesados quedan.

## Ajustes

Hay tres lugares para un valor suelto, y conviene elegir bien:

| Dónde | Para qué |
| :--- | :--- |
| Archivos de `config/` | Llaves y opciones. Es lo habitual, y se ven en `generado/configuracion.md` |
| `ajuste_sistema` | Un número que tiene que cambiar junto con otros datos de la base. Hoy son dos: el límite de fiado de los clientes nuevos y si terminó el primer uso |
| `primer_uso_dato` | Lo que recuerda la guía de primer uso |

En las dos tablas la lista de claves está en un `CHECK`, así que una clave nueva pide rehacer la tabla. En
`ajuste_sistema`, sin fila quiere decir «no hay valor», y no se puede guardar 0.

`schema_migraciones` es la lista de migraciones aplicadas con su huella. La escribe solo `Migrar`
(`backend/internal/shared/db/migrar.go`).

## Dónde se escribe

`backend/internal/backups/adaptadores/sqlite/`, `backend/internal/shared/outbox/outbox.go`,
`backend/internal/shared/configuracion/` y, para el límite de fiado,
`backend/internal/contabilidad/adaptadores/sqlite/limite_defecto.go`.
