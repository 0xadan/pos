# Propuesta 0154 — Android: vender sin sistema y pasar las ventas a la caja

- Estado: aprobada por el Dueño (2026-12-27); aplicada al maestro (v3.39) y al plan
- Detectada en: pedido del Dueño del 2026-12-27 (corte de luz); análisis en `docs/diseno/android/01-alcance.md` §10; aprobada como diseño el 2026-12-27
- Sección del documento maestro: 4 (requisitos), 3 (reglas), RN-04, RN-21, RN-23, 7.2 (modelo: `VENTA`), casos de prueba
- Láminas: `04b-pantallas.html` › «Sin luz o sin sistema» (Vender sin sistema, Cobrar sin sistema, Pasar a la caja)
- Toca plata, stock y facturación: se programa con prueba y con los revisores de dinero, pagos y fiscal.
- Los números nuevos (RF, RN, CP, HU) quedaron como están escritos acá al aplicarla (v3.39).

## Motivo

Con un corte de luz se apagan la PC, la impresora y el router: el sistema no existe y hoy se vende anotando en papel. Se pierde el stock y, sobre todo, queda sin atar la facturación de las transferencias y los QR que igual entran a Mercado Pago. El Dueño quiere seguir vendiendo con el celular y que esas ventas entren al sistema cuando vuelva.

Usar el backup de Drive en el celular se descartó: trae certificados y tokens, es del último Cierre Z y obligaría a unir dos sistemas. Alcanza con la copia de productos y precios (RF-24) y un registro de ventas en el celular.

## Texto actual

No existe. «Offline primero» habla de la PC sin internet, no de la PC apagada.

## Texto propuesto

> | **RF-95** | **Vender sin sistema.** Cuando el celular no tiene conexión con el local, «Vender» usa los precios y ofertas de la copia guardada (RF-24), dice de cuándo son y guarda cada venta en el celular con su hora, quién vendió, los renglones con el precio cobrado y un medio: efectivo, transferencia, QR impreso, tarjeta cobrada con una terminal que ande sola (por ejemplo el Point, con batería y datos) o fiado a un cliente; en los digitales, la cuenta de cobro. En un pesable el peso se escribe a mano o se lee de la etiqueta de la balanza. No imprime ticket ni abre el cajón, y no le manda el cobro a la terminal: el importe se teclea en ella. El celular avisa que no puede comprobar un pago digital. **Pasar a la caja:** cuando vuelve la conexión, la app ofrece pasar las ventas guardadas; muestra cuántas son, de qué horas y el total por medio, y marca lo que conviene mirar: un pago digital que coincide con un cobro recibido, uno que no aparece, y un producto cuyo precio en la PC ya era otro. Con un Cajero pide el PIN del Dueño. Las ventas guardadas no se borran del celular sin ese PIN. | Should | AND-2 | OBJ-06 |

> * **RN-28 (Ventas de contingencia):**
>   1. Entran como ventas confirmadas con origen «contingencia», con la hora y los importes que se cobraron: no se recalculan precios ni ofertas. Quedan en el turno abierto al pasarlas y el Cierre las muestra en un renglón aparte.
>   2. Cada una lleva una clave única generada en el celular: pasarla dos veces no la duplica (misma regla que `clave_solicitud`).
>   3. El stock se descuenta al pasarlas. Un producto dado de baja entra igual, con su nombre y precio cobrado.
>   4. Efectivo y fiado no se facturan (RN-04). El fiado genera su cargo en la cuenta del cliente con la fecha de la venta.
>   5. Un pago digital **nunca se factura solo por haberlo anotado**. Al pasar, se une a un cobro recibido (RN-23) de la misma cuenta, el mismo monto y posterior a la hora de la venta; unido, hay una sola factura: la del cobro, que pasa a ser la de la venta. Si hay más de un candidato, elige quien pasa las ventas. Si no aparece ninguno, la venta entra sin factura y queda «A revisar» hasta que el Dueño decida.
>   6. La tarjeta entra como tarjeta a mano (lote y cupón solo si `controlar_lotes` está prendida). Si la terminal es de una cuenta de Mercado Pago que mira sus cobros, vale el punto 5. Si es de otra cuenta, no hay cobro recibido con qué unirla y se factura al pasar, como una tarjeta a mano cobrada en la PC.
>   7. Un cobro recibido durante el corte no se factura en el Cierre Z mientras haya ventas de contingencia sin pasar o sin unir de esa cuenta (motivo `venta_sin_sistema`).
>   8. Queda auditado (`VENTAS_CONTINGENCIA_PASADAS`, con dispositivo, cantidad y total).

