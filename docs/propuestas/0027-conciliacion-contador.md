# Propuesta 0027 — Pre-cierre mensual para el contador: conciliación de cobros digitales contra comprobantes

- Estado: **aprobada (2026-12-10)**, pendiente de aplicar al documento maestro
- Detectada en: pedido del Dueño (2026-12-10), revisión de ideas. No es parte de una tarea en curso.
- Sección del documento maestro: 2.3 (RF-89 nuevo), 6 (HU-12, escenario `@PC-5` nuevo), 8.1 (CP-68 y CP-69), 8.2 (OBJ-03), 9 (PC-5), 11 (pantalla «Conciliación del mes»). Plan: ampliación de T-PC5-08.

## Motivo

Los CUITs son monotributistas y facturan Factura C. Con PC-3 cada pago digital genera su propia factura, con el CUIT de la cuenta que cobró (RN-04, RN-16). Además entran cobros sin venta (RF-80, RN-23), que se facturan solos o a mano, o se marcan «No es venta» (RF-81). Así, en un mes hay muchos comprobantes, repartidos entre varios CUITs, y varias maneras de que algo quede sin facturar o mal facturado:

- un comprobante que quedó `PendienteCAE` o `RechazadaARCA` y nadie resolvió (RN-19: pasados 5 días ARCA ya no lo acepta);
- un cobro recibido en pausa, «A revisar» o anterior a la activación (RN-23, puntos 2 y 4), que no tiene factura ni marca «No es venta»;
- una devolución de un pago digital sin su Nota de Crédito.

RF-48 solo prevé exportar los comprobantes de cada CUIT. No dice nada de lo que **falta** facturar ni de lo que no cierra. Hoy el Dueño tendría que cruzar a mano el CSV contra los movimientos de Mercado Pago antes de mandarle el mes al contador.

El Dueño quiere una vista de «pre-cierre» del mes que haga ese cruce sola, con los datos que el POS ya tiene, y que arme el paquete para el contador. Las correcciones las sigue haciendo el Dueño en las pantallas de siempre, y el envío al contador es manual.

## Texto actual

**2.3** (tabla de requisitos del módulo fiscal):

> | **RF-48** | Exportación mensual CSV/Excel de comprobantes por CUIT. | Should | PC-5 | OBJ-03 |

> | **RF-81** | **Facturación automática** de cobros recibidos, activable por cuenta (apagada por defecto), con botón **Pausar**. Cada cobro que cumple RN-23 genera una Factura C a Consumidor Final por su monto. Desde la pantalla se puede facturar a mano, marcar "No es venta" o hacer una Nota de Crédito (RF-38). | Should | PC-3 | OBJ-03 |

**6, HU-12:**

> * **HU-12 — Costos con IA y rentabilidad** *(RF-22, RF-41, RF-48, RF-51, RN-17)*
>   ```gherkin
>   @PC-5
>   Escenario: Boleta de compra actualiza costos
>     Dado que subo la foto de una boleta del mayorista
>     Cuando confirmo los ítems reconocidos
>     Entonces se actualizan los costos, se marcan márgenes bajo el mínimo y el ranking pasa de "estimado" a "real" para esos productos
>   ```

**8.1:** el último caso es CP-51. Las propuestas pendientes reservan otros números; esta usa CP-68 y CP-69.

**8.2:**

> | **OBJ-03** | RF-09, 10, 11, 38, 48, 54, 55, 70, 81 | RN-01, 02, 04, 09, 10, 11, 16, 19, 23 | CU-02, HU-08, HU-21 | CP-07 a 11, 23, 24, 28, 35, 47 a 50 |

**9:**

> | **PC-5 Ofertas, analítica y costos** | RF-14, 16, 22, 41, 48, 51, 52, 56 (PC), 57 (PC), 72, 73 | Una oferta creada, aplicada en caja y publicada en menos de 5 minutos desde la PC; ≥ 50% del monto vendido con costo real. |

**11:**

> | Fiscal | CUITs, certificados, topes, rubros habilitados, comprobantes, proyección | PC-3 |

> | Analítica | Ranking, rentabilidad real/estimada, mermas, exportación por CUIT | PC-5 |

**Plan (`docs/PLAN_IMPLEMENTACION.md`):**

> - [ ] **T-PC5-08 Exportación mensual por CUIT.** RF-48.

## Texto propuesto

**2.3, requisito nuevo** (después de RF-81):

