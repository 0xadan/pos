# Propuesta 0127 — Cuotas con el Point: que se cobren las que se eligieron en la caja

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto I58
- Sección del documento maestro: RF-53, RN-08, RN-14, RN-21, RN-26, CU-01 (Alternativo A), CU-05, un CP nuevo
- Decisión técnica: un ADR nuevo al programarla (extiende el 0034)

## Motivo
Al cobrar con el Point, la caja deja elegir las cuotas y suma el recargo del local. Pero a la terminal le manda **solo el monto**: la cantidad de cuotas no viaja, y al terminar nadie compara. Pueden pasar dos cosas:

- **El cliente paga de más.** En la caja se eligen 3 cuotas con 12 % de recargo; una compra de $10.000 pasa a $11.200. En la terminal se paga en 1 cuota. La venta se cierra igual, el ticket dice «Recargo tarjeta 3 cuotas» y el cliente pagó $1.200 por unas cuotas que no tuvo.
- **El local puede cobrar de menos.** En la caja se elige 1 cuota, sin recargo, y en la terminal se marcan 6. Si en la cuenta de Mercado Pago las cuotas las paga el local, el costo sale de su bolsillo.

El primer caso se reprodujo con pruebas; el segundo depende de la cuenta. No frena la instalación: el Point viene apagado. Hay que resolverlo **antes de prenderlo**.

## La decisión: ¿quién paga el costo de las cuotas?
Mercado Pago cobra por financiar. Para que la caja fije las cuotas, exige decirle quién paga ese costo:

| | A. Lo paga el local (recomendada) | B. Lo paga el cliente |
| :--- | :--- | :--- |
| Qué hace Mercado Pago | Le descuenta el costo al local. Al cliente no le suma interés. | Le suma el interés al cliente. Al local no le descuenta ese costo. |
| **Recargo del local** | **Sigue**: es la forma de recuperar ese costo. | **No se cobra con el Point**: el cliente pagaría dos veces. Queda solo para «A mano». |
| Compra de $10.000 en 3 cuotas, con recargo de 12 % | Al cliente se le cobran $11.200, en 3 cuotas sin otro interés | El local cobra $10.000 y el cliente paga además el interés de Mercado Pago |
| Ticket y factura | $11.200, con el recargo a la vista | $10.000. El interés no figura en el ticket ni en la factura del local |
| Quién cuida el número | El Dueño: si Mercado Pago sube el costo, hay que subir el recargo | Nadie: lo calcula Mercado Pago |
| Riesgo | Con el recargo corto, el local pierde la diferencia | La caja no puede decirle al cliente el total con interés |

Lo que **no** se puede hacer es sumar el recargo del local y además hacerle pagar el interés al cliente.

**Cuidado con el porcentaje (opción A).** El costo se descuenta sobre lo cobrado, que ya incluye el recargo. Con un costo inventado de 12 %: de $11.200 descuentan $1.344 y quedan $9.856, no $10.000. Para que queden $10.000 el recargo tendría que ser 13,64 %. La comisión normal de la tarjeta va aparte. Los porcentajes reales están en la cuenta de Mercado Pago.

**Recomendación: A.** El cliente ve en la caja el precio final, el recargo figura en el ticket y la factura, y vale la misma tabla para el Point y para «A mano», como ya dice RF-53. Si el Dueño prefiere no ocuparse de los porcentajes, conviene B. Los textos de abajo son los de A; al final está lo que cambia con B.

