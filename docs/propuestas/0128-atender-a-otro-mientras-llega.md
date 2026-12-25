# Propuesta 0128 — Atender a otro mientras llega la transferencia

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D1
- Sección del documento maestro: RF-08, RF-80, CU-01 (Alternativo B), sección 5 (`F3`), HU-03 y un CP nuevo
- Decisión técnica: ninguna nueva; se apoya en el ADR 0113

## Motivo
El cliente dice «ya te transfiero» y la ventana de espera tapa la caja: mientras tanto no se puede escanear lo del siguiente.

Se puede salir, pero hay que saber cómo, porque la pantalla no lo explica. Hoy son unos 7 pasos:

1. Cancelar el cobro.
2. Mandar el ticket a espera con `F3` y atender al siguiente.
3. Cuando entra la plata, tocar «Retomar ese ticket» en el aviso.
4. Abrir de nuevo el cobro.
5. Elegir Transferencia.
6. Buscarla.
7. Confirmarla.

Con esta propuesta quedan 3: **«Atender a otro mientras llega»**, **«Retomar y cobrar»** y **confirmar**.

No se pierde plata hoy: el camino largo funciona. Es una mejora de comodidad para las horas con cola.

Comprobado en el código (4ef0dce7): la espera ofrece «Cancelar el cobro», «Revisar ahora» y «Ya pagó: cargar a mano» (`botonesDe`, `cobroQR.ts`), y el aviso solo retoma el ticket (`retomarDeAviso`, `operacionesCaja.svelte.ts`), sin abrir el cobro.

## Cómo funciona
**Al dejarlo en espera**
1. En la espera de la transferencia, la cajera toca «Atender a otro mientras llega» o aprieta `F3`.
2. El sistema cancela esa búsqueda y deja el ticket en espera, todo junto. La caja queda vacía, lista para escanear.
3. Un renglón confirma qué pasó. Si la cuenta tiene «Ver cobros» prendido: «Ticket en espera. Te avisamos cuando llegue la transferencia.» Si no: «Ticket en espera. Cuando te muestre la transferencia, retomalo con Q.»

**Cuando llega la plata**
1. Sale el aviso que ya existe: «Llegaron $8.500 por transferencia. Coincide con el ticket en espera de las 11:20.»
2. La cajera toca «Retomar y cobrar». Si estaba atendiendo a otro, el ticket de ese otro queda en espera, como hoy.
3. Se abre directo la lista de transferencias, buscando en la cuenta donde entró la plata.
4. Si hay una sola, viene marcada y se confirma con `Enter` o con el botón. Si hay varias iguales, hay que elegir.

**Nunca se cobra solo.** Siempre confirma una persona, como hoy.

**Casos especiales**
- **La transferencia ya apareció en la pantalla:** no se ofrece el botón y `F3` no hace nada. Lo que corresponde es confirmarla (o cancelar el cobro si no es de ese cliente).
- **Pago en partes:** se ofrece solo si la transferencia es por el total del ticket. Con otra parte ya cobrada el ticket no puede ir a espera, y con una parte pendiente el aviso no lo reconocería.
- **Falta un dato para cobrar** (el DNI, o confirmar un rubro), o el total ya no es el que llegó: el ticket se retoma igual y se abre la ventana de cobro de siempre, en Transferencia, para completarlo.
- **No se pudo dejar en espera después de cancelar:** el ticket queda abierto en la caja, con el motivo a la vista. No se pierde nada.
- **Sin internet:** el botón funciona. Al volver, se ofrecen las transferencias ya traídas; si no está, se puede cargar a mano como hoy.
- **El cobro de cuenta (`Alt+W`)** no cambia: no tiene un ticket para dejar en espera.

## Cambio en RF-08
**Texto actual:** «La búsqueda de la transferencia de un ticket que estuvo en espera llega hasta que se creó (RN-03).»

**Texto nuevo:** «La búsqueda de la transferencia de un ticket que estuvo en espera llega hasta que se creó (RN-03). **Mientras se espera una transferencia por el total del ticket y todavía no apareció ninguna, "Atender a otro mientras llega" (o `F3`) cancela la búsqueda y deja el ticket en espera en un solo paso, sin PIN.**»

## Cambio en RF-80
**Texto actual:** «Un cobro que coincide con un ticket en espera avisa a la caja («Llegaron $ 8.500: coincide con el ticket en espera de las 11:20») y queda A revisar (RN-23).»