> | **RF-89** | **Conciliación del mes para el contador.** Para un mes y un CUIT (o todos), cruza los cobros digitales con los comprobantes usando solo los datos ya guardados (sin consultar a Mercado Pago ni a ARCA, funciona sin internet). Muestra: (a) pagos digitales de ventas y de cuenta corriente sin comprobante con CAE, o con su comprobante `PendienteCAE` de más de 24 h o `RechazadaARCA` sin resolver (RN-19); (b) cobros recibidos sin venta vinculada, sin factura vigente y sin marca "No es venta" (RN-23); (c) comprobantes cuyo monto no coincide con el de su pago o cobro recibido (RN-04); (d) Notas de Crédito y devoluciones del mes, marcando la devolución de un pago facturado sin NC; (e) por CUIT, el total facturado (Facturas − NC con CAE) contra el total cobrado digital, y el avance del tope anual (RN-02, RF-11). Cada inconsistencia trae una acción sugerida (facturar, marcar "No es venta", revisar) que abre la pantalla que ya existe para resolverla; la conciliación nunca factura, marca ni anula por su cuenta. El resultado es determinista: con los mismos datos da siempre lo mismo. Muestra la hora de la última consulta de cada cuenta (RF-80). Exporta el **paquete del mes** a un archivo: los CSV/Excel de RF-48 de cada CUIT más un resumen de la conciliación (totales e inconsistencias abiertas). El envío al contador es manual. No usa IA. | Should | PC-5 | OBJ-03 |

Reglas de cálculo que van con RF-89 (como nota debajo de la tabla de 2.3):

> - El mes se toma en hora de Argentina. Un pago pertenece al mes de su fecha. Un comprobante se cuenta por su `fecha_cbte`. Si el pago es de un mes y su comprobante del siguiente (por ejemplo, el último día a la noche), se muestra como «facturado en otro mes», no como inconsistencia.
> - «Cobrado digital» suma los pagos Transferencia, QR y Tarjeta (integrados o en modo Manual) de ventas y de cuenta corriente, menos las devoluciones a medios digitales, más los cobros recibidos que no estén marcados «No es venta». Un cobro recibido vinculado a una venta (`pago_id`) se cuenta una sola vez, por el pago.
> - En los cobros digitales de cuenta corriente se compara contra la parte imputada a cargos no facturados (RN-01), no contra el pago entero.
> - Las facturas por `C` (efectivo o fiado) suman al facturado y se muestran aparte; no son inconsistencias.
> - Un comprobante `Descartado` (7.4) no cuenta como facturado; su pago se muestra en (a) con el estado «descartado por el Dueño».

**6, HU-12.** Se agrega RF-89 a la lista de la historia y un escenario:

> * **HU-12 — Costos con IA y rentabilidad** *(RF-22, RF-41, RF-48, RF-51, RF-89, RN-17)*
>
> ```gherkin
> @PC-5
> Escenario: Pre-cierre del mes para el contador
>   Dado que en noviembre el CUIT B tiene un pago QR de $13.000 con su factura con CAE
>   Y un pago por transferencia de $8.000 con su comprobante "RechazadaARCA"
>   Y un cobro recibido de $5.000 sin venta, sin factura y sin marca "No es venta"
>   Cuando abro la conciliación de noviembre del CUIT B sin internet
>   Entonces veo dos inconsistencias: el pago de $8.000 con la acción "Revisar" y el cobro de $5.000 con "Facturar" y "No es venta"
>   Y el facturado del CUIT B es $13.000 contra $26.000 cobrados en digital
>   Y al elegir "Facturar" se abre la pantalla Cobros recibidos en ese cobro, sin facturar nada solo
> ```

**8.1, casos nuevos:**

> | **CP-68** | Inconsistencias del mes (RF-89) | Un CUIT con un pago facturado con CAE, un comprobante `PendienteCAE` de 3 días, un `RechazadaARCA`, un cobro recibido sin factura ni "No es venta", un comprobante por $9.000 sobre un pago de $10.000 y una devolución de un pago facturado sin NC | Aparecen exactamente cinco inconsistencias, cada una con su acción; el pago facturado no aparece. Ningún comprobante ni cobro cambia de estado. Sin red da el mismo resultado. | Positivo |
> | **CP-69** | Paquete del mes (RF-48, RF-89) | Dos CUITs con comprobantes en el mes y un pago del 30 a las 23:50 facturado el 1 | El archivo trae un CSV/Excel por CUIT y el resumen; los totales del resumen coinciden con la pantalla. El pago del 30 figura como «facturado en otro mes», no como inconsistencia. Exportar dos veces con los mismos datos da el mismo contenido. | Borde |

**8.2, fila OBJ-03:**

> | **OBJ-03** | RF-09, 10, 11, 38, 48, 54, 55, 70, 81, 89 | RN-01, 02, 04, 09, 10, 11, 16, 19, 23 | CU-02, HU-08, HU-12, HU-21 | CP-07 a 11, 23, 24, 28, 35, 47 a 50, 68, 69 |

**9, fila PC-5:**

> | **PC-5 Ofertas, analítica y costos** | RF-14, 16, 22, 41, 48, 51, 52, 56 (PC), 57 (PC), 72, 73, 89 | Una oferta creada, aplicada en caja y publicada en menos de 5 minutos desde la PC; ≥ 50% del monto vendido con costo real. |

