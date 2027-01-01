# Ofertas

Una oferta desde que se arma hasta que se saca el cartel: crearla, que la caja la aplique, anunciarla y terminarla. Leelo
si vas a tocar la pantalla Ofertas o si una oferta no aparece en la caja. Las reglas de cada tipo están en
[ofertas](../modulos/ofertas.md); la cuenta del descuento en el ticket, en [El ticket](../modulos/pos-ticket.md); los
carteles, en [Etiquetas y carteles](etiquetas-y-carteles.md).

## Qué hace

Hay seis tipos: un precio especial, «llevando N», una escalera de precios, un combo, una venta cruzada (llevando esto,
descuento en aquello) y un porcentaje para los productos de una categoría ([detalle](../modulos/ofertas-categoria.md)).
La pantalla muestra, mientras se escribe, cuánto queda de ganancia. Una vez activa, la caja la aplica sola: el cajero no
tiene que hacer nada.

Todo funciona sin internet, menos el asistente, «Proponer el texto con IA» y abrir WhatsApp Web.

## Diagrama

```mermaid
stateDiagram-v2
  [*] --> BORRADOR: guardar como borrador, idea o asistente
  [*] --> ACTIVA: guardar y activar
  BORRADOR --> ACTIVA: activar
  BORRADOR --> FINALIZADA: terminar
  ACTIVA --> FINALIZADA: terminar
  note right of ACTIVA
    Rige solo dentro de sus fechas y días.
    Al vencer sigue ACTIVA, pero ya no se aplica.
  end note
```

## Paso a paso

**1. Armar.** Hay varias entradas, y todas terminan en la misma ficha (`FichaOferta.svelte`,
`frontend/src/components/ofertas/`):

- «Oferta nueva», a mano. En una de precio, por cantidad o escalera se puede elegir todo un **grupo de precio**: vale para todos sus
  productos, también para los que entren después. En «Por categoría» se elige la categoría y el porcentaje; la ficha muestra quién
  participa y la lista de los que quedan afuera, con su motivo.
- «Ideas: se llevan juntos» (`CombosSugeridos.svelte`): combos sacados de las ventas. Aceptar una deja un borrador.
- El [asistente](../modulos/compras_ia-asistente.md), que deja un borrador.
- «Armar una oferta con estos», en una respuesta del asistente. No usa la IA.
- Botones que abren la ficha ya completada, sin guardar nada (`frontend/src/stores/ofertaPrecargada.ts`): repetir una oferta,
  armar una desde un grupo de precio, o desde un producto por vencer en Hoy.

**2. Ver si conviene.** Con los datos completos, la pantalla pide la cuenta al servidor un instante después de cada cambio
(`Simulador.svelte`). Lo único que calcula ella es el margen que se ve al lado del precio
(`frontend/src/lib/margenOferta.ts`). Muestra la ganancia, cuánto más hay que vender para ganar lo mismo y si otra
oferta tiene el mismo producto. En una escalera, el simulador tiene una fila por escalón (también la de 1 unidad), con lo
que deja cada uno; la ficha simula solo con los escalones sin error.

**3. Guardar.** El servidor vuelve a controlar todo. En una por categoría no se guarda si ningún producto llega al margen
(`409 sin_participantes`). Si la oferta deja menos ganancia que el **margen mínimo**
(`oferta_margen_minimo_pb`, en `config/features.json`), la rechaza y la ficha pide el PIN del Dueño ahí mismo, salvo
que ya esté verificado. Si además pierde plata, pregunta antes de activarla. «Guardar y activar» sobre un borrador son
dos pedidos: guardar y activar. Si falla el segundo, dice que quedó como borrador y el reintento hace solo ese.
Una por categoría no pide PIN: los productos que no llegan al margen quedan afuera.

**4. La caja la aplica.** Cada vez que cambia un ticket, `pos` pide `VigentesParaCaja`
(`backend/internal/ofertas/servicio/caja.go`) y rehace los descuentos. No hay aviso a la caja: una oferta recién
activada vale para los productos que se pasen después. Los renglones que ya estaban siguen al precio de antes; los
tienen en cuenta una venta cruzada y el reparto entre dos ofertas que comparten producto. Si dos ofertas tienen el mismo
producto, gana la que más le conviene al cliente.