**Texto nuevo:** «Un cobro que coincide con un ticket en espera avisa a la caja («Llegaron $ 8.500: coincide con el ticket en espera de las 11:20») y queda A revisar (RN-23). **Desde el aviso, "Retomar y cobrar" retoma ese ticket (el que esté abierto con productos queda en espera) y abre la búsqueda de la transferencia en la cuenta donde entró. Siempre confirma una persona. Si falta un dato o el total cambió, abre el cobro en Transferencia para completarlo.**»

## Cambio en CU-01, Alternativo B
**Texto actual:** «con 1 coincidencia no usada se ofrece confirmar; con 2+ se pide elegir; el nombre del pagador se muestra si MP lo informa.»

**Texto nuevo:** «con 1 coincidencia no usada se ofrece confirmar; con 2+ se pide elegir; el nombre del pagador se muestra si MP lo informa. **Si todavía no apareció ninguna, se puede atender a otro: el intento queda `Cancelado` y la venta, en espera (RF-08). Al retomarla se crea un intento nuevo.**»

## Cambio en la sección 5
**Texto actual:**

> | `F3` | Enviar ticket a espera | StarPOS |

**Texto nuevo:**

> | `F3` | Enviar ticket a espera **(también mientras se espera una transferencia que todavía no apareció, RF-08)** | StarPOS |

## Cambio en HU-03
**Texto actual:** los requisitos son «*(RF-02, RF-26, RF-30, RF-32, RN-21)*» y no hay ningún escenario con una transferencia.

**Texto nuevo:** se suman RF-08 y RF-80 a los requisitos y se agrega al final:
```gherkin
  @PC-2
  Escenario: Atender a otro mientras llega la transferencia
    Dado que espero una transferencia de $8.500 por el total del ticket y todavía no apareció
    Cuando toco "Atender a otro mientras llega"
    Entonces el ticket queda en espera, sin ningún pago, y puedo escanear lo del siguiente cliente

  @PC-2
  Escenario: Retomar y cobrar desde el aviso
    Dado que hay un ticket en espera de $8.500 y estoy atendiendo a otro cliente
    Y que entró una transferencia de $8.500 en una cuenta con "Ver cobros"
    Cuando toco "Retomar y cobrar" en el aviso
    Entonces el ticket del otro cliente queda en espera
    Y veo la transferencia encontrada, y la venta se cierra recién cuando la confirmo
```

## Prueba nueva en la sección de casos de prueba
**Texto actual:** no existe. **Se agrega** con el siguiente número libre al aplicarla (otras propuestas de esta tanda también suman casos) y se suma a la fila OBJ-02 de 8.2:

> | **CP-NN** | Atender a otro mientras llega (RF-08, RF-80) | Dos tickets de $8.500 dejados en espera desde la búsqueda; entra una sola transferencia de $8.500 | El aviso nombra los dos tickets y pide elegir cuál retomar. Al confirmar se cierra uno solo, con un pago y una factura; el otro sigue en espera y la transferencia usada no se puede volver a elegir. | Borde |

## Qué se ve y dónde
El dibujo se hace después de la aprobación. No hay pantallas nuevas.

| Dónde | Qué cambia |
| :--- | :--- |
| Espera de la transferencia | Un botón visible, **«Atender a otro mientras llega»**, con la tecla `F3` a la vista. Va separado de «Cancelar el cobro», para no confundirlos. Desaparece cuando aparece una transferencia. |
| Caja, después de tocarlo | El ticket vacío, el contador de tickets en espera con uno más y el renglón de confirmación. |
| Aviso de la caja, un ticket | **«Retomar y cobrar»** en lugar de «Retomar ese ticket». Con otro ticket abierto: «Dejar este en espera y cobrar». |
| Aviso de la caja, varios tickets iguales | Un botón por ticket, con su hora: «Retomar y cobrar el de las 11:20 · $8.500». |

El aviso sigue como hoy: no tapa el ticket, no corta el escaneo y no dice quién pagó. El nombre, si se conoce, se ve en la lista, antes de confirmar.

