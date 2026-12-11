# Propuesta 0023 — Combos y venta cruzada con piso de margen

- Estado: **aprobada y aplicada (2026-12-10)**
- Detectada en: pedido del Dueño (2026-12-10), revisión de ideas
- Sección del documento maestro: RF-14, RN-18, 2.6 (RF-84 y RF-85 nuevos), 4 (RN-25 nueva), CU-04, HU-11, 7.2 (`OFERTA`, `OFERTA_ITEM`), 8.1 (CP-58 a CP-61), 8.2, 9, 10.5, 11.

## Motivo

El Dueño quiere aprovechar lo que el cliente ya lleva para venderle algo más sin perder plata. Por ejemplo: si en el ticket hay hamburguesas y pan, ofrecerle 100 g de cheddar o de panceta con descuento. El descuento se calcula con los costos y márgenes que ya guarda el sistema, para que el conjunto nunca quede por debajo de un margen mínimo.

Hoy RF-14 prevé ofertas de tipo `COMBO`, pero no define:

- un piso de margen;
- un descuento condicionado a lo que ya hay en el ticket;
- un aviso en caja;
- una forma de encontrar qué productos se compran juntos.

La propuesta suma además dos ideas de la revisión del 2026-12-10: el **simulador de promociones** y el **aviso de margen bajo** al armar una oferta.

## Texto actual

> | **RF-14** | Ofertas como entidad: productos, precio o combo, precio por cantidad, vigencia; la caja aplica el precio al escanear. | Must | PC-5 | OBJ-04 |

> * **RN-18 (Ofertas):** Si un producto escaneado tiene una oferta vigente, se aplica su precio o la regla de cantidad; la línea guarda el ID de la oferta.

> CU-04, paso 1: «El Dueño crea la oferta: productos, precio o regla, vigencia. La IA puede sugerir candidatos (baja rotación, buen margen, vencimiento próximo).»

> 7.2: `OFERTA { id, titulo, tipo "PRECIO | COMBO | CANTIDAD", precio_centavos, cantidad_minima, vigencia_desde, vigencia_hasta, publicada_en, imagen_path }` · `OFERTA_ITEM { oferta_id, producto_id, cantidad_milesimas }`

## Texto propuesto

**RF-14** (se amplía):
> | **RF-14** | Ofertas como entidad: productos, precio o combo, precio por cantidad, **venta cruzada** (descuento en un producto complementario cuando el ticket ya tiene los productos disparadores), vigencia y **margen mínimo**; la caja aplica el precio al escanear. Al crear o editar una oferta se muestra el **simulador** (RF-85) y la oferta no se guarda por debajo del margen mínimo (RN-25). | Must | PC-5 | OBJ-04 |

**RN-18** (se amplía):
> * **RN-18 (Ofertas):** Si un producto escaneado tiene una oferta vigente, se aplica su precio o la regla de cantidad; la línea guarda el ID de la oferta. En una **venta cruzada**, cuando el ticket tiene todos los disparadores y se agrega el complemento, el descuento se aplica como línea `AJUSTE` sobre el complemento (RN-08), con el ID de la oferta. Si después se quita un disparador, el ajuste se quita también. Cada disparador habilita el descuento una sola vez por unidad (o por la cantidad mínima configurada). La caja aplica las ofertas con reglas fijas, sin IA (S7).

**Requisitos nuevos:**

