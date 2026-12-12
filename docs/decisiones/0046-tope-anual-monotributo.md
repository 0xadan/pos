# 0046 — Tope anual y CUIT sugerido (monotributo)

- Estado: aceptada (2026-12-12)
- Tarea: T-PC3-09
- Requisitos: RF-11, RF-70 (HU-21), RN-02, RN-16, RN-21, RF-09; CP-09 (cerrado con 80 %, ver propuesta 0034); arrastre de T-PC3-07 (`sin_nota_credito`)

## Contexto
RN-02 pide sumar el facturado de cada CUIT (Facturas − NC) de los últimos 12 meses, alertar al 80 % y 95 % del tope y sugerir, sin cambiar solo, el CUIT con más margen (RF-11, RN-16). El documento maestro deja abiertos varios huecos: qué cuenta como facturado (¿la factura en trámite?, ¿una NC que apunta a una factura fuera de la ventana?), cómo se cuenta la ventana el 29 de febrero, qué tope vale si hay varios con vigencia, cómo se proyecta el ritmo y cómo se ordena el sugerido. El punto 10.6 #4 dice «se usa hasta acercarse al tope y después se pasa al otro», lo que contradice «más margen» de RF-11 y RN-16. Hay que decidir antes de programar porque cambia el número que ve el Dueño y qué CUIT se preselecciona al cobrar.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Acumulado solo con CAE; alerta con CAE | Simple; nada que no esté autorizado | La alerta llega tarde: una factura en trámite puede llevar al CUIT al límite sin avisar |
| B. Alerta y sugerido con F + P (en trámite) y el número mostrado solo con F | Lado seguro: la alerta llega antes | Si una factura en trámite termina rechazada, la alerta fue prematura |
| C. Caché del acumulado | Lectura rápida | Riesgo de desfase con cada CAE; se descarta (se calcula al consultar) |
| D. Consultar ARCA para el ingreso bruto | Dato oficial | RF-11 y la regla de red prohíben consultar ARCA para esto; el ingreso bruto no es lo facturado |

## Decisión
**Qué suma (F, P, NC).** Por cada comprobante, sin tocar estados:
- `F` (facturado oficial) = facturas `tipo_cbte = 11` en `FacturadaCAE`, `ConNCParcial` o `AnuladaConNC`, menos NC `tipo_cbte = 13` en `FacturadaCAE`. `RechazadaARCA` y `Descartado` no cuentan.
- `P` (en trámite) = facturas `tipo_cbte = 11` en `PendienteCAE`. Se muestra aparte.
- **Nivel, margen, sugerido y proyección usan `A = F + P`** (lado seguro). El número «facturado» que se muestra es `F`.
- Una NC `PendienteCAE` no resta hasta tener CAE; su factura sigue sumando.
- **NC fuera de ventana:** la NC resta solo si su factura asociada (`cbte_asociado_id`, obligatorio en tipo 13 por 0026) tiene `fecha_cbte` dentro de la ventana. Como la NC es posterior a su factura, queda en la ventana también. Una factura fuera de ventana no suma, así que su NC no resta: el acumulado nunca baja de más.
- El acumulado lee solo `comprobante_fiscal`. Una devolución con `sin_nota_credito` no resta (ese pago no tenía factura, ADR 0044). Un `Alt+W` facturado y devuelto sin NC queda sumado (riesgo conocido, T-PC3-07; lado seguro).

**Ventana.** `fecha_cbte` en `(inicio, hoyBA]`, con `inicio` = mismo día de hace 12 meses en hora de Buenos Aires (exclusivo). Si ese día no existe (29/2), se toma el último día del mes; no se usa `AddDate`, que normaliza a 1/3. Ejemplo: hoy 2028-02-29 → inicio exclusivo 2027-02-28.

**Hora de `created_at` (pendientes sin número).** Una `PendienteCAE` sin número no tiene `fecha_cbte` (CHECK de 0019), así que entra por `created_at`. Se lleva a hora de Buenos Aires con **UTC−3 fijo** (`date(created_at, '-3 hours')`). Es correcto mientras Argentina no tenga horario de verano (hoy no lo tiene). Si volviera, hay que pasar por el puerto Reloj y la zona `America/Argentina/Buenos_Aires`. Hay una prueba en el borde (02:30Z, que es la noche anterior en Buenos Aires).

