# Propuesta 0129 — Botón «Se acabó» para armar el pedido durante el día

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D21
- Sección del documento maestro: RF-18, RF-30, 7.2, HU-14, sección 11 (Búsqueda, Reposición) y un CP nuevo
- Decisión técnica: necesita un ADR corto (tabla nueva y cuándo se va la marca)

## Motivo
Un cliente pide yerba y no queda. Hoy eso se puede escribir en una nota, y después hay que pasarlo a mano al pedido. En el apuro, se olvida.

La lista de Reposición no alcanza para darse cuenta, porque sale de dos cosas:

- **Lo que se vendió** en los días elegidos (la pantalla arranca en 30). Un producto que se terminó ayer todavía aparece, pero en el lugar que le toca por sus ventas y sin ninguna señal de que no queda. Uno que falta hace más de 30 días ya no aparece.
- **El stock**, solo si el control está prendido y el producto tiene «Avisar con». Viene apagado.

La propuesta: un botón **«Se acabó»** donde uno ya está mirando el producto. Un toque, y queda primero en Reposición con «Anotado hoy». Cuando se carga la compra, se va solo.

No traba ninguna venta y no es urgente. Sirve cuando los pedidos y las compras se cargan en el sistema: sin compras cargadas, las marcas solo se van a mano o al vencer.

Comprobado en el código (4ef0dce7): `ListarReposicion` (`catalogo/adaptadores/sqlite/reposicion.go`) trae lo vendido y, con el stock global prendido, lo que está en su mínimo. No hay ningún dato de «faltante». La ruta de reposición es solo del Dueño; la búsqueda y el consultor también los usa el Cajero.

## Cómo funciona
1. En la búsqueda o en la consulta de precio se toca «Se acabó». No pide PIN, motivo ni cantidad, y el ticket no cambia. Lo puede tocar también un Cajero, con o sin turno abierto y sin internet.
2. El producto queda anotado una sola vez, con quién y cuándo. El botón pasa a decir «Anotado» y, si fue un error, ahí mismo se quita.
3. En Reposición aparece primero, aunque no se haya vendido.
4. Se va cuando pasa lo primero de esto:
   - se carga una compra (a mano o con la boleta) que tiene ese producto. Si esa compra se anula, vuelve;
   - alguien lo quita;
   - pasan 30 días.
5. Si se vuelve a acabar, se anota de nuevo.

**Qué no hace:** no pone el stock en cero, no impide vender el producto si aparece uno y no manda ningún pedido. En un grupo de precio marca solo ese producto (se acabó el de frutilla, no todos los yogures).

**Qué no se puede anotar:** los genéricos de precio libre (Pan, Verdulería), que tampoco se pueden poner en un pedido, y lo que no está en el catálogo, que sigue yendo por nota (RF-91).

## Cambio en RF-18
**Texto actual:** «La reposición muestra el total estimado por proveedor y avisa si no llega a su pedido mínimo; primero va lo que se está por terminar.»

**Texto propuesto:** «La reposición muestra el total estimado por proveedor y avisa si no llega a su pedido mínimo; primero va **lo anotado con «Se acabó» y después** lo que se está por terminar.»

**Se agrega al final** (después de «Sin «Avisar con», la lista no marca el producto como bajo.»):

> **«Se acabó»**, en la búsqueda y en la consulta de precio, anota que un producto falta: entra en la lista aunque no se haya vendido ni controle stock, con quién lo anotó y cuándo. Lo puede anotar o quitar cualquier operador, sin PIN, con o sin turno y sin internet; no cambia el stock ni impide venderlo. La cantidad sugerida es la de siempre y, si no hay ninguna, un pack (o una unidad, o un kilo). La marca es una por producto y se va al cargar una compra que lo incluye (si esa compra se anula, vuelve), al quitarla o a los 30 días. No vale para los genéricos de precio libre. Si el proveedor ya tiene un pedido en borrador, la lista avisa cuántos anotados le faltan; no se agregan solos.

## Cambio en RF-30
**Texto actual:** «Consultor de precios (`V`) sin sumar al ticket. Muestra además el stock (si el producto lo controla), el grupo de precio y la oferta vigente; nunca el costo.»