> | **RF-84** | **Aviso de venta cruzada en caja.** Cuando el ticket tiene los disparadores de una oferta de venta cruzada vigente y todavía no tiene el complemento, la caja muestra una tarjeta no bloqueante («Llevando 100 g de cheddar: $300 menos») con un botón para agregar el complemento (si es pesable, abre el recuadro de pesable con la cantidad sugerida). Como máximo se muestra un aviso a la vez, no suena y no aparece con el modal de cobro abierto. Se registra si el aviso se mostró y si se aceptó. | Should | PC-5 | OBJ-04 |
> | **RF-85** | **Combos sugeridos y simulador.** (a) Fuera de la caja, el sistema analiza las ventas de los últimos 90 días y lista pares o grupos de productos que se compran juntos (cantidad de tickets y frecuencia relativa), con el **descuento máximo seguro** de cada uno según RN-25. La IA solo redacta el título y el texto y ordena las sugerencias; los números salen del cálculo, no del modelo. Cada sugerencia se acepta como oferta en borrador, que el Dueño revisa y activa. (b) **Simulador:** para cualquier oferta muestra el margen resultante en $ y %, si el costo es real o estimado (RN-17), y cuántas ventas más hacen falta para ganar lo mismo que sin la oferta. Al terminar la vigencia, muestra el resultado real: avisos mostrados y aceptados, ventas asociadas y margen. | Should | PC-5 | OBJ-04 |

**Regla nueva:**

> * **RN-25 (Piso de margen en ofertas):** Toda oferta tiene un margen mínimo en puntos básicos (por defecto `oferta_margen_minimo_pb` en `features.json`; editable por oferta). Para el conjunto mínimo de la oferta (disparadores + complemento con sus cantidades) se calcula `costo_total` con el costo vigente de cada producto (real o, si falta, el estimado de RN-17; los pesables por gramos según RN-06) y `precio_oferta` con los precios vigentes menos el descuento. La oferta se guarda si `precio_oferta − costo_total ≥ costo_total × margen_minimo_pb / 10000`. Por debajo de ese piso (incluso por debajo del costo, por ejemplo para liquidar mercadería por vencer) solo se guarda si el Dueño la fuerza con su PIN, y queda auditada (`OFERTA_BAJO_PISO`, RN-21). El **descuento máximo seguro** es el mayor descuento que cumple esa condición, en centavos y truncado (nunca se redondea a favor del descuento). Si algún producto del conjunto tiene costo estimado, la oferta se puede guardar, pero queda marcada «costo estimado». Si el costo de un producto sube (RF-41, RF-65) y una oferta vigente queda por debajo del piso, el sistema avisa al Dueño; la oferta no se desactiva sola. Todo el cálculo vive en el dominio con centavos `int64` y puntos básicos.

**CU-04, paso 1** (se amplía):
> 1. El Dueño crea la oferta: productos, precio o regla, vigencia y margen mínimo, o parte de un **combo sugerido** (RF-85). La IA puede sugerir candidatos (baja rotación, buen margen, vencimiento próximo, productos que se compran juntos). El simulador muestra el margen y el descuento máximo seguro antes de guardar.

**7.2, modelo de datos:**
- `OFERTA`:
  - `tipo` suma `CRUZADA` (`PRECIO | COMBO | CANTIDAD | CRUZADA`);
  - columnas nuevas `margen_minimo_pb`, `descuento_pb`, `descuento_centavos`, `estado` (`BORRADOR | ACTIVA | FINALIZADA`) y `origen` (`MANUAL | SUGERIDA | ASISTENTE`).
- `OFERTA_ITEM`: columna nueva `rol` (`DISPARADOR | COMPLEMENTO | ITEM`).
- Tabla nueva de solo agregado `OFERTA_AVISO`: `id`, `oferta_id`, `venta_id`, `mostrado_en`, `aceptado` (bool), `usuario_id`.

**HU-11**, escenarios nuevos:

```gherkin
@PC-5
Escenario: Venta cruzada con piso de margen
  Dado la oferta "Hamburguesa + pan: 100 g de cheddar con $300 menos" vigente con margen mínimo 15%
  Y el ticket tiene 4 hamburguesas y 1 paquete de pan
  Cuando la caja muestra el aviso y toco "Agregar"
  Y cargo 100 g de cheddar
  Entonces el cheddar lleva una línea de ajuste de -$300 asociada a la oferta
  Y el margen del conjunto no baja del 15%

@PC-5
Escenario: No se guarda una oferta por debajo del piso
  Dado que el descuento máximo seguro del combo es $420
  Cuando intento guardar la oferta con $500 de descuento
  Entonces el sistema no la guarda y me muestra el máximo de $420
  Y solo podría guardarla si el Dueño la fuerza con su PIN

@PC-5
Escenario: Combo sugerido desde las ventas
  Dado que en los últimos 90 días 120 tickets tuvieron hamburguesa y pan, y 35 de ellos también cheddar
  Cuando abro "Combos sugeridos"
  Entonces veo "Hamburguesa + pan → cheddar" con el descuento máximo seguro
  Y al aceptarlo queda una oferta en borrador que no se aplica en caja hasta que la active
```

