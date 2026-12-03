# Propuesta 0003 — La apertura de caja queda auditada sin PIN, y Más usados se define al abrir

- Estado: aprobada (2026-12-02) en su redacción por el Dueño (Parada 1 de T-PC1-09). **Pendiente de aplicar** al documento maestro en un commit aparte, con `POS_DOC_APROBADO=1`.
- Detectada en: T-PC1-09 (análisis, hallazgo 3 sobre RN-21 y hallazgo 8 sobre la persistencia de Más usados; revisión ronda 1, hallazgos de seguridad y datos)
- Sección del documento maestro: RN-21 (tabla de acciones), RF-63. Relacionado: RF-20, RF-46, sección 7.2 (`CAJA_TURNO`) y 10.5 (`mas_usados`).

## Motivo
1. **RN-21 no lista la apertura de caja.** El criterio *Acepta* de T-PC1-09 exige que «la apertura queda auditada», pero la tabla de RN-21 no tiene fila para `F`. Sin esa fila, no se sabe si la apertura pide PIN del Dueño. El Dueño decidió que **no pide PIN** (igual que `R`, `Alt+I`, `Y`, `X` y `Z`) y que sí queda en `LOG_AUDITORIA`.
2. **RF-63 deja sin definir el cálculo de Más usados.** Dice «16 productos de los últimos 7 días» pero no dice cómo se cuentan las ventas, qué productos entran ni cuál es la ventana exacta. El Dueño confirmó:
   - ranking por cantidad de tickets distintos donde aparece el producto;
   - elegibles: productos activos de precio libre, pesables y normales sin código de barras cargado;
   - ventana móvil de 168 h antes de la apertura del turno;
   - la lista se calcula al abrir y queda fija hasta la próxima apertura.

## Texto actual
> RN-21, tabla: las filas terminan con «Cierre X y Cierre Z | No | Sí», «Cambio de precio o costo | No | Sí (además del historial)» y «Reimpresión de ticket o de cierre | No | Sí». No hay fila de apertura de caja.

> RF-63: «…**Más usados** (16 productos de los últimos 7 días, recalculado solo al abrir la caja; si hay menos de 16 con ventas, se completa con los genéricos y luego con los pesables por PLU) y una pestaña por categoría…»

## Texto propuesto
> RN-21, tabla: agregar después de «Cierre X y Cierre Z»:
>
> | Apertura de caja (`F`), con su fondo fijo | No | Sí |

> RF-63: «…**Más usados** (16 productos de los últimos 7 días, recalculado solo al abrir la caja; si hay menos de 16 con ventas, se completa con los genéricos y luego con los pesables por PLU). Precisiones: el ranking cuenta **tickets distintos** donde aparece el producto (no líneas ni cantidades); desempate por la venta más reciente y luego por el id del producto; elegibles: productos activos de tipo precio libre, pesable y normal **sin código de barras cargado**; la ventana es móvil: los últimos `mas_usados.dias` días (7, es decir 168 h) antes de la apertura del turno; la lista se fija al abrir y queda igual hasta la próxima apertura. La apertura de caja no pide PIN del Dueño y queda en la auditoría (RN-21). Y una pestaña por categoría…»

## Impacto
- Requisitos / CP: RN-21 (fila nueva), RF-63 (precisiones), RF-20 y RF-46 sin cambio de texto. No hay CP propios de la apertura (análisis de T-PC1-09).
- Tareas del plan: ninguna tarea cambia de alcance. T-PC1-10 conecta el adaptador real de ventas con los filtros de RF-63 (ya anotado en su entrada del plan). T-PC1-12 muestra el panel con la lista fijada.
- Código ya hecho: `backend/internal/contabilidad/` (dominio, servicio y adaptadores), migración `0005_caja_turno.sql`, `TURNO_ABIERTO` en `LOG_AUDITORIA`, ADR 0011. Todo el código de T-PC1-09 sigue la redacción propuesta.
- Documento maestro: **no se edita en esta tarea.** La aplicación va en un commit aparte cuando el Dueño lo pida (`POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0003"`).

## Alternativas
- **Con PIN del Dueño** (la fila de RN-21 quedaría «Sí | Sí»). Hubiera sumado al `POST` de apertura el campo `pin`, los errores `pin_incorrecto` y `pin_bloqueado` y el campo en el modal. Descartada en la Parada 1: abrir la caja es una acción de todos los días y el Dueño prefirió que no pida PIN.
- **Ventana por días calendario desde las 00:00 de Buenos Aires.** Descartada: la ventana móvil de 168 h es la que se implementó y la que el Dueño aprobó.
- **No definir la fila de RN-21 ni las precisiones de RF-63** y dejarlas para una tarea posterior. Descartada: T-PC1-09 ya implementa esas reglas y la trazabilidad quedaría sin respaldo en el documento.