**5. La caja la ofrece.** En una venta cruzada, o cuando falta una unidad para completar un «llevando N», aparece un
aviso debajo de los renglones (`frontend/src/lib/cruzadaCaja.ts`). El cajero la ofrece y «Agregar» suma el producto.
Queda anotado que se ofreció y si se aceptó.

**6. Anunciar.** «Publicar en WhatsApp» (`frontend/src/components/publicar/ModalPublicar.svelte`) arma una imagen y un
texto con hasta 6 ofertas vigentes. El Dueño copia y pega: **el sistema no manda nada**. Cada vez que copia algo o abre
WhatsApp Web, las elegidas quedan marcadas como publicadas. «Proponer el texto con IA» escribe otro texto y gasta cupo
del asistente; si falla, queda el que había. Desde el celular del Dueño se manda con el menú Compartir del teléfono, con
foto, y queda publicada cuando él lo confirma ([publicar con Compartir](../frontend/celular.md#publicar-con-compartir-t-and3-02-láminas-04b-y-04p)).

**7. Cambiarla.** Sin ventas se edita todo. Con la primera venta la ficha se congela: quedan el título y acortar el final.
Para otro precio se termina y se hace una nueva.

**8. Terminar.** A mano, con una confirmación y sin PIN, y no se puede deshacer. O deja de aplicarse sola al pasar su
fecha. Un ticket que ya la tenía la mantiene en lo que está puesto. Si tenía un cartel, Hoy avisa que hay que sacarlo.

**9. Cómo le fue.** La ficha muestra lo vendido y lo ganado con la oferta (`PanelResultado.svelte`), sacado de las ventas. En una escalera, además, cuántos tickets llevaron 1, 2, 3 o más unidades (`tickets_por_escalon`, con la fila de 1 aunque esté en 0).

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué se ve |
| :--- | :--- | :--- |
| **Sin internet** | Crear, aplicar, terminar y copiar el anuncio andan igual | Apagados el texto con IA y WhatsApp Web; el asistente no contesta |
| **Sin respuesta** al crear | La pantalla no sabe si quedó. El reintento lleva la misma `clave_solicitud` (`frontend/src/lib/altaOferta.ts`) y el servidor devuelve la que ya creó. Si el formulario cambió, contesta 409 `clave_repetida`; la pantalla recupera la creada y la corrige | Un error de conexión; el reintento no la duplica |
| **Sin respuesta** al aceptar una idea | La pantalla pide la lista de nuevo. Si se insiste, el servidor rechaza una segunda con los mismos productos | Un error de conexión, y después «Ver oferta» en esa idea |
| **Se corta la luz** al guardar | Quedó entera o no quedó | Está o no está en la lista |
| **Se corta la luz** con el descuento en un ticket | El ticket se recupera con sus descuentos | El ticket como estaba |
| **Se repite el pedido** de terminar | El segundo se rechaza | «Esa oferta ya terminó.» |
| **Se repite el pedido** de activar un borrador | El segundo se rechaza, y el mensaje confunde: dice que no se activó aunque ya esté activa ([HALLAZGOS.md](../HALLAZGOS.md)) | «Se guardó como borrador; no se activó.» |
| El costo sube y deja la oferta con poca ganancia | Sigue activa y se sigue cobrando así | Un aviso en Ofertas, un número en el menú y un aviso al guardar la compra |
| El costo pasa el precio de la oferta (RN-25) | Se apaga en la misma transacción del cambio de costo: la caja no la aplica a lo que se cargue después; lo ya puesto en un ticket no cambia | «Sacá el cartel» en Hoy y en Ofertas, y «Apagada sola: bajo el costo». Vuelve al guardar la corrección (con ventas, bajo el costo pide PIN). En una escalera, basta un escalón bajo el costo para apagar toda la escalera (propuesta 0194). La guardada con PIN se apaga solo si el costo sube por encima del que ese PIN aprobó |
| Sale un producto de una por categoría (costo, comisión, categoría o baja) | Sale en la misma transacción del cambio; no vuelve solo, aunque vuelva a cumplir | «Salió N producto» en Ofertas y en Hoy, hasta aceptarlo con «Sumarlo» (queda en la auditoría) |
| La idea aceptada ya no sale de las ventas | No se crea nada | Que hay que actualizar las ideas |

## Oferta por monto en la caja

1. Al cargar un producto participante, la caja fija su marca (`item_venta_monto`). Un producto que no está marcado
   suma para llegar al importe, pero no recibe el descuento.
2. Al final del ticket, `AplicarMonto` calcula la base (lo que llega al importe) y reparte un `AJUSTE` por renglón, con la
   regla de la venta guardada. El cliente ve un solo renglón.
3. Con un descuento a mano al total: se aplica el que más le conviene al cliente. El que pierde queda en pausa y vuelve
   si el otro cae.
4. Cuando falta poco para el importe, la tarjeta «Le faltan $X para el 5 % de descuento» aparece desde el 90 % (sin
   botón «Agregar», como las demás). Se calla con «No, gracias» en ese ticket.

Detalle y contrato: [oferta por monto](../modulos/ofertas-monto.md).

## Sorteo con cupones

El sorteo no es un tipo de oferta: vive aparte, en la pestaña «Sorteos» de Ofertas, y no cambia el precio de nada.
Sus números, su cupón y su ganador están en [ofertas: sorteo](../modulos/ofertas-sorteos.md) y su flujo en
[sorteo con cupones](sorteo.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Los campos de la ficha | `frontend/src/components/ofertas/FichaOferta.svelte` y `frontend/src/lib/ofertasVista.ts` |
| La cuenta del margen | `Evaluar` (`backend/internal/ofertas/dominio/piso.go`) y, para el que se ve al lado del precio, `frontend/src/lib/margenOferta.ts` |
| Cuándo se puede editar | `modificarConVentas` (`backend/internal/ofertas/servicio/ofertas.go`) |
| Una entrada nueva que arme ofertas | Que deje un borrador, con `crear` del mismo archivo |
| El aviso en la caja | `AvisoCruzada` (`backend/internal/pos/servicio/ofertas.go`), `backend/internal/pos/dominio/ofertas_falta_una.go` y `frontend/src/components/caja/TarjetaCruzada.svelte` |
| La imagen para WhatsApp | `frontend/src/lib/publicar/piezaVarias.ts` y `lienzo.ts`; con foto, para el celular, `piezaFotos.ts`; el texto, en `backend/internal/ofertas/dominio/publicacion.go` |
| Quién participa de una por categoría, y cuándo sale | [Oferta por categoría](../modulos/ofertas-categoria.md#quién-participa) |

## Pruebas que lo cuidan

- `frontend/e2e/`: `ofertas.spec.ts`, `ofertas-kilo.spec.ts`, `combos.spec.ts`, `caja-ofertas.spec.ts`,
  `publicar.spec.ts`, `celular-publicar.spec.ts` y `sacar-cartel.spec.ts`.
- `backend/cmd/server/ofertas_test.go` (también las ideas de combo), `ofertas_publicacion_test.go`, `celulares_publicar_test.go` y
  `ofertas_aviso_simultaneo_test.go`.
- `backend/internal/pos/dominio/ofertas_test.go` y `ofertas_competencia_test.go`: el descuento en el ticket.

## Armar una oferta en el celular (T-AND1-04, ADR 0147)

1. El celular muestra las ofertas en borrador (`GET /api/celular/ofertas`), la más nueva primero, con «La armó <nombre>» si no es de quien mira.
2. Al guardar, `POST /api/celular/ofertas/simular` calcula precio normal, costo estimado y si queda `bajo_minimo`; `se_pisa_con` lista las ofertas que se pisan. El precio mínimo no viaja.
3. Crear o editar guarda el borrador; descartar la pasa a `FINALIZADA`.
4. Activar la oferta y mandarla a caja siguen en la PC. Un celular que intente activar recibe 403 `no_desde_celular`.

Los carteles de una oferta activa se imprimen desde el celular (ver [ofertas-carteles](../modulos/ofertas-carteles.md#encargado-carteles-t-and1-04-adr-0147)).
