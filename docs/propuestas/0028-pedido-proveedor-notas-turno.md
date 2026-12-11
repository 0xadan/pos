# Propuesta 0028 — Pedido al proveedor por WhatsApp y notas para el turno siguiente

- Estado: **aprobada (2026-12-10)**, pendiente de aplicar al documento maestro
- Detectada en: pedido del Dueño (2026-12-10), revisión de ideas. No es parte de una tarea en curso.
- Sección del documento maestro: 2.5 (RF-90 nuevo), 2.6 (RF-91 nuevo), 6 (HU-06 y HU-14), 7.2, 8.1 (CP-70 a CP-72), 8.2, 9, 11.

## Motivo

Son dos ideas chicas que salieron de revisar cómo se trabaja en el local.

**1. Pedido al proveedor.** Hoy el Dueño arma los pedidos a mano y los manda por WhatsApp desde el celular. El documento maestro prevé la lista de reposición (RF-18) y la agenda de proveedores (RF-43), pero no dice qué se hace con la lista: no hay forma de convertirla en un pedido, mandarlo y después controlar si llegó todo. `PROVEEDOR` ya tiene `telefono` en 7.2, y el POS ya arma enlaces `wa.me` con texto prearmado para clientes (RF-44, RF-71, `frontend/src/lib/whatsapp.ts`). Alcanza con el mismo patrón, sin API de WhatsApp (S9).

**2. Notas para el turno siguiente.** Cuando haya cajeros (PC-4, T-PC4-02), el Dueño necesita dejar pendientes para quien abre la caja, por ejemplo «controlar vencimiento de lácteos» o «llamar al de la soda». Hoy eso queda en un papel o en un mensaje. RF-20 cubre la apertura del turno, pero no prevé avisos para quien abre.

## Texto actual

Lo que se cita sigue igual salvo donde se indica en «Texto propuesto».

**1.5:**
> * **`[S9 — WhatsApp sin API]`:** El Dueño usa WhatsApp personal. Toda interacción con WhatsApp se hace por *Compartir* (Web Share API) o enlaces `wa.me`.

**2.5:**
> | **RF-18** | Lista de reposición basada en ventas + sugerencias IA. | Should | PC-6 | OBJ-05 |
> | **RF-41** | IA para boletas de compra: costos nuevos, alerta de margen bajo, precio sugerido. | Should | PC-5 | OBJ-05 |
> | **RF-43** | Agenda de proveedores y pagos pendientes. | Could | PC-6 | OBJ-05 |
> | **RF-65** | Carga manual de compras: proveedor, ítems, cantidades y costo unitario; actualiza costo e historial. | Must | PC-1 | OBJ-05 |

**2.6:**
> | **RF-20** | Apertura (fondo fijo), movimientos, pago a proveedores, arqueo ciego y cierre discriminado por medio y cuenta. No se puede vender sin turno abierto (la caja ofrece `F`). Los tickets en espera sobreviven al Cierre Z y pasan al turno siguiente, con aviso en el cierre. Fórmula del efectivo esperado en RN-22. | Must | PC-1 | OBJ-07 |
> | **RF-44** | Enviar ticket o saldo de fiado por WhatsApp mediante enlace `wa.me` con texto prearmado. | Should | PC-1 | OBJ-07 |

**6, encabezados de HU:**
> * **HU-06 — Aumento masivo, sangría, cierre y backup** *(RF-13, RF-15, RF-20, RF-25, RF-37, RF-40, RF-50, RN-07)*

> * **HU-14 — Reposición y stock opcional** *(RF-18, RF-19, RF-36, RF-43, RN-05)*

**7.2, convención de registros:**
> **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, `COBRO_RECIBIDO`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**.

