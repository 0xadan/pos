# Propuesta 0004 — Los avisos del lector fuera del cobro se separan por situación, y sin turno hay un aviso propio

- Estado: aprobada por el Dueño (2026-12-03) y aplicada al documento maestro (RN-15).
- Detectada en: T-PC1-11 (análisis, huecos 8 y 14; revisión ronda 1, hallazgo 5)
- Sección del documento maestro: RN-15 (modos de teclado y lector). Relacionado: RF-27, CP-37, CP-38, HU-01 @PC-1.

## Motivo
1. **RN-15 da un solo aviso para todo lo que no es el ticket.** Dice que el lector «se ignora, con sonido de error y el aviso "Terminá el cobro antes de escanear"» para el modal de cobro, el recuadro de pesable y los demás modales. Ese texto no sirve fuera del cobro: si la ventana abierta es el pesable o el fondo fijo, decir «Terminá el cobro» confunde.
2. **RN-15 no dice qué pasa con una lectura sin turno abierto.** Escanear antes de abrir la caja no tiene aviso definido. El análisis lo marcó como hueco (14), y la implementación de T-PC1-11 lo resolvió con un aviso propio.
3. Sin esta propuesta, el texto de la implementación (que ya está probado en Vitest y Playwright) difiere del documento maestro. La trazabilidad de CP-37 y CP-38 quedaría apoyada en un texto que el maestro no contiene.

## Texto actual
> * **Modal de cobro, recuadro de pesable y demás modales:** se ignora, con sonido de error y el aviso "Terminá el cobro antes de escanear". Así el total no cambia con una orden QR abierta.

## Texto propuesto
> * **Modal de cobro:** se ignora, con sonido de error y el aviso «Terminá el cobro antes de escanear». Así el total no cambia con una orden QR abierta.
> * **Recuadro de pesable y demás modales** (fondo fijo, genérico, ayuda `H`, etc.): se ignoran, con sonido de error y el aviso «Cerrá esta ventana antes de escanear.».
> * **Sin turno abierto** (en Escaneo o Búsqueda): la lectura se ignora, con sonido de error y el aviso «Abrí la caja con F antes de escanear.». No se agrega nada al ticket.

## Impacto
- Requisitos / CP:
  - RN-15: se reemplaza el bloque de modales por los tres puntos de arriba.
  - CP-37 (línea 409 del maestro, «se muestra "Terminá el cobro antes de escanear"»): el texto del caso de cobro no cambia.
  - CP-38 y HU-01 @PC-1: sin cambios de texto.
  - RF-27: sin cambios.
- Tareas del plan: ninguna cambia de alcance. T-PC1-16 (cobro real) ya tiene que mostrar el aviso de cobro; T-PC1-13 no toca estos avisos.
- Código ya hecho: `frontend/src/teclado/modos.ts` (`AVISO_COBRO`, `AVISO_MODAL`, `AVISO_SIN_TURNO`), `frontend/e2e/caja-modos.spec.ts`, `frontend/src/teclado/modos.test.ts`. Sigue la redacción propuesta.
- Documento maestro: **no se edita en esta tarea.** La aplicación va en un commit aparte, solo con la aprobación del Dueño y con `POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0004"`.

## Alternativas
- **Un solo aviso genérico para todo lo que no es ticket** («Cerrá esta ventana antes de escanear.»). Descartada: en el cobro, pedirle al operador que «cierre la ventana» no lo lleva a la acción correcta (terminar o cancelar el cobro).
- **No definir el aviso sin turno** y dejarlo para una tarea posterior. Descartada: la caja ya lo muestra desde T-PC1-11 y la trazabilidad quedaría sin respaldo en el documento.
