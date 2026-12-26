# Propuesta 0130 — Ofertas por kilo para fruta, verdura y fiambre

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D26 (viene de `docs/ideas.md`, T-PC5-01)
- Sección del documento maestro: RF-14, RF-30, RF-63, RN-06, RN-18, RN-25, 10.4, HU-11, matriz 8.2, dos CP nuevos
- Decisión técnica: un ADR nuevo al programarla (extiende el 0050, balanza, y las reglas de ofertas que se pisan)

## Motivo
«Tomate a $1.500 el kilo hasta el sábado» es la oferta más común de una verdulería y hoy no se puede cargar. Al intentarlo, el sistema contesta: «Los productos por peso solo van en una venta cruzada.»

Lo que queda es cambiar el precio del tomate y acordarse de volverlo atrás. Si uno se olvida, se sigue vendiendo barato. Además no hay aviso de margen, no queda registrado cuánto se vendió por la oferta y el cartel no puede mostrar «antes $2.000».

Se había dejado afuera por la **balanza que imprime etiquetas**: la etiqueta ya trae escrito cuánto se paga, y la caja no sabe a qué precio por kilo se calculó. Si la balanza no se entera de la oferta, el cartel dice un precio y la etiqueta cobra otro. Esta propuesta fija qué vale en cada caso.

## Qué se propone
1. La oferta de **precio** acepta un producto que se vende por peso. Se escribe el precio **por kilo**. Tiene lo mismo que las demás: fechas, días de la semana, aviso de margen, cartel, publicación y resultado.
2. La caja la aplica sola mientras está vigente y vuelve sola al precio normal.
3. El precio de oferta también va a la lista de la balanza, al empezar y al terminar.

Ejemplo, con el tomate a $2.000 el kilo y la oferta a $1.500:

| Cómo se vende | Sin oferta | Con la oferta |
| :--- | :--- | :--- |
| Se cargan 800 g | $1.600 | $1.200 |
| El cliente pide «$1.500 de tomate» | $1.500, 750 g | $1.500, **1 kg**: paga lo que pidió y lleva más |
| Etiqueta de la balanza con **importe** | Lo que dice la etiqueta | **Lo que dice la etiqueta**, sin otro descuento |
| Etiqueta de la balanza con **peso** | Peso × $2.000 | Peso × $1.500 |

## La decisión: ¿qué vale con una etiqueta que ya trae el importe?
| | A. Vale la etiqueta (recomendada) | B. La caja descuenta | C. No se acepta durante la oferta |
| :--- | :--- | :--- | :--- |
| Qué hace | Cobra lo impreso. La balanza recibe el precio de oferta | Le baja a la etiqueta la diferencia con el precio normal | Rechaza la etiqueta y pide pesar de nuevo |
| A favor | El cliente paga lo que lee en el paquete. Nunca descuenta dos veces | Funciona aunque la balanza no tenga la oferta | No cobra un importe viejo |
| En contra | Una etiqueta impresa antes de la oferta cobra el precio viejo; para darle la oferta hay que volver a pesar | Si la balanza ya tenía la oferta, **descuenta dos veces** y la caja no puede saberlo | Frena la fila |

La A es lo que RN-06 ya dice hoy («se toma el importe tal cual»). Lo mismo con «$1.500 de tomate»: RN-06 ya dice que se cobra lo pedido y cambian los gramos. Por eso no se vuelven a preguntar.

## Cambio en RF-14
**Texto actual:**

> la caja aplica el precio al escanear; si dos ofertas se pisan, aplica la más conveniente (RN-18).

**Texto propuesto:**

> la caja aplica el precio al escanear; si dos ofertas se pisan, aplica la más conveniente (RN-18). Una oferta de precio también puede ser de un **producto por peso**: el precio es **por kilo** y se aplica al pesarlo en la caja. Los productos por peso no van en ofertas por cantidad ni en combos, y los de precio libre no van en ninguna oferta.

## Cambio en RN-06
**Texto actual:**