**7.2, relaciones y entidades que cambian:**
> ```
>     PROVEEDOR ||--o{ COMPRA : vende
>     COMPRA ||--|{ COMPRA_ITEM : contiene
> ```
> ```
>     PROVEEDOR {
>         int id PK
>         string nombre
>         string cuit
>         string telefono
>         string contacto
>         string dias_visita
>         string notas
>         boolean activo
>     }
>     COMPRA {
>         int id PK
>         int proveedor_id FK
>         int usuario_id FK
>         date fecha
>         string numero_comprobante
>         int total_centavos
>         string origen "MANUAL | BOLETA_IA"
>         string archivo_path
>         string clave_solicitud UK "clave idempotente del alta (ADR 0022)"
>     }
> ```

`PROVEEDOR` ya tiene `telefono`: no cambia.

**8.2:**
> | **OBJ-05** | RF-17, 18, 19, 36, 41, 43, 59, 65, 66, 72 | RN-05, 17 | HU-02, HU-12, HU-14, HU-20, CU-03 | CP-17, 32 |
> | **OBJ-07** | RF-20, 21, 22, 24, 25, 42, 44, 50, 51, 58, 64, 69, 71, 74, 75, 78 | RN-07, 22 | HU-06, HU-07, HU-10, HU-18, HU-19 | CP-15, 18, 19, 29, 33, 42, 44 |

**9:**
> | **PC-4 Balanza, roles y continuidad** | RF-03, 25 (Drive), 26 (Cajero), 32, 58, 75, 76 | Dos semanas sin StarPOS. **Se apaga StarPOS.** |
> | **PC-6 Compras inteligentes y control** | RF-17, 18, 19, 36, 43, 45, 46 (tablero), 53 (Payway) | Lista de reposición semanal generada en minutos; todos los RF de la fase PC cerrados: **versión PC completa**. |

**11:**
> | Caja | Campo de código, ticket, totales y unidades, panel lateral (Más usados + categorías), indicador de modo de teclado, avisos | PC-1 |
> | Proveedores y compras | ABM de proveedores, carga manual de compras | PC-1 |
> | Reposición y proveedores | Lista sugerida, agenda | PC-6 |

No hay RF, HU ni CP sobre pedidos a proveedores ni sobre notas entre turnos.

## Texto propuesto

### 2.5, requisito nuevo

> | **RF-90** | **Pedido al proveedor por WhatsApp.** Desde la lista de reposición (RF-18) o desde la agenda de proveedores (RF-43) se arma un borrador de pedido por proveedor: productos, cantidades sugeridas que el Dueño puede editar, y sin precios salvo que el Dueño marque «Incluir último costo». El pedido se envía con un enlace `wa.me` al teléfono del proveedor con el texto prearmado, igual que RF-44 (S9: sin WhatsApp Business API ni envío automático). Si el proveedor no tiene teléfono válido, el botón queda deshabilitado («Sin teléfono») y se puede copiar el texto. Al enviarlo, el pedido queda guardado como enviado, con fecha y usuario, y no se edita más. Al cargar la compra de ese proveedor (RF-65 o RF-41) se puede elegir el pedido y ver pedido contra recibido: faltantes, cantidades de menos o de más, y productos que llegaron sin pedirse. La comparación solo informa: no cambia costos, precios ni stock. | Could | PC-6 | OBJ-05 |

Detalle para el ADR de la tarea, sin cambiar el texto del RF:
- Los productos se agrupan por el proveedor de `PRODUCTO`. Los que no tienen proveedor quedan en un grupo «Sin proveedor» para asignarlos.
- Desde la agenda, el pedido arranca vacío o con la sugerencia de reposición de ese proveedor.
- Cantidades en milésimas, con `unidades_por_pack` como en `COMPRA_ITEM` (el texto dice, por ejemplo, «2 bultos x 12»).
- Un pedido enviado puede vincularse a más de una compra (entregas parciales): la comparación suma todas. El Dueño lo da por recibido cuando quiere, o lo anula.
- Solo lo usa el Dueño (los cajeros no ven costos, sección 1.3).

### 2.6, requisito nuevo

