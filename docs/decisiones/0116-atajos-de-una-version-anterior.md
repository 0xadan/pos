# 0116 — Un `atajos.json` de una versión anterior no frena el arranque

- Estado: aceptada (2026-12-25; el Dueño aprobó el punto M179 de la auditoría)
- Tarea: T-NUE-115
- Requisitos: RF-27, RF-74, documento maestro sección 5
- Cambia: del 0013, que falten acciones en `config/atajos.json` impide arrancar

## Contexto
`atajos.json` se copia al instalar y `actualizar.sh` no lo toca. Con la regla del 0013, la primera versión que sume una acción no arranca con el archivo viejo y la actualización se vuelve atrás sola. Pasa lo mismo al recuperar una copia vieja con un programa más nuevo.

## Decisión
1. **Al arrancar y al revisar una copia** (`atajos.Cargar`), la acción que falta recibe su tecla por defecto. Si esa tecla ya la usa otra acción en un modo que choca, recibe la primera libre de `Alt+1`…`Alt+9`, `Alt+A`…`Alt+Z`, `F1`…`F11`. La tecla elegida por el Dueño no se toca y ninguna acción queda muda: la ayuda `H` muestra la que quedó y el registro avisa cada acción completada.
2. **El archivo no se reescribe al arrancar.** Configuración lee el mapa ya completado, sin cambios pendientes; el archivo queda completo la próxima vez que el Dueño guarda.
3. **Al guardar** (`atajos.Decodificar`) siguen siendo obligatorias todas las acciones.
4. Lo demás del 0013 sigue igual: JSON roto, acción desconocida, tecla prohibida, vacía o repetida impiden arrancar y se nombra la acción.

## Consecuencias
- Borrar a mano una acción del archivo ya no da error: vuelve su tecla por defecto.
- Volver a una versión anterior con un archivo guardado por la nueva sigue fallando por «acción desconocida». Lo mismo si una versión quita una acción del catálogo.

## Cómo se revierte
Que `atajos.Cargar` use `Decodificar`. No hay datos que deshacer.