> * **RN-06 (Pesables):** Por gramos: `Subtotal = Precio_por_Kg × Peso_en_gramos / 1000`, en enteros, redondeo al centavo (RNF-12). **Por importe:** el subtotal es el importe pedido por el cliente, sin recalcular; la cantidad se calcula como `importe × 1000 / precio_por_kg` redondeada al gramo y es informativa (ejemplo: $1.000 de jamón a $12.000/kg → línea de $1.000 con 83 g). En etiquetas de balanza con importe embebido se toma el importe tal cual y la cantidad se deriva igual.

**Texto propuesto:** el mismo, con este agregado al final:

> **Con una oferta por kilo vigente (RF-14)**, `Precio_por_Kg` es el de la oferta: por gramos baja el subtotal; por importe se cobra lo pedido y suben los gramos. Una etiqueta con **importe** embebido se cobra por lo impreso, sin otro descuento, también si se imprimió antes de empezar la oferta o si se cobra después de terminar; la cantidad se deriva con el precio que rige al leerla y puede ser aproximada en esos dos casos. Una etiqueta con **peso** embebido usa el precio que rige al leerla.

## Cambio en RN-18
**Texto actual:**

> * **RN-18 (Ofertas):** Si un producto escaneado tiene una oferta vigente, se aplica su precio o la regla de cantidad; la línea guarda el ID de la oferta. En una **venta cruzada**, cuando el ticket tiene todos los disparadores y se agrega el complemento, el descuento se aplica como línea `AJUSTE` sobre el complemento (RN-08), con el ID de la oferta. Si después se quita un disparador, el ajuste se quita también. Cada disparador habilita el descuento una sola vez por unidad (o por la cantidad mínima configurada). La caja aplica las ofertas con reglas fijas, sin IA (S7). Si un producto está en más de una oferta vigente, se pueden guardar igual (la pantalla avisa con cuáles se pisa) y la caja aplica la combinación que más le conviene al cliente, sin acumular: cada unidad entra en una sola oferta.

**Texto propuesto:** el mismo, con este agregado al final:

> En una **oferta por kilo** rige lo mismo, y cada gramo entra en una sola oferta. Una línea cargada por importe, o de una etiqueta con importe, toma la oferta por kilo de menor precio y no suma otra: su importe no se recalcula (RN-06). La línea ya cargada conserva su precio si la oferta termina con el ticket abierto o en espera.

## Cambio en RN-25
**Texto actual:**

> Para el conjunto mínimo de la oferta (disparadores + complemento con sus cantidades) se calcula `costo_total`

**Texto propuesto:**

> Para el conjunto mínimo de la oferta (disparadores + complemento con sus cantidades; en una oferta por kilo, 1 kg) se calcula `costo_total`

## Cambio en RF-30
**Texto actual:**

> Muestra además el stock (si el producto lo controla), el grupo de precio y la oferta vigente; nunca el costo.

**Texto propuesto:**

> Muestra además el stock (si el producto lo controla), el grupo de precio y la oferta vigente (en un producto por peso, por kilo); nunca el costo.

## Cambio en RF-63
**Texto actual:**

> Cada botón muestra nombre, precio por kg (y por 100 g en fiambres), PLU y foto opcional.

**Texto propuesto:**

> Cada botón muestra nombre, precio por kg (y por 100 g en fiambres), PLU y foto opcional. Con una oferta por kilo vigente muestra el precio de la oferta, marcado como oferta, y el recuadro calcula con ese precio.

## Cambio en 10.4, punto 1
**Texto actual:**

> 1. El sistema escribe en una carpeta configurada el archivo completo de PLU (PLU, nombre, precio por kg, tipo) cada vez que cambia el PLU, el nombre, el precio por kg o el estado activo de un pesable. Un aumento masivo genera una sola exportación. El Dueño también puede exportarlo a mano («Exportar a la balanza»). La pantalla muestra el archivo, cuándo cambió por última vez la lista y cuántos productos tiene.

**Texto propuesto:** el mismo, con este agregado al final:

> El precio por kg del archivo es el que rige en ese momento: con una oferta por kilo vigente, el de la oferta (si hay más de una, el menor). El archivo se vuelve a escribir al activarla, al terminarla y cuando empieza o termina su vigencia, también si rige solo algunos días de la semana. Si la PC estaba apagada en ese momento, se escribe al prenderla.

## Escenarios nuevos (HU-11)
```gherkin
  @PC-5
  Escenario: Oferta por kilo pesada en la caja
    Dado que "300 Tomate" es pesable a $2.000/kg y tiene una oferta vigente a $1.500/kg
    Cuando cargo 800 gramos
    Entonces la línea queda en $1.200 y asociada a la oferta
    Y si cargo $1.500 por importe, la línea queda en $1.500 con 1,000 kg

  @PC-5
  Escenario: Etiqueta de balanza durante una oferta por kilo
    Dado que el tomate tiene una oferta vigente a $1.500/kg
    Cuando escaneo una etiqueta de la balanza con importe de $1.600
    Entonces la línea queda en $1.600, sin otro descuento
```

## Pruebas nuevas (los números CP se asignan al aplicarla)
> | **CP-NN** | Oferta por kilo | Tomate a $2.000/kg, costo $1.000/kg; oferta a $1.500/kg; piso 15 % | 800 g = $1.200; $1.500 = 1 kg. Al terminar la vigencia, 800 g vuelven a $1.600. A $1.150/kg se guarda sin PIN; a $1.149/kg no, sin el PIN del Dueño. | Borde |

> | **CP-NN** | Oferta por kilo y balanza | La misma oferta, archivo de PLU y etiquetas con importe y con peso | El archivo lleva $1.500 al empezar y $2.000 al terminar, también si la PC estaba apagada en el cambio. La etiqueta con importe se cobra por lo impreso antes, durante y después; la de peso, al precio que rige. Nunca hay dos descuentos. | Borde |

En la matriz 8.2 se suman los dos CP a OBJ-04.

## Qué se ve en la pantalla
El dibujo se hace después de la aprobación. La caja y las ofertas las aprueba el Dueño.

- **Ofertas › ficha, tipo «Precio»:** al elegir un producto por peso, el campo dice «Precio por kilo» y al lado aparece «Normal: $2.000 el kilo». El simulador habla de kilos: «Ganás $500 por kilo».
- **Misma ficha, debajo de las fechas:** «Si usás la balanza que imprime etiquetas, mandale los precios al empezar y al terminar. Las etiquetas ya impresas se cobran por lo que dicen.»
- **Ofertas › lista:** «$1.500 el kilo» y lo vendido en kilos.
- **Caja, botones del panel y resultados de búsqueda:** el precio de oferta, el normal tachado y la palabra «Oferta» (no solo un color).
- **Caja, recuadro de peso:** arriba, «$1.500 el kilo · Oferta, antes $2.000». Los gramos y el importe se calculan con $1.500.
- **Caja, ticket:** «$1.500 el kilo», con la misma marca que las otras ofertas.
- **Consultor de precios (`V`):** «$1.500 el kilo hasta el 02/01».
- **Carteles y WhatsApp:** no hay modelos nuevos. El cálculo del cartel y el texto para publicar ya saben decir el precio por kilo y por 100 g.

No hay teclas nuevas.

