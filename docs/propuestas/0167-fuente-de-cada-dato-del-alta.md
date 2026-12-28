# Propuesta 0167 — El alta por código completa los campos sin aviso

- Estado: aprobada por delegación del Dueño (2026-12-28, «tomá vos las decisiones») y aplicada al documento maestro (v3.45)
- Detectada en: pedido del Dueño del 2026-12-28 («no me gusta la notificación "Encontramos este código", prefiero que no esté»); tarea FIX-20261228-visual-completa
- Sección del documento maestro: 3, RF-12

## Motivo
Los campos ya se ven completos y el aviso ocupaba lugar arriba del nombre. La fuente de la foto sugerida se sigue viendo debajo de la foto.

| Texto actual | Texto propuesto |
| :--- | :--- |
| El alta muestra de dónde vino cada dato y todo se puede corregir. | El alta completa los campos sin aviso y todo se puede corregir; de la foto sugerida muestra de dónde vino. |

## Impacto
La pantalla ya no muestra el aviso. La fuente de cada dato queda solo para el lector de pantalla (`FuentesEAN.svelte`).
