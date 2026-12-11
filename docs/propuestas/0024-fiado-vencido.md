# Propuesta 0024 — Antigüedad de la deuda de fiado (saldo vencido)

- Estado: **aprobada (2026-12-10)**, pendiente de aplicar al documento maestro
- Detectada en: pedido del Dueño (2026-12-10), revisión de ideas
- Sección del documento maestro: 2.6 (RF-86 nuevo; RF-44, RF-58 y RF-71 se mencionan), 4 (RN-01 y RN-21 sin cambios), 6 (HU-07), 7.2 (`CLIENTE`), 8.1 (CP-62 y CP-63), 8.2, 9, 10.5, 11.

## Motivo

La cuenta corriente ya funciona (T-PC1-15): saldo, límite, aviso al asignar con `W`, lista semanal de deudores y enlaces `wa.me`. Pero el sistema solo sabe **cuánto** debe cada cliente, no **desde cuándo**. Un cliente que debe $20.000 de la semana pasada no es lo mismo que uno que debe $20.000 de hace tres meses. Hoy la lista muestra los días desde el **último movimiento**, y eso engaña: un pago chico «reinicia» los días aunque la deuda vieja siga ahí.

El Dueño quiere:

- Un **plazo de pago** en días: uno general y, si hace falta, uno distinto para algún cliente.
- Ver la deuda de cada cliente partida por **antigüedad**: 0 a 30 días, 31 a 60 y más de 60.
- Ver quién tiene **saldo vencido** (lo que pasó el plazo), con la lista ordenada por la deuda más vieja.
- Un **aviso** al asignar con `W` a un cliente con saldo vencido. Es solo un aviso: no frena la venta.
- Un **recordatorio** por `wa.me` que diga cuánto está vencido. Lo manda la persona, como hoy; nunca sale solo (S9).

Todo se calcula con reglas fijas a partir de los movimientos guardados: sin IA, sin internet y siempre con el mismo resultado.

## Texto actual

**2.6:**

> | **RF-21** | Cuenta corriente (fiado): saldo como suma de movimientos, pagos parciales, búsqueda de cliente (`W`) y cobro (`Alt+W`). Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo). | Must | PC-1 | OBJ-07 |

> | **RF-44** | Enviar ticket o saldo de fiado por WhatsApp mediante enlace `wa.me` con texto prearmado. | Should | PC-1 | OBJ-07 |

> | **RF-71** | Límite de fiado por cliente, aviso al asignar con `W` un cliente con deuda y lista semanal de deudores con enlace `wa.me` por cliente. | Should | PC-1 | OBJ-07 |

> | **RF-58** | Resumen diario al Dueño al cierre (ventas por medio, diferencia de caja, % de tope por CUIT, estado del backup), enviable por `wa.me`. | Should | PC-4 | OBJ-07 |

**1.5:**

> * **`[S9 — WhatsApp sin API]`:** El Dueño usa WhatsApp personal. Toda interacción con WhatsApp se hace por *Compartir* (Web Share API) o enlaces `wa.me`.

**4, RN-01 (parte que se toma como referencia, sin cambios):**

> Los cobros digitales de cuenta corriente (`Alt+W`) se imputan a los cargos más viejos (FIFO) y se factura la parte imputada a cargos que no se facturaron.

**4, RN-21 (fila que se toma como referencia, sin cambios):**

> | Vender fiado por encima del límite del cliente | Sí | Sí |

**6, HU-07:**

> * **HU-07 — Cuenta corriente (fiado)** *(RF-21, RF-44, RF-71)*

(con los escenarios `@PC-1` «Venta a cuenta y cobro parcial» y «Fiado por encima del límite»).

**7.2, entidad `CLIENTE`:**

> ```
>     CLIENTE {
>         int id PK
>         string nombre
>         string telefono
>         string doc_nro
>         int limite_centavos "0 = sin limite"
>         boolean activo
>     }
> ```

**8.2, fila OBJ-07:**

> | **OBJ-07** | RF-20, 21, 22, 24, 25, 42, 44, 50, 51, 58, 64, 69, 71, 74, 75, 78 | RN-07, 22 | HU-06, HU-07, HU-10, HU-18, HU-19 | CP-15, 18, 19, 29, 33, 42, 44 |

**9, fila PC-4:**

> | **PC-4 Balanza, roles y continuidad** | RF-03, 25 (Drive), 26 (Cajero), 32, 58, 75, 76 | Dos semanas sin StarPOS. **Se apaga StarPOS.** |

**10.5:** el JSON de `config/features.json` no tiene un plazo de fiado.

**11, inventario de pantallas:**

> | Clientes y cuenta corriente | Alta, límite, movimientos, cobro, lista de deudores | PC-1 |

## Texto propuesto

**2.6, requisito nuevo (va debajo de RF-71):**