## Cómo funcionaría
1. **Con 2 cuotas o más**, la caja manda a la terminal la cantidad y que el costo lo paga el local. La terminal acepta solo crédito y normalmente saltea la pregunta de las cuotas. Si la tarjeta no admite esa cantidad, Mercado Pago igual muestra la pantalla para elegir otra: por eso hace falta el punto 3.
2. **Con 1 cuota** no se manda nada nuevo. Mercado Pago solo permite fijar las cuotas si se acepta únicamente crédito, y eso dejaría afuera al débito. La espera avisa que tiene que ser en 1 cuota.
3. **Al terminar se compara** lo elegido con lo que informó Mercado Pago. Si no coincide, la venta **se confirma igual**, porque la plata ya entró, pero la caja avisa y queda en la auditoría. El débito cuenta como 1 cuota. Si Mercado Pago no informa las cuotas, no se compara y se guardan las elegidas, como hoy.
4. **No se devuelve ni se cobra nada solo.** El ticket y la factura siguen siendo por lo cobrado de verdad. Si el cliente pagó un recargo de más, el Dueño decide: puede devolverlo desde Mercado Pago y corregir la factura con una Nota de Crédito por esa parte (RF-38).
5. **Si Mercado Pago rechaza el pedido**, por ejemplo porque el local no tiene ese plan, no se cobra: el ticket vuelve a la caja y se elige otra cantidad u otro medio.

## Cambio en RF-53
**Texto actual:**

> Puerto `TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`) con adaptadores: **Manual** (PC-1; sirve para cualquier terminal) y **MP Point** por API de Orders (PC-2). El recargo por cantidad de cuotas lo fija el Dueño en Configuración (tabla cuotas → recargo, guardada en `recargos_cuotas.json`, con PIN y auditado) y rige para las dos; la caja ofrece las cuotas de la tabla y el backend rechaza otras o un recargo distinto. Mientras el Dueño no cargue la tabla, el recargo se indica en cada cobro.

**Texto propuesto:** el mismo, y a continuación:

> Con MP Point, si se eligen 2 cuotas o más, la orden lleva esa cantidad, acepta solo crédito e indica que el costo de financiación lo paga el **local**, que lo recupera con su recargo; nunca se cobra el recargo del local junto con el interés de Mercado Pago al cliente. Con 1 cuota no se fija nada, para seguir aceptando débito. Al aprobarse el pago se comparan las cuotas elegidas con las informadas (el débito cuenta como 1): si difieren, la venta se confirma igual por el monto cobrado, la caja lo avisa y queda auditado. No se devuelve ni se cobra la diferencia sola.

## Cambio en RN-08
**Texto actual (final de la regla):** «El recargo por cuotas de tarjeta es un recargo.»

**Texto propuesto:** «El recargo por cuotas de tarjeta es un recargo; se calcula por las cuotas elegidas en la caja y no cambia si en la terminal se pagó en otra cantidad (RF-53).»

## Cambio en RN-14
**Texto actual:**

> * **RN-14 (Terminal sin respuesta):** Ante timeout se ejecuta `Consultar`; nunca se reintenta un cobro sin consultar. Si la terminal no responde, se pasa a carga manual con el monto completo.

**Texto propuesto:** el mismo, y a continuación: «Repetir el pedido para recuperar la orden (CP-22) manda las mismas cuotas y el mismo dato de quién paga el costo que el pedido original.»

## Cambio en RN-21
**Texto actual:** no hay una fila para esto. La más cercana es:

> | Confirmar a mano un cobro digital o tarjeta manual (RF-53, RF-77) | Solo si el operador es Cajero | Sí |

**Texto propuesto:** agregar debajo:

> | Cobro con Point pagado en otra cantidad de cuotas que la elegida (`CUOTAS_DISTINTAS`; lo anota el sistema, con la venta, las cuotas elegidas, las pagadas y el recargo cobrado) | No | Sí |

## Cambio en RN-26
**Texto actual (primer punto):**

> - El Dueño carga la comisión de cada cuenta de cobro por medio (Transferencia, QR, Tarjeta) en **puntos básicos** (por ejemplo, 0,99 % = 99). Para Tarjeta se puede cargar una comisión distinta por cantidad de cuotas; sin fila para esas cuotas, se usa la de 1 pago. Efectivo y Fiado no tienen comisión.

