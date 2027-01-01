# Datos: ofertas, carteles y etiquetas

Las ofertas, lo que se imprime para el salón y las colas de impresión. Leelo si vas a tocar una oferta de grupo,
un modelo de cartel o la cola de etiquetas. El descuento aplicado en una venta no está acá: es un renglón
`AJUSTE` del ticket, ver [Ventas](ventas.md).

```mermaid
erDiagram
  oferta ||--|{ oferta_item : "productos"
  grupo_precio |o--o{ oferta : "toda una familia"
  oferta ||--o{ oferta_aviso : "se ofreció en caja"
  oferta ||--o| oferta_cartel : "está colgado"
  oferta |o--o{ cola_cartel : "por imprimir"
  modelo_cartel |o--o{ cola_cartel : "con el modelo"
  producto ||--o{ cola_etiqueta : "por imprimir"
```

## Sorteos (T-NUE-161, ADR 0157)

Ocho tablas, en `backend/migrations/0151_sorteo.sql`: `sorteo` (con `estado`: `BORRADOR`, `ACTIVO` o `SUSPENDIDO`),
`sorteo_premio`, `sorteo_cupon` (una venta, como mucho), `sorteo_numero` (`UNIQUE(sorteo_id, numero)`),
`sorteo_anulacion` (la devolución que anuló), `sorteo_impresion` (cambia solo `impreso_en`, una vez), `sorteo_resultado`
(el ganador, con la prueba de la elección) y `sorteo_retiro`. Las de registro son de solo agregado. Están en la
7.2 del maestro. Qué significa cada columna y cada trigger, en
[ofertas: sorteo](../modulos/ofertas-sorteos.md).

## Ofertas

- **`oferta`** tiene seis tipos en uso: `PRECIO` (vale tanto), `CANTIDAD` (llevando N), `COMBO` (juntos valen tanto),
  `CRUZADA` (llevando A, descuento en B), `ESCALERA` (hasta 3 precios por cantidad, en `oferta_escalon`) y `CATEGORIA` (un
  porcentaje para los productos de `categoria_id`). Nace `ACTIVA` o, si se guarda así, `BORRADOR`. `FINALIZADA` es final.
  El `CHECK` de `tipo` admite también `MONTO` (migración 0148, que rehizo la tabla una sola vez); el dominio la sigue
  rechazando hasta su tarea.
- **`oferta` de escalera** lleva `precio_centavos`, `descuento_centavos` y `descuento_pb` en NULL (un `CHECK` lo exige). Su
  precio está en cada escalón.
- **`oferta_escalon`** son los escalones de una escalera: `oferta_id`, `cantidad_desde` (de 2 a 100.000, en la clave
  `(oferta_id, cantidad_desde)`) y `precio_centavos` (> 0). Un trigger no deja pasar más de 3 por oferta, ni en una que no
  sea `ESCALERA`. Sin ventas, al editar se borran y se vuelven a insertar; con ventas no se tocan. El
  escalón que alcanzó una venta no se guarda: se deduce de sus unidades (ADR 0154).
- **`oferta.categoria_id`** vale solo en `CATEGORIA` (un `CHECK` lo exige). **`oferta.salidas_vistas_id`** es la última fila de
  `oferta_participante` que el Dueño vio: apaga la franja de «salió solo» (migración 0149).
