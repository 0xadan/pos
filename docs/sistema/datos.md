# La base de datos

Qué guarda el POS, con qué convenciones y dónde se explica cada tema. Leelo antes de escribir una migración o
una consulta que no sea copia de otra. Es un índice: el detalle está en `datos/<tema>.md` y alcanza con leer el
que toca. Las listas completas están en `generado/` y las reglas en `.claude/rules/base-de-datos.md`.

## Dónde está y cómo se abre

Todo vive en un solo archivo SQLite, `pos.db`, dentro de la carpeta de datos (`POS_DIR_DATOS`). Lo abre
`db.Abrir` (`backend/internal/shared/db/base.go`), con dos entradas:

- **`Base.EnTransaccion`** escribe. Hay **una sola conexión** de escritura, y la transacción toma el lugar
  apenas empieza. Dos escrituras no se pisan: la segunda espera. Por eso nunca se llama a la red ni a la
  impresora adentro de una: frenaría toda la caja.
- **`Base.Lector`** lee. Son cuatro conexiones que no pueden escribir. La base trabaja en modo WAL (los cambios
  van primero a un archivo aparte, `pos.db-wal`), así que un informe largo no frena una venta.

Si dentro de una transacción se consulta con el lector en vez de con la transacción, no se ve lo que ella misma
acaba de escribir. Los repositorios reciben un `db.Ejecutor` justamente para que elija quien llama.

El archivo solo no es una copia: puede faltarle lo que está en `pos.db-wal`. Ver
[Copias](datos/copias-y-ajustes.md).

## Convenciones

| Qué | Cómo se guarda |
| :--- | :--- |
| Importes | Centavos, entero. Columnas `*_centavos` |
| Cantidades | Milésimas, entero: 1 unidad o 1 kg es 1000. Columnas `*_milesimas` |
| Porcentajes | Puntos básicos, entero: 21 % es 2100. Columnas `*_pb` |
| Momentos | Texto en UTC con milésimas de segundo. Se escriben con `db.Fecha` y se leen con `db.LeerFecha` |
| Meses | Texto `AAAA-MM`. Solo `facturado_externo.mes` |
| Días | Texto `AAAA-MM-DD`, día de Buenos Aires. Por ejemplo `compra.fecha`, `producto.vence_el` y `comprobante_fiscal.fecha_cbte` |
| Sí o no | 0 o 1 |
| Identificadores | Entero que pone SQLite. Las claves UUID son solo para no repetir una operación |

Un día y un momento no se comparan entre sí como texto: a las 22 de Buenos Aires, en UTC ya es mañana.

## Los tres tipos de tabla

1. **Registros.** Lo que pasó: ventas, pagos, movimientos, comprobantes, auditoría. Son **de solo agregado**: no
   se borran y casi nada se modifica. Un error se corrige con otra fila que lo compensa o lo anula.
2. **Maestros.** Productos, clientes, proveedores, cuentas de cobro. Se editan. Darlos de baja no borra la fila:
   pone `activo = 0`, la fecha en `deleted_at`, o las dos. **Cambia según la tabla**: `rubro` y `categoria` no
   tienen `activo`, y un cajero dado de baja queda sin fecha. Mirar una consulta vecina antes de filtrar. Casi
   todos los índices únicos miran solo los activos, así que un nombre dado de baja se puede volver a usar.
3. **Estado del sistema.** Conexiones, cachés y ajustes. Se pisan o se borran sin dejar historia.

Se borran de verdad pocas cosas:

- códigos de barra y grupos de precio vacíos;
- los productos de una oferta que todavía no tuvo ventas, y los de una oferta de grupo cuando un producto sale;
- un pedido a proveedor en borrador, con sus renglones;
- los rubros de un CUIT y lo facturado afuera cargado a mano;
- algo de estado: claves guardadas, el aviso de clave rechazada, el límite de fiado por defecto y las
  condiciones de IVA de ARCA.

## La base también controla

Las reglas están en el servicio, que da el mensaje al usuario, y muchas se repiten en la base como red de
seguridad. Un **trigger** es código que SQLite corre solo cuando cambia una tabla. Acá hay de dos clases:

