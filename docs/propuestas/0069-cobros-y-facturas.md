# Propuesta 0069 — «Cobros recibidos» y «Facturas pendientes» en una sola pantalla

- Estado: **descartada** (2026-12-27: el Dueño pidió cerrar las propuestas viejas; el lienzo «POS desde cero», aprobado el 2026-12-23, conserva las dos pantallas, láminas I-Cobros-recibidos e I-Facturas-pendientes). Nunca se programó
- Detectada en: revisión de uso de las dos pantallas (2026-12-22)
- Sección del documento maestro: sección 11 (pantallas), RF-80 y RF-81

## Motivo

Las dos pantallas se confunden: «Cobros recibidos» parece incluir todos los cobros. «Facturas pendientes» está casi siempre vacía y ocupa un lugar fijo en el menú. Además, un cobro que se factura puede terminar en la otra pantalla si ARCA lo rechaza.

## Texto actual (sección 11)

> | Cobros recibidos | Transferencias que entran sin venta, estado, facturar, "No es venta", pausa, NC | PC-2/PC-3 |

## Texto propuesto (sección 11)

> | Cobros y facturas | Pantalla de Gestión (grupo «Plata y facturas») con dos pestañas. **Cobros sin venta:** transferencias que entran sin venta; abre en «Para decidir», con «Facturar» (pregunta antes), «No es venta», pausa y NC. **Facturas con problemas:** lo que ARCA no aprobó y las ventas que quedaron sin factura, primero lo que necesita una acción y después lo que se resuelve solo; cada una con su botón. El menú muestra la suma de lo pendiente | PC-2/PC-3 |

En RF-80, RF-81 y RF-89, «Cobros recibidos» pasa a «Cobros sin venta» donde nombra la pantalla.

## Impacto

- Solo cambia la interfaz: no cambian estados, reglas de facturación, PIN ni API.
- `#/cobros-recibidos` y `#/facturacion-pendiente` siguen andando y abren su pestaña.
- «Conciliación» queda aparte: es una tarea del mes.
- Dibujos: `../pos-rediseno/bocetos/COBROS-Y-FACTURAS/render/`.
- A definir al programar: adónde lleva «Ver la venta» y qué se puede hacer ahí con una venta que quedó sin factura.

## Alternativas

- Dejar las dos entradas y cambiar solo los nombres: es menos trabajo, pero «Facturas pendientes» sigue ocupando un lugar casi siempre vacío.
- Mezclar todo en una sola lista: descartada; decidir si algo es una venta y arreglar una factura son tareas distintas.
