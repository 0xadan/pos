# Propuesta 0135 — Aviso de mucho efectivo en el cajón

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto D40
- Sección del documento maestro: RF-20, HU-18, 10.5, sección 11, matriz 8.2 y un CP nuevo
- Decisión técnica: no hace falta un ADR nuevo

## Motivo
En un día de mucha venta el cajón se va llenando y nada te recuerda sacar plata. Queda efectivo de más a la vista, y a la noche hay más para contar.

El sistema ya sabe cuánto efectivo debería haber (RN-22), pero solo lo dice si lo preguntás. Esta propuesta suma un aviso: elegís un monto y, cuando el cajón llega a ese monto, la caja te dice «Conviene hacer un retiro.».

Hay un cuidado. Hoy el cajero cuenta la plata al cierre **sin saber cuánto debería haber**, y por eso el conteo sirve de control. Si el aviso le apareciera a él, ya sabría que hay «al menos tanto». Por eso el aviso **solo te aparece a vos**, y no dice cuánto hay.

## Qué se propone
1. **Un monto, elegido por vos** en Configuración, con tu PIN. Viene apagado (0).
2. **Se compara con el efectivo que debería haber:** fondo fijo, más lo que entró, menos lo que salió. Incluye el fondo fijo.
3. **Aparece solo si vos entraste con tu PIN** en esa caja y sigue tu nombre puesto. Si está un cajero, no aparece nada.
4. **No frena nada:** no suena, no tapa la pantalla y se puede seguir vendiendo y escaneando.
5. **Se va solo** cuando un retiro, un pago a proveedor u otra salida deja el cajón por debajo del monto. Si lo cerrás con la X, vuelve en una hora si todavía hay de más.

Ejemplo, con el aviso en $200.000 y un fondo fijo de $20.000:

| Qué pasa | Debería haber | Si estás vos con tu PIN | Si está un cajero |
| :--- | ---: | :--- | :--- |
| Ventas en efectivo por $170.000 | $190.000 | Nada | Nada |
| Otra venta de $10.000 | $200.000 | «Conviene hacer un retiro.» | Nada |
| Retirás $150.000 | $50.000 | Se va | Nada |

## La decisión: ¿quién ve el aviso?
| | A. Solo vos, con tu PIN puesto (recomendada) | B. Cualquiera que esté en la caja |
| :--- | :--- | :--- |
| A favor | El cajero sigue contando sin pistas | Avisa aunque no estés |
| En contra | Si no estás en la caja, nadie se entera en ese momento; lo ves al entrar con tu PIN | El cajero sabe que hay al menos ese monto. El conteo del cierre controla menos |

La A es la que respeta lo que RF-20 dice hoy. Si casi nunca atendés vos la caja, el aviso te va a servir poco.

## Cambio en RF-20
**Texto actual:**

> Fuera del cierre, el efectivo que debería haber en el cajón lo ve solo el Dueño (verificado o con su PIN) y queda auditado; al Cajero no se le muestra.

**Texto propuesto:**

> Fuera del cierre, el efectivo que debería haber en el cajón lo ve solo el Dueño (verificado o con su PIN) y queda auditado; al Cajero no se le muestra. **Aviso de retiro:** el Dueño puede fijar un monto (`efectivo_aviso_retiro_centavos`; 0 = apagado). Cuando el efectivo esperado (RN-22) es igual o mayor, la caja avisa «Conviene hacer un retiro.», sin decir cuánto hay ni cuál es el monto, y solo si el operador es el Dueño verificado. No bloquea ni suena, no pide PIN y no se audita, porque no muestra el efectivo. Al Cajero no se le muestra el aviso ni el monto elegido. Se va cuando el efectivo esperado baja del monto; cerrado a mano, vuelve una hora después si sigue igual.

## Cambio en 10.5
**Texto actual:**

```text
  "cert_arca_alerta_dias": 30
}
```

**Texto propuesto:**