**Tope vigente y categoría.** Vale la fila de la categoría con mayor `vigencia_desde ≤ hoyBA`, para toda la ventana (fila futura ignorada). La categoría de `cuit_monotributo` se normaliza (trim + mayúscula); si no es `[A-K]`, el CUIT queda «Falta cargar el tope» y aparece el aviso «Categoría inválida en el CUIT». Sin tope vigente: sin %, sin alerta y el CUIT no se sugiere.

**Umbrales (enteros exactos).** Con `T` el tope:
- amarilla: `A·100 ≥ T·80`;
- roja: `A·100 ≥ T·95`;
- superado: `A ≥ T`.
El porcentaje mostrado se trunca en puntos básicos (`ProporcionPB`). Los mínimos se calculan con `MultiplicarDividirHaciaArriba`, así no hay float ni desborde con pct ≤ 100.

**Proyección.** `días` = desde `MIN(fecha_cbte)` de las facturas de la ventana (con CAE o en trámite) hasta hoy, ambos inclusive, con tope en los días de la ventana. Una factura `PendienteCAE` sin número cuenta como 1 día (desvío registrado en `03-implementacion.md`). Mes = 30 días: `meses = ⌈(T−A)·días / (A·30)⌉`. `A ≤ 0` o `días ≤ 0` → «Sin datos para proyectar»; `A ≥ T` → «Ya llegó al tope». Ejemplo de HU-21: A = 60 %, 225 días → 8 %/mes → 5 meses.
Limitación aceptada: si el operador alterna CUIT, el ritmo histórico de cada uno no predice su ritmo futuro. Se rotula como estimación.

