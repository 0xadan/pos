# Propuesta 0134 — Avisar «Sacá el cartel» cuando termina una oferta, y tira de estante para almacén

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D38 (viene de `docs/ideas.md`, 2026-12-16)
- Sección del documento maestro: RF-16, 7.2, HU-11, sección 11 (Etiquetas y carteles) y un CP nuevo
- Decisión técnica: necesita un ADR corto (tabla nueva y cuándo se da por impreso un cartel)

## Motivo
Una oferta termina el domingo a la noche. El lunes la caja ya cobra el precio normal, sola. Pero el cartel sigue colgado, el cliente lleva el producto por ese precio y reclama en la caja. Hoy nada te lo recuerda.

La propuesta: el sistema anota solo de qué ofertas imprimiste un cartel y, cuando la oferta termina, la pantalla Hoy te dice **«Sacá el cartel de Yerba 1 kg»**. Tocás «Ya lo saqué» y listo.

De paso se arregla un dibujo que hoy sale mal: la **tira de estante** de una oferta de precio dice siempre «HOY EN VERDULERÍA», aunque la oferta sea de fideos.

Comprobado en el código (4ef0dce7):
- La cola de carteles (`cola_cartel`) guarda qué oferta se imprimió en la Epson y cuándo, pero nadie lo usa al terminar la oferta. De la hoja A4 (PDF) no queda ningún registro.
- Para una oferta de tipo Precio, el único dibujo de tira es `verduleria` (`modelosPartes`, en `ofertas/dominio/partes.go`), con ese título fijo en `MoldeTira.svelte`.

## Cómo funciona el aviso
1. Imprimís un cartel. Queda anotado que esa oferta tiene cartel:
   - **Epson:** cuando sale al menos una copia entera, aunque después se corte.
   - **Hoja A4:** cuando se arma el PDF, para imprimirlo o guardarlo. El sistema no puede saber si lo imprimiste.
2. La oferta termina, porque llegó su fecha o porque tocaste «Terminar la oferta».
3. En Hoy aparece «Sacá el cartel de…», con el día en que terminó.
4. Tocás «Ya lo saqué» y se va. No pide PIN. Si no lo tocás, sigue ahí: no vence solo.

Hay un aviso por oferta, no por papel: si imprimiste tres copias, es uno solo. Si corrés la fecha de una oferta vencida que no tuvo ventas, el aviso se va porque la oferta volvió a estar vigente.

**Qué no hace:**
- No avisa por la **«Lista de ofertas»** (el papel con todas juntas) ni por los carteles hechos fuera del sistema.
- No avisa los días en que la oferta no rige (una oferta «solo viernes», un martes).
- No avisa si cambiás el precio con la oferta en curso. Es una decisión ya tomada (`docs/ideas.md`, 2026-12-16).

## La tira de estante para almacén
Un dibujo nuevo, «Estante», con «OFERTA» en lugar de «HOY EN VERDULERÍA». Lleva el nombre, el precio, el de antes si hay ahorro, la vigencia y el precio por kilo o litro. Sirve para cualquier oferta de precio y es el primero de la lista. «Verdulería» queda para elegirlo cuando corresponda.

## Cambio en RF-16
**Texto actual** (parte): «Se pueden imprimir varias ofertas en lote y una «Lista de ofertas» vigentes en un ticket. Los modelos de cartel del sistema también se pueden eliminar y volver a poner, salvo los que hacen falta para que ninguna oferta quede sin cartel (Verdulería, 2x1, Combo, Precio, Condición y al menos uno entre Precio gigante y De la semana).»

**Texto propuesto:** «Se pueden imprimir varias ofertas en lote y una «Lista de ofertas» vigentes en un ticket. **La tira de estante de una oferta de precio tiene dos modelos: «Estante», para cualquier producto, y «Verdulería».** Los modelos de cartel del sistema también se pueden eliminar y volver a poner, salvo los que hacen falta para que ninguna oferta quede sin cartel (**Estante**, 2x1, Combo, Precio, Condición y al menos uno entre Precio gigante y De la semana).»

**Se agrega al final** (después de «si no sirve para la oferta o el lugar, se usa el último usado.»):

> El sistema anota de qué ofertas se imprimió un cartel (en la Epson, si salió al menos una copia; en A4, al armar el PDF). Cuando la oferta termina, por fecha o a mano, la pantalla Hoy avisa «Sacá el cartel de…» hasta que el Dueño toca «Ya lo saqué», sin PIN. Hay un aviso por oferta, no por copia. La «Lista de ofertas» no se anota.

