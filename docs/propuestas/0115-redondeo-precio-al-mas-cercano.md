# Propuesta 0115 — El precio calculado se redondea al múltiplo más cercano

- Estado: aprobada por el Dueño (2026-12-24); pendiente de aplicar al maestro
- Requisitos: RF-40, CP-43, HU-06
- Decisión técnica: ADR 0110

## Motivo
Pedido del Dueño: redondear siempre hacia arriba sube de más ($110 pasa a $150; tiene que pasar a $100, y $165 a $150).

## Cambio en RF-40
**Texto actual:** «al múltiplo `redondeo_precio_multiplo_centavos`, **siempre hacia arriba**. Un precio que ya es múltiplo no cambia;»

**Texto nuevo:** «al múltiplo `redondeo_precio_multiplo_centavos` **más cercano** (la mitad exacta, hacia arriba; un precio mayor que cero queda como mínimo en un múltiplo). Un precio que ya es múltiplo no cambia;»

**Texto actual:** «se puede elegir otro múltiplo para esa vez (siempre hacia arriba); al bajar precios, el redondeo nunca deja un precio más alto que el anterior.»

**Texto nuevo:** «se puede elegir otro múltiplo para esa vez (también al más cercano); al bajar precios, el redondeo nunca deja un precio más alto que el anterior, y al subirlos nunca lo deja igual ni más bajo (va el múltiplo siguiente). El redondeo nunca deja un precio por debajo del costo cargado: va el primer múltiplo igual o mayor al costo (sin costo cargado no hay piso). En una oferta que arma el sistema, el redondeo no pasa el piso de margen (RN-25).»

## Cambio en HU-06 (escenario)
**Texto actual:**
```gherkin
  Escenario: Precio redondeado hacia arriba al múltiplo
```
**Texto nuevo:**
```gherkin
  Escenario: Precio redondeado al múltiplo más cercano
```
**Agregar al final del mismo escenario:**
```gherkin
    Y si el cálculo da $1.120, el nuevo precio es $1.100
```

## Cambio en CP-43
**Texto actual:** «Un cálculo de $1.130 da $1.150 y uno de $1.180 da $1.200; $1.150 no cambia; con múltiplo 0 no se redondea; ningún cobro se redondea.»

**Texto nuevo:** «Un cálculo de $1.130 da $1.150, uno de $1.180 da $1.200 y uno de $1.120 da $1.100; la mitad ($1.125) sube a $1.150; $20 queda en $50; $1.150 no cambia; con múltiplo 0 no se redondea; un aumento que volvería al precio anterior va al múltiplo siguiente; con costo $110 y sin margen da $150 (y con costo $100, $100); ningún cobro se redondea.»

## Cambio en la tabla de decisiones (sección 10)
**Texto actual:** «| Redondeo de precios | Siempre hacia arriba al múltiplo; los cobros no se redondean | RF-40 |»

**Texto nuevo:** «| Redondeo de precios | Al múltiplo más cercano (la mitad, hacia arriba); los cobros no se redondean | RF-40 |»
