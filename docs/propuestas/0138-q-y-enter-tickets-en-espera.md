# Propuesta 0138 — Mandar y retomar tickets en espera con Q y Enter, con seña

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: pedido literal del Dueño (2026-12-25)
- Sección del documento maestro: RF-02, sección 5 (`Q`), RN-15, 7.2 (`VENTA`), HU-03 y un CP nuevo
- Decisión técnica: ninguna; la seña es un dato de la venta

## Motivo
El Dueño: «quiero pasar rápido y fácil un ticket en espera, yo antes hacía "Q" y luego "ENTER" y listo, y para retomar también».

Hoy, con un ticket abierto con productos, Q y Enter retoma el último guardado. Para mandar el ticket a espera hay que usar F3 o pasar por otra ventana. La propuesta hace que Q y Enter sirvan para guardar y para retomar, según lo que tenga el ticket abierto, y suma una seña para reconocer cada ticket en la lista.

## Cómo funcionaría
1. `Q` abre la ventana de siempre (lista de tickets en espera).
2. Con productos en el ticket abierto, la primera fila es «Este ticket: guardarlo en espera», ya marcada. `Enter` lo guarda en espera y cierra la ventana.
3. Con el ticket vacío, queda marcado el último guardado. `Enter` lo retoma, como hoy.
4. Las flechas `↑`/`↓` pasan a otro ticket. `Enter` en él lo retoma y, si el ticket abierto tenía productos, queda en espera, como hoy.
5. Los números `1` a `9` retoman directo el ticket de esa fila.
6. `F3` sigue igual: guarda el ticket en espera sin abrir la lista.
7. Si se aprieta `Enter` antes de que cargue la lista, no se pierde nada y no actúa sobre otro ticket.
8. Una lectura del lector con la ventana abierta no tiene efecto (RN-15), tampoco sus dígitos ni su `Enter`.

**Cambio de comportamiento.** Hoy, con un ticket abierto, `Q` y `Enter` retoma el último guardado. Pasa a guardar el ticket abierto; para retomar otro hay que usar una flecha.

### Seña
- Texto corto y opcional, hasta 30 caracteres, para reconocer un ticket en espera («campera roja»).
- Se escribe en la ventana de `Q`, o al lado de un ticket ya guardado.
- Nunca frena `Q` y `Enter`: es opcional.
- En la lista se ve en lugar de «Sin cliente» (o junto al cliente).
- No sale en el ticket impreso: es un dato distinto de la nota del ticket (propuesta 0080).
- Se guarda con el ticket y se limpia al vaciarlo, como la nota y el cliente (propuesta 0079, D3).
- Mientras se escribe la seña, los números y `Enter` son del campo. `Enter` guarda la seña: si el ticket abierto tiene productos, lo guarda también en espera y cierra la ventana; si la seña es de un ticket ya guardado, solo guarda la seña y la ventana queda abierta.
- Una lectura del lector en ese campo se ignora con sonido de error (RN-15).
- Va una columna nueva en `VENTA` (7.2).

## Cambio en RF-02
**Texto actual:** «El último renglón quitado del ticket se puede recuperar, con sus descuentos, mientras no se haya cargado nada más ni abierto un cobro.»

**Texto propuesto:** el mismo, y a continuación: «`Q` abre la lista de tickets en espera. Con productos en el ticket abierto, la primera fila es «Este ticket: guardarlo en espera», ya marcada, y `Enter` lo guarda y cierra la ventana. Con el ticket vacío, queda marcado el último guardado y `Enter` lo retoma. Las flechas pasan a otro ticket: `Enter` en él lo retoma y deja el abierto en espera. Los números `1` a `9` retoman directo el ticket de esa fila. `F3` sigue igual. Si se aprieta `Enter` antes de que cargue la lista, no se pierde nada ni actúa sobre otro ticket; una lectura del lector con la ventana abierta no tiene efecto (RN-15). Cada ticket puede tener una seña corta y opcional (hasta 30 caracteres) para reconocerlo en la lista; no frena `Q` y `Enter`, no sale en el ticket impreso y se limpia al vaciar el ticket. Mientras se escribe, `Enter` guarda la seña; en «Este ticket», guarda además el ticket en espera (RN-15).»

## Cambio en la sección 5
**Texto actual:**

> | `Q` | Ver tickets en espera | StarPOS |

