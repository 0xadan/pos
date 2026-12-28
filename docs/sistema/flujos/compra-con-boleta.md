# Compra con boleta

El Dueño saca una foto de la boleta, la IA la lee y él la revisa antes de guardarla como compra. Leelo si vas a tocar esa
pantalla o si una compra se cargó mal. Qué hace la lectura por dentro está en
[Boletas y listas](../modulos/compras_ia-lecturas.md), y qué cambia una compra, en
[Stock y compras](../modulos/catalogo-stock-y-compras.md). La lista de precios de un corredor es parecida, pero no es una
compra.

## Qué hace

De una foto sale una lista de renglones con el producto ya buscado y el costo por unidad. Los que están claros ya
vienen sumados a la compra y los dudosos no. Al guardar se actualizan los costos y, si el producto lo controla, el
stock. **Los precios de venta no cambian.**

Leer necesita internet y la IA prendida. Guardar, no. Y siempre se puede cargar la compra a mano.

## Diagrama

```mermaid
sequenceDiagram
  actor Dueño
  participant P as Pantalla
  participant S as Servidor
  participant B as Base
  participant G as Gemini

  Dueño->>P: Elige foto y proveedor
  P->>S: Leer la boleta
  S->>B: Anota el pedido (cuenta para el tope)
  S->>G: Manda la foto, una sola vez
  G-->>S: Renglones como texto
  S->>S: Valida, busca productos, marca dudosos
  S->>B: Guarda el resultado
  S-->>P: Renglones para revisar
  Dueño->>P: Corrige y pasa a la compra
  Dueño->>P: Suma los que faltan y guarda
  P->>S: Confirmar, con la clave de esta lectura
  S->>B: Compra, costos y stock, todo junto
  S->>S: Archiva la foto
  S-->>P: Compra guardada
```

## Paso a paso

**1. Elegir.** `LeerBoleta.svelte` (`frontend/src/components/compras/`) pide la foto y el proveedor. Antes de mandar nada
avisa si la IA está apagada, si falta la clave o si se llegó al tope del día. También calcula la huella de la foto: si es
una que ya se leyó, ofrece abrir esa lectura sin gastar otra, si es de las últimas 24 horas y todavía no tiene compra.

**2. Leer.** El pedido lo guarda `stores/boleta.svelte.ts`, y no la pantalla: si el Dueño sale y vuelve, la lectura sigue
ahí. «Cancelar y cargar a mano» deja de esperar, pero la foto ya salió y cuenta para el tope.

**3. El servidor lee y clasifica.** `LeerBoleta` (`backend/internal/compras_ia/servicio/boleta.go`). Todavía no cambió
nada de los productos.

**4. Revisar.** `RevisionBoleta.svelte` muestra cada renglón con su motivo de duda. El Dueño elige el producto y
corrige la cantidad o el costo. Cada cambio de costo se vuelve a controlar en el servidor, y hasta que no contesta ese
renglón no se puede sumar.

**5. Pasar a la compra.** `CompraDeBoleta.svelte` es parecida a la compra a mano: fecha, número, si se pagó o queda a
pagar, y el pedido al que corresponde. Los renglones dudosos y los que se corrigieron en la revisión dicen
«Sin cargar»: hay que sumarlos con el botón **+**. Con la cruz se saca uno.

**6. Impuestos.** Si el proveedor pasa los precios sin IVA, el costo final lo calcula el servidor. Se elige en esta misma
pantalla o ya viene recordado de ese proveedor. Mientras calcula, o si falla, no se puede guardar.

**7. Guardar.** `ConfirmarBoleta` registra la compra por el mismo camino que la manual. El pedido lleva una **clave**:
un código que nace con la lectura y no cambia, para que repetirlo no cargue dos compras. La misma foto leída otra vez,
o un número de comprobante repetido, frenan el guardado hasta que el Dueño diga «Guardar igual». Si esta misma lectura
ya tiene su compra, solo se puede ir a verla.

