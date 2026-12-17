# Cierre — T-PC5-09

Commit: `T-PC5-09: IA de boletas y alerta de costo (backend)`.
Cerrada salvo [Frontend] (pantalla «Leer boleta» y alertas, en `docs/tareas/FRONTEND-PENDIENTE.md`). Sin [Persona]. Propuesta 0038 y ADR 0057 escritos; maestro sin tocar.

## Pantalla (2026-12-17)
Cerrada. «Leer boleta» en Compras (subir o sacar con la webcam, proveedor, lectura, revisión con dudosas en amarillo, elegir producto, editar línea, guardar con «Guardar igual» ante boleta o número repetidos), alertas de costo («Subió X%», «Bajó X%», margen bajo y precio sugerido con «Cambiar precio») al guardar la boleta y en la compra a mano, y aviso de ofertas bajo el piso con «Ver ofertas» (RF-41, RF-72, HU-20, CP-17, CP-54, CP-60). Sin teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian. Plan de pantalla v3 aprobado por el Dueño delegado (`02-plan.md`, «Plan de pantalla»), tandas 0 a 6 y revisión de pantalla de 1 ronda.

Decisiones del Dueño delegado que la pantalla aplica (detalle en `ESTADO.md` y en «Decisiones» del plan):
- Alerta RF-72 solo si la suba supera el umbral; las bajadas no alertan, pero sí marcan la línea dudosa si son grandes.
- Costo anterior 0 no alerta; costo nuevo 0 no aparece en las alertas.
- Precio sugerido = costo con el margen objetivo de la categoría (RF-40); si desborda, queda sin precio sugerido y no es error.
- Solo JPEG o PNG de hasta 10 MB; los PDF quedan fuera.
- Lectura con token de un solo uso y una clave de confirmación por boleta: reintentar con la misma clave no duplica la compra.
- Lector (RN-15): en la pantalla de boleta solo llena el buscador de «Elegir producto» o va a «+ Nuevo producto»; el resto se ignora con sonido de error.

Desvíos del diseño, anotados en `ESTADO.md`: `Buscador` (compartido) suma la prop opcional `grande`; «Cambiar precio» y el título de `CabeceraGestion` quedan a 1–4 px del lienzo; la lista de Compras tiene «Otro rango» y «Compras del mes» (no están en el dibujo); `BoletaErrorFoto` conserva el proveedor elegido en vez de «Elegí uno» (diferencia deliberada); los dibujos de `CompraNuevaAlertas` y `CompraNueva` difieren entre sí y el detalle «288 (packs de 12)» se dejó como está; `AvisoGestion` (✕) queda 4 px a la izquierda. Son componentes compartidos del marco de gestión, fuera de esta tarea.

Commit: `T-PC5-09: cierre de la pantalla de Leer boleta y alertas de costo`

Cuerpo del commit:
```
Pantalla «Leer boleta» en Compras: subir o sacar la foto, revisión con
dudosas en amarillo, elegir producto, editar línea y guardar. Alertas de
costo al guardar la boleta y en la compra a mano, aviso de ofertas bajo
el piso. Revisión de costo con variacion_pb con signo.

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```
