---
description: "Muestra y cambia hasta dónde trabajan los agentes sin el Dueño — nivel de autonomía (1 a 4), límite (tarea o etapa), modo (backend, diseno, frontend, completo), carriles, motor de cada carril (Claude Code o Antigravity) y hora de corte — y explica cómo lanzar, seguir y frenar la corrida."
argument-hint: "(vacío para ver; o lo que querés cambiar, ej. «nivel 4», «hasta PC-6», «cortá a las 7:30»)"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/autonomia.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Autonomía: $ARGUMENTS

El archivo que manda es `.agents/config/autonomia.json` (se lee del worktree principal, sin commit: vale desde la próxima vuelta aunque haya una corrida andando). Los niveles están en `.agents/ORQUESTADOR.md` §12.

1. Corré `python3 scripts/agentes/autonomia.py ver` y `scripts/agentes/carril.sh estado`.
2. **Sin argumento:** mostrale al Dueño, en criollo y en menos de 15 líneas:
   - el nivel actual y, en una línea cada uno, los cuatro niveles (qué decide solo y dónde frena);
   - hasta dónde llega (límite), el modo y los carriles;
   - si hay una corrida andando y qué le espera a él («Para el Dueño»);
   - lo que **nunca** se decide sin él: el documento maestro, `git push`, credenciales y servicios reales, pasos `[Persona]`, dependencias nuevas, borrar datos, sumar alcance.
   Después preguntá qué quiere cambiar (una sola pregunta, con opciones).
3. **Con argumento o con su respuesta:** traducilo a uno o más cambios y aplicalos:
   - `python3 scripts/agentes/autonomia.py poner nivel 1|2|3|4`
   - `python3 scripts/agentes/autonomia.py poner limite <T-PC5-03 | PC-5>`
   - `python3 scripts/agentes/autonomia.py poner modo backend|diseno|frontend|completo`
   - `python3 scripts/agentes/autonomia.py poner carriles 1|2|3|4` (vale al lanzar la próxima corrida)
   - `python3 scripts/agentes/autonomia.py poner hora_corte 07:30` (o `no`)
   - `python3 scripts/agentes/autonomia.py poner motores claude,agy,agy` (uno por carril, desde c1; uno solo vale para todos; `no` = todos claude). Vale desde la próxima iteración de cada carril. Solo para una corrida: `scripts/agentes/paralelo.sh --motores claude,agy,agy`
   - `python3 scripts/agentes/autonomia.py poner modelo.agy gemini-4-neon-high` y `poner esfuerzo.agy high` (o `no` para el que trae el motor; los modelos, con `agy models`)
4. Avisos antes de aplicar (preguntá solo si corresponde):
   - **Nivel 4:** encadena etapas y pone los tags sin él. Recomendalo recién después de una etapa entera en nivel 3 sin sorpresas.
   - **Pantallas** (`.agents/ORQUESTADOR.md` §12.3): primero `modo: diseno` (el diseñador dibuja todo lo de `docs/tareas/FRONTEND-PENDIENTE.md`), después el Dueño aprueba con `/pos:disenar`, y recién ahí `modo: frontend`, que solo programa lo aprobado. Si pide `frontend` con pantallas sin aprobar, avisale cuáles faltan.
   - **`modo: completo`** con tareas `cerrada salvo [Frontend]`: esas tareas vuelven a la cola para terminar su pantalla.
   - **Motores:** sin ningún carril con `claude`, lo de `solo_claude` (riesgo alto y cierres) queda esperando. `agy` gasta el cupo de la cuenta de Google del Dueño y le manda el código a Google.
5. Mostrá cómo quedó (`autonomia.py ver`) y los tres comandos: `make autonomo` (lanzar; `make autonomo FONDO=1` en segundo plano), `make autonomo-estado` (ver) y `make autonomo-parar` (frenar: cada carril termina su fase). **No lances la corrida** salvo que el Dueño lo pida.
6. El archivo `.agents/config/autonomia.json` queda modificado sin commit: ofrecé el commit `Agentes: autonomía nivel N hasta <límite>` si el Dueño quiere dejarlo guardado.
