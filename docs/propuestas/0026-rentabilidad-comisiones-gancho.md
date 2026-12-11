# Propuesta 0026 — Rentabilidad neta con comisiones de cobro y mapa de productos

- Estado: **aprobada (2026-12-10)**, pendiente de aplicar al documento maestro
- Detectada en: pedido del Dueño (2026-12-10), revisión de ideas. No es parte de una tarea en curso.
- Sección del documento maestro: 2.6 (RF-22), 4 (RN-17 y RN-26 nueva), 6 (HU-12), 7.2 (`COMISION_COBRO` nueva y `PAGO`), 8.1 (CP-66 y CP-67), 8.2, 9.

## Motivo

RF-22 pide «rentabilidad neta», pero el documento no dice qué se resta para llegar a lo «neto». Hoy solo se cuentan el costo del producto (real o estimado, RN-17) y los ajustes prorrateados (RN-08). Las comisiones que cobran Mercado Pago y la terminal por cada QR, transferencia o tarjeta (con cuotas, más caras) no aparecen en ningún lado:

- `CUENTA_COBRO` (7.2) no tiene ningún dato de comisión.
- `PAGO` (7.2) tampoco.
- El código de `backend/internal/pagos` no lee ni guarda comisiones. La respuesta de pagos de MP que se usa hoy (`pagoRespuesta`) solo lee monto, estado, medio y referencias.

Resultado: un producto que se vende casi siempre con tarjeta en cuotas puede parecer rentable y no serlo.

Además, el Dueño quiere saber qué rol cumple cada producto. Hay productos que se venden mucho con poco margen pero «traen» tickets grandes (gancho). Otros venden mucho y dejan buen margen (estrella). Otros casi no rotan (inmovilizados). Y otros pierden plata después de comisiones (a revisar). Hoy el ranking de RF-22 muestra unidades, monto y ganancia, pero no esta lectura.

## Texto actual

> | **RF-22** | Ranking de más vendidos (unidades, monto, ganancia real o estimada) y rentabilidad neta. | Must | PC-5 | OBJ-07 |

> * **RN-17 (Margen estimado):** Los genéricos y los productos sin costo usan el margen estimado de su genérico o categoría. Los reportes distinguen ganancia real de estimada.

> * **RN-08 (Recargos y descuentos):** `%` o `$`, por ítem o total, siempre como **líneas** `AJUSTE` en `ITEM_VENTA` (con `item_ajustado_id` si es por ítem). Para los informes por producto y rubro, un ajuste total se prorratea entre los ítems en proporción a su importe; cada parte se trunca hacia cero y el resto va al ítem de mayor importe (la suma de las partes es exacta). El recargo por cuotas de tarjeta es un recargo.

(RN-08 no cambia; se cita porque RN-26 usa su mismo prorrateo.)

> * **HU-12 — Costos con IA y rentabilidad** *(RF-22, RF-41, RF-48, RF-51, RN-17)*
>   ```gherkin
>   @PC-5
>   Escenario: Boleta de compra actualiza costos
>     Dado que subo la foto de una boleta del mayorista
>     Cuando confirmo los ítems reconocidos
>     Entonces se actualizan los costos, se marcan márgenes bajo el mínimo y el ranking pasa de "estimado" a "real" para esos productos
>   ```

7.2, `CUENTA_COBRO`:

> ```
>     CUENTA_COBRO {
>         int id PK
>         string cuit FK
>         string tipo "MP | POINT | PAYWAY | MANUAL"
>         string nombre
>         ...
>         boolean admite_transferencia "al menos uno de los tres admite_ es verdadero"
>         boolean admite_qr
>         boolean admite_tarjeta
>         ...
>         int rubro_id FK
>     }
> ```

7.2, `PAGO`: tiene `cuenta_cobro_id`, `medio`, `monto_centavos` y `cuotas`, pero ningún dato de comisión.

8.2, fila OBJ-07:

