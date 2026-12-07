# Propuesta 0008 — La reimpresión lleva la línea «REIMPRESIÓN» (sec. 11.1)

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-17 (análisis, huecos «Valores por defecto»; plan, diseño de reimpresión)
- Sección del documento maestro: 11.1 (contenido mínimo de los impresos, ticket no fiscal PC-1). Relacionado: RF-47 (reimprimir con `P`) y RN-21 (auditoría de la reimpresión).

## Motivo
1. **11.1 no distingue un ticket reimpreso de uno original.** Con `P` se puede reimprimir el último ticket. Sin una marca, el cliente o el cajero no sabe si el papel es el original o una copia, y un ticket de más puede pasar por una segunda venta.
2. La implementación ya imprime la línea «REIMPRESIÓN» (centrada y en negrita) y mantiene la fecha original del ticket. Esto no está en el maestro.
3. Se audita la reimpresión (`TICKET_REIMPRESO`, sin PIN, RN-21). La primera impresión no se audita. El maestro no lo dice.

## Texto actual
> **Ticket no fiscal (PC-1):** nombre de fantasía, dirección y teléfono del comercio; fecha y hora; número de ticket; operador; ítems (descripción, cantidad o peso, precio unitario, importe); líneas de ajuste; total; pagos por medio y vuelto; cliente y saldo si es fiado; leyenda **"Documento no válido como factura"**; si algún comprobante quedó `PendienteCAE`, la leyenda "Comprobante en trámite".

## Texto propuesto
> **Ticket no fiscal (PC-1):** nombre de fantasía, dirección y teléfono del comercio; fecha y hora; número de ticket; operador; ítems (descripción, cantidad o peso, precio unitario, importe); líneas de ajuste; total; pagos por medio y vuelto; cliente y saldo si es fiado; leyenda **"Documento no válido como factura"**; si algún comprobante quedó `PendienteCAE`, la leyenda "Comprobante en trámite". **En una reimpresión (`P`, RF-47), la línea «REIMPRESIÓN» centrada y en negrita, con la fecha y hora originales de la venta.** La reimpresión queda anotada en la auditoría (`TICKET_REIMPRESO`) sin pedir PIN.

## Impacto
- Requisitos / CP: 11.1, RF-47, RN-21. CP-04 no cambia (su caso es la impresión original). Ningún CP nuevo: la prueba automática ya existe (`TestComponerTicket_Lineas`, `TestReimprimirUltimo`).
- Tareas del plan: T-PC1-17 ya la cumple. T-PC1-22 (reimpresión desde `Alt+T`) debe usar la misma línea.
- Código ya hecho: `hardware/dominio/ticket.go` (`Reimpresion`), `pos/servicio/reimpresion.go` (auditoría y evento).
- Documento maestro: no se edita en esta tarea; la aplicación va en un commit aparte con la aprobación del Dueño.

## Alternativas
- Marcar la reimpresión solo en la auditoría y no en el papel. Descartada: el cliente que recibe una copia tiene que verlo en el ticket.
- Imprimir «COPIA» en vez de «REIMPRESIÓN». No es la opción de la implementación: se usa «REIMPRESIÓN» para que coincida con el mensaje de la pantalla al apretar `P` («Reimprimiendo ticket Nº …»).