**8. Después de guardar.** La pantalla anota los vencimientos y, si se pidió, recuerda cómo pasa los precios ese
proveedor. Si algo de eso falla lo avisa, y la compra ya está. Si hay ofertas con poca ganancia, por esta
compra o por otra cosa, también lo avisa. Cómo pasar el costo nuevo al precio de venta está en [Cambio de
precio](cambio-de-precio.md).

### Desde el asistente

El Dueño puede adjuntar la foto en el asistente y pedir «cargala». La lectura es la misma y gasta el mismo tope. El
asistente **no guarda ninguna compra**: deja una tarjeta con un botón que abre esa lectura en el paso 4, durante 24 horas.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve el Dueño |
| :--- | :--- | :--- |
| **Sin internet** al leer | El pedido contó para el tope. No se guarda ningún renglón y la foto sigue elegida | Que no se pudo, y «cargar a mano» |
| **Sin internet** al guardar | Guarda igual: no sale nada a la red | Nada |
| **Sin respuesta** de Gemini | A los 45 segundos se corta. No se reintenta solo | Lo mismo que sin internet |
| **Sin respuesta** del servidor al guardar | La pantalla recuerda que no sabe. Con «Guardar» de nuevo manda la misma clave y recibe la compra ya hecha | Un error, y después la compra |
| **Se corta la luz** mientras lee | El pedido quedó anotado sin resultado y gastó cupo | Hay que leerla de nuevo |
| **Se corta la luz** en plena revisión | Se pierden las correcciones. La lectura se puede abrir de nuevo por 24 horas, eligiendo la misma foto | «Abrir esa lectura» |
| **Se corta la luz** al guardar | O quedó todo o no quedó nada. Si la foto no se llegó a archivar, la limpieza de las 24 horas ve que tiene compra y la pasa a su lugar | La compra está o no está |
| **Se repite el pedido** de guardar | La misma clave devuelve la misma compra | Una sola compra |
| Pasaron más de 24 horas | La lectura no se puede volver a abrir. La foto se borra en el próximo arranque o lectura | Que hay que leerla de nuevo |

Un caso raro: el primer intento se guardó pero la respuesta se perdió, y el Dueño corrige algo antes de reintentar. El
servidor devuelve la compra **original**, sin la corrección. La pantalla compara proveedor, fecha, número y renglones
(`esLaMismaConfirmacion`, `frontend/src/lib/boleta.ts`) y, si algo cambió, manda a revisarla en Compras. **No compara
el pago**: está en [HALLAZGOS.md](../HALLAZGOS.md).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| La pantalla de elegir la foto | `frontend/src/components/compras/LeerBoleta.svelte`; la foto al costado, `PanelArchivo.svelte` |
| Qué renglones vienen ya sumados | `frontend/src/lib/boleta.ts` |
| Los textos de cada duda o error | `frontend/src/lib/boletaVista.ts` |
| Cuándo se pierde o se conserva lo hecho | `frontend/src/stores/boleta.svelte.ts` |
| Un dato más en la compra | `CompraDeBoleta.svelte`, `pedidoConfirmarBoleta` (`frontend/src/lib/boleta.ts`), `ConfirmarBoleta` y su ruta (`backend/internal/compras_ia/adaptadores/http/boleta.go`), y `RegistrarCompra` (`backend/internal/compras_ia/adaptadores/catalogo/boleta.go`), que copia campo por campo y pierde sin avisar el que falte. También la compra a mano: `RegistrarCompraConAlertas` (`backend/internal/catalogo/servicio/compras.go`) y `FormCompra.svelte` |
| La lectura y las dudas | [Boletas y listas](../modulos/compras_ia-lecturas.md#dónde-tocar) |

## Pruebas que lo cuidan

- `frontend/e2e/compras-boleta.spec.ts` y `asistente-borradores.spec.ts`: de punta a punta, con la IA falsa.
- `frontend/src/lib/boleta.test.ts` y `frontend/src/stores/boleta.svelte.test.ts`.
- `backend/cmd/server/boletas_test.go`: por la API real.
- `backend/internal/compras_ia/servicio/boleta_test.go`.