## Cambio en 7.2 (modelo de datos)
**Texto actual:**

```
    OFERTA ||--o{ COLA_CARTEL : se_imprime_en
```

**Texto propuesto:**

```
    OFERTA ||--o{ COLA_CARTEL : se_imprime_en
    OFERTA ||--o| OFERTA_CARTEL : tiene_colgado

    OFERTA_CARTEL {
        int oferta_id PK "FK; una fila por oferta"
        datetime impreso_en "la última vez que se imprimió"
        datetime sacado_en "NULL = no se marcó; vuelve a NULL si se imprime de nuevo"
        int sacado_por FK "NULL si no se marcó"
    }
```

Va en una tabla aparte porque la base no deja modificar una oferta terminada, y «Ya lo saqué» se toca justamente entonces. El aviso se calcula: hay cartel impreso, no se marcó como sacado y la oferta terminó o venció. No se suma una máquina de estados: 7.4 no cambia.

## Cambio en HU-11
**Texto actual:** ningún escenario habla del cartel después de terminar la oferta. Se agregan al final:

```gherkin
  @PC-5
  Escenario: Aviso para sacar el cartel
    Dado que imprimí un cartel de la oferta "Yerba 1kg a $3.500", vigente hasta el domingo
    Cuando el lunes abro Hoy
    Entonces veo "Sacá el cartel de Yerba 1kg a $3.500"
    Y al tocar "Ya lo saqué" el aviso se va y no vuelve

  @PC-5
  Escenario: Sin cartel no hay aviso
    Dado que la oferta "Fideos a $900" terminó y nunca imprimí su cartel
    Cuando abro Hoy
    Entonces no veo ningún aviso de esa oferta
```

## Cambio en la sección 11 (pantallas)
**Texto actual** (parte de la fila «Etiquetas y carteles»): «El botón «Etiquetas» de Productos, el «Cartel» de cada oferta y `Alt+E` en la caja abren esta pantalla con lo que corresponde ya elegido; «Lista de ofertas» se imprime desde la pestaña de carteles (propuesta 0061)»

**Texto propuesto:** el mismo, y se agrega: «**. Cuando termina una oferta con cartel impreso, Hoy avisa que hay que sacarlo (propuesta 0134)**»

## Prueba nueva en la sección 8.1
**Texto actual:** no existe. **Se agrega** con el siguiente número libre (otras propuestas pendientes también suman casos) y se suma a la fila OBJ-06 de 8.2:

> | **CP-NN** | Aviso de cartel colgado (RF-16) | Cuatro ofertas: una con cartel en la Epson, una con PDF A4, una sin cartel y una cuyo cartel no salió porque la impresora no respondió; adaptador falso de impresora | Al vencer o terminarlas, avisan solo las dos primeras. «Ya lo saqué» las quita; tocarlo dos veces no cambia nada. Vigentes, no avisan. El Cajero no puede ver ni marcar los avisos. | Positivo / Negativo |

## Qué se ve y dónde
El dibujo se hace después de la aprobación.

- **Hoy, en «Hay que resolver»:** un renglón «Sacá el cartel de Yerba 1 kg a $3.500.», debajo «Terminó ayer. La caja ya cobra el precio normal.» y el botón «Ya lo saqué». Va después de lo que tiene que ver con plata o facturas.
- **Si terminan varias juntas** (más de tres): un solo renglón, «Sacá los carteles de 6 ofertas.», con los nombres debajo y «Ya los saqué».
- **Al tocar «Terminar la oferta»,** si tiene cartel, la ventana suma «Acordate de sacar el cartel.».
- **Etiquetas y carteles › Carteles:** en «Estante», el modelo nuevo «Estante» primero. También aparece en «Modelos».

El Cajero no ve Hoy ni imprime carteles, así que no ve el aviso.

## Los otros dibujos del punto D38
No entran en esta propuesta. Quedan así, para hacerlos de a uno si los pedís:

| Pedido | Qué falta | Tamaño |
| :--- | :--- | :--- |
| «Guardar imagen» en WhatsApp, si no se puede copiar | Un botón. El documento maestro ya lo prevé para el celular (CU-04) | Chico |
| Logo del local en la imagen de WhatsApp | CU-04 ya dice «con logo». Hace falta poder subirlo en Configuración | Chico a medio |
| Cartel «Fiestas» | Solo el dibujo (A4). El diseño aprobado el 2026-12-23 lo dejó afuera a propósito | Chico |
| Cartel «Producto nuevo» | No sale de una oferta, así que necesita otra entrada | Medio |
| Precios por cantidad (1, 2, 3 o más) | La oferta tiene un solo escalón: cambia el cálculo de la caja. Necesita su propia propuesta | Grande |

