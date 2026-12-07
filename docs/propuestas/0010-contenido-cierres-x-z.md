# Propuesta 0010 — Contenido impreso de los Cierres X y Z y reimpresión `F6` (sec. 11.1)

- Estado: aprobada por el Dueño (2026-12-06) y aplicada al documento maestro.
- Detectada en: T-PC1-18 (análisis, hueco 3; decisión del Dueño en `docs/tareas/T-PC1-18/ESTADO.md` el 2026-12-06)
- Sección del documento maestro: 11.1 (Contenido mínimo de los impresos). Relacionado: RF-20 (cierres X y Z, reimpresión `F6`), RN-22 (fórmula del esperado), CP-45 (aviso de tickets en espera), HU-18, HU-20 y propuesta `0008`.

## Motivo
1. **La sección 11.1 no define qué imprimen los Cierres X y Z.** Define el ticket no fiscal, la Factura C, la etiqueta de góndola y el ticket interno de movimientos, pero no especifica los datos de los cierres de turno aunque el mapa de atajos incluye `X`, `Z` y `F6` (reimprimir cierres).
2. **Arqueo ciego y trazabilidad en papel.** El Cierre X debe mostrar totales por concepto y el detalle de movimientos (incluidos concepto o proveedor, como piden HU-18 y HU-20), **sin** revelar el efectivo esperado ni la diferencia antes de la declaración. El Cierre Z debe sumar esperado, contado, diferencia (`Faltante`, `Sobrante` o `Sin diferencia`) y el aviso de tickets en espera que pasan al turno siguiente (CP-45).
3. **Reimpresión con `F6`.** Igual que en el ticket de venta (propuesta `0008`), un Cierre Z reimpreso con `F6` debe identificarse claramente con la línea «REIMPRESIÓN».

## Texto actual
> **Ticket interno de retiro, ingreso o pago a proveedor:** tipo, monto, concepto o proveedor, operador, fecha y hora.

*(La sección 11.1 no tiene actualmente entrada para los Cierres X y Z.)*

## Texto propuesto
Agregar a continuación del ticket interno en la sección **11.1 Contenido mínimo de los impresos**:

> **Cierre X y Cierre Z (PC-1):** nombre de fantasía, dirección y teléfono del comercio; título **CIERRE X** o **CIERRE Z Nº {turno}**; en una reimpresión (`F6`), la línea **«REIMPRESIÓN»** centrada y en negrita; fecha y hora de apertura y de corte (`Hasta` en el X, `Cierre` en el Z); operador; fondo fijo; cantidad de ventas; totales de ventas por medio (efectivo neto de vuelto y fiado siempre; otros medios cuando correspondan); cobros de cuenta corriente en efectivo; totales de ingresos, retiros y pagos a proveedores (más gastos y devoluciones en efectivo si son distintos de cero); detalle de cada movimiento del turno con su tipo e importe (concepto en retiros, ingresos y gastos; nombre del proveedor en pagos a proveedores).
> - El **Cierre X** no imprime efectivo esperado, efectivo contado ni diferencia (arqueo ciego).
> - El **Cierre Z** suma **efectivo esperado** (RN-22), **efectivo contado**, **diferencia** (`Faltante`, `Sobrante` o `Sin diferencia`) y, si quedan tickets en espera, el aviso correspondiente en singular o plural (*"Hay 1 ticket en espera. Pasa al turno siguiente."* / *"Hay N tickets en espera. Pasan al turno siguiente."*).

## Impacto
- Requisitos / CP: sección 11.1, RF-20, RN-22, CP-45, HU-18, HU-20.
- Tareas del plan: T-PC1-18 ya lo implementa y fija sus golden files en 42 y 48 columnas (`testdata/escpos/cierre-*`); T-PC1-23 (arqueo por cuenta de cobro y lote) ampliará el desglose cuando sume cuentas digitales y tarjetas.
- Código ya hecho: `backend/internal/hardware/dominio/cierre.go` (`ComponerCierre`, `ImpresoCierre`) y `backend/internal/hardware/adaptadores/contabilidad/fuente.go`.
- Documento maestro: no se edita en esta tarea; la aplicación va en un commit aparte con la aprobación del Dueño (`POS_DOC_APROBADO=1`).

## Alternativas
- Imprimir solo totales por concepto sin listar cada movimiento. Descartada por el Dueño (2026-12-06): los escenarios HU-18 y HU-20 requieren ver el concepto del ingreso y el proveedor del pago en el Cierre X.
- Incluir el efectivo esperado también en el Cierre X. Descartada: rompe el arqueo ciego antes de `F2`/`Z`.
