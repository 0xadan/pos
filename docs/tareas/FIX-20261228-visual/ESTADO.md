# Estado — cinco arreglos visuales de la auditoría del 2026-12-28

Fase actual: cerrada · rama `agentes/auditar` · motor claude. Solo `frontend/`.
Origen: `docs/auditoria/2026-12-28-visual.md`, parte B («Lo que quedó peor o a medias»). Pares antes/después: `../pos-rediseno/auditoria-2026-12-28/pares/`.

## Qué eligió el Dueño (2026-12-28)
1. **R-1 Mermas:** se deshace el punto 3 de la propuesta 0159. Vuelve «Dar de baja mercadería» y el botón «Dar de baja», como la lámina I-Mermas. «Lo que se dio de baja» y su vacío no se tocan.
2. **R-2 Conciliación («Para revisar»):** el negocio se corta con «…» en un renglón (nombre entero en el `title`), como el 26/12.
3. **R-3 Cómo va el turno:** «1 venta · lote 10» en un renglón.
4. **R-4 Ficha de producto:** «Subir», «Cámara» y «Buscar en internet» en un renglón a 1920.
5. **R-5 Asistente con el Dueño sin verificar:** queda como antes de esta tarea. Primero había elegido «Falta tu PIN» con el botón «Poner el PIN»; al ver el dibujo no lo aprobó y pidió volver atrás. Dice «El asistente es solo para el Dueño.» con «Cambiar de usuario», como la lámina H-Asistente-estados. «Falta tu PIN» queda solo en Configuración › Usuarios y PIN.
6. **«Agregar» del cobro en efectivo: no se toca.** Se ve solo al recibir de menos (U-119); no era un error.

## Hecho
- R-1 a R-4: en el commit `9eade3a6`. Repasados el 2026-12-28 contra lo elegido: siguen en el código.
- R-5: programado en `9eade3a6` y deshecho al cierre. La lámina no cambió.
