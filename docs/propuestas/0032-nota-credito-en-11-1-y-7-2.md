# Propuesta 0032 — Nota de Crédito en 11.1 y 7.2; aclaración de RN-01 y RF-86

- Estado: **aprobada y aplicada (2026-12-12)**, maestro v3.7. Decisión delegada por el Dueño: se aprueba tal como está.
- Detectada en: T-PC3-07 (ADR 0044, decisiones 2, 10 y V1)
- Sección del documento maestro: 11.1 (impresos), 7.2 (modelo de datos y registros), RN-01 y RF-86

## Motivo
T-PC3-07 implementa tres cosas que el maestro no dice:

1. **La NC impresa.** 11.1 describe solo la Factura C. La Nota de Crédito C sale con el mismo layout, con su título, su código y la línea del comprobante que anula.
2. **La tabla `devolucion_nc`.** Es el vínculo devolución ↔ NC (con `UNIQUE(devolucion_id, comprobante_id)`), y no está en 7.2. ADR 0044 la deja fuera del modelo hasta que se apruebe esta propuesta.
3. **El ajuste de fiado (V1).** RN-01 y RF-86 dicen que todo lo pagado se descuenta primero de los cargos más viejos (FIFO). Con la devolución de un fiado, el `AJUSTE` se imputa primero al cargo de su propia venta, con `facturable = 0`. Sin esta aclaración, el maestro y el código se contradicen. Es una precisión de una regla existente (ADR 0040, punto 7 y desvío 2), no una función nueva.

## Texto actual
> **11.1, Factura C (PC-3):** «además, razón social, CUIT, domicilio, IIBB, inicio de actividades y condición frente al IVA del emisor; tipo y número (`PV-número`); datos y condición IVA del receptor; leyenda "A CONSUMIDOR FINAL" cuando corresponda; CAE, vencimiento del CAE y QR de ARCA. Una factura por cada pago digital (RN-04); si la venta tiene varias, se imprimen seguidas.»

> **7.2, relaciones:** `COMPROBANTE_FISCAL ||--o{ COMPROBANTE_FISCAL : nota_de_credito_de`

> **7.2, registros:** «`DEVOLUCION`, `DEVOLUCION_ITEM`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, …» (sin `DEVOLUCION_NC`).

> **RN-01**, último párrafo: «… Los cobros recibidos sin venta siguen RN-23.»

> **RF-86**, frase: «Para el cálculo, todo lo pagado se descuenta primero de los cargos más viejos (FIFO, el mismo orden que RN-01).»

## Texto propuesto
> **11.1, Nota de crédito C (PC-3):** «mismo formato que la Factura C, con el título «NOTA DE CRÉDITO C», el código 013 y la línea «Asoc. Factura C Nº PV-número» con el comprobante que anula; CAE, vencimiento del CAE y QR de ARCA. Se imprime o se entrega solo desde Consultar ventas (`Alt+T`), sin cajón y sin impresión automática.»

> **7.2, entidad nueva:**
> ```
>     DEVOLUCION_NC {
>         int id PK
>         int devolucion_id FK
>         int comprobante_id FK "factura (tipo 11) que anula la NC"
>         int nota_credito_id FK "COMPROBANTE_FISCAL tipo 13, UNIQUE"
>         int monto_centavos
>         datetime created_at
>     }
> ```
> Relaciones: `DEVOLUCION ||--o{ DEVOLUCION_NC : anula_con` y `COMPROBANTE_FISCAL ||--o{ DEVOLUCION_NC : anulada_por`. Restricción: `UNIQUE(devolucion_id, comprobante_id)`. Solo agregado (como `IMPUTACION_CC`). `DEVOLUCION_NC` se suma a la lista de registros.

> **RN-01**, se agrega al final: «En la devolución de un fiado, el ajuste se imputa primero al cargo de su propia venta (con `facturable = 0`); el resto, si lo hay, sigue FIFO.»

> **RF-86**, la frase queda: «Para el cálculo, todo lo pagado se descuenta primero de los cargos más viejos (FIFO, el mismo orden que RN-01), salvo la devolución de un fiado: su ajuste se descuenta primero del cargo de su propia venta, y solo el resto sigue FIFO.»

## Impacto
- **Requisitos / CP:** RF-38 y CP-11 (la NC impresa y el modelo). RN-01 y RF-86 (la aclaración del ajuste). CP-62 y CP-63 (antigüedad, PC-4): pueden cambiar en los casos con devolución de fiado. Revisar en PC-4.
- **Tareas del plan:** T-PC3-07 (ya implementada, F6); T-PC3-09 (acumulado por CUIT: solo cuentan las NC con CAE); T-PC3-11 (NC del cobro de cuenta, fuera de alcance); PC-4 (RF-86, antigüedad).
- **Código ya hecho:** migraciones `0025_nota_credito.sql` y `0026_nota_credito_ajustes.sql`; `hardware/dominio/factura.go` (layout de la NC y golden `testdata/escpos/nota-credito-c-{42,48}`); `contabilidad/servicio/clientes.go` (imputación del `AJUSTE` a su cargo).

## Alternativas
- **No aclarar y dejar todo en el ADR 0044.** Menos trabajo, pero el maestro (que manda según `CLAUDE.md`) quedaría sin la tabla, sin la NC impresa y con el FIFO sin excepción.
- **Escribir una regla nueva, RN-01.bis.** Más formal, pero agrega un ID para algo que RN-01 ya cubre.
- **Aclarar solo RN-01 y no RF-86.** La antigüedad de PC-4 quedaría sin el caso del fiado devuelto.
