# ofertas

Qué ofertas hay, si dejan ganancia, cuáles rigen y qué ideas sugiere el sistema. Leelo si vas a tocar cómo se crea,
se controla o se termina una oferta. Cómo entra el descuento en el ticket **no está acá**: lo hace `pos`, en
[El ticket](pos-ticket.md). El recorrido con la pantalla está en [Ofertas](../flujos/ofertas.md), y las tablas, en
[Datos](../datos/ofertas-carteles-etiquetas.md).

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| Crear, editar, activar o terminar; el margen mínimo; las ideas de combos; el texto para WhatsApp | Este |
| El sorteo con cupones (pestaña «Sorteos»): números, cupón, ganador y retiro | [ofertas: sorteo](ofertas-sorteos.md) |
| Los carteles: qué dicen, la cola, los modelos, el aviso de sacarlos | [Carteles](ofertas-carteles.md) |
| Cuánto se descuenta en un ticket | [pos: el ticket](pos-ticket.md) |
| La oferta por categoría: quién participa, cuándo sale, «Sumarlo» | [Oferta por categoría](ofertas-categoria.md) |
| La oferta por monto: qué renglón recibe, el aviso «Le faltan…», la devolución | [Oferta por monto](ofertas-monto.md) |

Tres palabras que se repiten:

- **Piso de margen:** la ganancia mínima, sobre el costo, que tiene que dejar una oferta. Está en
  `oferta_margen_minimo_pb` (`config/features.json`) y cada oferta guarda el suyo.
- **Costo estimado:** si un producto no tiene costo real, se calcula uno desde el precio y su margen o, si no tiene, el de
  su categoría.
- **Vigente:** activa, dentro de las fechas y en un día de la semana elegido. Activa sola no alcanza.

## Servicios principales

Hay un solo `Servicio` (`ofertas/servicio/`), repartido por tema. Las rutas cortas cuelgan de `backend/internal/`.

- `ofertas.go`: alta, edición, activar, terminar, simular y alertas. El alta con `clave_solicitud` (`alta_clave.go`; opcional en la PC, obligatoria en el celular) devuelve, si se repite, la oferta ya creada, sin volver a pasar por el piso ni auditar; con otros datos, 409 `clave_repetida`. Un alta rechazada no gasta la clave.
- `caja.go`: lo que lee `pos`.
- `combos.go`: ideas de combos y cómo le fue a una oferta. `borrador_productos.go` y `borrador_asistente.go`: borradores
  que no arma el Dueño a mano.
- `participantes.go`: la oferta por categoría (quién participa, cuándo sale, «Sumarlo»); ver [Oferta por categoría](ofertas-categoria.md).
- `publicacion.go`, `pieza.go` y `diseno.go`: el texto y los datos para anunciar.
- `carteles.go`, `cola_cartel.go`, `cartel_colgado.go` y `modelos_fijos.go`: [Carteles](ofertas-carteles.md).

### El control del margen

`Evaluar` (`ofertas/dominio/piso.go`) hace la cuenta sobre lo mínimo que se vende con la oferta: una unidad, las N de
una por cantidad, o el conjunto de un combo. De ahí salen el margen, el descuento máximo seguro y «cuántas ventas más
necesitás para ganar lo mismo». El simulador de la pantalla y el control al guardar usan la **misma** función.

Si queda por debajo del piso, `autorizarPiso` la rechaza con `bajo_piso` y dice el precio mínimo seguro (o el descuento
máximo, en una venta cruzada). El Dueño puede insistir con su PIN (o sin escribirlo, si ya está verificado), y queda en
la auditoría como `OFERTA_BAJO_PISO`. Vale también para un borrador, y se vuelve a controlar al activarlo, porque el
costo pudo subir en el medio.

Si el costo de un producto pasa el precio de la oferta, **se apaga sola** (RN-25, T-NUE-157, [ADR 0153](../../decisiones/0153-oferta-apagada-tabla-y-aviso-de-costo.md)). Lo cuenta `BajoCosto` (`ofertas/dominio/apagado.go`): precio menor que costo, sin comisión y solo con costo real cargado. `catalogo` avisa una sola vez, al final de la transacción que cambió el costo, y `RevisarCostos` (`ofertas/servicio/apagado.go`) la apaga.