Mientras tanto, «Fiestas» se puede hacer subiendo un modelo propio para la Epson.

## Impacto
- **Requisitos / CP:** RF-16, HU-11 y un CP nuevo. RN-18 (cómo se aplican las ofertas) y RN-21 (PIN y auditoría) no cambian: imprimir un cartel tampoco se audita hoy (ADR 0068).
- **Tareas del plan:** dos tareas chicas e independientes: el aviso y la tira. En cada una, primero Go y la API; después la pantalla, con el dibujo aprobado.
- **Migraciones:** dos, una por tarea (el número se reserva al programar; la última es la 0109).
  - Aviso: la tabla `oferta_cartel`. Al crearla, toma de `cola_cartel` las ofertas que siguen vigentes y ya tienen cartel de la Epson. Las terminadas no, para no llenar Hoy de avisos viejos.
  - Tira: `modelo_cartel_fijo` solo acepta una lista cerrada de modelos (migración 0066). Hay que rehacer esa tabla para sumar «Estante», sin perder cuáles eliminó el Dueño ni cuál usa siempre.
- **Código (backend, `ofertas`):** anotar en `imprimirCopias` y en `CartelesPDF`; dos rutas nuevas, solo del Dueño, para ver los avisos y marcar «Ya lo saqué»; el modelo nuevo en `modelosPartes` y `modelos_fijos.go`. Si falla la anotación, el cartel sale igual y queda en el registro.
- **Pantallas:** `Hoy.svelte` (sus renglones hoy solo llevan enlaces; este necesita un botón que hace algo), `ConfirmarTerminar`, `MoldeTira` y la lista de modelos.
- **Caja, precios y red:** sin cambios. Funciona sin internet.
- **Pruebas:** de tabla para cuándo avisa (vigente, vencida, terminada, sacada, reimpresa); de integración con la impresora falsa que falla en la primera y en la segunda copia, el PDF, los permisos y la migración; Vitest para Hoy y el dibujo; y la e2e de carteles.
- **Esfuerzo:** medio, más cerca de chico.

## Riesgos
- **Aviso de más.** Si guardaste el PDF y no lo imprimiste, avisa igual. Se va con un toque.
- **Aviso de menos.** El papel de la «Lista de ofertas» y los carteles hechos a mano no se anotan. El aviso ayuda, pero no reemplaza mirar la góndola.
- **«Ya lo saqué» sin haberlo sacado,** o quedó una segunda copia. El sistema no lo puede saber.
- **No abrir Hoy.** El aviso está solo ahí. Si abre un Cajero y el Dueño no está, nadie lo ve hasta que entre.
- **El último modelo usado.** La pantalla recuerda el último modelo elegido: si era «Verdulería», la primera tira de almacén puede volver a mostrarlo. Se ve en la vista previa y se cambia ahí.

## Alternativas
- **Dejarlo como está.** Los carteles ya llevan la fecha de vigencia impresa; depende de que alguien se acuerde.
- **Que el Dueño marque a mano «Colgué el cartel».** Más exacto, pero es un paso más y se olvida.
- **Avisar en la caja al Cajero.** Llega a quien está en el local, pero suma avisos en la pantalla de venta. Se puede agregar después.
- **Avisar un día antes.** Sirve para planificar, pero Ofertas ya muestra «Vencen pronto», y sacar el cartel antes de tiempo también está mal.
- **Usar solo la cola de la Epson, sin tabla nueva.** No alcanza: no sabe de las hojas A4 ni dónde guardar «Ya lo saqué».

## Recomendación
Aprobarla con las dos partes: el aviso y la tira de almacén. La tira conviene primero, porque hoy sale con un texto equivocado. El aviso rinde cuando uses ofertas seguido.

**Para decidir:**
1. ¿El aviso va solo en Hoy, que ves vos, o también en la caja, para el Cajero? Recomendado: solo en Hoy, para empezar.
2. ¿La hoja A4 cuenta como cartel impreso, aunque solo hayas guardado el PDF? Recomendado: sí; es mejor un aviso de más.
3. De los otros dibujos, ¿cuál querés después? Recomendado: «Guardar imagen», que es el más chico.

## Respuesta del Dueño (2026-12-25)

Se aprobó la opción recomendada: aviso solo en Hoy; la hoja A4 cuenta como impresa; «Guardar imagen» como próximo dibujo (2026-12-25).