> | **RF-91** | **Notas para el turno siguiente.** El Dueño o un operador deja notas o pendientes de texto corto (hasta 200 caracteres). Al abrir el turno siguiente (RF-20) aparecen en un aviso que no bloquea: se puede vender y usar el lector igual, sin cerrarlo. Cada nota se marca como hecha y queda registrado quién y cuándo. Las pendientes siguen apareciendo en los turnos siguientes hasta que se marcan. Las notas nunca se borran y se pueden consultar las hechas. Funciona sin internet. | Could | PC-4 | OBJ-07 |

No se agrega atajo: el aviso y la lista de notas tienen botones visibles (ADR 0028). Si hace falta un atajo, se define en la sección 5 al implementar. El formulario para escribir una nota se abre en modo Modal, y ahí una lectura del lector se ignora con sonido de error (RN-15, «demás modales»).

En el futuro el asistente IA (propuesta 0022, RF-83) podría proponer notas como borrador para que el Dueño las confirme. Esta propuesta **no** lo incluye: RF-91 no usa IA.

### 6, escenarios

**HU-14** pasa a citar RF-90:
> * **HU-14 — Reposición y stock opcional** *(RF-18, RF-19, RF-36, RF-43, RF-90, RN-05)*

Se agregan:
```gherkin
@PC-6
Escenario: Pedido al proveedor desde la reposición
  Dado que la lista de reposición sugiere 24 "Yerba 1kg" y 12 "Azúcar 1kg" de "Distribuidora Sur"
  Y "Distribuidora Sur" tiene teléfono
  Cuando cambio la yerba a 36 y elijo "Enviar por WhatsApp"
  Entonces se abre un enlace wa.me al teléfono del proveedor con "Yerba 1kg x 36" y "Azúcar 1kg x 12", sin precios
  Y el pedido queda guardado como enviado con la fecha y mi usuario

@PC-6
Escenario: Faltantes al recibir la compra
  Dado un pedido enviado a "Distribuidora Sur" con 36 "Yerba 1kg" y 12 "Azúcar 1kg"
  Cuando cargo la compra de "Distribuidora Sur" con 30 "Yerba 1kg" y elijo ese pedido
  Entonces veo que faltan 6 "Yerba 1kg" y 12 "Azúcar 1kg"
  Y los costos se actualizan solo por lo que cargué en la compra
```

**HU-06** pasa a citar RF-91:
> * **HU-06 — Aumento masivo, sangría, cierre y backup** *(RF-13, RF-15, RF-20, RF-25, RF-37, RF-40, RF-50, RF-91, RN-07)*

Se agrega:
```gherkin
@PC-4
Escenario: Nota para el turno siguiente
  Dado que el Dueño dejó la nota "Controlar vencimiento de lácteos"
  Cuando un cajero abre el turno siguiente con "F"
  Entonces ve la nota en un aviso que no le impide escanear ni cobrar
  Y cuando la marca como hecha queda registrado su usuario y la hora, y no vuelve a aparecer
```

**Por qué PC-4 para las notas:** hasta T-PC4-02 el único usuario es el Dueño, que abre y cierra la caja él mismo; la nota recién tiene sentido cuando otra persona abre el turno y hay que registrar quién la marcó. **Por qué PC-6 para el pedido:** depende de la lista de reposición (T-PC6-02) y de la agenda (T-PC6-03), que son de PC-6.

### 7.2, modelo de datos

Relaciones nuevas:
```
    PROVEEDOR ||--o{ PEDIDO_PROVEEDOR : recibe
    PEDIDO_PROVEEDOR ||--|{ PEDIDO_PROVEEDOR_ITEM : contiene
    PRODUCTO ||--o{ PEDIDO_PROVEEDOR_ITEM : pedido_en
    PEDIDO_PROVEEDOR ||--o{ COMPRA : se_recibe_en
    USUARIO ||--o{ NOTA_TURNO : escribe
    CAJA_TURNO ||--o{ NOTA_TURNO : origina
```