**Texto propuesto:** «Consultor de precios (`V`) sin sumar al ticket. Muestra además el stock (si el producto lo controla), el grupo de precio y la oferta vigente; nunca el costo. **Desde ahí se puede anotar «Se acabó» (RF-18).**»

## Cambio en 7.2 (modelo de datos)
**Texto actual** (en la lista de «Registros», las tablas que nunca se borran): «`MOVIMIENTO_STOCK`, `OUTBOX`, `LOG_AUDITORIA`, `NOTA_TURNO`, `OFERTA_AVISO`».

**Texto propuesto:** «`MOVIMIENTO_STOCK`, `OUTBOX`, `LOG_AUDITORIA`, `NOTA_TURNO`, **`FALTANTE_ANOTADO`,** `OFERTA_AVISO`».

Se agregan al diagrama las relaciones y la tabla:

```
    PRODUCTO ||--o{ FALTANTE_ANOTADO : se_acabo
    USUARIO ||--o{ FALTANTE_ANOTADO : anota

    FALTANTE_ANOTADO {
        int id PK
        int producto_id FK
        int usuario_id FK "quien lo anotó"
        int quitado_por FK "NULL si nadie lo quitó"
        datetime quitado_en
        datetime created_at
    }
```

Que la marca siga vigente se calcula: no está quitada, no pasaron 30 días y no hay una compra sin anular, cargada después, con ese producto. No se suma una máquina de estados: 7.4 no cambia.

## Cambio en HU-14
**Texto actual:** hay tres escenarios (rotación, pedido y faltantes al recibir). Ninguno habla de un producto que se acabó. Se agregan al final:

```gherkin
  @PC-6
  Escenario: Anotar que un producto se acabó
    Dado que "Yerba 1kg" no controla stock y no se vendió en los últimos 30 días
    Cuando la busco en la caja y toco "Se acabó"
    Entonces el ticket en curso no cambia
    Y en Reposición "Yerba 1kg" aparece primera entre los productos de su proveedor con "Anotado hoy"

  @PC-6
  Escenario: La marca se va al cargar la compra
    Dado que "Yerba 1kg" está anotada con "Se acabó"
    Cuando cargo una compra con "Yerba 1kg"
    Entonces deja de estar anotada
    Y si anulo esa compra vuelve a estarlo
```

## Cambio en la sección 11 (pantallas)
**Texto actual:**

> | Búsqueda de artículos | Resultados por nombre/código, stock (`Alt+S`) si está activo | PC-1 |

> | Reposición y proveedores | Lista sugerida, agenda, pedidos por proveedor con envío `wa.me` | PC-6 |

**Texto propuesto:**

> | Búsqueda de artículos | Resultados por nombre/código, stock (`Alt+S`) si está activo, **«Se acabó» (PC-6)** | PC-1 |

> | Reposición y proveedores | Lista sugerida **con lo anotado primero**, agenda, pedidos por proveedor con envío `wa.me` | PC-6 |

## Prueba nueva en la sección 8.1
**Texto actual:** no existe. **Se agrega** con el siguiente número libre (otras propuestas pendientes también suman casos) y se suma a la fila OBJ-05 de 8.2:

> | **CP-NN** | Producto anotado con «Se acabó» (RF-18) | Un producto sin ventas ni stock, uno con ventas y un genérico; stock global apagado | Los dos primeros quedan primeros en su proveedor; el que no tiene ventas sugiere un pack. Tocar dos veces deja una sola marca. Cargar la compra la saca, anularla la devuelve y a los 30 días vence. El genérico no se puede anotar. Stock, precios y ticket, iguales. | Positivo / Negativo |

## Qué se ve y dónde
El dibujo se hace después de la aprobación.

- **Búsqueda de la caja:** un botón chico «Se acabó» en cada renglón, al lado del precio. Tiene que estar en el renglón y no abajo: con el mouse, tocar un renglón ya lo agrega al ticket, así que no hay forma de elegirlo antes. El botón no agrega nada ni saca el cursor de Buscar. No aparece en los genéricos.
- **Consulta de precio (`V`):** «Se acabó» abajo, junto a «Cerrar» y «Agregar al ticket».
- **Ya anotado:** en los dos lugares dice «Anotado hoy» (o «Anotado el 24/12») y ofrece «Quitar».
- **Reposición:** los proveedores con algo anotado van primero, con «2 anotados»; «Sin proveedor» también sube si tiene alguno. Dentro del proveedor, los anotados van arriba, con «Anotado hoy · Marta» debajo del nombre y «Quitar».
- **Reposición, con un borrador ya armado:** «2 anotados no están en el borrador.», al lado de «Editar el pedido». Se agregan a mano ahí adentro.
- **Reposición vacía o sin ventas:** si hay anotados, se muestran igual.
- **Hoy, tarjeta de lo que falta reponer:** los anotados primero.