## Impacto
- **Requisitos / CP:** RF-08, RF-80, CU-01, sección 5, HU-03 y un CP nuevo. RF-02, RN-03, RN-15, RN-23, CP-06, CP-37 y CP-45 no cambian.
- **Estados (7.4):** ninguno nuevo. Son dos pasos que ya existen: el intento queda `Cancelado` y la venta vuelve a `EnCurso` y pasa a `Pausada`.
- **Código, pantalla:** `EsperaTransferencia.svelte`, `AvisoTicketEnEspera.svelte`, `CajaPC.svelte`, `cobroCaja.svelte.ts`, `operacionesCaja.svelte.ts` y `cobroQR.ts` (la tecla).
- **Código, servidor:** no se prevé ninguno. Se usan en orden las rutas de cancelar el cobro, dejar en espera, retomar e iniciar el cobro por transferencia.
- **Migraciones:** ninguna. **Consultas a Mercado Pago:** las mismas; retomar abre una búsqueda igual a la de hoy.
- **Pruebas:** Vitest: cuándo se ofrece el botón (sin candidatas, con candidatas, pago en partes), `F3` y la ráfaga del lector, falla al dejar en espera, dato faltante, total cambiado, y doble toque. Playwright, con adaptadores falsos: ampliar `transferencia-ticket-espera.spec.ts` con el camino entero. Go: una prueba del recorrido cancelar, espera, retomar y confirmar, que deje un solo pago y una sola factura.
- **Documentos:** ayuda `H`, `CHANGELOG.md` y el manual de la caja, si nombra el camino largo.

## Riesgos
- **Confirmar la transferencia de otro cliente** cuando hay dos tickets del mismo monto. Es el riesgo principal y ya existe hoy, pero va a haber más tickets en espera a la vez. Lo cubren la confirmación de una persona, el nombre de quien pagó (si Mercado Pago lo informa), la hora del ticket en el aviso y que una transferencia usada no se puede volver a elegir.
- **Que el cliente se vaya con la mercadería sin haber pagado.** El ticket en espera no es una venta cobrada. Conviene que la bolsa quede en el mostrador hasta confirmar.
- **El aviso puede no salir.** Solo sale en cuentas con «Ver cobros» prendido, tarda unos 30 segundos y no aparece si el cliente transfiere otro monto. Además, si se recarga la pantalla, el aviso no vuelve. En todos los casos el ticket sigue en `Q`, y al cobrarlo se busca la transferencia desde que se creó el ticket, hasta 12 horas atrás.
- **Un ticket olvidado** se cancela en el Cierre Z, que antes avisa cuántos hay. Si la plata había entrado, queda en «A revisar» y no se factura sola (RN-23).

## Alternativas
- **Solo el botón, sin «Retomar y cobrar».** Menos trabajo, pero deja la mitad de los pasos, justo cuando la plata ya llegó.
- **Achicar la ventana de espera y dejar la búsqueda corriendo mientras se atiende a otro.** Avisaría en segundos y sin «Ver cobros». En contra: serían dos ventas abiertas a la vez en la caja, algo que hoy el sistema impide, y habría que rehacer reglas y estados. Mucho más riesgo por poca ganancia.
- **Que la venta se cierre sola cuando llega el monto.** No se recomienda: con dos clientes del mismo importe cobraría el ticket equivocado.
- **No cambiar nada** y enseñar el camino largo. No cuesta nada, pero en hora de cola se olvida.

## Preguntas para el Dueño
1. ¿`F3` tiene que servir también desde la espera, además del botón? **Recomendado: sí.** Es la misma tecla que ya manda un ticket a espera.
2. En el aviso, ¿«Retomar y cobrar» reemplaza a «Retomar ese ticket», o quedan los dos? **Recomendado: que lo reemplace.** Si solo querés mirar el ticket, lo retomás con `Q`, o cancelás la búsqueda y queda abierto.

## Recomendación
Aprobarla como está. Es la mejora que más tiempo ahorra en la caja, no toca la base de datos ni la facturación y usa pasos que ya están probados. Si se suma una sola comodidad antes de instalar, que sea esta. Esfuerzo: medio. Primero va el dibujo, que aprueba el Dueño porque es una pantalla de cobro.

## Queda afuera
- Lo mismo para el QR y el Point: cancelar esos cobros exige consultar a Mercado Pago, y el cliente paga en el momento.
- Marcar en la lista de `Q` cuáles tickets esperan una transferencia.
- Que el aviso reconozca un monto distinto del total o un pago en partes.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las dos opciones recomendadas: `F3` también desde la espera, y «Retomar y cobrar» reemplaza a «Retomar ese ticket» (2026-12-25).