**Sugerido.** Entre los CUIT de `CuitsParaFacturar` con tope vigente y certificado no vencido:
1. se excluye el CUIT con `A ≥ T` (100 % o más), aunque tenga margen en centavos de otro tope;
2. van primero los que están **debajo del 80 %**, ordenados por **mayor uso** (`A / T`, en puntos básicos): se sigue llenando el CUIT que está en uso (10.6 #4: «un CUIT se usa hasta acercarse a su tope y después se pasa al otro»);
3. después los amarillos (80 % a 95 %) por **mayor margen `T − A` en centavos**, y los rojos (≥ 95 %) solo si no hay otro, con el mismo orden;
4. empate → menor CUIT (orden estable);
5. ninguno → sin sugerido (vuelve el orden actual).

**Actualizado (2026-12-12, propuesta 0034 aprobada con cambio en a).** La primera versión ordenaba a todos los no rojos por más margen en centavos. Con dos CUIT debajo del 80 % eso hace que el sugerido salte de uno a otro, contra lo que el Dueño confirmó en 10.6 #4 y lo que pide CP-09 («al 80 % … sugiere otro»). Entre amarillos y rojos el margen en centavos sigue mandando: es lo que queda por facturar antes del límite.

**Preselección en el cobro (RN-16).** `cuentaInicial` → `preseleccionarCuenta` (`frontend/src/lib/cobro.ts`), en este orden: lo elegido a mano no se pisa; si no, una cuenta apta del CUIT sugerido (la integrada primero); si no hay, la primera apta del orden actual (integrada primero). Nunca una cuenta no apta (CP-28). El sugerido **gana a una cuenta integrada de otro CUIT**: es lo que pide RN-16 («la cuenta del CUIT sugerido»). Esta regla va en el CHANGELOG para que el Dueño la vea. El CUIT sugerido no se preselecciona si ninguna de sus cuentas es apta (`cuitSugeridoPreseleccionable`). Nunca cambia de CUIT solo. En la `C` (efectivo o fiado a pedido), el selector arranca en el sugerido solo si ese CUIT cubre los rubros de la venta; si no, queda sin preselección. El backend no cambia `cuitFacturaDelCobro`: con varios CUIT la `C` sigue exigiendo elección explícita.

**Recordatorio.** Fechas de Buenos Aires: 1/1 a 5/2 vence el 5/2; 1/7 a 5/8 vence el 5/8, ambos inclusive. Aviso por turno hasta «Entendido»; el descarte se guarda en `localStorage` con `turno_id` + vencimiento (sin turno, turno 0 + vencimiento). No bloquea y no cambia el modo de teclado.

**Alta y edición de topes.** PIN del Dueño y auditoría `CONFIGURACION_CAMBIADA` (entidad `tope_monotributo`, detalle con `accion`, `categoria`, `vigencia_desde`, `tope_anual_centavos` y `antes` en la edición) en la misma transacción (RN-21). Se editan monto y vigencia; no se borra. Validar antes de pedir el PIN (decisión de la revisión de seguridad, aceptada).

**Migración e índices (0029 + 0030).** `0029_tope_monotributo.sql` crea la tabla `tope_monotributo` (CHECK de categoría, tope > 0 y fechas, `created_at`/`updated_at` como el resto de las tablas, `UNIQUE (categoria, vigencia_desde)`) y un primer índice del acumulado. La revisión de datos (ronda 1) vio que ese índice no servía a la consulta real (`FacturadoPorCuit` filtra por rango de `fecha_cbte` y, aparte, por `created_at` de los pendientes sin número). **Se agrega `0030_tope_indice.sql`** que hace `DROP` del índice de 0029 y crea dos índices: `comprobante_fiscal_tope (fecha_cbte, cuit)` para los que tienen fecha, y `comprobante_fiscal_tope_sin_fecha (created_at)` para los pendientes sin número. Ambos parciales (`tipo_cbte IN (11,13)` y estado no rechazado/descartado). La prueba `EXPLAIN QUERY PLAN` corre sobre la consulta exacta. **Por qué 0030 y no editar 0029:** `shared/db/migrar.go` guarda el sha256 de cada migración aplicada y arranca mal si el archivo cambió; editar 0029 rompería las bases donde ya corrió. Las migraciones son solo hacia adelante (CLAUDE.md).

## Consecuencias
- Se suma `FacturadoPorCuit` (una consulta por CUIT agrupada) y `ResumenTopes`/`SugerenciaTope` en `fiscal`; `pos` consume la sugerencia por su puerto `CuitsFacturables`. Sin puertos externos nuevos.
- `GET /api/fiscal/tope`, `GET/POST /api/fiscal/topes`, `PUT /api/fiscal/topes/{id}` (contrato en `02-plan.md`). `GET /api/caja/ticket/aptitud-cobro` suma `cuit_sugerido`, `topes_monotributo` y `cuentas[].cuit`; `tope_centavos` (RN-09) no cambia.
- Nunca se consulta ARCA: el acumulado, el nivel y el sugerido salen de la base local (prueba con WSFE falso, 0 llamadas).
- Sin teclas nuevas: la ayuda `H` no cambia. Todo se opera con botones (ADR 0028).
- Sin dependencias nuevas.
- Un CUIT con alerta de nivel amarillo o rojo se avisa en el modal de cobro, pero no bloquea (RN-16).
- Pendiente para tareas futuras (`docs/ideas.md`): nivel con la venta en curso (`A + monto ≥ T`); preselección por rubro del sugerido; ingresos brutos reales de ARCA; limitar `GET /api/fiscal/tope` por rol (T-PC4-02).
- Cambios en `CLAUDE.md`: ninguno (el stack no cambia; los topes no figuran en él).
- Punto abierto del maestro: 10.6 #4 contra RF-11/RN-16, y CP-09 (79 % → 80 %). Se llevan a la propuesta 0034; el CP-09 literal no se cierra hasta que el Dueño real la apruebe.

## Cómo se revierte
- Código: revertir el commit de la tarea (la tabla queda vacía si nadie cargó topes).
- Base: los índices se quitan con una migración hacia adelante (0031) con `DROP INDEX`. No se reedita 0029 ni 0030 una vez aplicadas (el runner lo rechaza por checksum). `tope_monotributo` no es tabla de registro: si quedó sin datos, puede quitarse con otra migración hacia adelante.
- Datos: los topes cargados se corrigen con `PUT` (PIN y auditoría); no se borran.