> | **OBJ-07** | RF-20, 21, 22, 24, 25, 42, 44, 50, 51, 58, 64, 69, 71, 74, 75, 78 | RN-07, 22 | HU-06, HU-07, HU-10, HU-18, HU-19 | CP-15, 18, 19, 29, 33, 42, 44 |

## Texto propuesto

**2.6, RF-22:**

> | **RF-22** | Ranking de más vendidos (unidades, monto, ganancia real o estimada) y **rentabilidad neta**: ganancia menos la comisión de cobro de cada pago digital (RN-26). Incluye un **mapa de productos** del período (30 o 60 días) que clasifica cada producto como **Estrella**, **Gancho**, **Inmovilizado** o **A revisar** con reglas fijas, sin IA. | Must | PC-5 | OBJ-07 |

**4, RN-17.** Se agrega al final:

> Los reportes también distinguen la comisión real de la estimada (RN-26).

**4, regla nueva:**

> * **RN-26 (Comisión de cobro y rentabilidad neta):**
>   - El Dueño carga la comisión de cada cuenta de cobro por medio (Transferencia, QR, Tarjeta) en **puntos básicos** (por ejemplo, 0,99 % = 99). Para Tarjeta se puede cargar una comisión distinta por cantidad de cuotas; sin fila para esas cuotas, se usa la de 1 pago. Efectivo y Fiado no tienen comisión.
>   - Cada cambio de comisión queda como una fila nueva con su fecha de vigencia. Un pago usa la comisión vigente en su fecha, así cambiar la tarifa hoy no cambia la rentabilidad de meses pasados.
>   - **Comisión real:** si Mercado Pago la informa en una respuesta que el POS ya recibe al aprobar el pago, se guarda y se usa. No se hacen consultas nuevas a MP solo para esto. **Comisión estimada:** en cualquier otro caso (modo Manual, Payway, MP sin el dato), monto del pago × puntos básicos / 10.000, redondeado al centavo con la función de `shared/dinero`.
>   - La comisión de cada venta es la suma de las de sus pagos. Para los informes por producto y rubro se prorratea entre las líneas de la venta con el mismo método de RN-08 (en proporción al importe ya ajustado; partes truncadas hacia cero; el resto al ítem de mayor importe; la suma es exacta).
>   - Rentabilidad neta de una línea = importe ajustado − costo (real o estimado, RN-17) − comisión prorrateada. Todo en centavos `int64`.
>   - Las comisiones de cobros de cuenta corriente (`Alt+W`) y de cobros recibidos sin venta (RN-23) no se asignan a productos: aparecen como un total aparte del período.
>   - Sin comisión cargada para una cuenta y medio, el informe lo avisa y la toma como cero.

**6, HU-12.** Se agrega `RN-26` a la lista de la historia y dos escenarios:

```gherkin
@PC-5
Escenario: La rentabilidad neta descuenta la comisión de cobro
  Dado que la cuenta "Almacén MP" tiene comisión de QR de 99 puntos básicos
  Y vendí "Yerba 1kg" por $10.000 con costo real de $7.000, cobrada con QR por esa cuenta
  Cuando abro la rentabilidad del día
  Entonces la ganancia de "Yerba 1kg" es $3.000 y la rentabilidad neta es $2.901
  Y la comisión figura como "estimada"

@PC-5
Escenario: Mapa de productos
  Dado las ventas de los últimos 30 días
  Cuando abro el mapa de productos
  Entonces cada producto aparece en una sola categoría: Estrella, Gancho, Inmovilizado o A revisar
  Y un producto con rentabilidad neta negativa en el período aparece en "A revisar"
```

**Reglas del mapa de productos** (van en RF-22 o en la descripción de la pantalla de la sección 11; se decide al aplicar). El período es de 30 o 60 días. La frecuencia se cuenta en **tickets distintos**, igual que RF-63. Los umbrales se configuran en `config/rentabilidad.json`. Los valores iniciales (abajo) los confirma el Dueño:

1. **A revisar:** rentabilidad neta total del período menor que cero. Tiene prioridad sobre las demás.
2. **Estrella:** está en el 20 % superior por frecuencia **y** su margen neto (rentabilidad neta / importe, en puntos básicos) es igual o mayor al margen alto (inicial: 2.500).
3. **Gancho:** está en el 20 % superior por frecuencia, su margen neto es menor al margen bajo (inicial: 1.000) **y** el ticket promedio de los tickets que lo incluyen es igual o mayor al ticket promedio general × 13.000 / 10.000 (inicial: 30 % más).
4. **Inmovilizado:** producto activo dado de alta hace más de 60 días que está en el 20 % inferior por frecuencia o sin ventas en el período. Si el stock opcional (RF-19) está activo, se muestra además el capital parado (stock × costo).
5. Los demás quedan **sin clasificar**.

Cada producto muestra si su ganancia y su comisión son reales o estimadas (RN-17). Son reglas fijas, sin IA. El asistente (propuesta 0022) puede leer el resultado con su herramienta `rentabilidad`, sin recalcularlo. Se excluyen las líneas `SENA` y `ENVASE`, como el resto del ranking (7.3).

**7.2, modelo de datos:**

- Tabla nueva `COMISION_COBRO`, de solo agregado: `id`, `cuenta_cobro_id FK`, `medio` (`TRANSFERENCIA | QR | TARJETA`), `cuotas` (NULL salvo Tarjeta), `comision_pb` (entero ≥ 0), `vigente_desde`, `usuario_id FK`, `created_at`. Relación `CUENTA_COBRO ||--o{ COMISION_COBRO : cobra`.
- `PAGO`: columna nueva `comision_real_centavos` (entero, NULL si MP no la informó), que se escribe al crear el pago y no cambia después. `CUENTA_COBRO` no cambia.
- 7.4: sin estados nuevos.

**8.1, casos de prueba:**

> | **CP-66** | Rentabilidad neta con comisión y pago mixto | Cuenta con QR a 99 pb y Tarjeta en 3 cuotas a 1.500 pb; venta de 3 ítems cobrada parte en efectivo, parte en QR y parte en tarjeta en 3 cuotas, con un descuento total | La comisión de la venta es la suma de la de cada pago digital (el efectivo no suma). Prorrateada a las líneas según RN-08, la suma de las partes es exacta. Rentabilidad neta = importe ajustado − costo − comisión. Si MP informó la comisión real de un pago, se usa esa y figura como «real». | Borde |
> | **CP-67** | Mapa de productos determinista | Datos de 30 días armados para tener un producto de cada categoría y uno con margen neto negativo | Cada producto cae en una sola categoría según las reglas. El de margen negativo va a «A revisar» aunque también cumpla «Gancho». Con los mismos datos, dos corridas dan el mismo resultado. Cambiar hoy la comisión no cambia el resultado de ventas anteriores. | Positivo |

**8.2, fila OBJ-07:**

> | **OBJ-07** | RF-20, 21, 22, 24, 25, 42, 44, 50, 51, 58, 64, 69, 71, 74, 75, 78 | RN-07, 22, **26** | HU-06, HU-07, HU-10, **HU-12**, HU-18, HU-19 | CP-15, 18, 19, 29, 33, 42, 44, **66, 67** |

(HU-12 ya figura en OBJ-05; se suma también a OBJ-07 porque RF-22 es de OBJ-07.)

**9, Hoja de ruta:** PC-5 ya incluye RF-22, así que no cambia la tabla. Se suma al criterio de cierre de PC-5: «la rentabilidad neta descuenta comisiones (con aviso para las cuentas sin comisión cargada)».

## Ubicación en el plan

Se propone **ampliar T-PC5-06 (Ranking y rentabilidad)** en vez de crear una tarea nueva:

- Es la tarea que ya cierra RF-22, y RF-22 es justamente donde falta definir «neta».
- Usa el mismo prorrateo de RN-08 y la misma consulta de líneas que el ranking, así que no se arma dos veces.
- El mapa es otra vista sobre los mismos números del período.
- La carga de comisiones es una pantalla chica dentro de la configuración de cuentas de cobro, que ya existe (T-PC1-23, T-PC2-02).

