# 0154 — Oferta por escalera: descuento en AJUSTE, reparto por unidad y una sola rehechura de `oferta`

- Estado: aceptada (2026-12-31, por delegación del Dueño)
- Tarea: T-NUE-158
- Requisitos: RF-14, RN-18, RN-25, RN-30, RN-31; CP-133 y CP-143

## Contexto
La oferta por escalera (RF-14): de 1 a 3 escalones para un producto o un grupo de precio, por ejemplo «2 o más a $1.750 c/u, 3 o más a $1.650». Hay que decidir tres cosas. Primero, cómo se descuenta en el ticket sin romper el cálculo de RN-08 ni el de RN-18 cuando la misma unidad podría entrar en otra oferta. Segundo, cómo se guarda el escalón y si hace falta guardar cuál alcanzó cada venta. Tercero, cómo se agrega el tipo nuevo a la tabla `oferta`, cuyo `CHECK` de `tipo` no se puede cambiar en SQLite sin rehacerla.

Restricciones: el cobro de una venta no puede cambiar con una oferta que ya está en el ticket, las tablas de registro son de solo agregado, y la migración no puede editar una ya aplicada (CLAUDE.md, «Nunca editar una migración ya aplicada»).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. La línea se cobra directo a precio del escalón (como la oferta de precio) | Un solo renglón por producto | Con una oferta que se pisa, el reparto de RN-18 deja de ser exacto; cada unidad no tiene su descuento |
| B. La línea queda a precio normal y marcada, y el descuento va en `AJUSTE` por la diferencia con `ImporteLinea(precio del escalón, cantidad)` | Igual que la oferta por cantidad; cada unidad entra en una sola oferta; exacto por línea, sin prorrateo (RN-08) | Un renglón más en el ticket |
| C. Guardar el escalón alcanzado en cada venta | Historia fija | Duplica lo que ya dicen las ventas; con ventas no se editan los escalones, así que se puede deducir |
| D. Deducir el escalón al leer, con las unidades de la venta | Sin columna nueva; no hay dato que pueda quedar viejo | Hay que recalcular al mostrar «Cómo le fue» |
| E. Rehacer `oferta` tres veces (una por tipo: escalera, categoría, monto) | Cada tarea suma lo suyo | Tres copias de una tabla con triggers, índices y claves foráneas; tres ventanas de riesgo sobre los datos de ofertas |
| F. Rehacer `oferta` una sola vez con los siete tipos de 7.2 | Una sola operación sobre los datos; 159 y 160 suman columnas sin volver a rehacerla | El dominio tiene que seguir rechazando CATEGORIA y MONTO hasta su tarea |

## Decisión
- **Ticket: opción B.** La escalera va en `AJUSTE` y compite unidad por unidad. Una unidad es un «juego» en el reparto de RN-18 (`mejorConMenosJuegos`): se prueban n unidades, desde las libres hasta 0, y todas van al escalón de n. Una unidad por debajo del primer escalón no descuenta.
- **Escalón alcanzado: opción D.** No se guarda. Con ventas no se editan los escalones (solo el título y el final), así que el escalón de una venta se deduce de sus unidades con la misma función que usa la caja.
- **Datos: opción F.** La migración 0148 rehace `oferta` una sola vez, con el mismo nombre y las 24 columnas nombradas, y acepta los siete tipos del 7.2. La tabla nueva `oferta_escalon` guarda los escalones (hasta 3, con un trigger que exige una oferta `ESCALERA`). `grupo_precio_id` admite `ESCALERA`.

## Consecuencias
- Una escalera de grupo cuenta sus unidades entre todos los productos del grupo; el piso usa el mayor costo y el menor precio normal (RN-31).
- La regla de RN-25 se aplica a la escalera completa: un escalón bajo el costo apaga toda la escalera (propuesta 0194).
- Las ofertas viejas no cambian de camino: los vectores de `testdata/ofertas/ticket.json` no se regeneraron.
- El motor de ofertas del celular (TS) no recibe el tipo nuevo. La copia del celular manda la escalera aparte, como «no se aplica sin sistema» (RF-95).
- Cambios en `CLAUDE.md`: ninguno. Cambios en `.claude/rules/dinero.md`: la línea de grupos de precio suma `ESCALERA` (propuesta de cambio en el cierre de T-NUE-158).
- Dependencias nuevas: ninguna.

## Cómo se revierte
Una escalera sin ventas se edita o se borra como cualquier oferta sin ventas; una con ventas se termina (`FINALIZADA` es final). Volver atrás la 0148 exige una migración nueva que rehaga `oferta` otra vez con el `CHECK` anterior (con `PRAGMA defer_foreign_keys`), sin editar la 0148 ya aplicada. Las ofertas `ESCALERA` con ventas no se borran: son registro.