**Texto propuesto:** el mismo, y a continuación: «Con MP Point, la comisión de 2 cuotas o más incluye el costo de financiación que paga el local (RF-53).»

Sin esa carga, la ganancia de las ventas en cuotas aparece más alta de lo que es.

## Cambio en CU-01, Alternativo A
**Texto actual:** «* **Alternativo A (Point):** igual, con `type: point` y la orden asignada a la terminal en modo PDV.»

**Texto propuesto:** «* **Alternativo A (Point):** igual, con `type: point`, la orden asignada a la terminal en modo PDV y las cuotas elegidas (RF-53).»

## Cambio en CU-05
**Texto actual (pasos 2 y 4):**

> 2. Se crea un `INTENTO_COBRO` y `Cobrar(monto, id_intento)` envía el monto a la terminal.

> 4. Aprobado → se guardan marca, últimos 4, cuotas, lote, cupón y autorización; se confirma la venta.

**Texto propuesto:**

> 2. Se crea un `INTENTO_COBRO` y `Cobrar(monto, cuotas, id_intento)` envía el monto a la terminal y, con 2 cuotas o más, también las cuotas.

> 4. Aprobado → se guardan marca, últimos 4, cuotas pagadas, lote, cupón y autorización; se confirma la venta. Si las cuotas pagadas no son las elegidas, la caja avisa y queda auditado (RN-21).

**Agregar como alternativo:** «* **Alternativo (cuotas no aceptadas):** si Mercado Pago rechaza la orden, no se cobra: el ticket vuelve a la caja sin recargo y se elige otra cantidad u otro medio.»

## Prueba nueva (el número CP se asigna al aplicarla; se suma a la fila OBJ-02 de 8.2)
> | **CP-NN** | Cuotas con el Point | Ticket de $10.000; 3 cuotas con 12 %; terminal falsa | El pedido lleva $11.200, 3 cuotas, solo crédito y costo a cargo del local. Si se paga en 3, no hay aviso. Si se paga en 1, la venta se confirma por $11.200, el pago guarda 1 cuota, la caja avisa y hay una sola fila `CUOTAS_DISTINTAS`, aunque la respuesta llegue dos veces. Con 1 cuota elegida, el pedido no fija cuotas y el débito no genera aviso. | Borde |

## Qué se ve en la pantalla
El dibujo se hace después de la aprobación.

- **Espera del Point:** en grande, junto al monto, «Tiene que ser en 3 cuotas» o «Tiene que ser en 1 cuota». Hoy la cantidad aparece en letra chica, al lado del nombre de la terminal.
- **Caja, después de cobrar:** si no coincidió, un aviso que queda hasta cerrarlo y no frena la venta siguiente: «Ticket 1.271: se eligieron 3 cuotas y se pagó en 1. Se cobró un recargo de $1.200.» Al revés: «Se eligió 1 cuota y se pagó en 6. Revisá el costo en Mercado Pago.»
- **Configuración › Cuentas de cobro › Opciones y cuotas:** en «Recargo por cuotas», una línea: «Con el Point, el costo de las cuotas lo paga el local. El recargo tiene que cubrirlo.»
- **Auditoría:** el texto «Cuotas distintas a las elegidas».