- **`oferta_participante`** es quién participa en una oferta por categoría: `participa`, `motivo` (NULL si participa),
  `subio_costo`, `precio_centavos`, `costo_centavos` (NULL sin costo), `comision_pb`, `usuario_id` (solo en lo aceptado con
  «Sumarlo») y `creado_en`. Es de solo agregado: triggers contra `UPDATE`, `DELETE` y reemplazo. Manda la última fila de
  cada producto; la vista `oferta_participante_vigente` la resume y dice si alguna vez entró (`participo`). Ver
  [Oferta por categoría](../modulos/ofertas-categoria.md#tablas).
- **`oferta_item`** son sus productos. El `rol` distingue los comunes (`ITEM`) del que dispara la cruzada
  (`DISPARADOR`) y del que recibe el descuento (`COMPLEMENTO`).
- **`oferta_aviso`** es cuando la caja sugirió la oferta y si el cliente aceptó. Hay uno por venta y oferta.
- **`oferta_cartel`** dice si hay un cartel colgado, para avisar que hay que sacarlo: lo está mientras
  `sacado_en` sea `NULL`. Está aparte porque una oferta finalizada no se puede modificar, y justo ahí hace falta
  anotar que se sacó.

- **`oferta_apagada`** es el apagado bajo el costo (RN-25, migración 0147): una fila por cada vez que se apagó, con el
  producto que pasó el precio, su costo y el precio. `resuelta_en` NULL quiere decir que sigue apagada, y solo puede haber
  una abierta por oferta. Es de solo agregado: un trigger impide borrarla y reescribir lo que ya cerró. `sacado_en` y
  `sacado_por` son «Ya lo saqué». Va aparte de `oferta` porque una oferta finalizada no se puede tocar.
- **`oferta.bajo_piso_autorizada`** vale 1 si el Dueño guardó o activó la oferta con PIN por debajo del piso. Los
  costos que aprobó están en **`oferta_costo_autorizado`** (migración 0153), por producto y por unidad o kilo: la oferta se
  apaga solo si el costo sube por encima de esos. Cada PIN reemplaza a los anteriores; la auditoría conserva todos.

**`ACTIVA` no quiere decir que hoy rige.** Nada la finaliza sola al vencer. Para saber si rige hay que mirar
también `vigencia_desde`, `vigencia_hasta` y `dias_semana`. Este último guarda siete días en un número, un bit
por día con el lunes primero, y 0 es todos los días. `VigentesParaCaja`
(`backend/internal/ofertas/servicio/caja.go`) ya lo hace.

**Una oferta de grupo escribe sola.** Si `grupo_precio_id` está puesto (solo en PRECIO, CANTIDAD o ESCALERA), los productos de `oferta_item` los
mantienen triggers sobre `producto` cuando alguien entra o sale del grupo ([detalle](productos-y-precios.md)).
Finalizada, queda con los productos que tenía.

La oferta por monto (`TipoMonto`, T-NUE-160) guarda su importe mínimo en `oferta.monto_minimo_centavos`: vale solo en
ese tipo (`CHECK`), y su porcentaje va en `descuento_pb`, como en las demás. Sus participantes van en `oferta_participante`,
igual que categoría. Detalle: [oferta por monto](../modulos/ofertas-monto.md).

### Cómo se corrige

Lo que decide es si ya tuvo ventas. **Sin ventas**, en borrador o activa, se edita todo, y sus productos se
borran y se cargan de nuevo. **Con ventas**, solo el título y la fecha de fin, que se puede acortar pero no
alargar. Para cambiar el precio se finaliza y se hace otra: así las ventas viejas siguen apuntando a lo que de
verdad se ofreció. Lo controla el servicio, no la base.

## Carteles

- **`cola_cartel`** es lo que espera imprimirse. Guarda la imagen ya dibujada **solo mientras está pendiente**;
  al imprimir o descartar se vacía, para que la base no crezca. Hay 20 pendientes como máximo. Sin `oferta_id`
  es la «Lista de ofertas». `huella` impide encolar dos veces el mismo.
- **`modelo_cartel`** son los modelos que subió el Dueño. **No se editan**: se sube otro y se da de baja el
  viejo. La tabla es de catálogo, aunque se use para ofertas.
- **`modelo_cartel_fijo`** son los que vienen con el programa. Una fila solo dice si está prendido; el dibujo
  está en la pantalla. La lista de claves está en un `CHECK`: un modelo nuevo pide migración.
- **`modelo_cartel_predeterminado`** es una sola fila que apunta a uno de los dos anteriores, o a ninguno.
- **`diseno_publicacion`** son diseños guardados de publicaciones.

## Etiquetas de góndola

- **`cola_etiqueta`** es una etiqueta por imprimir. Nace con un producto cargado a mano, con un cambio de precio
  a mano o por aumento masivo, o cuando alguien la pide. Una importación no la crea, y un `PRECIO_LIBRE` no
  lleva. **No guarda el precio**: se lee del producto al imprimir, así que sale el vigente.
- Hay **una pendiente por producto**. Un segundo cambio de precio no agrega otra: actualiza el motivo.
- **`modelo_etiqueta`** son los modelos. El clásico es la única fila sin dibujo (`svg` en `NULL`) y no se puede
  dar de baja. Los de fábrica se pueden sacar y volver a poner; un modelo subido que se da de baja no vuelve.
  Los cuatro de fábrica (`fabrica` = `precio-grande`, `oferta`, `fiambre`, `chica`) ocupan los 72 mm imprimibles, sin
  marco (migración 0146). Volver a poner uno trae ese diseño.

## Trampas

- Impresa o descartada es final, en las dos colas. Volver a imprimir crea otra fila.
- `oferta.grupo_precio_id` y `oferta.asistente_paso_id` apuntan a otra tabla sin declararlo. La segunda la
  controla un trigger; la primera, nada, y en una oferta finalizada puede apuntar a un grupo ya borrado.
- Los nombres de modelos no se repiten entre activos, y la comparación ignora mayúsculas, pero no acentos.
- Una oferta con precio menor al margen mínimo no la frena la base: la frena el servicio, y el Dueño puede
  forzarla. Hay ofertas guardadas por debajo de su `margen_minimo_pb`.

## Dónde se escribe

`backend/internal/ofertas/adaptadores/sqlite/` (`repositorio.go`, `cola_cartel.go`, `cartel_colgado.go`,
`modelos_fijos.go`, `diseno.go`, `publicacion.go`). Etiquetas y modelos subidos, en
`backend/internal/catalogo/adaptadores/sqlite/` (`etiquetas.go`, `modelos_etiqueta.go`, `modelos_cartel.go`).

## Autor y clave del alta (T-AND1-04, ADR 0147)

- `oferta.armada_por_usuario_id` (FK a `usuario`): quién la armó. NULL en las ofertas anteriores a la migración 0137. Se guarda en toda alta, también desde la PC.
- `oferta.clave_solicitud` (única si no es NULL, 1 a 100 caracteres) y `oferta.huella_solicitud` (SHA-256 de 64): un alta repetida con la misma clave y huella devuelve la oferta existente sin escribir; con otra huella da 409 `clave_repetida`. Las usan el borrador del celular y el alta de la PC, de cualquier tipo (F-045). En la PC la huella cubre todos los datos de la oferta, con el estado, y deja afuera el PIN y `forzar_bajo_piso`.
- No se usa `solicitud_celular` para esto (ver ADR 0147).
- Descartar un borrador es pasarlo a `FINALIZADA`, la misma transición de `Finalizar`.
