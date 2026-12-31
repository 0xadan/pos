# Propuesta 0191 — Flechas ← y → en el cobro y las filas de botones; `P` reimprime el último ticket en Escaneo; «REIMPRESIÓN» solo desde la segunda salida

- Estado: propuesta. El cambio de comportamiento lo aprobó el Dueño el 2026-12-31 («Perfecto, apruebo los cambios»), pero no vio este texto: falta aprobarlo para aplicarlo al maestro.
- Detectada en: FIX-20261231-prueba-real (prueba con la impresora real y el teclado)
- Sección del documento maestro: RF-47 (línea 180) y sección 5 (líneas 520 y 545; la fila de los botones rápidos de rubro no está en la tabla y se propone agregarla debajo de `↑` / `↓`, línea 550). Revierte en parte el punto 2 de la propuesta 0059.

## Motivo
- En el cobro, las flechas solo elegían medio con `↑` `↓`. El Dueño pidió que `←` `→` también cambien de medio, y que en las demás filas de botones de la PC las flechas laterales elijan la opción vecina. Con texto escrito, las flechas siguen siendo del cursor: cambian de medio solo al llegar a la punta del texto.
- La 0059 cambió `P` por `Alt+P` para reimprimir en Escaneo, porque `P` dentro del cobro confirma e imprime. El Dueño pidió volver a `P` en Escaneo, además de `Alt+P`. Dentro del cobro, `P` sigue confirmando e imprimiendo.

## Texto actual
RF-47 (línea 180):
> … Reimprimir último ticket con `Alt+P` en modo Escaneo.

Sección 5, fila `Espacio` (línea 520), parte del texto:
> … el medio se elige con `↑`/`↓`, tocándolo o con `Alt+1` Efectivo, …

Sección 5, fila `Alt+P` (línea 545):
> | `Alt+P` | Reimprimir último ticket (antes `P`, que dentro del cobro confirma e imprime; propuesta 0059) | Nuevo |

## Texto propuesto
RF-47:
> … Reimprimir último ticket con `P` o `Alt+P` en modo Escaneo.

Sección 5, fila `Espacio`, la parte de los medios:
> … el medio se elige con `↑`/`↓` o `←`/`→`, tocándolo o con `Alt+1` Efectivo, …; con el cursor en un campo de texto, `←`/`→` mueven el cursor y cambian de medio solo en la punta del texto …

Sección 5, fila `Alt+P`, reemplazada por una fila para `P` y `Alt+P`:
> | `P` y `Alt+P` | Reimprimir último ticket en modo Escaneo. Dentro del cobro, `P` sigue confirmando e imprime. Si el mapa asigna `P` a otra acción, gana el mapa. | Nuevo |

Sección 5, fila nueva debajo de `↑` / `↓`:
> | `←` / `→` | Con el foco fuera de un campo de texto, en Escaneo con turno abierto: cambia el rubro de los botones rápidos | Nuevo |

## Impacto
- Requisitos / CP: RF-47 y sección 5 (filas `Espacio`, `P`/`Alt+P` y la nueva de rubros). La tabla de cambios de la sección 10 (línea 3260, «Alt+P en lugar de P (propuesta 0059)») quedaría como «`P` y `Alt+P`».
- Tareas del plan: T-PC1-17 (reimprimir en Escaneo, con `P`) y las de los botones de la caja.
- Código ya hecho: `frontend/src/teclado/flechas.ts` (`flechaOcupada`, `moverEnFila`, `elegirConFlecha`), `frontend/src/teclado/caja.ts` (`medioPorFlecha`, reimprimir con `P`), `frontend/src/components/base/FilaBotones.svelte` (props `flechas` y `conTab`), `frontend/src/views/CajaPC.svelte`.
- Documentación ya actualizada: `docs/sistema/frontend/teclado-y-lector.md`, CHANGELOG.

## Alternativas
- Dejar solo `Alt+P` (la 0059 tal como está). Descartada por el Dueño al probar el cobro.
- Que `P` reimprima también dentro del cobro, sin confirmar. Se pierde la confirmación con `P` que pidió el Dueño en la 0059 y en RF-47.

## Segundo cambio: «REIMPRESIÓN» solo desde la segunda salida del ticket

- Estado: el mismo que la propuesta (aprobado por el Dueño el 2026-12-31; el texto no lo vio).
- Motivo: el ticket salía con «REIMPRESIÓN» aunque fuera el primer papel de la venta (el del cobro, o el primero que se pedía después, por ejemplo con `P` cuando el cobro no imprimió). Ahora el primer pedido sale limpio, sin auditoría y esperando el CAE; desde el segundo, con la marca.
- Regla: el primer pedido es el que no encuentra otro `TicketImpresionPedida` de la venta en el outbox (`reimprimir`, `pos/servicio/reimpresion.go`). Vale igual en la PC (`P`, `Alt+P`, `Alt+T` de la venta) y en el celular (`POST /api/celular/ventas/{id}/imprimir`). «Imprimir factura» (`Alt+T` del comprobante) no cuenta como primer pedido del ticket: audita siempre.

### Texto actual
RF-47 (línea 180): sin mención de la marca «REIMPRESIÓN».

11.1, ticket (línea 3386):
> En una reimpresión (`P`, RF-47), la línea «REIMPRESIÓN» centrada y en negrita, con la fecha y hora originales de la venta. La reimpresión queda anotada en la auditoría (`TICKET_REIMPRESO`) sin pedir PIN.

### Texto propuesto
RF-47, agregar al final de la frase de reimpresión:
> El primer pedido del ticket de una venta sale sin marca de reimpresión y sin auditoría; los siguientes, con «REIMPRESIÓN» y auditados (`TICKET_REIMPRESO`), sin PIN.

11.1, ticket (línea 3386):
> Desde la segunda salida del ticket (`P`, `Alt+P` o `Alt+T`, RF-47), la línea «REIMPRESIÓN» centrada y en negrita, con la fecha y hora originales de la venta. La primera salida no lleva la línea. Cada reimpresión queda anotada en la auditoría (`TICKET_REIMPRESO`) sin pedir PIN.

### Impacto
- Requisitos / CP: RF-47 y 11.1 (ticket). Los CP de reimpresión que pidan la línea en la primera salida, si los hay, se revisan.
- Código ya hecho: `backend/internal/pos/servicio/reimpresion.go`, `hardware/servicio/manejadores.go` (la marca de la factura en papel único), `docs/sistema` y ADR 0043 enmendados.
- Alternativas: quitar la marca del todo (se pierde la señal de copia para el cajero; no se propone), o marcar todas las salidas (es lo que se cambió).
