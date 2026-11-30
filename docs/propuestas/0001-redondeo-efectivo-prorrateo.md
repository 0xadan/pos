# Propuesta 0001 — Redondeo de efectivo (importe menor que el múltiplo), unidad de la clave y prorrateo de RN-08

- Estado: reemplazada por 0002 (RF-40 y 10.5); el punto de RN-08 pasa a 0002
- Detectada en: T-PC1-02 (revisión ronda 1, hallazgo 5; verificación 05-verificacion.md)
- Sección del documento maestro: RF-40 (con CP-43 y HU-18), RN-08, sección 10.5 (feature flags)

## Motivo
1. **RF-40 no dice qué pasa si el importe es menor que el múltiplo.** Con múltiplo de $50 y una venta de $30 en efectivo, el texto "siempre hacia abajo" dejaría el total en $0. El Dueño decidió que no se redondea en ese caso (los precios van en saltos de $50, y más adelante de $100 por la inflación). La regla está en el código (`RedondearEfectivo`) y en `docs/decisiones/0004-dinero-y-redondeos.md`, pero el documento maestro no la tiene.
2. **La clave `redondeo_efectivo_multiplo` (10.5) no tiene unidad.** El código la trata en centavos (5000 = $50; 0 = sin redondeo). Otras claves de la misma sección ya dicen la unidad en el nombre (`arca_tope_consumidor_final_centavos`), así que conviene escribirla igual o aclarar la unidad en el comentario.
3. **RN-08 no dice que las partes del prorrateo se truncan.** El texto actual dice "el resto del redondeo va al ítem de mayor importe", y el redondeo al centavo es mitad lejos de cero (RNF-12). Con esa regla, el resto puede invertir el signo del ítem mayor (`-3` entre seis ítems de `1`). El Dueño aprobó truncar las partes hacia cero y dar el resto al de mayor importe (ADR 0004, opción B).

## Texto actual
> **RF-40** — Redondeo configurable de efectivo al múltiplo `redondeo_efectivo_multiplo`, **siempre hacia abajo** (a favor del cliente), registrado como línea de ajuste. Solo afecta al pago en efectivo.

> **RN-08** (fragmento) — … Para los informes por producto y rubro, un ajuste total se prorratea entre los ítems en proporción a su importe; el resto del redondeo va al ítem de mayor importe. …

> **10.5** — `"redondeo_efectivo_multiplo": 0,`

## Texto propuesto
> **RF-40** — Redondeo configurable de efectivo al múltiplo `redondeo_efectivo_multiplo` (en centavos: 5000 = $50; 0 = sin redondeo), **siempre hacia abajo** (a favor del cliente), registrado como línea de ajuste. Solo afecta al pago en efectivo. **Si el importe es menor que el múltiplo, no se redondea.**

> **RN-08** (fragmento) — … Para los informes por producto y rubro, un ajuste total se prorratea entre los ítems en proporción a su importe; **cada parte se trunca hacia cero** y el resto va al ítem de mayor importe (ese ítem puede recibir hasta n−1 centavos de más, donde n es la cantidad de ítems; la suma de las partes es exacta). …

> **10.5** — `"redondeo_efectivo_multiplo": 0,   // en centavos: 5000 = $50; 0 = sin redondeo`

## Impacto
- Requisitos / CP: RF-40 y CP-43 (sin cambio en el escenario de HU-18: $4.980 → $4.950 sigue igual). Se sugiere agregar un caso: importe menor que el múltiplo (por ejemplo, $30 con múltiplo de $50 → sin línea de redondeo, total $30). RN-08 sin CP propio hoy; la prueba de prorrateo queda en `dinero`.
- Tareas del plan: T-PC1-16 (línea de redondeo y cobro) tiene que respetar la regla de importe menor. T-PC5-06 (informes por producto y rubro) tiene que mostrar el prorrateo con el resto en el ítem de mayor importe.
- Código ya hecho: `backend/internal/shared/dinero/efectivo.go` y `prorrateo.go` ya cumplen las tres reglas. `flags.go` ya dice la unidad. Sin cambios de código si se aprueba.

## Alternativas
- Renombrar la clave a `redondeo_efectivo_multiplo_centavos`: más claro, pero cambia `features.json` y las pruebas de `flags`. Se deja como alternativa si el Dueño prefiere el nombre explícito.
- Para RN-08, prorrateo por método del mayor resto (ADR 0004, opción C): reparto más parejo entre ítems. Se descartó por la regla de "resto al mayor" que ya figura en el documento maestro.
- Para RF-40, redondear importes menores a $0: descartado, regalaría la mercadería.
