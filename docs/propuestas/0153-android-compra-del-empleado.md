# Propuesta 0153 — Android: la compra en el mayorista hecha por un empleado

- Estado: aprobada por el Dueño (2026-12-27); aplicada al maestro (v3.39) y al plan
- Detectada en: diseño de la fase Android (`docs/diseno/android/01-alcance.md` §8; recomendaciones aprobadas por el Dueño el 2026-12-26)
- Sección del documento maestro: RF-18, RF-26, RF-78, RN-21, HU-10, casos de prueba
- Láminas: `04-pantallas.html` (Inicio del empleado, Compra de hoy, renglón más caro, Terminar la compra) y `04b-pantallas.html` (Lista sugerida, Mandar la compra)
- Toca plata que sale del local (tope de gasto y rendición): se programa con prueba.
- Los números nuevos (RF, RN, CP) quedaron como están escritos acá al aplicarla (v3.39).

## Motivo

RF-78 pide una «lista de compras con tildes». El Dueño avisó que las compras en el mayorista las hace un empleado. Una lista suelta con tildes no le sirve: no dice por qué está cada cosa, no controla cuánto gasta ni qué hacer si algo subió, y lo comprado no queda atado a lo pedido. El sistema ya tiene la lista sugerida y los pedidos por proveedor (RF-18), pero solo para el Dueño.

## Texto actual

> | **RF-78** | Lista de compras con tildes en la PWA, generada desde las ventas y la lista de reposición; funciona offline. | Should | AND-2 | OBJ-07 |

## Texto propuesto

> | **RF-78** | **Compra encargada.** La lista de compras del celular es un pedido de RF-18 que el Dueño manda a una persona. Al mandarlo indica quién compra, un tope de gasto, el efectivo que le da y desde qué porcentaje de aumento hay que consultarle (10 % por defecto); se recuerdan los valores de la última vez. Cada renglón lleva su **motivo** («Se acabó», «Queda poco» o «Se vende») y la cantidad en bultos. Quien compra ve la lista por rubro, con el último costo si el pedido va «con costos», y responde cada renglón de un toque: «Lo llevé», «Llevé menos», «No había», «Estaba caro» o «Llevé otro» (escaneando el reemplazo). Al cargar el precio de hoy, la app dice cuánto cambió contra el último costo y, si pasa el porcentaje fijado, pide consultar (abre WhatsApp con el texto armado). La cuenta de lo gastado contra el tope está siempre a la vista. Al terminar saca la foto de la boleta y la app dice cuánto vuelto devolver. El Dueño recibe en la PC la compra «a revisar» (RF-41) con las diferencias contra lo respondido. Funciona sin conexión: el pedido se baja al mandarlo y las respuestas suben al volver. | Should | AND-2 | OBJ-07 |

> | **RF-94** | **Permiso «Hace las compras».** El Dueño puede dárselo a un cajero (apagado por defecto, RF-26). Con él, el cajero ve solo los pedidos que le mandaron y responde sus renglones. | Should | AND-2 | OBJ-07 |

> * **RN-27 (Quien compra no decide precios):** quien hace una compra encargada nunca cambia costos ni precios de venta, ni ve precios de venta, ganancias o ventas en plata. Los costos entran solo cuando el Dueño confirma la compra (RN-17). El tope de gasto y el efectivo entregado son datos del pedido: no mueven la caja; el retiro de plata se sigue anotando en la PC (`R`).

RF-18, se agrega: «La lista sugerida mira por defecto lo vendido desde la última compra a ese proveedor. Además de "Se acabó", cualquier operador puede anotar "Queda poco".»

Escenario nuevo (HU-10):

```gherkin
@AND-2
Escenario: Compra encargada con un precio que subió
  Dado un pedido a "Maxiconsumo" mandado a Marta con consulta desde 10 %
  Y el renglón "Aceite Natura 900 ml" con último costo $2.410,00
  Cuando Marta carga que hoy sale $2.850,00
  Entonces ve "18 % más caro" y la opción de consultarle al Dueño
  Y al responder "Estaba caro" la cuenta de lo gastado no cambia
```

Casos de prueba nuevos:

> | **CP-106** | Compra encargada sin conexión (RF-78) | Pedido bajado, celular en modo avión | Se responden renglones y la cuenta se actualiza; al volver la conexión suben una sola vez. | Positivo |
> | **CP-107** | Solo lo suyo (RF-94, RN-27) | Cajero con el permiso | Ve únicamente los pedidos que le mandaron, sin precios de venta; sin el permiso recibe 403. | Negativo |
> | **CP-108** | Rendición (RF-78) | Efectivo entregado $250.000,00, gastado $241.850,00 | La pantalla final dice que vuelven $8.150,00; la caja no registra ningún movimiento. | Positivo |

## Impacto

- Requisitos / CP: RF-18, RF-26, RF-78; RF-94, RN-27 y CP-106 a CP-108 nuevos. RN-21 suma `PEDIDO_ENCARGADO`.
- Tareas del plan: T-AND2-03 pasa a ser «Compra encargada» y se parte en backend (encargar, responder renglones, terminar, permiso, motivo, «Queda poco») y pantalla. Depende de T-AND2-01 y de la cola sin conexión (propuesta 0155).
- Código ya hecho: `GET /api/reposicion` ya junta vendido, «Avisar con» y «Se acabó», en bultos y con último costo; los pedidos ya tienen «con costos / sin costos» y comparación contra la boleta. Falta: persona asignada, tope, efectivo y porcentaje en el pedido; motivo y respuesta por renglón; nivel en el faltante; el permiso. Migración nueva.

## Alternativas

- Lista de compras aparte del pedido (el RF-78 de hoy): descartada; duplica conceptos y lo comprado no queda atado a lo pedido.
- Que el empleado arme el pedido: descartada; el Dueño pierde el control del gasto.
- Sin backend: mandar el pedido «con costos» por WhatsApp (ya existe). Sirve para arrancar, sin cuenta, tope ni comparación.
