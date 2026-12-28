# Receta: cambiar cómo se calcula o redondea un precio

Para cambiar la cuenta que va del costo al precio, un aumento, o cómo se redondea. No sirve para cambiar **el
múltiplo** (redondear a $50 o a $100): eso lo elige el Dueño en Configuración. Tampoco para el camino con que se
guarda un precio, que está en [cambio de precio](../flujos/cambio-de-precio.md).

## Antes de empezar

- [catalogo: precios](../modulos/catalogo-precios.md#redondeo-y-precio-sugerido) y `.claude/rules/dinero.md`.
- `docs/decisiones/0110-redondeo-precio-al-mas-cercano.md`: por qué redondea al más cercano y qué se probó antes.
- **Es una decisión del Dueño.** Cambia lo que paga la gente.
- **Son dos redondeos distintos.** No los mezcles:

| Redondeo | Dónde vive | Se usa en |
| :--- | :--- | :--- |
| **Al centavo**, la mitad se aleja del cero | `backend/internal/shared/dinero/`, y copiado en `frontend/src/lib/dinero.ts` | Toda cuenta: renglones, porcentajes, prorrateos |
| **Al múltiplo**, el más cercano y la mitad sube | `backend/internal/shared/dinero/precio.go`; `actuaPisoDeCosto`, en la pantalla, repite una parte (paso 4) | Precios que calcula el sistema: costo y margen, aumentos, ofertas armadas |

Los precios escritos a mano y los cobros no se redondean al múltiplo.

## Pasos

1. **Primero la tabla de casos**, en `backend/internal/shared/dinero/precio_test.go`, con los números que aprobó el
   Dueño: justo en la mitad, un centavo antes, uno después, sin múltiplo, y un precio menor que el múltiplo.
2. **La función**, en `precio.go`. Son tres: `RedondearPrecio`, `RedondearPrecioDeSuba` (nunca deja el precio igual o
   más bajo al subir) y `RespetarCosto` (que el redondeo no lo baje del costo; si la cuenta ya daba menos que el
   costo, se respeta).
3. **Los que la llaman**, que combinan esas funciones:
   - `backend/internal/catalogo/dominio/aumento.go`: `CalcularAumento` es el aumento masivo y `PrecioDesdeCosto`, el
     precio sugerido.
   - `backend/internal/catalogo/dominio/costo_nuevo.go`: el precio cuando cambia un costo.
   - `backend/internal/ofertas/servicio/borrador_productos.go`: «Armar oferta con estos». No usa `RespetarCosto`: a
     las ofertas las cuida el margen mínimo (RN-25).
4. **La pantalla no calcula el precio.** Se lo pide al servidor con `POST /api/catalogo/precio-sugerido`, desde
   `frontend/src/lib/precioProducto.ts`, `productoRapidoCuenta.ts`, la ficha de una oferta y
   `BloquePrecioProducto.svelte`. Pero `actuaPisoDeCosto`, en el primero de esos archivos, **repite el redondeo al más
   cercano** para saber si avisa que actuó el piso del costo: se cambia a la vez, con `precioProducto.test.ts`.
   Ninguna prueba compara esa cuenta con la de Go. Revisá también **los textos** que la explican, en
   `PreciosStock.svelte`, `AumentoMasivo.svelte` y `BloquePrecioProducto.svelte`.
5. **Si cambia el redondeo al centavo**, se cambia en Go y en `frontend/src/lib/dinero.ts` a la vez. Las dos partes
   leen los mismos casos de `testdata/dinero/`. Algunas pantallas repiten la cuenta para mostrar un porcentaje o un
   precio por kilo: buscá «lejos de cero» en `frontend/src/`.
6. **La decisión y la regla**: el ADR nuevo o la enmienda, y `.claude/rules/dinero.md`.

## Solo el aumento masivo

Para que el aumento redondee distinto sin mover el precio sugerido, las ofertas ni el resto:

1. **Una función nueva** en `shared/dinero/precio.go`, con sus casos. No cambies `RedondearPrecio` ni
   `RedondearPrecioDeSuba`: las usan también el costo nuevo y las ofertas.
2. **`CalcularAumento`**, y solo la rama que corresponda. Hoy, si el precio **sube** usa `RedondearPrecioDeSuba` y si
   **baja**, `RedondearPrecio`. Después va `RespetarCosto` y, al final, si era una baja y quedó más alto que el precio
   anterior, deja el anterior: ese orden importa. La llama `calcularLote` (`catalogo/servicio/aumento.go`), para la vista
   previa y para aplicar: no pueden dar distinto.
3. **El texto** de `AumentoMasivo.svelte` que dice que «va al más cercano». El de `BloquePrecioProducto.svelte` habla de
   los demás: no se toca. Revisá el de `PreciosStock.svelte`, porque ese múltiplo es también el que trae puesto el aumento.
4. **Las pruebas**: `TestCalcularAumento…` (`catalogo/dominio/aumento_test.go`), y `TestAumento_Bebidas10_HU06`
   y `TestCalcularAumento_Opciones_RF13` (`catalogo/servicio/aumento_test.go`).

**«Siempre para arriba» ya se usó y el Dueño lo cambió** (ADR 0110): con múltiplo de $50, algo que tenía que quedar en
$110 pasaba a $150. Si lo vuelve a pedir, mostrale ese caso. Y preguntale por las bajas: para arriba, una baja chica
puede no bajar nada.

## Ejemplo para imitar

El cambio de «siempre para arriba» a «al más cercano», commit `73169839`, y el piso del costo que se sumó después,
`f641e770`. Se ven los tres que llaman, los textos y todas las pruebas que cambiaron de número. Desde entonces la
cuenta del alta rápida pasó de la pantalla al servidor: en ese punto, mirá el código de hoy.

## Lo que piden las pruebas

Se probó que la mitad exacta baje en vez de subir. De los paquetes `shared/dinero`, `catalogo/dominio` y `ofertas`,
fallaron tres pruebas:

- `TestRedondearPrecio_RF40_CP43` y `TestRedondearPrecio_Propiedades_RF40`
  (`backend/internal/shared/dinero/precio_test.go`).
- `TestCalcularAumento` (`backend/internal/catalogo/dominio/aumento_test.go`).

**Las de `ofertas` y `catalogo/servicio` pasaron todas**: ninguna usa un precio que caiga justo en la mitad, así que en
verde no la prueban. Si tu cambio la toca, agregá el caso en `borrador_productos_test.go`.

## Qué se olvida siempre

- **Lo guardado no se recalcula.** Los precios de hoy quedan como están hasta el próximo cambio. Si el Dueño espera
  otra cosa, es un aumento masivo que pide él.
- **Los grupos de precio** guardan una copia del precio en cada producto. Escribir por afuera de `cambiarPreciosTx`
  deja la copia distinta del grupo.
- **Al bajar, el redondeo nunca deja un precio más alto que el anterior**, y al subir, nunca lo deja igual. Un cambio
  en la función básica puede romper cualquiera de las dos.
- **Sin costo no hay piso.** Un producto con costo 0 redondea sin ese control.
- **El costo no se redondea al múltiplo.** Tampoco el total del ticket.
- **El costo estimado va siempre para arriba** (`CostoEstimado`). Es otra regla, a propósito.
- **Nada de decimales.** La cuenta intermedia va en enteros grandes y se divide una sola vez, al final. Dividir en el
  medio redondea dos veces.
- **En Playwright el múltiplo es 0** (`frontend/e2e/servidor.sh`), o sea sin redondeo: que pase esa suite no prueba
  nada de esto.
- **El precio nuevo llega a otros lados**: etiquetas pendientes, balanza, margen de las ofertas y tickets abiertos.
  Qué se mueve y qué no está en [cambio de precio](../flujos/cambio-de-precio.md#qué-se-mueve-y-qué-no).

## Cómo comprobarlo

Desde `backend/`:

```bash
go test ./internal/shared/dinero ./internal/catalogo/dominio ./internal/ofertas/...
go test ./internal/catalogo/servicio -run 'Aumento|PrecioSugerido|Costo'
```

En la pantalla, `make test-frontend`. Y a mano, con el múltiplo de verdad: un aumento chico sobre un producto barato,
que es donde el redondeo más se nota.
