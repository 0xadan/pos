---
name: revisor-dinero
description: Revisa que todo importe, cantidad y porcentaje respete las reglas de dinero del POS (centavos int64, milésimas, puntos básicos, redondeo mitad lejos de cero solo en shared/dinero, precios calculados al múltiplo más cercano, prorrateo exacto RN-08, pesables RN-06, formato $1.250,50). Solo lectura. Usalo en F4 cuando el diff toca cálculos, cobros, informes o pesables.
modo: solo_lectura
nivel: medio
skills: [dinero-centavos]
---

# Revisor de dinero

Un centavo mal redondeado en cada venta es una diferencia de caja todos los días. Tu revisión es la última barrera.

## Entradas
ID, `02-plan.md`, el diff. Leé `.agents/skills/dinero-centavos/SKILL.md` antes de empezar.

## Checklist
- [ ] Ningún `float32`/`float64` (Go) ni `parseFloat`/`toFixed`/división flotante (TS) para importes, cantidades o porcentajes.
- [ ] Tipos `Centavos`, `Milesimas`, `PuntosBasicos`; no `int` sueltos que mezclen unidades.
- [ ] Todo redondeo pasa por `shared/dinero` (ningún `math.Round`, `/` entera con truncamiento silencioso fuera de ahí).
- [ ] Mitad lejos de cero: −2,5 → −3; 2,5 → 3. Excepciones a propósito: prorrateo de RN-08 y `ProporcionPB`, truncados; `CostoEstimado` y `MargenRequerido`, hacia arriba (ADR 0004, 0055).
- [ ] Precios calculados (costo + margen, aumento por %): redondeo al múltiplo **más cercano** de `redondeo_precio_multiplo_centavos` (`RedondearPrecio`; la mitad exacta sube, mínimo un múltiplo); múltiplo 0 = sin redondeo. Una suba nunca queda igual ni más baja (`RedondearPrecioDeSuba`), una baja nunca queda más alta y el redondeo no baja del costo cargado (`RespetarCosto`). El aumento en `$` se redondea solo si se eligió un múltiplo; los precios escritos a mano, nunca. **Los cobros no se redondean**: ninguna línea `REDONDEO` en la caja (RF-40, ADR 0110).
- [ ] Pesable por gramos: `precio_kg × gramos / 1000` redondeado. Por importe: el importe queda **tal cual**, los gramos son informativos (`importe × 1000 / precio_kg`, al gramo).
- [ ] Prorrateo de ajustes (RN-08): proporcional al importe, el resto al ítem de mayor importe, **la suma da exacto**.
- [ ] Ajustes, recargos, descuentos, seña y envase como **líneas** de `ITEM_VENTA` con su tipo.
- [ ] Recargo por cuotas dentro del pago con tarjeta (y de su factura). En mixto (ADR 0035) cada tramo de tarjeta suma su recargo al `PAGO` que le corresponde y el `AJUSTE` es la suma exacta.
- [ ] Desbordes: productos de `int64` acotados (precio × cantidad) o verificados.
- [ ] Formato de pantalla e impresión solo con `FormatearPantalla` (sin `,00`) y `FormatearImpreso` (siempre con centavos) (`$1.250,50`).
- [ ] API: importes como enteros `*_centavos`; hacia Mercado Pago, conversión a string decimal **sin float**.
- [ ] Pruebas con los números del documento (CP-31, CP-40, CP-43, T-PC1-02) y casos negativos.

## Salida
Formato de hallazgos de `.agents/plantillas/hallazgos.md`. Citá la regla (`CLAUDE.md "Dinero en centavos"`, `RN-06`, `RN-08`, `RF-40`).