- **Los que impiden.** Son casi todos. Cortan la operación con un texto propio, que se reconoce con
  `db.EsRegla`. Un índice único repetido se reconoce con `db.EsUnico`.
- **Los que escriben a escondidas.** Son pocos y sorprenden: el saldo de stock lo escribe un trigger sobre
  `movimiento_stock`, y los productos de una oferta de grupo los mantienen tres triggers sobre `producto`. No
  hay más que esos cuatro; `grep 'escribe en' docs/sistema/generado/tablas.md` los lista.

No usar `INSERT OR REPLACE` ni `INSERT OR IGNORE` sobre un registro. Casi siempre un trigger de alta frena la
fila repetida con un error, pero hay índices únicos que ningún trigger mira (por ejemplo, `oferta_aviso` por
venta y oferta): ahí `OR IGNORE` no guarda nada y no avisa. Para saber si algo ya se hizo, primero se busca por
su clave.

## Agregar una migración

Se crea un archivo `.sql` en `backend/migrations/` con el número siguiente; el programa la aplica al arrancar.
El cómo está en la skill `.agents/skills/sqlite-migraciones/SKILL.md`. Lo que más se olvida:

- **En un registro que cambia de estado, una columna nueva no queda protegida sola.** Los triggers `*_inmutable`
  nombran las columnas una por una: hay que borrarlo y crearlo de nuevo con la columna sumada, como hizo la
  0040. Los `*_sin_update` cubren todas.
- **Un `CHECK` o un `UNIQUE` de la tabla no se cambian.** Se rehace la tabla entera, con sus índices y triggers.
  La 0119 es un ejemplo. Un valor nuevo en una lista cerrada (medio, tipo, origen, estado) casi siempre pide
  esto.
- **Hay referencias sin declarar.** Algunas columnas que se sumaron después apuntan a otra tabla sin
  `REFERENCES`, y las cuida un trigger o nada. La columna «A qué apunta» de `generado/columnas.md` lo muestra.
- **Una migración aplicada no se toca, ni un espacio.** Se guarda su huella y, si cambia, el programa no
  arranca.
- **Una tabla nueva necesita dueño** en `duenoDeTabla` (`backend/internal/cruces_tablas_test.go`), y después hay
  que regenerar las listas.

## Busco X, mirá Y

| Busco | Documento |
| :--- | :--- |
| El ticket, sus renglones, una devolución, una seña | [Ventas y devoluciones](datos/ventas.md) |
| Un pago, un QR, una terminal, las cuentas de cobro y sus comisiones | [Cobros e intentos](datos/cobros.md) |
| Lo que debe un cliente, qué pago cubrió qué fiado, anular un cobro | [Cuenta corriente](datos/cuenta-corriente.md) |
| El turno, el conteo de billetes, retiros, lotes de tarjeta, mermas | [Caja y turnos](datos/caja.md) |
| Facturas, notas de crédito, CUIT, tope del Monotributo | [Facturación](datos/facturacion.md) |
| Plata que entró a Mercado Pago sin ticket | [Cobros recibidos](datos/cobros-recibidos.md) |
| Productos, códigos, rubros, precios, grupos de precio | [Productos y precios](datos/productos-y-precios.md) |
| Stock, compras, proveedores, pedidos, pagos pendientes | [Stock y compras](datos/stock-y-compras.md) |
| Ofertas, combos, carteles, etiquetas de góndola | [Ofertas, carteles y etiquetas](datos/ofertas-carteles-etiquetas.md) |
| El asistente, la lectura de boletas y listas | [IA](datos/ia.md) |
| Usuarios, PIN, dispositivos, auditoría, secretos | [Usuarios y auditoría](datos/usuarios-y-auditoria.md) |
| Copias de seguridad, outbox, ajustes sueltos | [Copias, outbox y ajustes](datos/copias-y-ajustes.md) |
| La lista de tablas, su dueño, triggers e índices únicos | [generado/tablas.md](generado/tablas.md) |
| Las columnas de una tabla | [generado/columnas.md](generado/columnas.md) |

Para ver el motivo de una columna rara, `grep -rn 'nombre_columna' backend/migrations/`: las migraciones tienen
comentarios que explican por qué se agregó.