## Impacto
- **Oferta (`ofertas/dominio/oferta.go`):** aceptar un pesable en el tipo `PRECIO`; seguir rechazándolo en `CANTIDAD` y `COMBO`. El cálculo del margen (`piso.go`) ya da bien para 1 kg. `borrador_productos.go` tiene el mismo rechazo y hay que abrirlo igual.
- **Caja (`pos`):** es la parte delicada. `ConOferta` y el reparto entre ofertas que se pisan (`ofertas_competencia.go`) hoy saltean los pesables, y `AgregarPesable` ni consulta la oferta de precio. Hay que cubrir los tres caminos: recuadro, PLU escrito y etiqueta.
- **API:** el panel, la búsqueda y el consultor devuelven el precio normal, el de oferta y la oferta. Hoy el recuadro calcula con el precio normal que recibió antes; tiene que usar el que rige al abrirlo.
- **Balanza (`catalogo/servicio/balanza.go`):** exportar el precio que rige y pedir la exportación en cada cambio. Hoy nada se dispara solo por la hora: se suma una revisión por minuto, que no escribe si el archivo no cambió.
- **Migraciones:** ninguna prevista. `oferta` guarda el precio en centavos y el producto dice que es por kilo. Si el plan necesita distinguir en la línea «cargado por importe», sería una columna nueva en `item_venta`.
- **Pantallas:** `FichaOferta`, `Simulador`, `ListaOfertas`, `BotonProducto`, `PanelBusqueda`, `ModalPesable`, `CajaTicket` y `ModalConsultor`.
- **Pruebas:** tabla del dominio (gramos, importe, etiqueta, ofertas que se pisan, ticket en espera, devolución); archivo de PLU contra su muestra; reloj falso para el inicio, el fin y los días de la semana; Vitest del recuadro; una e2e de caja. Cambian las pruebas que hoy esperan el rechazo.
- **Tareas:** dos. (1) Oferta, caja y cartel. (2) Lista de la balanza. La 2 tiene que estar antes de usar ofertas por kilo con la balanza de etiquetas.
- **No cambia:** el precio del producto, la etiqueta de góndola, las facturas ni las ventas ya hechas. Funciona sin internet.

## Riesgos
- **Que la balanza no reciba el precio.** El sistema solo deja el archivo; lo manda el programa de la balanza, y el sistema no puede comprobar que llegó. Si no llega, el cartel dice $1.500 y la etiqueta cobra $2.000 el kilo. El formato del archivo todavía no se probó con una balanza real (ADR 0050).
- **Paquetes pesados antes.** Al empezar la oferta hay que volver a pesar los que quedaron en la heladera; al terminar, los que tienen el precio de oferta se siguen cobrando baratos.
- **Días de la semana con balanza.** Una oferta de «martes y jueves» cambia la lista varias veces por semana. Con balanza conviene usar fechas corridas.
- **Lo que se vende como genérico no entra.** Si el cajero cobra el tomate con `04` Verdulería, la caja no sabe que es tomate y no aplica la oferta. El producto tiene que estar cargado por kilo.
- **El margen no cuenta lo que se tira.** El aviso compara contra el costo del kilo comprado. En verdura, la ganancia real es menor.
- **Kilos aproximados.** En una etiqueta impresa con otro precio, los kilos que se anotan (y el stock, si se controla) no son exactos. El importe sí.

## Alternativas
- **Seguir cambiando el precio a mano.** No cuesta nada y también llega a la balanza, pero hay que acordarse de volverlo atrás y no queda registro.
- **Que la oferta cambie el precio del producto y lo devuelva al terminar.** Parece simple, pero ensucia el historial de precios, imprime etiquetas de góndola y choca con un aumento hecho en el medio. Descartada.
- **Ofertas por kilo solo para lo que se pesa en la caja, sin balanza.** Es la tarea 1 sola. Sirve mientras no haya balanza de etiquetas.
- **Hacer también «2 kg por $2.800» y combos con peso.** Obliga a decidir qué pasa con 1,9 kg o 2,3 kg. Conviene después de ver cómo anda esta.

## Recomendación
Aprobarla con la **opción A** (vale la etiqueta) y hacer las dos tareas en orden. Hoy la balanza es genérica, sin etiquetas (10.3): la primera ya sirve sola. Mientras tanto, se sigue cambiando el precio por kilo a mano.

## Pregunta para el Dueño
La balanza de etiquetas todavía no se compró (10.3). ¿Empezamos por la caja y dejamos la lista de la balanza para cuando la tengas? Recomendado: sí.

## Queda afuera
- «2 kg por $X», combos con productos por peso y las ideas de combos con pesables o genéricos (`docs/ideas.md`, T-PC5-12).
- Ofertas en los genéricos de precio libre.
- Avisar en la caja que una etiqueta se imprimió con el precio viejo: con el importe solo no se puede saber.

## Respuesta del Dueño (2026-12-25)

Se aprobó la opción A (vale la etiqueta) y las dos tareas en orden (2026-12-25).