- Queda una fila abierta en `oferta_apagada`. La oferta sigue `ACTIVA`: `VigentesParaCaja` no la trae, y Ofertas la muestra como «Apagada sola: bajo el costo».
- Lo que ya estaba en un ticket no cambia; una unidad nueva no toma la oferta.
- Se prende al guardar la corrección o al activarla. Sin ventas, cuenta el piso de siempre; con ventas, bajo el costo pide PIN. Si el costo baja solo, sigue apagada.
- El PIN con que se guarda una oferta por debajo del piso aprueba **el costo de ese día**, real o estimado (`oferta_costo_autorizado`). `BajoCostoSinAutorizar` (`ofertas/dominio/apagado_autorizado.go`) no cuenta un costo igual o más bajo que ese; con uno más alto que pasa el precio, se apaga como las demás. Combo y cruzada se comparan por el conjunto. Una vez apagada pierde la autorización: prenderla bajo el costo pide PIN, aunque el costo haya vuelto al aprobado.
- Al arrancar, `RevisarTodas` guarda el apagado de las que ya estaban bajo el costo. Si falla, se registra y el servidor arranca igual.

**La escalera** (T-NUE-158, [ADR 0154](../../decisiones/0154-oferta-por-escalera-en-ajuste-y-unidad-a-unidad.md)) mira cada escalón por unidad (`EscalonEvaluado`). El piso se controla en cada uno: uno por debajo pide PIN, igual que la oferta sola, y queda en `OFERTA_BAJO_PISO` con los escalones. En un grupo de precio usa el **mayor costo** y el **menor precio normal** de sus productos (RN-31). La evaluación general es la del escalón más barato, y cumple el piso solo si cumplen todos. Un escalón bajo el costo apaga la escalera entera (`BajoCosto` mira el más barato), y el cartel lo anuncia una sola vez.

### Qué valida cada tipo

`Validar` (`ofertas/dominio/oferta.go`) es la lista completa. Lo que más sorprende:

- Un producto de precio libre no entra en ninguna, porque no tiene precio del cual descontar.
- Uno por peso entra solo en una de precio (por kilo) o en una cruzada.
- Una de todo un grupo de precio puede ser de precio, por cantidad o escalera, nada más.
- Una por categoría (`CATEGORIA`) no lleva productos ni precios: lleva `categoria_id` y un porcentaje de 0,01 % a 99,99 %. Quién entra lo decide el piso por producto, no `Validar` ([Oferta por categoría](ofertas-categoria.md)).
- Una escalera tiene de 1 a 3 escalones: cantidades de 2 a 100.000, cada una mayor que la anterior, y precios mayores que
  $0 y cada vez más bajos. Un producto por peso o de precio libre no entra. Un pack sí se guarda, pero en la caja sus
  unidades no cuentan. «Menor al precio normal» se mira aparte (`ValidarContraPrecioNormal`): en el alta, en la edición sin
  ventas, al simular y al activar, no en `Validar`, que también corre con ventas.

### Ofertas de grupo

Guarda un renglón por cada producto del grupo, pero para el margen, el cartel y el anuncio cuenta como uno solo, con el
nombre del grupo (`ComoUno`, `ofertas/dominio/grupo.go`). En la caja, por cantidad, los productos se mezclan: dos sabores
distintos completan un «llevá 2». Los renglones se mantienen solos en la base, no en este módulo
([detalle](../datos/ofertas-carteles-etiquetas.md)).

### Las ideas de combos

`SugerenciasDe` mira qué productos se vendieron juntos en los últimos días y propone un descuento: la mitad del máximo
seguro, un cuarto si el costo es estimado, y nunca más de la mitad del precio del producto que se regala o rebaja. Si se
acepta como combo, el precio se redondea al múltiplo y puede variar un poco. No usa IA ni internet.

Al aceptar, la pantalla manda qué productos, el tipo de oferta y el período mirado, **nunca importes**. El servidor
rehace la cuenta con las ventas y los costos de ese momento, y guarda un borrador. La IA puede ponerle un título más
lindo; si está apagada o falla, el título es la frase de la idea («A + B: llevá los dos y ahorrá») y sigue igual.

Cuántas ventas hacen falta y cuántas ideas se muestran está en `config/combos.json`.

## Puertos y adaptadores

Los adaptadores son internos: no sale nada a la red desde acá. Los «falsos» están en las pruebas.

| Puerto | Para qué | Adaptador real |
| :--- | :--- | :--- |
| `Repositorio` y los `Repositorio…` de carteles y diseños | La base | `ofertas/adaptadores/sqlite/` |
| `Catalogo`, `FotosProductos`, `ModelosCartel` | Precio, costo, grupo, foto y modelos subidos | `ofertas/adaptadores/catalogo/` |
| `Ventas` | Qué se vendió y con qué resultado | `ofertas/adaptadores/ventas/` |
| `AutorizadorPIN` | El PIN del Dueño | `ofertas/adaptadores/usuarios/` |
| `ImpresoraCarteles` | Imprimir | `ofertas/adaptadores/impresora/`, sobre [hardware](hardware.md) |
| `Redactor` | El título de un combo | `backend/internal/compras_ia/`, opcional |