## Impacto
- **Código (backend):** el pedido a la terminal (`pagos/adaptadores/mercadopago/point.go`) suma `config.payment_method` con `default_type: "credit_card"`, `default_installments` e `installments_cost: "seller"` desde 2 cuotas. Las cuotas ya llegan hasta ese archivo; ahí se pierden. La comparación va en `cobradoPoint` (`pos/servicio/cobro_point.go`), con la auditoría en la misma transacción, también en un cobro en partes. La respuesta y el WebSocket suman las cuotas pagadas.
- **Terminal falsa:** hoy devuelve siempre las cuotas pedidas y por eso las pruebas no veían el problema. Tiene que poder devolver otras.
- **Migraciones:** ninguna. Las cuotas elegidas ya se guardan en el intento y las pagadas, en el pago.
- **Pantallas:** `EsperaPoint.svelte`, el aviso en la caja, `RecargosCuotas.svelte` y `auditoriaVista.ts`.
- **Pruebas:** el cuerpo del pedido con 1 y con 3 cuotas (`httptest`); la repetición del pedido con el mismo contenido; cuotas iguales, distintas, débito y sin informar; aviso único; Vitest de la espera y del aviso; una e2e con la terminal falsa.
- **[Persona], antes de prender el Point:** pedirle a Mercado Pago que habilite la preconfiguración de cuotas, activar el plan de cuotas a cargo del local, cargar los recargos y las comisiones, y hacer un cobro real en 3 cuotas y otro con débito.
- **No cambia:** «A mano» (el cajero escribe las cuotas del cupón), el QR, ni las ventas ya hechas.

## Riesgos
- **Depende de Mercado Pago.** Según su documentación, fijar las cuotas lo habilita su equipo comercial. No dice qué pasa si falta el plan o el monto no llega al mínimo. Nada de esto se probó con una terminal real.
- **El recargo puede quedar corto** si Mercado Pago cambia el costo. El sistema no lo consulta ni lo avisa.
- **Con 1 cuota se puede marcar otra cantidad en la terminal.** No se impide; se avisa después.
- **Cobrar distinto con tarjeta que en efectivo** puede tener límites legales o del contrato con Mercado Pago. No es nuevo, pero conviene consultarlo con el contador antes de prender el Point.

## Alternativas
- **B. Lo paga el cliente.** La orden lleva `installments_cost: "buyer"` y el recargo con el Point es siempre 0, aunque la tabla diga otra cosa. En RF-53 cambia «rige para las dos» por «rige solo para Manual», y no se tocan RN-08 ni RN-26. En la caja, al elegir el Point: «Sin recargo del local. El interés lo suma Mercado Pago». Hay que probar si la terminal le muestra el total con interés al cliente antes de pagar.
- **C. Solo avisar.** No mandar las cuotas; pedir en grande que se marquen en la terminal y avisar si no coinciden. No necesita habilitación, pero el error sigue siendo fácil y se ve tarde. Es el plan de respaldo si Mercado Pago no habilita la función; ahí también hay que saber quién paga el costo en la cuenta.
- **D. Una sola cuota con el Point.** Sin nada que habilitar, pero las cuotas quedan solo para «A mano».
- **E. Un botón «Débito» aparte de «1 cuota».** Permitiría fijar también la de 1 cuota, a cambio de un paso más en los cobros más comunes. Se puede sumar después.
- **F. No confirmar la venta si las cuotas no coinciden.** Descartada: la plata ya entró y el ticket quedaría trabado con el cliente adelante.

## Recomendación
Aprobar la **opción A**, con el aviso si las cuotas no coinciden. No prender el Point hasta tener la habilitación de Mercado Pago y las dos pruebas reales; si no la dan, pasar a la C.

## Preguntas para el Dueño
1. ¿Quién paga el costo de las cuotas con el Point: el local, y lo recupera con su recargo (A, recomendada), o el cliente, y entonces no hay recargo del local (B)?
2. Con 1 cuota, ¿alcanza con avisar si en la terminal se marcó otra cantidad (recomendado), o preferís un botón «Débito» aparte?

## Queda afuera
- Devolver el recargo de más con un botón.
- Consultar en Mercado Pago el costo de las cuotas o proponer el recargo.

Fuente: documentación de Mercado Pago, «Integrar el procesamiento de pagos» (`https://www.mercadopago.com.ar/developers/es/docs/mp-point/payment-processing`), leída el 2026-12-25.

## Respuesta del Dueño (2026-12-25)

Se aprobó la opción A: el costo de las cuotas lo paga el local y el recargo lo recupera; aviso si las cuotas no coinciden. El Point no se prende hasta la habilitación de Mercado Pago y las pruebas [Persona] (2026-12-25).