**Texto propuesto:**

> | `Q` | Ver tickets en espera. Con productos en el ticket, `Enter` lo guarda en espera; con el ticket vacío, `Enter` retoma el último guardado; `↑`/`↓` eligen otro y `1`–`9` retoman el de esa fila (RF-02) | StarPOS |

## Cambio en RN-15
**Texto actual (final de la regla):** «…se ignora con sonido de error.»

**Texto propuesto:** el mismo, y a continuación: «En el campo de seña de la ventana de tickets en espera (RF-02), los números y el `Enter` son del campo, y una lectura del lector se ignora con sonido de error.»

## Cambio en 7.2 (modelo de datos)
**Texto actual:** `VENTA` tiene la columna `nota`.

**Texto propuesto:** se agrega debajo de `nota`:

```
        string sena "hasta 30 letras; texto corto para reconocer un ticket en espera; no sale impreso; se limpia al vaciar el ticket"
```

## Cambio en HU-03
**Texto actual:** no hay escenarios de Q y Enter. **Se agregan al final:**

```gherkin
  @PC-1
  Escenario: Guardar el ticket en espera con Q y Enter
    Dado que tengo productos en el ticket abierto
    Cuando presiono "Q" y luego "Enter"
    Entonces el ticket queda en espera y la ventana se cierra

  @PC-1
  Escenario: Retomar el último ticket guardado con Q y Enter
    Dado que el ticket está vacío y hay un ticket guardado
    Cuando presiono "Q" y luego "Enter"
    Entonces retomo ese ticket con sus productos

  @PC-1
  Escenario: Seña para reconocer un ticket en espera
    Dado que tengo un ticket en espera
    Cuando escribo la seña "campera roja" y presiono "Enter"
    Entonces la lista muestra "campera roja" en lugar de "Sin cliente"
    Y la seña no sale en el ticket impreso
```

## Prueba nueva en la sección 8.1
> | **CP-98** | Q y Enter para guardar y retomar (RF-02) | Ticket con 2 productos; luego ticket vacío con un ticket guardado; lista con flechas; seña de 31 caracteres | `Q` y `Enter` guardan el ticket y cierran; con el vacío retoman el guardado; `↑` y `Enter` retoman el elegido y dejan el abierto en espera; `1` a `9` retoman directo; `Enter` antes de cargar la lista no hace nada; una lectura del lector con la ventana abierta no tiene efecto; la seña se guarda con el ticket, se ve en la lista, no sale impresa y se rechaza con más de 30 caracteres. | Positivo / Borde |

Se suma a la fila OBJ-01 de 8.2.

## Impacto
- **Requisitos / CP:** RF-02, sección 5, RN-15, 7.2 (`VENTA`), HU-03 y un CP nuevo. RN-03, RN-23, CP-06 y CP-37 no cambian.
- **Código:** Vitest para `espera.svelte.ts`, `ModalEspera.svelte` y `teclado/caja.ts`; una prueba de caja que guarda y retoma con `Q` y `Enter`. La columna `sena` es una migración nueva, solo agregado de columna.
- **Pantallas:** `ModalEspera.svelte` (fila nueva, campo de seña), `CajaPC.svelte` si el ticket abierto muestra la seña.

## Riesgos
- **Cambio de hábito.** Quien usaba `Q` + `Enter` para retomar tiene que usar una flecha. Se avisa en el CHANGELOG.
- **Enter con el campo de seña.** Si se aprieta `Enter` sin querer al escribir la seña, el ticket puede quedar en espera. Se puede deshacer retomándolo.

## Alternativas
- **Dejarlo como está.** `Q` más flecha y `Enter` sirve, pero es más pasos.
- **Solo `F3` para guardar.** Ya existe, pero no retoma con el mismo gesto.

## Pregunta para el Dueño (respondida)
Sí: sumar Q y Enter para guardar y retomar, y la seña (Dueño, 2026-12-25). Los valores que el Dueño no fijó (30 caracteres y el comportamiento de `Enter` dentro del campo de seña) quedan como se escribieron acá, para revisar al programar.

## Respuesta del Dueño (2026-12-25)

Se aprobó: sumar Q y Enter para guardar y retomar, y la seña (2026-12-25). Los valores que el Dueño no fijó (30 caracteres y el comportamiento de Enter en el campo de seña) quedan como se escribieron, para revisar al programar.
