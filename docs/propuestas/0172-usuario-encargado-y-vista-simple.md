# Propuesta 0172 — Usuario «Encargado» y vista simple del celular

- Estado: aprobada por el Dueño (2026-12-29); aplicada al maestro (v3.48)
- Detectada en: pedido del Dueño antes de empezar T-AND1-02 (2026-12-29)
- Sección del documento maestro: RF-23, RF-26, RF-99 (nuevo), RN-21, RN-30 (nueva), 7.2 (`USUARIO`), CP-124 a CP-128 (nuevos)

## Motivo

El Dueño quiere que una persona mayor use el celular para consultar precios, crear productos, imprimir etiquetas, armar ofertas y pedidos, y comparar costos. Hoy no hay con qué: el Cajero no ve costos, ofertas ni pedidos, y el Dueño puede todo. Además, la app está pensada para alguien que ya la conoce.

Son dos cosas separadas: **qué puede hacer** (un rol nuevo) y **cómo se ve** (una vista que se prende por persona).

Decidido por el Dueño el 2026-12-29: cambia precios de productos que ya existen; las ofertas que arma las activa el Dueño; no vende ni cobra.

## Texto actual

> RF-23: «**Quién la usa:** el Dueño y los cajeros, cada uno con su PIN (RF-26); el cajero no ve costos, ganancias ni ventas en plata.»

> RF-26: «**PC-4:** usuarios Cajero con permisos restringidos y bloqueo tras 5 PIN fallidos; […]»

> RN-21, tabla: «| Cambio de precio o costo | No | Sí (además del historial) |»

> 7.2, `USUARIO`: «string rol "DUENO | CAJERO"»

## Texto propuesto

> RF-23: «**Quién la usa:** el Dueño, los cajeros **y los encargados**, cada uno con su PIN (RF-26); el cajero no ve costos, ganancias ni ventas en plata. **El encargado ve costos, pero no ganancias ni ventas en plata (RN-30).**»

> RF-26, se agrega: «**AND-1:** usuarios **Encargado**, que usan el sistema solo desde un celular (RN-30). El Dueño los da de alta y de baja en la PC con su PIN, con el mismo bloqueo que un cajero. No aparecen para operar la caja.»

> **RF-99 (nuevo, Must, AND-1, OBJ-06):** «**Vista simple del celular.** El Dueño la prende o apaga por persona, en la PC; en un encargado viene prendida. El inicio tiene solo botones grandes: **Ver un precio, Producto nuevo, Etiquetas, Ofertas y Pedidos**, según lo que esa persona puede hacer. Letra y botones más grandes que en la vista común; una sola cosa por pantalla; «Volver» e «Inicio» siempre en el mismo lugar. Antes de guardar o imprimir muestra qué va a pasar y pide confirmar. No agrega ni quita permisos.»

> **RN-30 (nueva, Encargado):** «
> - **Puede:** consultar productos, precios y costos; comparar costos entre proveedores; crear productos, con su costo; cambiar el precio de venta de uno que ya existe; imprimir etiquetas; imprimir carteles de ofertas activas; armar ofertas y pedidos en borrador; anotar faltantes.
> - **El precio** se cambia viendo el anterior y el nuevo juntos. Si queda por debajo del costo, no se guarda. Queda auditado a su nombre.
> - **Las ofertas** quedan en borrador y la caja no las aplica hasta que el Dueño las activa. No puede armar una por debajo del piso de margen (RN-25).
> - **Los pedidos** quedan en borrador. Mandarlos al proveedor es del Dueño.
> - **No puede:** vender, cobrar ni tocar la caja; cambiar el costo de un producto que ya existe; dar de baja productos; cargar o anular compras; ver ganancias, ventas en plata, clientes, deudas, cierres, facturas, usuarios ni Configuración. El sistema lo rechaza aunque se pida sin pasar por la pantalla.»

> RN-21, tabla, se agregan: «| Alta de un encargado, o prender y apagar la vista simple (RF-26, RF-99) | Sí | Sí |» y «| Oferta o pedido en borrador armado por un encargado (RN-30) | No | Sí |»

> 7.2, `USUARIO`: «string rol "DUENO | CAJERO **| ENCARGADO**"» y «**boolean vista_simple "RF-99; prendida por defecto en un encargado"**»

> Casos de prueba nuevos:
>
> | ID | Caso | Datos | Esperado | Tipo |
> | :--- | :--- | :--- | :--- | :--- |
> | CP-124 | Límites del encargado (RN-30) | Encargado en un celular vinculado | Vender, cobrar, cambiar un costo, activar una oferta y mandar un pedido reciben 403. No ve ganancias ni ventas en plata. | Negativo |
> | CP-125 | Precio cambiado por un encargado (RN-30) | Producto de $1.900,00 con costo $1.500,00 | A $2.100,00 se guarda y queda auditado a su nombre. A $1.400,00 no se guarda. | Positivo / Negativo |
> | CP-126 | Oferta de un encargado (RN-30) | Oferta armada en el celular | La caja cobra el precio normal hasta que el Dueño la activa. | Positivo |
> | CP-127 | El encargado no opera la caja (RF-26) | Encargado activo | No aparece en el cambio de operador de la PC y su PIN no sirve ahí. | Negativo |
> | CP-128 | Vista simple (RF-99) | La misma persona con la vista prendida y apagada | Cambia el inicio y el tamaño; lo que puede hacer es igual. | Positivo |

## Impacto

- **Tareas del plan:** se suma T-AND1-04 «Encargado y vista simple», después de T-AND1-02, porque usa sus pantallas de productos, etiquetas y carteles. Incluye armar ofertas y pedidos y comparar costos desde el celular con lo que el backend ya tiene. No adelanta la compra encargada (T-AND2-03) ni el uso sin conexión.
- **Orden:** T-AND2-01 y T-AND2-04 (vender con un corte de luz) quedan después de T-AND1-04, salvo que el Dueño prefiera lo contrario.
- **Código ya hecho:** migración nueva, porque la base hoy acepta solo dos roles; lista de permisos propia, cerrada por defecto como la del celular; revisar cada lugar que hoy trata como Dueño a todo el que no es Cajero. Los borradores de ofertas y pedidos ya existen.
- **Diseño:** láminas nuevas de la vista simple en el lienzo «POS en el celular», y el alta del encargado en la PC. Se aprueban antes de programar.
- **Sin cambios:** caja, cobros y facturación.

## Alternativas

- **Más permisos para un Cajero:** no hace falta un rol nuevo, pero el Cajero vende y opera la caja, que es lo que acá no se quiere.
- **Darle el PIN del Dueño con una vista simple:** es lo más rápido, pero podría anular ventas, devolver plata y ver todo.
- **Vista simple para todos:** a quien ya conoce la app le agrega pasos.

## Para tener en cuenta

Quien ve el costo y el precio puede calcular la ganancia de un producto. RN-30 le oculta los informes de ganancias y ventas, no esa cuenta.