Texto propuesto en el plan:

> - [ ] **T-PC5-06 Ranking, rentabilidad neta y mapa de productos.** Real y estimada, con ajustes prorrateados, comisiones de cobro por cuenta y medio, y clasificación Estrella / Gancho / Inmovilizado / A revisar (RF-22, RN-17, RN-08, RN-26).
>   *Acepta:* el ranking distingue ganancia real de estimada y suma igual que el informe de ventas; CP-66, CP-67 y los escenarios `@PC-5` de HU-12.

Si la tarea queda muy grande, se puede partir en T-PC5-06 (ranking y rentabilidad neta) y una tarea siguiente para el mapa. La herramienta `rentabilidad` de T-PC5-10 (propuesta 0022) depende de esta tarea.

## Impacto

- **Requisitos y CP:** RF-22 y RN-17 cambian de texto; RN-26, CP-66 y CP-67 son nuevos; HU-12 suma dos escenarios `@PC-5`. RN-08 no cambia. No cambian las cuatro máquinas de estados.
- **Tareas del plan:** T-PC5-06 se amplía (ver arriba). T-PC5-10 (asistente, propuesta 0022) usa su resultado. Si RF-19 sigue apagado hasta PC-6, el capital parado del inmovilizado aparece recién cuando se active el stock.
- **Configuración:** archivo nuevo `config/rentabilidad.json` con período por defecto y umbrales en puntos básicos. Va con su copia vigente en `/var/lib/pos/config/`.
- **Código ya hecho** (solo leído, no se toca ahora):
  - `backend/internal/pagos/dominio/entidades.go` (`CuentaCobro`, `DatosCuentaCobro`): sin datos de comisión. La tabla nueva `COMISION_COBRO` evita tocar esta estructura.
  - `backend/migrations/0007_clientes_cc_pagos.sql`: el disparador de `pago` impide cambiar columnas después de crear el pago. Por eso `comision_real_centavos` se escribe solo al crear el pago y la columna se agrega con una migración nueva (no se edita la 0007). Los pagos ya guardados quedan con NULL y usan la comisión estimada.
  - `backend/internal/pagos/adaptadores/mercadopago/pagos.go` (`pagoRespuesta`) y `point.go`: hoy no leen comisiones. En T-PC5-06 habría que agregar la lectura del campo de MP, si existe en esas respuestas.
- **A verificar** (con el investigador de APIs, antes de planificar T-PC5-06):
  - En qué campo informa MP la comisión (se suele mencionar `fee_details` o el neto recibido en `transaction_details`). Hay que confirmar si viene en las respuestas que el POS ya recibe: la búsqueda de pagos, la orden `processed` de QR y la de Point.
  - Si al devolver un pago MP reintegra la comisión. Hasta confirmarlo, una devolución no descuenta la comisión estimada.
  
  Si el dato no viene sin consultas nuevas, se usa solo la comisión configurada y no se cambian las reglas de red de `CLAUDE.md`.
- **ADR:** uno para la comisión real frente a la estimada y la tabla con vigencia.

## Alternativas

- **Una sola comisión por cuenta (sin medio ni cuotas):** más simple de cargar, pero la tarjeta en cuotas cuesta varias veces más que el QR y el número saldría mal.
- **Guardar la comisión en `CUENTA_COBRO` sin historial:** más simple, pero cambiar la tarifa reescribiría la rentabilidad de meses pasados.
- **Prorratear la comisión solo a las líneas «pagadas» con ese medio:** no se puede saber qué línea pagó cada medio en un pago mixto. El prorrateo por importe de RN-08 es exacto y ya está acordado.
- **Clasificar productos con IA:** descartado. Tiene que dar siempre lo mismo y poder explicarse. El asistente solo lee el resultado.
- **Solo la rentabilidad neta, sin mapa:** cumple RF-22, pero no responde qué productos sostienen el ticket y cuáles inmovilizan plata.
