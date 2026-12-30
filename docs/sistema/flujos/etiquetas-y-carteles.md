# Etiquetas y carteles

Cómo sale un papel para el salón: la etiqueta de góndola con el precio y el cartel de una oferta. Leelo si vas a tocar la
pantalla Etiquetas (`Alt+E`) o si un papel salió repetido, con el precio viejo o no salió. Lo propio de cada uno está en
[Etiquetas](../modulos/catalogo-etiquetas-y-balanza.md) y [Carteles](../modulos/ofertas-carteles.md); cómo se habla con la
impresora, en [hardware](../modulos/hardware.md).

## Qué hace

La pantalla tiene tres pestañas: Etiquetas, que usan el Dueño y el Cajero, y Carteles y Mis modelos, solo del Dueño.
En las dos primeras se elige qué imprimir, se ve cómo sale y se imprime en el momento.

Las dos colas se parecen, pero se llenan distinto:

| | Etiquetas | Carteles |
| :--- | :--- | :--- |
| Quién las pone en la cola | El sistema, cuando cambia un precio, o una persona | Nadie: aparecen todas las ofertas vigentes |
| Qué es lo que espera | Lo que falta imprimir | Lo que se mandó y **no salió** |
| Qué se guarda | Solo el producto: sale el precio de ese momento | La imagen ya dibujada, con su precio |

## Diagrama

```mermaid
sequenceDiagram
  actor Dueño
  participant P as Pantalla
  participant S as Servidor
  participant B as Base
  participant I as Impresora

  Dueño->>P: Tilda ofertas
  P->>S: Pide qué dice cada cartel
  S-->>P: Textos, precios, modelos y versión
  Dueño->>P: Elige lugar y copias, e imprime
  P->>P: Dibuja la imagen
  P->>S: Imprimir, con imagen, copias y versión
  S->>S: ¿La versión sigue igual?
  alt cambió la oferta o un precio
    S-->>P: No imprime
    P->>S: Pide los datos de nuevo y redibuja
  else sigue igual
    S->>B: Guarda en la cola
    loop cada copia
      S->>I: Una copia
    end
    alt salieron todas
      S->>B: Marca impreso
      S-->>P: Listo
    else falló la impresora
      S->>B: Queda pendiente
      S-->>P: En cola
    end
  end
```

## Paso a paso

### Una etiqueta

**1. Entra a la cola** con la mayoría de los cambios de precio, o porque alguien la pide. Cuáles sí y cuáles no está en
[Cambio de precio](cambio-de-precio.md).

**2. Se elige.** `PestanaEtiquetas.svelte` (`frontend/src/components/etiquetas/`) muestra las pendientes. Se puede sumar
otra con el lector, por nombre o por categoría. Una lectura que llega mientras se imprime no se pierde: entra al terminar.

**3. Se imprime.** Con el modelo clásico, la impresora la escribe con sus letras. Con otro modelo, la pantalla la dibuja y
manda la imagen, de a 20 por vez. Un producto al que ese modelo no le sirve sale con el clásico. Si el modelo no se
puede dibujar, esa tanda sale con el clásico, se avisa y ahí se corta: las demás siguen en la cola.

**4. Lo que sale se va de la cola**, de a una. Si la impresora falla, corta ahí y el resto queda esperando.

### Un cartel

**1. Se elige.** `PestanaCarteles.svelte` lista las ofertas vigentes con el estado de su cartel: sin imprimir, ya
impreso, en cola porque no salió, o viejo porque cambió la oferta. Arrancan tildadas las que faltan, hasta 20, o las que
se eligieron en Ofertas.

**2. Se dibuja.** `PanelCartel.svelte` (`frontend/src/components/carteles/`) pide al servidor qué dice el cartel y qué
modelos le sirven. Se elige dónde va: Góndola, Mostrador o Estante, por la impresora de tickets; o Vidriera, en hojas A4.

**3. Se imprime.** Por la Epson va un pedido por oferta. Hay dos fallas distintas:

- Si **falla la impresora**, ese cartel queda en la cola y la pantalla sigue con los demás. Volver a tocar «Imprimir»
  no lo saca: el servidor ve que ya está esperando. Hay que tocar «Reintentar».
