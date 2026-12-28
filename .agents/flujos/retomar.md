---
name: retomar
description: Retoma una tarea que quedó a medias (en esta u otra herramienta o agente) leyendo su registro en docs/tareas/<ID>/ESTADO.md y continúa desde el próximo paso.
argumento: "<ID de la tarea>"
---

# Retomar {{ARGUMENTOS}}

1. Leé `docs/tareas/{{ARGUMENTOS}}/ESTADO.md` y después solo lo que haga falta para la fase en curso: el archivo de la fase anterior en esa carpeta y la sección de esa fase en `.agents/ORQUESTADOR.md` (§12 dice cómo leerlo por partes).
2. Comprobá que el árbol coincide con el estado:
   - `git log --oneline <commit-base>..HEAD` y `git status`.
   - Si `ESTADO.md` dice F3 o posterior, corré `make test` para ver dónde está.
   - Si algo no coincide (archivos que el estado no menciona, pruebas que no deberían fallar), contalo y preguntá antes de seguir.
3. Agregá una línea a la bitácora de `ESTADO.md`: fecha, herramienta/agente, fase retomada.
4. Si la fase era una parada (plan o cierre esperando aprobación), volvé a mostrar el resumen y repetí la pregunta.
5. Si no, seguí el flujo `tarea` desde "Próximo paso".