Historia nueva:

```gherkin
* HU-24 — Vender sin sistema (Android, AND-2) (RF-95, RN-28)

@AND-2
Escenario: Venta en efectivo sin sistema
  Dado que el celular no tiene conexión con el local y su copia es de hoy
  Cuando escaneo "Yerba Playadito 1 kg" y cobro $4.850,00 en efectivo
  Entonces la venta queda guardada en el celular con su hora

@AND-2
Escenario: Pasar a la caja una transferencia que llegó
  Dada una venta guardada de $14.555,00 por transferencia a la cuenta de Adán
  Y un cobro recibido de $14.555,00 en esa cuenta, un minuto después
  Cuando paso las ventas a la caja
  Entonces la venta queda confirmada y unida a ese cobro
  Y hay una sola Factura C por $14.555,00

@AND-2
Escenario: La transferencia no aparece
  Dada una venta guardada de $8.400,00 por transferencia sin ningún cobro por ese monto
  Cuando paso las ventas a la caja
  Entonces la venta entra sin factura y queda "A revisar"
```

Casos de prueba nuevos:

> | **CP-109** | Pasar dos veces (RN-28) | Lote ya pasado, se reenvía por un corte de conexión | No se duplica ninguna venta ni se descuenta stock de nuevo. | Negativo |
> | **CP-110** | Precio cobrado (RN-28) | Producto vendido a $1.900,00; en la PC ya valía $2.100,00 | La venta entra por $1.900,00 y se avisa la diferencia. | Positivo |
> | **CP-111** | Una sola factura (RN-28, RN-23) | Venta por QR sin sistema y su cobro recibido | Un comprobante; el Cierre Z no pide otro. | Positivo |
> | **CP-118** | Tarjeta sin sistema (RN-28) | Venta cobrada con el Point suelto | Entra como tarjeta a mano en su cuenta; si llegó el cobro a Mercado Pago, una sola factura. | Positivo |
> | **CP-112** | Cajero sin PIN (RF-95) | Cajero intenta pasar las ventas | Pide el PIN del Dueño; sin él no entra nada. | Negativo |

## Impacto

- Requisitos / CP: RF-95, RN-28, HU-24 y CP-109 a CP-112 y CP-118 nuevos. RN-23 suma el motivo `venta_sin_sistema`. RN-21 suma la acción. El modelo de `VENTA` suma origen, clave de contingencia y dispositivo.
- Máquinas de estados (7.4): **sin estados nuevos.** La venta nace Confirmada; el cobro recibido usa los estados que ya tiene. Si al programar hiciera falta uno, se pide aparte.
- Tareas del plan: tarea nueva T-AND2-04 «Vender sin sistema», después de T-AND1-01, T-AND1-02 y T-AND2-01; backend primero (recibir el lote, unir con cobros, Cierre) y después las tres pantallas.
- Código ya hecho: la unión de un pago anotado a mano con un cobro recibido y la espera de la factura ya existen (ADR 0084, 0113, 0114) y se reutilizan; el motor de ofertas vive en el backend: el celular necesita una versión para calcular sin sistema, con los mismos vectores de prueba que Go. Migración y ADR nuevos.
- Límites aceptados por el Dueño: sin ticket; la tarjeta, solo tecleando el importe en la terminal; el pago se mira en Mercado Pago; un precio cambiado después de la última copia se cobra al valor viejo.
- Decidido por el Dueño (2026-12-27): se puede cobrar con el Point suelto, que tiene batería y datos; entra como tarjeta a mano (ADR 0130, ADR 0132).

## Alternativas

- Backup de Drive en el celular: descartada (secretos en el teléfono, datos de ayer, dos sistemas que unir).
- Solo «Sumar precios» (cuenta que no registra): queda como primer paso, sin backend; no resuelve stock ni facturación.
- UPS para PC, router e impresora: se recomienda igual; cubre los cortes cortos y no reemplaza esto en los largos.
- Facturar el pago digital al pasar la venta, sin esperar el cobro recibido: descartada; es la manera de facturar dos veces.