`Ventas`, `Catalogo` y el PIN tienen partes opcionales: si el adaptador no las ofrece, el servidor arranca igual y esa
parte falta: un dato que no se muestra, o una oferta de grupo que no se puede crear. Un método
nuevo que «no anda» puede ser un adaptador que no lo implementa.

## Tablas propias

`grep '| ofertas |' docs/sistema/generado/tablas.md`. Los modelos de cartel que sube el Dueño (`modelo_cartel`) son de
`catalogo`.

Los escalones de una escalera van en `oferta_escalon` (hasta 3, desde 2 unidades, por unidad; migración 0148). Al editar una sin ventas se borran y se vuelven a insertar.

El apagado bajo el costo vive en `oferta_apagada` (una fila por cada vez que se apagó, migración 0147) y en `oferta.bajo_piso_autorizada`, que marca la oferta guardada con PIN por debajo del piso. Los costos que aprobó ese PIN, por producto, van en `oferta_costo_autorizado` (migración 0153).

Los participantes de una oferta por categoría van en `oferta_participante`, de solo agregado, con la vista `oferta_participante_vigente` (migración 0149; `oferta.categoria_id` y `oferta.salidas_vistas_id`). Detalle en [Oferta por categoría](ofertas-categoria.md#tablas).

## Rutas

Todas las propias son solo del Dueño: `grep '| ofertas |' docs/sistema/generado/rutas.md`. Lo que usa el Cajero, el aviso
de venta cruzada, está en las rutas de `pos` (`/api/caja/ofertas/aviso`).

## Eventos

Ninguno, ni de la cola ni por WebSocket. Un ticket abierto toma una oferta nueva recién en su próximo cambio.

## Quién depende de él

- `pos`, por `pos/adaptadores/ofertas/`: `VigentesParaCaja` para lo que entra, `ParaCaja` para lo que ya estaba puesto y
  las devoluciones, y `MarcarAviso` cuando se ofrece en la caja.
- `catalogo`, por `catalogo/adaptadores/ofertas/`: muestra la oferta en la ficha del producto, y recibe de `ofertas` el aviso de cambio de costo (`AlCambiarPrecios`) para revisar el apagado.
- `compras_ia`: el asistente las consulta y deja borradores.

## Reglas que no se rompen

`.claude/rules/dinero.md` (centavos, redondeo, grupos) y `.claude/rules/consultas-externas.md` (qué recibe la IA). La caja
tiene que poder leer las ofertas **sin internet y sin IA**.

## Trampas

- **`ACTIVA` no quiere decir que rige.** Hay que mirar fechas y días. No repetir la cuenta: usar `VigentesParaCaja`.
- **Los días de la semana ya se eligen**, en «Días» de la ficha: todos, lunes a viernes, sábados y domingos, viernes a
  domingo, o un día suelto (`OPCIONES_DIAS`, `frontend/src/lib/ofertasVista.ts`). Otra combinación entra solo por la API
  (`dias_semana`, con 1 = lunes), y ahí un `PUT` sin ese campo la deja en todos los días. La cuenta es `RigeEn`
  (`ofertas/dominio/dias.go`), y la miran la caja, la lista, la balanza y «Cómo le fue»; el cartel y WhatsApp escriben
  los días. **No los mira `Solapadas`**: avisa que dos ofertas se pisan aunque sean de días distintos
  ([HALLAZGOS.md](../HALLAZGOS.md)).
- **Con ventas casi no se edita:** solo el título y acortar el final. Lo controla `modificarConVentas`; si hace falta otro
  precio, se termina y se hace una nueva.
- **Dos ofertas del mismo producto se pueden guardar.** La respuesta avisa con cuáles se pisa y la caja elige la que más
  le conviene al cliente. La excepción son los borradores automáticos (idea aceptada o asistente), que se rechazan para no
  duplicar.
- **Los borradores del asistente nunca pasan por debajo del piso**, ni con PIN.
- **Una apagada sigue `ACTIVA`.** «Ya lo saqué» cierra el aviso del cartel; no la prende ni la apaga. Para prenderla hay que guardarla corregida.
- **Con ventas, los escalones no se editan.** Igual que el precio: si hace falta otro, se termina y se hace una nueva. El escalón que alcanzó una venta no se guarda: se deduce de sus unidades (ADR 0154).
- **«Cómo le fue» de una escalera** (`tickets_por_escalon`) cuenta las unidades marcadas o ajustadas por la oferta, menos lo devuelto. Si otra oferta ganó el precio de esa unidad, igual cuenta en la escalera (desvío aceptado en T-NUE-158; ver `docs/ideas.md`).
- **Si un producto de la escalera pasa a pesable, precio libre o pack**, la caja deja de contarlo para la escalera (un pack nunca cuenta); lo ya cargado conserva su precio. La ficha no rechaza un pack: la escalera lo guarda.
- **Una por categoría no se apaga entera**: un producto bajo el costo sale de ella, y si no queda ninguno sigue vigente sin aplicar ([Oferta por categoría](ofertas-categoria.md#trampas)).
- **Terminar es definitivo** y no pide PIN.
- **El PIN se comprueba antes de abrir la transacción**: es lento a propósito, y adentro frenaría a toda la base.
- **El margen mínimo no se cambia desde Configuración**, y una oferta con ventas se queda con el que tenía.

## Pruebas que lo cuidan

En `backend/internal/ofertas/`: `ofertas/dominio/oferta_test.go`, `piso_test.go`, `grupo_test.go`, `kilo_test.go`,
`dias_test.go` y `combos_test.go`; `ofertas/servicio/ofertas_test.go`, `ofertas_carrera_test.go`, `alertas_test.go`,
`caja_test.go`, `combos_test.go`, `borrador_productos_test.go` y `publicacion_test.go`.

En `backend/cmd/server/`: `ofertas_test.go`, `combos_test.go` y `asistente_oferta_test.go`. En `frontend/e2e/`:
`ofertas.spec.ts`, `ofertas-kilo.spec.ts`, `combos.spec.ts`, `publicar.spec.ts` y `caja-ofertas.spec.ts`.

La escalera (CP-133, CP-143, RN-18, RN-25, RN-30, RN-31): `ofertas/dominio/escalera_test.go`, `pos/dominio/ofertas_escalera_test.go` y `ofertas_escalera_disputa_test.go`, `margen_ajuste_test.go`; `cmd/server/ofertas_escalera_test.go`, `migrations/oferta_escalera_test.go` (0148) y `compras_ia/adaptadores/herramientas/escalera_test.go`. En la pantalla, `frontend/src/lib/ofertasEscalera.test.ts`, `celular/lib/noAplican.test.ts` y `frontend/e2e/oferta-escalera.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un tipo de oferta nuevo | `ofertas/dominio/` (`oferta.go`, `piso.go`, `partes.go`), `pos/dominio/ofertas.go` y `ofertas_competencia.go`, el `CHECK` de la tabla (migración) y `frontend/src/components/ofertas/` |
| Una regla para guardar | `Validar`, o `armar` si necesita datos del catálogo |
| Cuánto descuenta una idea | `propuesto` (`ofertas/servicio/combos.go`) |
| Cuántas ideas y con qué mínimo | `config/combos.json`; un valor inválido usa los de fábrica y no frena el arranque |
| El texto para WhatsApp | `TextoMensaje` (`ofertas/dominio/publicacion.go`) |
| Por qué se decidió así | `docs/decisiones/0054-ofertas-en-la-linea.md`, `0060-combos-sugeridos-resultado-ofertas.md`, `0098-ofertas-que-se-pisan.md`, `0125-ofertas-por-kilo.md` y `0134-oferta-de-un-grupo-de-precio.md` |

## Borradores desde el celular (T-AND1-04, ADR 0147)

- `ofertas/servicio/borrador_celular.go`: el Dueño y el Encargado arman ofertas en borrador desde el celular. Solo se editan las de tipo PRECIO o CANTIDAD, sin grupo y con un solo producto.
- Alcance: el Encargado ve y toca solo las suyas (`armada_por_usuario_id`); lo ajeno da 404. El Dueño ve todos los borradores.
- Crear: `Estado=BORRADOR`. Editar y descartar revisan autor y estado otra vez dentro de la transacción, por si el Dueño la activó en el medio (409 `ya_no_es_borrador`).
- Bajo el piso de margen se rechaza siempre (409 `bajo_piso`, sin porcentaje). El celular no puede forzarlo.
- Activar y mandar siguen en la PC. Una oferta convertida en combo o de grupo se edita y descarta solo en la PC (409 `solo_en_pc`).
- Auditoría `OFERTA_BORRADOR` en la misma transacción, solo si opera un encargado.

## Copia para el celular (T-AND2-01, ADR 0148)

`GET /api/celular/copia/ofertas` (`ParaCopia` en `ofertas/servicio/caja.go`) da las ofertas vigentes con sus días y productos, sin margen ni quién la armó. El celular elige cuál rige con las mismas reglas que la caja (`frontend/src/celular/lib/copia.ts`). Las apagadas (RN-25) no van: `ParaCopia` las deja afuera.

Las escaleras y las de categoría no van en `ofertas`: el celular no las aplica sin sistema. Van aparte, en `no_aplican` (RF-95), solo con id, título, vigencia y días, para avisar que no rigen. `noAplicanDe` (`frontend/src/celular/lib/copia.ts`) las junta y `Vender` las muestra debajo del ticket. La ficha del producto en el celular muestra la escalera que rige: la lee del consultor de la caja (`/api/caja/consultor/{codigo}`), no de la copia.
