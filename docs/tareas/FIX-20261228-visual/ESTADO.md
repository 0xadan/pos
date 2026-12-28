# Estado — cinco arreglos visuales de la auditoría del 2026-12-28

Fase actual: F3 (pruebas en rojo) · rama `agentes/auditar` · motor claude. Solo `frontend/`.
Origen: `docs/auditoria/2026-12-28-visual.md`, parte B («Lo que quedó peor o a medias»). Pares antes/después: `../pos-rediseno/auditoria-2026-12-28/pares/`.

## Qué eligió el Dueño (2026-12-28)
1. **R-1 Mermas:** se deshace el punto 3 de la propuesta 0159. Vuelve «Dar de baja mercadería» y el botón «Dar de baja», como la lámina I-Mermas. «Lo que se dio de baja» y su vacío no se tocan.
2. **R-2 Conciliación («Para revisar»):** el negocio se corta con «…» en un renglón (nombre entero en el `title`), como el 26/12.
3. **R-3 Cómo va el turno:** «1 venta · lote 10» en un renglón.
4. **R-4 Ficha de producto:** «Subir», «Cámara» y «Buscar en internet» en un renglón a 1920.
5. **R-5 Asistente con el Dueño sin verificar:** «Falta tu PIN», «Poné tu PIN de Dueño para usar el asistente.» y botón «Poner el PIN», que lo pide ahí. Con un Cajero queda «El asistente es solo para el Dueño.».
6. **«Agregar» del cobro en efectivo: no se toca.** Se ve solo al recibir de menos (U-119); no era un error.

## Próximo paso
`qa-pruebas`: pruebas que fallan. Después `dev-frontend`, revisión (`revisor-caja`, `revisor-alcance`) y verificación.

## R-5
F3: hecho. Panel «Falta tu PIN» con `ModalPIN` ahí mismo (solo Dueño sin verificar). Vitest 106/106, svelte-check y eslint limpios, `e2e/asistente.spec.ts` 7/7. Sin desvíos; specs sin editar.

## R-1 a R-4
- F3 R-1: hecho. Panel «Dar de baja mercadería» y botón «Dar de baja»; vitest y e2e de mermas en verde.
- F3 R-2: hecho. «Negocio» con `truncate` y `title`; vitest en verde.
- F3 R-3: hecho. La cantidad con un lote o ninguno va en un renglón (`min-w-30`); con varios lotes baja de renglón (`w-30`). Vitest y e2e X a 1366 y 1920 en verde. El Cierre Z usa la misma pieza: sin e2e propia corrida en esta tanda.
- F3 R-4: hecho. `px-2` en los tres botones y `gap-1.5`; a 1920 un renglón, a 1366 dos como antes.

## Pendiente de diseño
- Asistente, sin el PIN del Dueño: el estado «Falta tu PIN» («Poné tu PIN de Dueño para usar el asistente.» y el botón «Poner el PIN») no tiene lámina. `docs/diseno/desde-cero/src/config.py:96` dibuja solo «No es el Dueño». El texto lo eligió el Dueño el 2026-12-28; falta dibujarlo para el lienzo (no editado en esta tarea).
