# Propuesta 0014 — El aviso de falla al reimprimir desde Alt+T (RN-13)

- Estado: aprobada en contenido por el Dueño (2026-12-07, al aprobar el plan de T-PC1-22); pendiente de aplicar al documento maestro en commit aparte.
- Detectada en: T-PC1-22 (análisis, pregunta 8 de `01-analisis.md`; plan aprobado el 2026-12-07; ADR 0023)
- Sección del documento maestro: RN-13 (Impresión y entrega). Relacionado: RF-47, RF-64, HU-19 @PC-1, CP-42.

## Motivo
1. **RN-13 da un único aviso de falla de impresión.** Dice «Revisá la impresora y apretá P para reimprimir.», pero `P` reimprime solo el último ticket de la caja (RF-47). Una venta vieja se reimprime desde la consulta de ventas (`Alt+T`, RF-64), no con `P`. Si la reimpresión falla desde ahí, el aviso «apretá P» no sirve.
2. **El código ya distingue los dos casos.** `hardware/servicio/manejadores.go` (función del aviso de ticket) dice «…reimprimilo desde Alt+T.» cuando la reimpresión sale de la consulta (`DesdeConsulta`), y «…apretá P para reimprimir.» en el resto. Sin esta propuesta, el texto del maestro difiere del de la implementación (que ya está probado en `reimpresion_consulta_test.go`).

## Texto actual
> * **RN-13 (Impresión y entrega):** Imprimir es opcional por venta. Si la impresora no imprime el ticket, se reintenta hasta 120 s desde la confirmación; después se descarta, la venta queda igual y la caja avisa «No se imprimió el ticket Nº …. Revisá la impresora y apretá P para reimprimir.». La reimpresión con `P` (RF-47) la reemplaza. En ventas facturadas se registra cómo se entregó cada comprobante. …

## Texto propuesto
> * **RN-13 (Impresión y entrega):** Imprimir es opcional por venta. Si la impresora no imprime el ticket, se reintenta hasta 120 s desde la confirmación; después se descarta, la venta queda igual y la caja avisa, según desde dónde se pidió la impresión:
>   * Al cobrar o al reimprimir con `P` (RF-47): «No se imprimió el ticket Nº …. Revisá la impresora y apretá P para reimprimir.».
>   * Al reimprimir una venta desde la consulta de ventas (`Alt+T`): «No se imprimió el ticket Nº …. Revisá la impresora y reimprimilo desde Alt+T.».
>
>   La reimpresión (`P` o `Alt+T`, RF-47 y RF-64) la reemplaza. En ventas facturadas se registra cómo se entregó cada comprobante. …

## Impacto
- Requisitos / CP: RN-13 (solo el texto del aviso); RF-47 y HU-19 no cambian; CP-42 no cambia. Prueba: `hardware/servicio/reimpresion_consulta_test.go`.
- Tareas del plan: ninguna cambia de alcance. T-PC1-22 ya lo implementa.
- Código ya hecho: `backend/internal/hardware/servicio/manejadores.go` (mensaje del aviso según `DesdeConsulta`), `backend/internal/pos/servicio/reimpresion.go` (`ReimprimirVenta`, `desde_consulta`), `frontend/src/components/ModalConsultarVentas.svelte`.
- Documento maestro: **no se edita en esta tarea.** La aplicación va en un commit aparte: `POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0014"`.

## Alternativas
- Usar un solo aviso que diga «reimprimilo desde P o Alt+T». Descartada: `P` no reimprime ventas viejas, y el mensaje tiene que nombrar la tecla que sirve en cada caso.
- No cambiar el maestro y dejar el texto de la implementación como excepción. Descartada: la trazabilidad de RN-13 quedaría apoyada en un texto que el maestro no contiene.