> | **RF-86** | **Antigüedad del fiado y saldo vencido.** Cada cliente tiene un plazo de pago en días: el general (`fiado_plazo_dias`, 10.5) o uno propio (`CLIENTE.plazo_dias`). El saldo se reparte por antigüedad en tres tramos (0–30, 31–60 y más de 60 días) y la parte que supera el plazo es el **saldo vencido**. Para el cálculo, todo lo pagado se descuenta primero de los cargos más viejos (FIFO, el mismo orden que RN-01). La lista de deudores (RF-71) muestra los tramos, marca «Vencido» y se ordena por la deuda más vieja. Al asignar con `W` un cliente con saldo vencido, la caja avisa el monto vencido, sin bloquear (el límite sigue pidiendo PIN según RN-21). El recordatorio `wa.me` (RF-44) menciona el monto vencido; nunca se envía solo (S9). Funciona sin internet. | Should | PC-4 | OBJ-07 |

**Regla de cálculo (va como texto de RF-86 o como nota debajo de la tabla de 2.6):**

> - **Cargos** son los movimientos que suben la deuda (`CARGO`, `SALDO_INICIAL` y `AJUSTE` positivo). **Créditos** son los que la bajan (`PAGO` y `AJUSTE` negativo).
> - Se suman todos los créditos y ese total se descuenta de los cargos de más viejo a más nuevo (por `fecha_hora` y, si empatan, por `id`). Lo que queda sin cubrir de cada cargo es su **parte pendiente**.
> - La **antigüedad** de una parte pendiente son los días de calendario de Buenos Aires desde la fecha de su cargo hasta hoy.
> - Una parte pendiente está **vencida** cuando su antigüedad es **mayor** que el plazo del cliente. El día del plazo todavía no vence.
> - Si el saldo es cero o a favor, no hay nada vencido.
> - La suma de los tres tramos es igual al saldo (RF-21). Todo en centavos, sin redondeos.
> - El `SALDO_INICIAL` cuenta desde la fecha en que se cargó.

**2.6, RF-71 (se agrega al final):**

> La antigüedad y el saldo vencido se ven según RF-86.

**2.6, RF-58 (opcional, si el Dueño lo quiere en el resumen):**

> | **RF-58** | Resumen diario al Dueño al cierre (ventas por medio, diferencia de caja, % de tope por CUIT, estado del backup, **fiado vencido total y cantidad de clientes con saldo vencido**), enviable por `wa.me`. | Should | PC-4 | OBJ-07 |

**4, RN-01 y RN-21:** sin cambios. Tener saldo vencido no pide PIN; solo pasar el límite lo pide, como hoy.

**6, HU-07.** El encabezado pasa a *(RF-21, RF-44, RF-71, RF-86)* y se agregan dos escenarios:

```gherkin
@PC-4
Escenario: Lista de deudores con saldo vencido
  Dado que el plazo general de fiado es 30 días
  Y que "Juan Pérez" tiene cargos de $10.000 de hace 70 días, $5.000 de hace 40 días y $3.000 de hace 5 días
  Y que hace 10 días pagó $12.000
  Cuando abro la lista de deudores
  Entonces su saldo es $6.000: $3.000 de 0 a 30 días y $3.000 de 31 a 60 días
  Y figura marcado "Vencido" con $3.000 vencidos, antes que los clientes con deuda más nueva
  Y el recordatorio por wa.me dice que tiene $3.000 vencidos

@PC-4
Escenario: Aviso de saldo vencido al asignar con W
  Dado que "Juan Pérez" tiene $3.000 vencidos y está dentro de su límite
  Cuando con "W" lo asigno a una venta y cobro con "5" Fiado
  Entonces la caja muestra el aviso "Tiene $3.000 vencidos" sin frenar la venta
  Y no se pide el PIN del Dueño
```

**7.2, entidad `CLIENTE`** (se agrega una columna):

> ```
>     CLIENTE {
>         int id PK
>         string nombre
>         string telefono
>         string doc_nro
>         int limite_centavos "0 = sin limite"
>         int plazo_dias "NULL = usa fiado_plazo_dias"
>         boolean activo
>     }
> ```

No hay tabla nueva: la antigüedad se calcula cada vez con los `MOVIMIENTO_CC`, que no cambian.

**8.1, casos nuevos:**

> | **CP-62** | Antigüedad FIFO del fiado | Plazo general 30 días; cliente con cargos de $10.000 (hace 70 días), $5.000 (hace 40) y $3.000 (hace 5) y un pago de $12.000 (hace 10) | Saldo $6.000 = $3.000 (0–30) + $3.000 (31–60) + $0 (+60); vencido $3.000. Un cargo de hace exactamente 30 días no está vencido y uno de hace 31 sí. Con `plazo_dias` = 60 en ese cliente, el vencido es $0. Con saldo a favor, nada vencido. | Borde |
> | **CP-63** | Aviso y recordatorio de saldo vencido | Cliente con $3.000 vencidos, límite $20.000 y saldo $6.000 | `W` muestra el aviso con el monto vencido y no bloquea. Una venta fiada de $2.000 no pide PIN; una de $15.000 sí (RN-21). El enlace `wa.me` menciona $3.000 vencidos y no se envía nada solo. Sin teléfono, el botón queda deshabilitado. Funciona sin internet. | Positivo |

