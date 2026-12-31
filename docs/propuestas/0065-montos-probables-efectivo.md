# Propuesta 0065 — Botones de efectivo con los montos probables del total

- Estado: rechazada por delegación del Dueño (2026-12-30). Siguen los billetes fijos de RF-67, que se acumulan: el lienzo vigente, «POS desde cero», no dibuja los montos probables, y cambiaría la costumbre del cajero
- Detectada en: implementación del lienzo «POS — Todas las pantallas y flujos», versión `1797783542-64be` (2026-12-20)
- Sección del documento maestro: 3 (RF-67), 5 (mapa de atajos: `Espacio` y `F6`), 6 (HU-18, escenario «Billetes rápidos acumulados») y CP-31

## Motivo
El lienzo nuevo dibuja los cuatro botones de efectivo del cobro con **los montos con que suele pagar el cliente para ese total**, en lugar de billetes fijos. Nota del lienzo (`cobro-f0n`): «Los atajos de efectivo son los montos probables para ese total ($20.100 · $21.000 · $25.000 · $30.000)», para un total de $20.050.

Eso contradice RF-67, que fija `F5` $1.000, `F6` $2.000, `F7` $10.000 y `F8` $20.000 y dice que **se acumulan**, y su escenario Gherkin. Como cambia cómo trabaja el cajero, no se aplicó: la app sigue con los billetes de RF-67, y el resto del diseño de la versión 64be sí está hecho.

## Texto actual
RF-67:
> Billetes rápidos en el cobro en efectivo: `F5` $1.000, `F6` $2.000, `F7` $10.000, `F8` $20.000 (se **acumulan**: `F5` dos veces = $2.000) y `J` justo (dentro del modal de cobro), con vuelto inmediato. `Retroceso` borra el importe entregado.

HU-18:
> Escenario: Billetes rápidos acumulados — Dado una venta de $1.700 en efectivo, cuando presiono "F5" dos veces, entonces el importe entregado es $2.000 y el vuelto $300.

CP-31: Venta de $7.300 en efectivo; `F7` ($10.000) muestra vuelto $2.700 y `Enter` cierra.

## Texto propuesto
RF-67:
> Montos rápidos en el cobro en efectivo: cuatro botones con los montos probables para el total en efectivo, que es el total redondeado hacia arriba a $100, $1.000, $5.000 y $10.000, siempre crecientes. Por ejemplo, con $20.050 son $20.100, $21.000, $25.000 y $30.000. Van en `F5`…`F8`. Cada uno **pone** ese monto como importe entregado (no se acumulan). `J` es justo. El vuelto se ve al instante. `Retroceso` borra el importe entregado.

HU-18, escenario nuevo en lugar de «Billetes rápidos acumulados»:
> Escenario: Montos rápidos probables — Dado una venta de $20.050 en efectivo, entonces los montos rápidos son $20.100, $21.000, $25.000 y $30.000; cuando presiono "F6", el importe entregado es $21.000 y el vuelto $950.

CP-31: Venta de $7.300 en efectivo; `F7` ($10.000, el redondeo a $5.000 da $10.000) muestra vuelto $2.700 y `Enter` cierra. CP-31 no cambia de resultado.

Sección 5: «en efectivo, `F5`…`F8` montos rápidos probables y `J` justo»; en `F6`, «en el modal de efectivo es el segundo monto rápido».

## Impacto
- **Requisitos y CP:** RF-67, HU-18 (un escenario) y CP-31, que da el mismo resultado.
- **Cajero:**
  - Para el total más común alcanza un toque.
  - Se pierde la suma de billetes: con un total de $1.700 que se paga con $1.000 + $1.000, hoy se toca F5 dos veces y con la propuesta se toca el monto de $2.000.
  - Si el cliente paga con una combinación rara, se escribe el monto con el teclado.
- **Código:** ya se probó en esta tanda y se volvió atrás.
  - Se rehace con una función `montosProbables` en `frontend/src/lib/cobro.ts`, los rótulos en `PanelEfectivo.svelte` y el despacho en `ModalCobro.svelte`.
  - Hay que actualizar `caja-cobro.spec.ts`, `cobro-diseno.spec.ts`, `caracterizacion-atajos.spec.ts` y `src/lib/testdata/despachoCaja.json`.
  - El backend no cambia.
- **Atajos:** las acciones `billete_1000`…`billete_20000` de `config/atajos.json` conviene renombrarlas a `monto_rapido_1`…`4` (las teclas no cambian).

## Alternativas
1. **Quedarse con RF-67** y pedir que el lienzo dibuje $1.000 · $2.000 · $10.000 · $20.000.
2. **Mixto:** los cuatro probables a la vista y que tocar de nuevo el mismo botón sume, aunque es menos claro.
3. **Probables en pantalla y billetes en las teclas:** dos comportamientos para lo que se ve igual. No se recomienda.