```text
  "cert_arca_alerta_dias": 30,
  "efectivo_aviso_retiro_centavos": 0
}
```

Y después del párrafo de `fiado_plazo_dias`:

> `efectivo_aviso_retiro_centavos` va en centavos (20000000 = $200.000); 0 = sin aviso (RF-20). Rige al instante y no se le envía al Cajero.

## Cambio en la sección 11
**Texto actual (fila Caja):**

> avisos (notas del turno en PC-4; tarjeta de venta cruzada en PC-5)

**Texto propuesto:**

> avisos (notas del turno y aviso de retiro, solo para el Dueño, en PC-4; tarjeta de venta cruzada en PC-5)

**Texto actual (fila Configuración):**

> **La caja:** atajos y lector, genéricos, búsqueda y más usados, fiado, precios y stock.

**Texto propuesto:**

> **La caja:** atajos y lector, genéricos, búsqueda y más usados, aviso de retiro, fiado, precios y stock.

## Lo que no cambia
- **RN-21:** no lleva filas nuevas. Elegir el monto ya entra en «Cambio de configuración, feature flags o usuarios» (con PIN y auditoría). Ver la cifra sigue siendo `EFECTIVO_ESPERADO_VISTO`.
- **RN-22:** la cuenta del efectivo esperado es la misma.
- **Sección 5:** no hay teclas nuevas; el retiro sigue en `R`.

## Escenarios nuevos (HU-18)
**Texto actual:**

> * **HU-18 — Caja: ingresos y contador** *(RF-67, RF-68, RF-69, RN-22)*

**Texto propuesto:**

> * **HU-18 — Caja: ingresos y contador** *(RF-20, RF-67, RF-68, RF-69, RN-22)*

```gherkin
  @PC-4
  Escenario: Aviso de retiro para el Dueño
    Dado que el aviso de retiro está en $200.000 y el efectivo esperado es $190.000
    Y que el operador es el Dueño, que entró con su PIN
    Cuando cobro una venta de $10.000 en efectivo
    Entonces la caja avisa "Conviene hacer un retiro." sin mostrar ningún monto
    Y puedo seguir escaneando sin cerrar el aviso
    Y cuando con "R" retiro $150.000, el aviso se va

  @PC-4
  Escenario: El Cajero no ve el aviso de retiro
    Dado que el aviso de retiro está en $200.000 y el efectivo esperado es $250.000
    Cuando el operador es un Cajero
    Entonces la caja no muestra el aviso ni el monto elegido
    Y cuando el Dueño entra con su PIN, el aviso aparece
```

## Prueba nueva (el número CP se asigna al aplicarla)
> | **CP-NN** | Aviso de retiro (RF-20) | Aviso en $200.000; fondo fijo $20.000; ventas en efectivo | Con $199.999,99 no avisa; con $200.000 avisa al Dueño verificado, sin cifras. Al Cajero y al Dueño sin PIN no les avisa ni les llega el monto. Una venta por transferencia no lo cambia. Un retiro que baja del monto lo saca. En 0 no avisa nunca. | Borde |

En la matriz 8.2 se suma a OBJ-07.

## Qué se ve en la pantalla
El dibujo se hace después de la aprobación. La caja la aprueba el Dueño.

- **Caja, renglón de avisos** (el mismo de las notas del turno y la impresora): «Conviene hacer un retiro.», con el botón «Hacer un retiro» y la X para cerrar. El botón abre la ventana de siempre, la de `R`. Tiene la prioridad más baja: un cobro por QR sin ticket, la impresora o una nota van primero, y este queda en «Ver 1 aviso más».
- **Con el cobro abierto** no aparece; espera a que termine.
- **Configuración › Caja y teclas:** «Avisarme cuando en el cajón haya», con un campo en pesos. Debajo: «0 = no avisar. Cuenta también el fondo fijo. Solo lo ves vos, cuando entraste con tu PIN.» Un cajero que mira Configuración no ve este campo.