**8.2, fila OBJ-07:**

> | **OBJ-07** | RF-20, 21, 22, 24, 25, 42, 44, 50, 51, 58, 64, 69, 71, 74, 75, 78, 86 | RN-07, 22 | HU-06, HU-07, HU-10, HU-18, HU-19 | CP-15, 18, 19, 29, 33, 42, 44, 62, 63 |

**9, fila PC-4:**

> | **PC-4 Balanza, roles y continuidad** | RF-03, 25 (Drive), 26 (Cajero), 32, 58, 75, 76, 86 | Dos semanas sin StarPOS. **Se apaga StarPOS.** |

**10.5, `config/features.json`** (se agrega una clave):

> ```json
>   "fiado_plazo_dias": 30,
> ```

Y debajo del JSON: «`fiado_plazo_dias` va en días (de 1 a 365) y se usa cuando el cliente no tiene plazo propio (RF-86).»

**11, inventario de pantallas:**

> | Clientes y cuenta corriente | Alta, límite, plazo de pago, movimientos, cobro, lista de deudores con antigüedad y saldo vencido | PC-1/PC-4 |

## Impacto

- **Requisitos / CP:** RF-86 nuevo; RF-71 y RF-58 (opcional) suman una frase. RF-21, RF-44, RN-01 y RN-21 no cambian. CP-62 y CP-63 nuevos. Dos escenarios `@PC-4` en HU-07; no hace falta HU-25.
- **Tareas del plan:** propongo una **tarea nueva, T-PC4-07 «Antigüedad del fiado y saldo vencido»** (RF-86, CP-62, CP-63), ubicada en la lista antes de T-PC4-04. No conviene sumarla a T-PC4-04:
  - T-PC4-04 trata del resumen diario y los avisos de salud. Esta toca otra parte: clientes, `W`, lista de deudores y una migración.
  - El plan pide una tarea por sesión. Juntas quedan demasiado grandes para revisarlas bien.
  - Si va antes, T-PC4-04 solo suma la línea «fiado vencido» al resumen (RF-58) usando lo que deja hecho T-PC4-07.
- **Configuración:** `fiado_plazo_dias` en `config/features.json` (valor por defecto 30). Cambiarlo pide PIN y queda auditado, como cualquier cambio de configuración (RN-21). El plazo propio de un cliente se cambia desde su ficha, como el límite.
- **Código ya hecho** (`backend/internal/contabilidad`, T-PC1-15; ADR 0016):
  - `dominio/clientes.go`: `Deudor` tiene `UltimoMovimiento` y `DiasDeuda` (días desde el último movimiento). Se suma una función pura de antigüedad FIFO (tramos, vencido, deuda más vieja) con pruebas de tabla. PC-3 puede usar el mismo orden para la imputación de RN-01.
  - `servicio/clientes.go`, `ListarDeudores`: hoy filtra por `min_dias` sobre el último movimiento y el repositorio ordena por saldo (de mayor a menor). Pasa a ordenar por la deuda más vieja y a devolver tramos y vencido. El filtro `min_dias` sigue.
  - `adaptadores/http/clientes.go`: `deudorSalida` y la ficha del cliente suman tramos, vencido y plazo. El alta y la edición aceptan `plazo_dias`.
  - Migración nueva: `ALTER TABLE cliente ADD COLUMN plazo_dias` (NULL o de 1 a 365). `0007_clientes_cc_pagos.sql` no se toca.
  - Frontend: `lib/whatsapp.ts` (texto con monto vencido), `views/Clientes.svelte` (tramos, marca y orden), `ModalAsignarCliente.svelte` y `CajaPC.svelte` (aviso al asignar con `W`).
  - ADR 0016, punto 3, dice que la lista se ordena por mayor deuda. Hay que dejar una nota o una ADR nueva con el cambio de orden.
- **Datos de StarPOS:** el `SALDO_INICIAL` cuenta desde la fecha de alta. Un saldo migrado puede parecer más nuevo de lo que es hasta que pase el plazo.

## Alternativas

- **Días desde el último movimiento (como hoy):** no hace falta nada nuevo, pero un pago chico esconde la deuda vieja.
- **Vencimiento por cada venta, con fecha guardada en el cargo:** más preciso si los plazos cambian, pero suma columnas a `MOVIMIENTO_CC` (tabla de solo agregado) y no aporta para un almacén. Con el cálculo FIFO no hace falta guardar nada.
- **Bloquear la venta fiada con saldo vencido:** más firme, pero el Dueño pidió solo un aviso. Para frenar ya existe el límite con PIN.
- **Enviar el recordatorio solo:** descartado. Rompe S9 (WhatsApp sin API).
