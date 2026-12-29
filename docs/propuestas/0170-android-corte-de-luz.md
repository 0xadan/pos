# Propuesta 0170 — Vender sin sistema: lo que faltaba para un corte de luz real

- Estado: aprobada por el Dueño (2026-12-29); aplicada al maestro (v3.47)
- Detectada en: revisión previa a T-AND1-01, pedida por el Dueño (2026-12-29)
- Sección del documento maestro: RF-24, RF-95, RN-28, sección 8 (casos de prueba), sección 13 (instalación)
- Completa la propuesta 0154. No cambia lo aprobado: precios guardados, ventas guardadas en el celular y «Pasar a la caja».

## Motivo

RF-95 dice que con la PC apagada se vende desde el celular. Siguiéndolo paso a paso, hay siete cosas que lo frenarían:

1. **El QR impreso de la caja necesita la PC.** Está en modo integrado: el cliente paga la orden que cargó el sistema. Sin orden, la app de Mercado Pago lo deja esperando.
2. **El Point está vinculado al sistema.** Para teclear el importe hay que pasarlo a mano al modo sin integrar y reiniciarlo.
3. **El PIN lo comprueba la PC.** No está dicho cómo se entra sin ella. Guardar los PIN en el celular no conviene: son números cortos y, con el celular perdido, se adivinan probando.
4. **La copia (RF-24) no trae clientes ni cuentas de cobro**, y RF-95 los usa para el fiado y los pagos digitales.
5. **El Cierre Z no sabe que hay ventas en un celular.** El efectivo de esas ventas aparece como sobrante.
6. **Un celular dado de baja con ventas sin pasar** las perdería.
7. **No está escrito que la PC se prenda sola** cuando vuelve la luz.

## Texto actual

> RF-24: «El celular guarda una copia de productos, códigos, precios, ofertas vigentes, rubros y proveedores; los costos, solo si quien la usa puede verlos.»

> RF-95: «…un medio: efectivo, transferencia, QR impreso, tarjeta cobrada con una terminal que ande sola (por ejemplo el Point, con batería y datos) o fiado a un cliente; en los digitales, la cuenta de cobro.»

> RF-95: «Las ventas guardadas no se borran del celular sin ese PIN (RN-28).»

> Sección 13, punto 7: «**UPS:** NUT configurado para apagar ordenadamente.»

## Texto propuesto

> RF-24, se reemplaza la oración: «El celular guarda una copia de productos, códigos, precios, ofertas vigentes, rubros, proveedores, **cuentas de cobro (nombre, medios y rubro; nunca sus claves) y, con el fiado prendido, los clientes activos (solo nombre y cuánto les queda de límite)**; los costos, solo si quien la usa puede verlos. **La app abre aunque la PC esté apagada.**»

> RF-95, «QR impreso» pasa a: «**un QR impreso que no dependa del sistema (uno aparte del QR de la caja, que sin la PC no cobra)**».

> RF-95, la tarjeta pasa a: «tarjeta cobrada con una terminal que ande sola (por ejemplo el Point, con batería y datos, **pasado antes al modo sin vincular; la app muestra los pasos y, al volver el sistema, recuerda vincularlo de nuevo**)».

> RF-95, se agrega: «**Quién vende:** sin conexión se elige el nombre, sin PIN, y la venta queda marcada como sin comprobar; elegir un nombre no muestra costos ni habilita nada más. Los costos se ven sin conexión solo si el último que entró con PIN en ese celular fue el Dueño y nadie eligió otro nombre después. Los PIN nunca se guardan en el celular. **Una venta cargada por error** se marca como tal, no se borra: no suma, y se ve al pasar las ventas. **Un fiado por encima del límite** avisa y se puede guardar; al pasarlo pide el PIN del Dueño.»

> RN-28, punto 9 nuevo: «**Antes del Cierre Z.** Al reconectarse, el celular avisa cuántas ventas guardadas tiene y por cuánto, aunque nadie las pase todavía. El Cierre Z muestra ese aviso. También avisa si el sistema estuvo apagado durante el turno y algún celular vinculado no se conectó desde entonces. Es un aviso: el cierre se puede hacer igual. Si las ventas se pasan después de ese Cierre, entran en el turno abierto (punto 1) y el renglón aparte dice que su efectivo ya se contó en el cierre anterior.»

> RN-28, punto 10 nuevo: «**Celular dado de baja.** Borra su copia de datos, pero conserva las ventas sin pasar. Se pasan volviendo a vincularlo.»

> Sección 13, punto 7: «**UPS:** NUT configurado para apagar ordenadamente. **La PC se configura en la BIOS para prenderse sola al volver la luz, y se prueba cortándola.**»

Casos de prueba nuevos:

> | **CP-119** | Abrir la app con la PC apagada (RF-24) | Celular vinculado, sin conexión con el local | La app abre y dice que no hay conexión. | Positivo |
> | **CP-120** | Vender sin PIN (RF-95) | Sin conexión, el último que entró con PIN fue el Dueño; se elige «Marta» | La venta se guarda a nombre de Marta, marcada sin comprobar; no se ven costos. En el celular no hay ningún PIN guardado. | Positivo/Negativo |
> | **CP-121** | Cierre Z con ventas en el celular (RN-28) | Celular reconectado con 3 ventas sin pasar por $21.300,00 | El Cierre Z avisa las 3 ventas y el total, y deja cerrar. | Positivo |
> | **CP-122** | Celular dado de baja con ventas (RN-28) | 2 ventas sin pasar, el celular se revoca | La copia de datos se borra y las 2 ventas siguen; se pasan al vincularlo de nuevo. | Negativo |
> | **CP-123** | Fiado sobre el límite sin sistema (RF-95) | Al cliente le quedan $2.000,00; se le fían $5.000,00 | Avisa y guarda; al pasar pide el PIN del Dueño. | Positivo/Negativo |

## Impacto

- Tareas del plan: T-AND1-01 suma que la app abra con la PC apagada (CP-119). T-AND2-01 suma cuentas y clientes a la copia. T-AND2-04 suma el resto.
- Máquinas de estados (7.4): sin cambios.
- Código ya hecho: ninguno de estos puntos está programado. El Cierre Z suma avisos, no cálculos.
- Láminas nuevas: elegir quién vende, lista de ventas guardadas, pasos del Point, y el aviso en el Cierre Z (lo aprueba solo el Dueño).
- El Dueño: imprimir un QR que cobre sin el sistema y probarlo con un pago chico. Probar también el Point desvinculado.

## Sin confirmar

- Que un cobro hecho con el QR suelto llegue a «cobros recibidos» y se pueda unir a su venta. Si llega como «A revisar», la venta no se factura sola. Se mira con el pago de prueba.

## Alternativas

- Guardar los PIN cifrados en el celular: descartada; con el celular en la mano se pueden probar todos.
- Frenar el Cierre Z hasta pasar las ventas: descartada; un celular roto o sin batería dejaría la caja sin cerrar.
- No aceptar QR ni tarjeta sin sistema: es más simple, pero deja solo efectivo, transferencia y fiado.

Fuentes de Mercado Pago (consultadas el 2026-12-29): [modos del QR](https://www.mercadopago.com.ar/developers/es/docs/qr-code/create-store-and-pos), [pasar el Point al modo sin integrar](https://www.mercadopago.com.ar/developers/es/docs/mp-point/resources/troubleshooting).
