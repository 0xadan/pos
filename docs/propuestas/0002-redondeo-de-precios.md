# Propuesta 0002 — El redondeo es del precio de venta, no del cobro

- Estado: aprobada (2026-11-29), con los criterios por defecto
- Pedida por: el Dueño (2026-11-29), después de cerrar T-PC1-02
- Reemplaza: la propuesta 0001 en lo que toca a RF-40 y a la clave de 10.5. De la 0001 queda vigente el punto de RN-08.
- Secciones del documento maestro: RF-40, RN-04, RN-08, HU-18, HU-06, CP-43, modelo de datos 7.2 (`VENTA`, `ITEM_VENTA`), tabla de decisiones, 10.5 y la matriz de trazabilidad.

## Motivo
El requisito original se entendió mal. En la caja no se redondea ningún cobro, ni en efectivo ni con otros medios de pago. El redondeo se aplica al **precio de venta** cuando el sistema lo calcula:
- al crear un producto a partir del costo más el margen;
- al aplicar un aumento masivo por porcentaje.

El precio se redondea **siempre hacia arriba** al múltiplo configurado: hoy $50 y más adelante $100. Por ejemplo, $1.130 queda en $1.150 y $1.180 en $1.200. Como cambia el precio del producto, no agrega líneas al ticket ni depende del medio de pago.

Sobre RN-08: siguen existiendo los descuentos y recargos sobre el total de la venta (`E`/`D`), así que el Dueño aprueba la opción B del ADR 0004. Cada parte del prorrateo se trunca hacia cero y el resto va al ítem de mayor importe.

## Criterios por defecto (para confirmar junto con la propuesta)
- Un precio que ya es múltiplo del valor configurado no cambia ($1.150 queda en $1.150).
- Con múltiplo `0` no se redondea.
- Solo se redondean los precios que **calcula** el sistema. Un precio que el Dueño escribe a mano se guarda tal cual.
- Un aumento masivo en `$` (importe fijo) no se redondea: el pedido habla solo de porcentaje.
- La regla vale también para el precio por kg de los pesables cuando se calcula.

## Texto actual → texto propuesto

**RF-40** (fila de la tabla de requisitos)
> Actual: Redondeo configurable de efectivo al múltiplo `redondeo_efectivo_multiplo`, **siempre hacia abajo** (a favor del cliente), registrado como línea de ajuste. Solo afecta al pago en efectivo. | Could | PC-1 | OBJ-01

> Propuesto: Redondeo configurable del **precio de venta calculado** (costo + margen al crear un producto, o aumento masivo por %) al múltiplo `redondeo_precio_multiplo_centavos`, **siempre hacia arriba**. Cambia el precio del producto: no genera líneas en el ticket ni depende del medio de pago. Los cobros no se redondean. | Could | PC-1 | OBJ-04

**RN-04**: se quita la frase "el redondeo de efectivo (RF-40) solo afecta al pago en efectivo".

**RN-08** (fragmento)
> Actual: … el resto del redondeo va al ítem de mayor importe.

> Propuesto: … cada parte se trunca hacia cero y el resto va al ítem de mayor importe (la suma de las partes es exacta).

**HU-18**: se titula "Caja: ingresos y contador", se saca RF-40 de sus requisitos y se elimina el escenario "Redondeo de efectivo a favor del cliente".

**HU-06**: suma RF-40 a sus requisitos y agrega este escenario:
```gherkin
@PC-1
Escenario: Precio redondeado hacia arriba al múltiplo
  Dado que el redondeo de precios está configurado en múltiplos de $50
  Cuando un aumento del 13% sobre un precio de $1.000 da $1.130
  Entonces el nuevo precio es $1.150
  Y si el cálculo da $1.180, el nuevo precio es $1.200
```

**CP-43**
> Actual: Redondeo de efectivo | Múltiplo $50 | Venta de $4.980 en efectivo → línea "Redondeo −$30", total $4.950. | Positivo

> Propuesto: Redondeo de precio | Múltiplo $50 | Un cálculo de $1.130 da $1.150 y uno de $1.180 da $1.200; $1.150 no cambia; con múltiplo 0 no se redondea; ningún cobro se redondea. | Positivo

**Modelo 7.2**
- `VENTA.ajustes_centavos`: "suma de lineas AJUSTE" (se quita "y REDONDEO").
- `ITEM_VENTA.tipo`: `PRODUCTO | GENERICO | PESABLE | AJUSTE | SENA | ENVASE` (se quita `REDONDEO`).

**Tabla de decisiones**
> Actual: Redondeo de efectivo | Siempre hacia abajo (a favor del cliente) | RF-40

> Propuesto: Redondeo de precios | Siempre hacia arriba al múltiplo; los cobros no se redondean | RF-40

**10.5**
- `"redondeo_efectivo_multiplo": 0,` pasa a `"redondeo_precio_multiplo_centavos": 0,`
- El texto "`redondeo_efectivo_multiplo: 0` = sin redondeo" pasa a "`redondeo_precio_multiplo_centavos` va en centavos (5000 = $50, 10000 = $100); 0 = sin redondeo".

**Trazabilidad**: RF-40 y CP-43 pasan de la fila de OBJ-01 a la de OBJ-04.

## Impacto
- **Código (corrección de T-PC1-02):**
  - `dinero/efectivo.go` se reemplaza por `RedondearPrecio`, hacia arriba y con error si el resultado desborda.
  - La clave se renombra en `config/features.json`, `flags.go` y sus pruebas.
  - Se actualizan ADR 0004 y `CHANGELOG`.
- **Plan:**
  - En T-PC1-02 y T-PC1-16 se quita "redondeo de efectivo".
  - T-PC1-20 (aumento masivo) usa `RedondearPrecio`.
  - El alta con costo + margen la toma la tarea del plan que calcule el precio desde el costo.
- **Reglas del proyecto:** `CLAUDE.md` ("El redondeo de efectivo es siempre hacia abajo"), la skill `dinero-centavos`, el rol `revisor-dinero` y la checklist de terminado. Después se regeneran los adaptadores.
- **Datos:** no hay migraciones todavía, así que no se pierde nada.