Entidades nuevas:
```
    PEDIDO_PROVEEDOR {
        int id PK
        int proveedor_id FK
        int usuario_id FK
        string estado "BORRADOR | ENVIADO | RECIBIDO | ANULADO"
        boolean incluye_costos
        string texto_enviado "texto exacto del enlace wa.me"
        datetime enviado_en
        datetime cerrado_en
    }
    PEDIDO_PROVEEDOR_ITEM {
        int id PK
        int pedido_id FK
        int producto_id FK
        string descripcion
        int cantidad_milesimas
        int unidades_por_pack
        int cantidad_sugerida_milesimas "lo que propuso RF-18; NULL si se cargó a mano"
    }
    NOTA_TURNO {
        int id PK
        int usuario_id FK "quien la escribió"
        int turno_origen_id FK "turno abierto al escribirla; NULL si no había"
        string texto
        string estado "PENDIENTE | HECHA"
        int hecha_por FK
        datetime hecha_en
    }
```

`COMPRA` suma una columna (por migración nueva, solo hacia adelante):
```
        int pedido_id FK "NULL si la compra no viene de un pedido"
```

En la convención de registros se agregan `PEDIDO_PROVEEDOR` (desde `ENVIADO`), `PEDIDO_PROVEEDOR_ITEM` (de un pedido enviado) y `NOTA_TURNO`:
> **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, `COBRO_RECIBIDO`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`, `NOTA_TURNO` y los `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**. Un pedido en `BORRADOR` se puede editar o descartar.

Los estados de `PEDIDO_PROVEEDOR` y `NOTA_TURNO` son una columna simple, como los de `CAJA_TURNO`: **7.4 no cambia** y no se suma una quinta máquina de estados.

### 8.1, casos de prueba

> | **CP-70** | Pedido al proveedor por `wa.me` | Proveedor con teléfono `011 15-1234-5678`; otro sin teléfono | El enlace va a `wa.me/5491112345678` con el texto de los productos y cantidades editadas, sin precios; con «Incluir último costo» aparecen los costos. El pedido queda `ENVIADO` y no se puede editar. Para el proveedor sin teléfono el botón dice «Sin teléfono» y se puede copiar el texto. | Positivo |
> | **CP-71** | Pedido contra recibido | Pedido enviado de 36 yerba y 12 azúcar; dos compras vinculadas (20 y 10 yerba) | La comparación suma las dos compras: faltan 6 yerba y 12 azúcar; un producto recibido sin pedirse figura aparte. Ningún costo, precio ni stock cambia por la comparación. | Borde |
> | **CP-72** | Nota para el turno siguiente | Una nota pendiente, turno cerrado | Al abrir el turno aparece el aviso; con el aviso a la vista el lector agrega al ticket y se puede cobrar. Al marcarla hecha queda el usuario y la hora, y no aparece en el turno siguiente; una nota sin marcar vuelve a aparecer. Funciona sin internet. | Positivo |

### 8.2

> | **OBJ-05** | RF-17, 18, 19, 36, 41, 43, 59, 65, 66, 72, 90 | RN-05, 17 | HU-02, HU-12, HU-14, HU-20, CU-03 | CP-17, 32, 70, 71 |
> | **OBJ-07** | RF-20, 21, 22, 24, 25, 42, 44, 50, 51, 58, 64, 69, 71, 74, 75, 78, 91 | RN-07, 22 | HU-06, HU-07, HU-10, HU-18, HU-19 | CP-15, 18, 19, 29, 33, 42, 44, 72 |

### 9

> | **PC-4 Balanza, roles y continuidad** | RF-03, 25 (Drive), 26 (Cajero), 32, 58, 75, 76, 91 | Dos semanas sin StarPOS. **Se apaga StarPOS.** |
> | **PC-6 Compras inteligentes y control** | RF-17, 18, 19, 36, 43, 45, 46 (tablero), 53 (Payway), 90 | Lista de reposición semanal generada en minutos; todos los RF de la fase PC cerrados: **versión PC completa**. |