## Impacto
- **Requisitos / CP:** RF-20, HU-18 y un CP nuevo.
- **Tareas del plan:** una, chica. Primero Go y la API; la pantalla, con el dibujo aprobado.
- **Migraciones:** ninguna. El monto va en `features.json`. Si la PC ya instalada no tiene la clave, vale 0.
- **Backend (`contabilidad` y `shared/flags`):** la llave nueva, editable y con efecto inmediato, que no acepta negativos; y una consulta que responde solo sí o no, sin cifras, para el Dueño verificado y vedada al Cajero. Usa la cuenta que ya existe (`EfectivoEsperadoTurno`).
- **Que el monto no se filtre:** hoy `GET /api/configuracion` le manda todas las llaves también al Cajero. Hay que sacarle esta en la respuesta, no solo en la pantalla. Tampoco va a los avisos de salud (`GET /api/salud/avisos`), porque el Cajero puede pedirlos. Y si se guarda otra llave desde la sesión de un cajero con tu PIN, el monto elegido no se tiene que perder por no haber llegado a esa pantalla.
- **Pantallas:** `CajaAvisos`, `avisosCaja` y `FlagsCaja`. La caja pregunta al abrir, cuando entra el Dueño y después de cada operación que mueve efectivo; nunca antes de cerrar la venta. Si la consulta falla, no muestra nada y se sigue vendiendo.
- **Pruebas:** tabla del límite (justo, un centavo menos, apagado); permisos y respuesta sin monto para el Cajero; Vitest del aviso (prioridad, cerrar, volver en una hora, foco sin tocar); una prueba de caja que cobra, ve el aviso y retira.
- **Funciona sin internet.** El asistente de IA no lo usa.
- **Esfuerzo:** chico.

## Riesgos
- **Te vas y dejás tu usuario puesto.** Tu PIN sigue valiendo hasta que tocás «Salir», entra otro o se reinicia el sistema. El que quede en la caja vería el aviso. Ya pasa hoy con la cifra del cajón: hay que salir al irse.
- **Trabajás sin haber puesto el PIN.** Al prender la PC, la caja arranca a tu nombre pero sin PIN, y ahí el aviso no aparece. Es a propósito: cualquiera puede estar usando esa pantalla.
- **Un monto muy bajo** avisa todo el día y se deja de mirar.
- **Quedarte sin cambio** por retirar de más. El aviso no dice cuánto sacar.
- **No es una medida exacta.** Es lo que debería haber según lo anotado. Si alguien sacó plata sin registrarla, el sistema no lo sabe.

## Alternativas
- **Dejarlo como está.** «Efectivo en el cajón», en Hoy, ya te dice la cifra cuando la pedís. Hay que acordarse.
- **Mostrarlo a todos (B).** Sirve más si nunca estás en la caja, pero le da una pista al que después cuenta.
- **Avisar por cantidad de ventas o por hora,** a todos («Son las 18: ¿toca un retiro?»). No da pistas del monto, pero avisa también con el cajón vacío.
- **Obligar a hacer el retiro para seguir vendiendo.** Frena la fila. Descartada.

## Recomendación
Aprobarla con la **opción A** y dejarla apagada al principio. Después de dos o tres semanas, mirá el efectivo de los Cierres Z y elegí el monto. No es urgente: es prevención.

## Preguntas para el Dueño
1. ¿El aviso lo ves solo vos, cuando entraste con tu PIN (A, recomendada), o también los cajeros (B)?
2. ¿Está bien que arranque apagado y elijas el monto después de ver unas semanas de cierres (recomendado)?
3. Si lo cerrás sin retirar, ¿está bien que vuelva en una hora (recomendado)?

## Queda afuera
- Sugerir cuánto retirar o llevar una caja fuerte aparte.
- Avisarte al celular (la fase Android todavía no está).

## Respuesta del Dueño (2026-12-25)

Se aprobaron las tres opciones recomendadas: aviso solo para el Dueño con su PIN, arranca apagado y vuelve en una hora (2026-12-25).
