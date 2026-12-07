# Propuesta 0006 — Pendiente 7 resuelto; pendiente 11 abierto hasta cargar los datos reales

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-17 (análisis, huecos 1 y 2; plan, decisiones; ESTADO, decisiones tomadas)
- Sección del documento maestro: 10.6 (Pendientes Abiertos), ítems 7 y 11. Relacionado: 11.1 (contenido del ticket) y 13 (instalación).

## Motivo
1. **Pendiente 7 (modelo de la TM-T20).** El Dueño lo resolvió el 2026-12-05: la impresora es una **TM-T20II**. El ítem sigue listado como abierto y además bloqueaba T-PC1-17 (`[Bloquea: pendiente 7]` en el plan). Hay que marcarlo resuelto para que el plan y el maestro coincidan.
2. **Pendiente 11 (datos del encabezado).** La tarea necesitó una decisión provisoria del Dueño (2026-12-05): `config/comercio.json` lleva datos de ejemplo, y los reales se cargan en `/var/lib/pos/config/comercio.json` antes de la prueba [Persona] de T-PC1-17. Un dato faltante no imprime su línea. El pendiente no se cierra hasta que el Dueño cargue los datos reales.

## Texto actual
> 7. Modelo exacto de la TM-T20 (II, III, IV o X): figura en la etiqueta de abajo; cambia la página de códigos, el corte y si imprime QR nativo (RF-04).

> 11. Datos del comercio para el encabezado del ticket (nombre de fantasía, dirección, teléfono).

## Texto propuesto
> 7. ~~Modelo exacto de la TM-T20~~ **Resuelto (2026-12-05):** Epson TM-T20II. Confirmar en la PC del local con la prueba [Persona] de T-PC1-17 (`pos-server prueba-impresora`).

> 11. Datos del comercio para el encabezado del ticket (nombre de fantasía, dirección, teléfono). **Pendiente hasta que el Dueño cargue `/var/lib/pos/config/comercio.json`.** Hasta entonces, el ticket usa los datos de ejemplo de `config/comercio.json` y no imprime las líneas que falten.

## Impacto
- Requisitos / CP: ninguno cambia. RF-04 y 11.1 siguen igual.
- Tareas del plan: T-PC1-17 deja de estar bloqueada por el pendiente 7 (su [Persona] sigue abierto). T-PC1-24 (pantalla de configuración) puede editar el comercio más adelante.
- Código ya hecho: `config/comercio.json` (ejemplo), `hardware/servicio.CargarComercio`.
- Documento maestro: no se edita en esta tarea; la aplicación va en un commit aparte con la aprobación del Dueño.

## Alternativas
- Marcar el 11 como resuelto con los datos de ejemplo. Descartada: el ticket real saldría con datos inventados.
- Dejar el 7 abierto hasta la prueba real. Descartada: el modelo ya está confirmado; solo falta verificarlo en la impresora.