- Si **falla el pedido**, se corta ahí. Las que ya se mandaron quedan destildadas, y «Imprimir» sigue desde la que falta.

Vidriera arma un PDF que se abre o se guarda.

**4. Se cuelga y se saca.** Al terminar la oferta, Hoy avisa «Sacá el cartel de…» hasta que alguien toca «Ya lo saqué».

### Un modelo propio

En Mis modelos el Dueño sube un dibujo SVG con marcas como `{{precio}}`. El servidor lo limpia con una lista de lo
permitido y lo guarda. Desde ahí funciona como los demás, para etiquetas o para carteles de la Epson.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué se ve |
| :--- | :--- | :--- |
| **Sin internet** | Nada: todo es local | Nada |
| **La impresora no responde**, etiquetas | Se corta. Lo impreso salió de la cola y el resto sigue | Que falló y cuántas salieron |
| **La impresora no responde**, carteles | El cartel queda en la cola. Puede haber salido una parte | «Puede haber salido: revisá la impresora» y «Reintentar» |
| **Sin respuesta** del servidor, etiquetas | La pantalla vuelve a leer la cola | Lo que de verdad falta |
| **Sin respuesta** del servidor, carteles | No se sabe si salió. Si había salido, volver a imprimir pasados 10 segundos saca otro. Si quedó en la cola, no imprime: hay que tocar «Reintentar» | Un error; hay que mirar la impresora |
| **Se corta la luz** después de imprimir y antes de anotarlo | Sigue pendiente. Al imprimir de nuevo sale otra vez | Un papel de más |
| **Se repite el pedido** de un cartel | La misma imagen, en 10 segundos, no se imprime otra vez | Un solo cartel |
| **El precio cambió** entre dibujar e imprimir un cartel | No imprime. La pantalla pide los datos y redibuja | El cartel nuevo; hay que tocar «Imprimir» otra vez |
| Lo mismo con una etiqueta | Con un modelo, el servidor no la imprime. Con el clásico sale el precio nuevo | «Cambió el precio de…», y la cola actualizada |
| El cartel esperaba en la cola y la oferta cambió | El servidor rechaza el reintento: la imagen es vieja | Un aviso; hay que «Quitar» e imprimirlo de nuevo |

Ninguno se reintenta solo, a diferencia del ticket. Tampoco frena la caja más que un papel por vez: entre uno y otro puede
entrar un ticket.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué se ve o se tilda en la cola | `PestanaEtiquetas.svelte` y `PestanaCarteles.svelte`; los estados del cartel, en `frontend/src/lib/colaCarteles.ts` |
| Cómo se ve un cartel | El molde, en `frontend/src/components/carteles/moldes/`; sirve para la vista previa y para el papel |
| Qué dice un cartel | `ArmarPartes` (`backend/internal/ofertas/dominio/partes.go`) |
| Cómo pasa de dibujo a imagen | `frontend/src/lib/cartelesImprimir.ts` y `cartelesRaster.ts`; para modelos subidos, `etiquetaModeloRaster.ts` |
| Llegar con algo elegido desde otra pantalla | `frontend/src/stores/eleccionEtiquetas.svelte.ts` |
| Un impreso nuevo para el salón | [hardware](../modulos/hardware.md#dónde-tocar), y decidir si necesita cola propia |

## Pruebas que lo cuidan

- `frontend/e2e/`: `etiquetas-y-carteles.spec.ts`, `productos-etiquetas.spec.ts`, `etiquetas-modelos.spec.ts`,
  `carteles.spec.ts`, `carteles-cola.spec.ts`, `carteles-modelos.spec.ts` y `carteles-raster.spec.ts`.
- `frontend/src/components/etiquetas/etiquetas.test.ts` y `frontend/src/components/carteles/moldes.test.ts`.
- `backend/internal/ofertas/servicio/cola_cartel_test.go` y `backend/internal/catalogo/servicio/etiquetas_test.go`.

## Carteles desde el celular del Encargado (T-AND1-04, ADR 0147)

El Encargado imprime carteles de ofertas activas desde el celular, dentro de Ofertas (no es una sección aparte). Las reglas de permiso y los errores están en [ofertas-carteles](../modulos/ofertas-carteles.md#encargado-carteles-t-and1-04-adr-0147).