**8.1, casos de prueba:**

> | **CP-58** | Descuento máximo seguro | Combo con costos reales, piso 15% | El cálculo devuelve el mayor descuento en centavos que deja ≥ 15%; un centavo más no cumple. | Positivo |
> | **CP-59** | Disparador quitado | Venta cruzada aplicada y luego se quita el pan | El ajuste del cheddar se quita y el total vuelve al precio normal. | Negativo |
> | **CP-60** | Costo sube con oferta vigente | Llega una boleta que sube el costo del cheddar | Aviso al Dueño de oferta bajo el piso; la oferta sigue vigente hasta que él decida. | Negativo |
> | **CP-61** | Sin IA ni internet | Caja sin conexión con una venta cruzada vigente | El aviso y el descuento funcionan igual (S7, offline). | Positivo |

**Otras secciones:**
- **8.2:** RF-84 y RF-85 van a OBJ-04, y se suman RN-25 y CP-58 a CP-61.
- **9:** se suman a PC-5.
- **10.5:** `"oferta_margen_minimo_pb": 1500`.
- **11:** pantalla «Ofertas», con el simulador y la pestaña «Combos sugeridos». En Caja se suma la tarjeta de aviso de venta cruzada.
- **Sección 5 (atajos):** una tecla para aceptar el aviso, que se define al implementar. La tarjeta tiene botón visible (ADR 0028).

## Impacto

- **Requisitos y CP:** RF-14 y RN-18 cambian de texto; RF-84, RF-85, RN-25 y CP-58 a CP-61 son nuevos. RN-21 suma la acción `OFERTA_BAJO_PISO`, con PIN (corrección del 2026-12-10: piso firme, el Dueño puede forzarlo con PIN). No cambian las máquinas de estados de 7.4: el `estado` de la oferta es un atributo, no una de las cuatro máquinas.
- **Tareas:**
  - **T-PC5-01 Ofertas en caja** suma los tipos `CRUZADA`, el piso RN-25, el aviso RF-84 y el simulador sin «combos sugeridos».
  - **Tarea nueva T-PC5-12 Combos sugeridos y resultado de ofertas** (RF-85 a), después de T-PC5-06, porque usa la rentabilidad real o estimada.
  - Con la propuesta 0022, la herramienta `proponer_oferta` del asistente usa el mismo cálculo y crea ofertas en `BORRADOR` (origen `ASISTENTE`).
- **Dinero:** el cálculo usa centavos y puntos básicos y trunca a favor del margen. El ajuste es una línea `AJUSTE` de RN-08, así que los informes lo prorratean como hoy.
- **Pesables:** el complemento puede ser por gramos. El descuento es fijo por la cantidad sugerida (100 g); si se carga más, el descuento no crece.
- **Código ya hecho:** ninguno. Las ofertas son de PC-5.

## Alternativas

- **Que la IA decida el descuento en caja, en vivo:** viola S7, depende de internet y puede inventar números. Se descarta.
- **Descuento porcentual sobre el complemento en vez de monto fijo:** más simple de comunicar («20% en cheddar»), pero con pesables el monto cambia con el peso. Se admite como opción (`descuento_pb`), con el piso calculado sobre la cantidad sugerida.
- **Solo combos fijos de precio cerrado (`COMBO`):** ya está en RF-14, pero obliga a llevar todo y no aprovecha lo que el cliente ya eligió.
- **Sin sugerencias automáticas:** el Dueño arma los combos a mano con el simulador. Es más barato y se puede hacer primero (T-PC5-01) y dejar RF-85 (a) para después.