No se suma una tecla: en Búsqueda las letras escriben, y la acción no es de cada venta. La sección 5 no cambia.

## Impacto
- **Requisitos / CP:** RF-18, RF-30, HU-14 y un CP nuevo. RN-05 (stock opcional), RN-21 y RN-24 no cambian: la marca guarda quién y cuándo, y no necesita auditoría aparte.
- **Tareas del plan:** una tarea nueva. Primero la parte de Go y la API; después las pantallas, con el dibujo aprobado.
- **Migración:** una, con la tabla `faltante_anotado` (el número se reserva al programar; la última es la 0109). No toca datos existentes.
- **Código (backend, `catalogo`):** anotar, quitar y ver los anotados, con permiso para el Cajero; sumar los anotados a `ListarReposicion` y a la respuesta de `GET /api/reposicion`. `RegistrarCompra` y anular compra no se tocan, porque la vigencia se calcula.
- **Búsqueda:** los anotados se piden aparte, para no hacer más lenta la búsqueda (RNF-01).
- **Asistente de IA:** arma la reposición con la misma lista, así que también incluye los anotados. A Gemini no se le manda quién anotó.
- **Pantallas:** `PanelBusqueda`, `ModalConsultor`, `ReposicionLista` y la tarjeta de Hoy.
- **Pruebas:** de tabla para la vigencia (compra, compra anulada, quitar, 30 días) y la cantidad sugerida; de integración para la lista y los permisos; Vitest para el botón, que no agrega al ticket ni pierde el foco; y una prueba de caja que anota y sigue vendiendo.
- **Esfuerzo:** medio.

## Riesgos
- **Marcas viejas.** Si no se cargan las compras, la lista se llenaría de avisos. Por eso vencen a los 30 días y se pueden quitar.
- **Una marca que vence y el producto sigue faltando.** Desaparece sin aviso; hay que anotarlo otra vez.
- **Compra incompleta.** Si se pidieron 24 y llegaron 6, la marca se va igual. Lo que faltó se ve en el pedido contra lo recibido (RF-90).
- **Boleta cargada tarde.** Si la mercadería llegó a la mañana, se acabó a la tarde y la boleta se carga a la noche, la marca se va aunque falte. Es raro y se anota de nuevo.
- **Pedir dos veces.** Entre que se manda el pedido y llega, el producto sigue anotado. Ya pasa hoy con todo lo de la lista: Reposición no descuenta lo pedido. Esta propuesta no lo cambia.
- **Tocarlo sin querer** al buscar. No afecta la venta y se quita ahí mismo.

## Alternativas
- **Dejarlo como está,** con notas. Funciona, pero hay que pasar cada nota a mano al pedido.
- **Prender el stock y cargar «Avisar con».** Es más exacto y ya existe, pero exige contar la mercadería y cargar todas las compras.
- **Agregarlo directo al borrador del proveedor.** Falla si el producto no tiene proveedor, y un Cajero estaría cambiando un pedido del Dueño.
- **Marcas sin vencimiento.** Más simple, pero es justo el riesgo de la lista llena.
- **Que se vaya al mandar el pedido.** Evita pedir dos veces, pero si el proveedor no lo trae, se pierde el aviso.

## Recomendación
Aprobarla como está, y programarla cuando los pedidos ya se hagan desde el sistema.

**Para decidir:**
1. ¿Está bien que la marca venza a los 30 días? Recomendado: sí.
2. ¿Los cajeros también pueden anotar y quitar, sin PIN? Recomendado: sí; son los que escuchan al cliente, y queda quién fue.
3. Si ya hay un pedido en borrador, ¿alcanza con que avise, sin agregar solo? Recomendado: sí; el pedido lo arma el Dueño.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las tres opciones recomendadas: vence a los 30 días, cajeros pueden anotar y quitar sin PIN, y con pedido en borrador solo avisa (2026-12-25).