**11, fila nueva** (después de «Fiscal»):

> | Conciliación del mes | Mes y CUIT, inconsistencias con acción sugerida que abre Consultar ventas, Cobros recibidos o Fiscal, NC y devoluciones del mes, facturado contra cobrado digital y avance del tope por CUIT, hora de la última consulta por cuenta, exportación del paquete del mes | PC-5 |

**Plan, T-PC5-08** (fuera del documento maestro, se actualiza al aplicar):

> - [ ] **T-PC5-08 Exportación mensual por CUIT y conciliación del mes.** CSV/Excel de comprobantes por CUIT, conciliación de cobros digitales contra comprobantes y paquete del mes para el contador (RF-48, RF-89). Depende de PC-3 (T-PC3-04, T-PC3-07, T-PC3-08, T-PC3-09 y T-PC3-11).

## Impacto

- **Requisitos / CP:** RF-89 nuevo; RF-48 sin cambios de texto (el paquete lo reutiliza). HU-12 suma RF-89 y un escenario `@PC-5`. CP-68 y CP-69 nuevos. No cambia ninguna RN ni ninguna máquina de estados de 7.4: la conciliación solo lee.
- **Modelo de datos (7.2):** no hace falta ninguna tabla. Todo sale de `PAGO`, `COMPROBANTE_FISCAL`, `COBRO_RECIBIDO`, `DEVOLUCION`, `CUENTA_COBRO` y los topes de RF-09. Si el Dueño quiere guardar cada exportación (ver «Puntos a decidir»), se agrega la acción a la auditoría, sin tabla nueva.
- **Tareas del plan:** T-PC5-08 se amplía en vez de crear una tarea nueva, por tres motivos: (1) el paquete del mes **es** la exportación de RF-48 más el resumen, así que comparten consulta, formato y archivo; (2) la conciliación necesita lo de PC-3 (comprobantes, NC, estados, tope y facturación de cobros recibidos), y PC-5 ya viene después de PC-3; (3) T-PC5-08 hoy es chica, y sumarle la conciliación la deja en un tamaño razonable para una sesión.
- **Pantallas (11):** una pantalla nueva, «Conciliación del mes». Las acciones abren pantallas que ya existen (Consultar ventas, Cobros recibidos, Fiscal). Las acciones que resuelven siguen pidiendo PIN y auditando según RN-21. Se puede entrar desde Fiscal y desde Analítica (exportación por CUIT). Si hace falta un atajo, se define en la sección 5 al implementar (cerca de `Alt+Z`, «Reportes y exportaciones»).
- **Red y seguridad:** no se agregan consultas externas. Sin IA. El archivo exportado tiene DNI/CUIT de receptores (los de RN-09): se guarda solo donde lo elija el Dueño y nunca se sube solo a ningún lado.
- **Otras propuestas:** 0022 (pendiente de aplicar) también toca 8.2, 9 y 11. Si se aplican las dos, las filas se combinan.
- **Código ya hecho:** ninguno. T-PC2-09 (cobros recibidos) ya guarda lo que la conciliación necesita de RN-23.

## Puntos a decidir

- **Auditoría de la exportación:** se propone sumar a RN-21 la fila «Exportar el paquete del mes | No | Sí», porque el archivo sale de la PC con datos de clientes. Si el Dueño no la quiere, se deja afuera.
- **CUIT emisor distinto del de la cuenta:** RN-16 ya lo impide al facturar. Si se quiere un control extra, (c) podría marcar también los comprobantes cuyo CUIT no es el de la cuenta que cobró. Hoy no se incluye para no ampliar el alcance.

## Alternativas

- **Solo la exportación de RF-48 (como hoy):** más simple, pero el cruce lo hace el Dueño a mano y los faltantes se descubren tarde, a veces después de los 5 días de RN-19.
- **Conciliar contra la cuenta de Mercado Pago en el momento:** consultaría la API al abrir la pantalla. Daría más cobertura, pero no funciona sin internet, depende de los límites de MP (429) y suma tráfico a la red que CLAUDE.md acota. Se descarta: alcanza con lo que ya trajo el poller de RF-80.
- **Que la conciliación corrija sola** (facturar los faltantes, marcar «No es venta»): rompe RN-23 (nunca hacia atrás, nada se factura solo en pausa) y saltea el PIN de RN-21. Se descarta.
- **Mandar el paquete por correo o a Drive automáticamente:** suma credenciales y una salida de red nuevas. Por ahora el envío es manual; se puede proponer más adelante.
- **Tarea nueva en PC-3** en vez de ampliar T-PC5-08: adelanta valor, pero PC-3 ya es una etapa pesada y su cierre no lo necesita. Si el Dueño la quiere antes, se puede mover a PC-3 como tarea propia después de T-PC3-11.