### 11

> | Caja | Campo de código, ticket, totales y unidades, panel lateral (Más usados + categorías), indicador de modo de teclado, avisos (notas del turno en PC-4) | PC-1/PC-4 |
> | Proveedores y compras | ABM de proveedores, carga manual de compras (comparación con el pedido en PC-6) | PC-1/PC-6 |
> | Reposición y proveedores | Lista sugerida, agenda, pedidos por proveedor con envío `wa.me` | PC-6 |
> | Notas del turno | Escribir nota, pendientes, marcar hecha (quién y cuándo), historial de hechas | PC-4 |

## Impacto

- **Requisitos y CP:** RF-90, RF-91 y CP-70 a CP-72, todos nuevos. RF-18, RF-20, RF-41, RF-43, RF-44 y RF-65 no cambian de texto. HU-06 y HU-14 suman un requisito y escenarios. S9 no cambia: se respeta tal cual. No cambian las cuatro máquinas de estados (7.4) ni RN-21 (escribir o marcar una nota y enviar un pedido no piden PIN).
- **Tareas del plan:**
  - **T-PC6-02 Lista de reposición** se amplía: RF-18 y RF-90 (parte armado y envío). *Acepta:* el escenario de reposición de HU-14 y «Pedido al proveedor desde la reposición» (CP-70).
  - **T-PC6-03 Agenda de proveedores** se amplía: RF-43 y RF-90 (pedido desde la agenda, vínculo con la compra y comparación). *Acepta:* el pago pendiente que vence mañana aparece en los avisos, y «Faltantes al recibir la compra» (CP-71).
  - **T-PC4-08 Notas para el turno siguiente** (nueva). RF-91. Depende de T-PC4-02 (usuarios Cajero). *Acepta:* escenario «Nota para el turno siguiente» de HU-06 (CP-72). Va antes de T-PC4-06 (dos semanas sin StarPOS), así los cajeros ya la tienen durante esas dos semanas.
- **ADR que se van a necesitar:** uno para los pedidos (formato del texto, vínculo con compras, entregas parciales) en T-PC6-02 o T-PC6-03, y uno corto para las notas en T-PC4-08.
- **Código ya hecho:** ninguno se rompe.
  - `frontend/src/lib/whatsapp.ts` (T-PC1-15) se reusa: ya normaliza teléfonos argentinos y arma el enlace.
  - Las compras manuales (T-PC1-21, ADR 0022) siguen igual. En PC-6 se suma la columna `COMPRA.pedido_id` con una migración nueva, y el formulario de compra suma un selector opcional de pedido.
  - La apertura (T-PC1-09) sigue igual. En PC-4 la caja suma el aviso después de abrir el turno.
- **Red y privacidad:** nada sale del POS. El enlace `wa.me` lo abre el navegador o el escritorio del Dueño, como en RF-44.

## Alternativas

- **Pedido sin guardar** (solo armar el texto y abrir `wa.me`). Es más simple, pero no permite comparar con lo recibido, que es la mitad del valor.
- **Comparación que ajusta la compra sola** (por ejemplo, completar la compra con lo pedido). Se descarta: la compra tiene que reflejar la boleta real, y el costo solo cambia por lo cargado (RF-65).
- **WhatsApp Business API para mandar y leer pedidos.** Se descarta por S9.
- **Notas dentro del Cierre Z** (aviso solo en el cierre, como los tickets en espera). No llega a quien abre si el que cierra es otra persona.
- **Notas en PC-1 o PC-2**, solo para el Dueño. Se puede, pero con un solo usuario no aporta mucho; conviene esperar a los roles de T-PC4-02.
- **No hacerlo.** El Dueño sigue con el celular y papel.
