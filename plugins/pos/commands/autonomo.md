---
description: "Trabaja las tareas del plan en serie sin el Dueño presente (pensado para /loop) — un Dueño delegado con Fable aprueba plan y cierre, cada tarea se mergea a main local y el loop se detiene en el límite o ante algo que solo el Dueño puede resolver."
argument-hint: "<ID de la última tarea a hacer, ej. T-PC3-05; vacío = la que diga docs/tareas/AUTONOMO.md>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/autonomo.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Modo autónomo — una tarea por iteración

Autorización del Dueño (2026-12-11): trabajar sin él "hasta donde diga", con un **Dueño delegado** (subagente con el modelo `fable`) que reemplaza sus respuestas en las paradas 1 y 2, y merge a `main` local después de cada cierre aprobado. Todo lo demás de `.agents/ORQUESTADOR.md` sigue igual: pruebas primero, revisores, `make test`/`lint`/`test-e2e` en verde, máximo 2 rondas de revisión (sin ronda 3), sin `git push`, sin editar el documento maestro.

**Nunca uses AskUserQuestion ni esperes una respuesta en el chat.** El Dueño no está.

## 0. Control (cada iteración)
1. Leé `docs/tareas/AUTONOMO.md`. Si `Estado` no dice `ACTIVO` (`PARAR`, `TERMINADO`) → paso 6 (terminar).
2. Límite = `Límite` de ese archivo si no está vacío; si no, `$ARGUMENTS`. Sin ninguno de los dos → terminá avisando que falta el límite.
3. Cada iteración hace **una sola unidad de trabajo** (una tarea, un cierre de etapa o una corrección) y termina en el paso 7. No encadenes dos tareas en la misma iteración.

## 1. Elegir qué hacer (en este orden, siempre)
1. `python3 scripts/agentes/estado.py --completo` y `git tag -l 'etapa-*'`.
2. **Corrección o cierre de etapa en curso:** si existe `docs/tareas/CIERRE-<etapa>.md` o `AUDITORIA-<etapa>.md` sin tag `etapa-<etapa>` y con hallazgos `BLOQUEANTE`/`IMPORTANTE` sin corregir → la próxima corrección (flujo `corregir`, sección 3).
3. **Etapa terminada sin cerrar:** si una etapa **desde PC-2** tiene todas sus tareas tildadas (o `cerrada salvo [Persona]`) y no tiene tag `etapa-<etapa en minúsculas>` (ej. `etapa-pc-2`) → flujo `cierre-etapa` de esa etapa. PC-1 se cerró antes de la auditoría por etapa: no se audita en modo autónomo salvo que el Dueño lo pida.
4. Si hay un registro abierto en `docs/tareas/<ID>/ESTADO.md` (fase distinta de `cerrada` y de `cerrada salvo [Persona]`), retomalo (flujo `retomar`).
5. Si no, la primera tarea no tildada del plan que **no esté en `AUTONOMO.md` → "Bloqueadas"** y cuyas dependencias no estén bloqueadas. Si no queda ninguna hasta el límite (o la primera está después del límite en el orden del plan) → paso 6.
6. **Límite y fin de etapa:** si la tarea límite es la última de su etapa, el loop no termina al cerrarla: hace también el `cierre-etapa` de esa etapa (con sus correcciones) y recién ahí va al paso 6.
4. Dependencias: una tarea anterior `cerrada salvo [Persona]` cuenta como hecha, **salvo** que la tarea nueva necesite el resultado de ese paso (por ejemplo una medición o un criterio de etapa). Si hay duda, preguntale al Dueño delegado.

## 2. Preparar el árbol
- Debés estar en `main` con `git status` limpio, o en `tarea/<ID>` de la tarea que retomás.
- Si hay cambios sin commitear que no son de la tarea en curso → **parar** (motivo F).
- Tarea nueva: `git switch -c tarea/<ID>` desde `main`.
- Corrección de auditoría: `git switch -c corregir/<etapa>-<n>` desde `main` (`n` = número del hallazgo en la auditoría). El cierre de etapa sin correcciones trabaja en `main` (solo escribe `CIERRE-`/`AUDITORIA-` y el tag).
- Si quedó una rama `tarea/<ID>` o `corregir/…` de una iteración cortada, seguí en ella; no crees otra.

## 3. Trabajar la tarea
Seguí el flujo `tarea` (`.agents/ORQUESTADOR.md`, F0 a F7) en **modo A**, con estos reemplazos:

- **Tiempos** (`.agents/ORQUESTADOR.md` §3, F3, F4 y F5; no cambian qué se revisa ni qué se prueba):
  - Backend y frontend en paralelo cuando las rutas no se pisan: pruebas rojas, implementación y correcciones de F4. Lanzá los dos subagentes en el mismo mensaje.
  - Los revisores de F4 van todos en el mismo mensaje y devuelven los hallazgos en su respuesta, sin escribir archivos. La ronda 2 mira solo el diff de la corrección. No hay ronda 3: si después de la ronda 2 queda un `BLOQUEANTE` o `IMPORTANTE` → paso 5 (motivo D).
  - Playwright: specs afectadas con `make test-e2e SPEC=…` mientras se corrige; la suite entera una vez en F5, y otra vez solo si hubo que corregir algo después. Nunca dos `make test-e2e` a la vez, ni junto con `make test`.
  - Un commit por fase (o por tanda), con `ESTADO.md` adentro. Sin commits sueltos de «estado».
  - No esperes mirando a un subagente: mientras corre la suite entera o un revisor, adelantá lo que no dependa de su resultado (consolidar `04-revision.md`, lanzar al documentador con lo que ya es firme).
  - Bitácora de `AUTONOMO.md`: sumá a la fila de cada tarea cuánto tardó (hora del primer y del último commit) y en qué fase se fue más tiempo.
- **Contexto liviano:** delegá todo el trabajo pesado en subagentes (analista, arquitecto, qa, dev, revisores, verificador, documentador). En tu propio contexto quedan solo resúmenes cortos y `ESTADO.md`.
- **Toda parada 🛑 de cualquier flujo** (`tarea`: plan y cierre; `corregir`: plan y cierre; `cierre-etapa`: confirmación final) → consultá al Dueño delegado (sección 4) en lugar de preguntar. Anotá en `ESTADO.md` (o en el `CIERRE-`/`AUDITORIA-` de la etapa) el veredicto y que lo dio el Dueño delegado.
  - `APROBADO` → seguí.
  - `CAMBIOS` → aplicalos (nuevo arquitecto o vuelta a F3) y volvé a consultar. Máximo 2 vueltas por parada; a la tercera → `PARAR`.
  - `PARAR` → paso 5.
- **Motivo A (falta información en el maestro):** pedile al Dueño delegado que elija. Él toma la opción más conservadora y compatible con el maestro, sin ampliar el alcance. Anotala en `ESTADO.md` → "Decisiones tomadas en la tarea" con la marca `(Dueño delegado)` y en `AUTONOMO.md` → "Para revisar". Si la única salida es cambiar el maestro → motivo G.
- **Riesgo alto** (definición en `.agents/ORQUESTADOR.md` §6: dinero, cobros, fiscal, estados, outbox, migraciones, cripto). No se frena, pero se mira dos veces:
  - En la Parada 1, además del Dueño delegado, lanzá un segundo subagente `general-purpose` con `model: "fable"` como **abogado del diablo**: lee solo `01-analisis.md`, `02-plan.md` y las secciones del maestro citadas, y tiene que buscar la forma en que ese plan pierde dinero, duplica un cobro o una factura, o rompe una regla de `CLAUDE.md`. Si encuentra una concreta (con el ID de la regla), cuenta como `CAMBIOS`.
  - En F4 participa siempre `revisor-pruebas`.
  - Al cerrar, anotá la tarea en `AUTONOMO.md` → "Para revisar" con la marca `riesgo alto` y, en una línea, qué decidió el Dueño delegado.
- **Fin de etapa:** lo dispara el paso 1 (etapa con todo tildado y sin tag), no la memoria de la iteración anterior. `cierre-etapa` corre con el Dueño delegado en lugar del Dueño. Los hallazgos `BLOQUEANTE` e `IMPORTANTE` de la auditoría se corrigen con el flujo `corregir`, **una corrección por iteración**, en `corregir/<etapa>-<n>`, con commit `T-<etapa>-NN: corrige …` (ID de la tarea que originó el problema) y el mismo merge `--no-ff` a `main` del cierre. Al corregir cada hallazgo, marcalo como corregido en `AUDITORIA-<etapa>.md`. Cuando no quedan pendientes, la iteración siguiente vuelve a `cierre-etapa` para confirmar y poner el tag.
- **Ideas nuevas:** no se proponen requisitos nuevos (alcance congelado, `.agents/ORQUESTADOR.md` §8): se anotan en `docs/ideas.md`.
- **Motivos B, D, F y G** (sección 8 del orquestador) → paso 5 (bloquea esa tarea; el loop sigue con otra). Para G, antes escribí la propuesta en `docs/propuestas/` (flujo `proponer-cambio`).
- **Motivo E y pasos `[Persona]` (credenciales, certificados o servicios reales) no frenan nada.** Nunca uses ni pidas ARCA de producción, tokens reales de Mercado Pago, la impresora real ni certificados de producción. Hacé **todo lo automatizable** con adaptadores falsos o `httptest` y cerrá la tarea como `cerrada salvo [Persona]` (sin tildar). Ejemplo, T-PC3-10: los 100 comprobantes con cortes de red simulados contra un WSFE falso con las mismas reglas de idempotencia, más el comando o guion que el Dueño correrá contra homologación real y la lista de pasos para los certificados de producción. En `AUTONOMO.md` → "Para el Dueño" anotá qué tiene que hacer y cómo (flujo `persona`). Después seguí con la próxima tarea.
- **Cierre (F7), con `APROBADO`:**
  1. Tildá la tarea en el plan (salvo `[Persona]` pendiente), `git add` de lo de la tarea y `git commit` en `tarea/<ID>` con el mensaje de `06-cierre.md`.
  2. `git switch main && git merge --no-ff tarea/<ID> -m "Merge <ID>: <título corto>"` y `git branch -d tarea/<ID>`.
  3. Si el merge tiene conflictos → `git merge --abort` y paso 5.
  4. Fila en la bitácora de `AUTONOMO.md`: fecha, tarea, resultado, commit, pruebas (números) y decisiones del Dueño delegado.
- Al terminar la tarea → paso 7 (siguiente iteración). Si alcanzaste el límite → paso 6.

## 4. Dueño delegado
Lanzá un subagente `general-purpose` con `model: "fable"` y un prompt nuevo (sin tu razonamiento) que diga:

> Sos el **Dueño delegado** del POS (lee `CLAUDE.md`). El Dueño real duerme y te autorizó a aprobar en su lugar. Solo leés; no editás nada. Tarea `<ID>`, registro en `docs/tareas/<ID>/`. Te toca: `<plan | cierre | elegir entre opciones>`.
> - **Plan:** si la tarea cambia algo visible, mirá los PNG de los artboards o bocetos que nombra el plan: aprobá solo si todo lo visible tiene uno y el boceto se ve del mismo estilo que el lienzo. Leé la entrada de la tarea en `docs/PLAN_IMPLEMENTACION.md`, `01-analisis.md`, `02-plan.md` y las secciones del maestro (`docs/analisis-funcional.md`) que citan. Aprobá solo si hace exactamente lo que pide la tarea (ni más ni menos), cada escenario `@<etapa>` y CP en alcance tiene prueba, respeta las reglas de `CLAUDE.md` (centavos, idempotencia, outbox, secretos, auditoría, offline, interfaz gráfica, ADR 0028) y no inventa requisitos.
> - **Cierre:** leé `03`–`06`, `git diff --stat <commit-base>` y lo que haga falta del diff. Aprobá solo si `05-verificacion.md` muestra `make test`, `make lint` (y `make test-e2e` si toca la caja) en verde con números, sin bloqueantes ni importantes abiertos en `04-revision.md`, con `CHANGELOG` actualizado y sin el maestro tocado. Comprobá por tu cuenta al menos una afirmación de la evidencia. Si la tarea cambia algo visible en `frontend/`, aprobá solo si hay comparación lado a lado con el lienzo sin diferencias abiertas (salvo las deliberadas de `ESTADO.md`) o la nota «Pantallas sin lienzo» (skill `diseno-mostrador`). Si la tarea cierra como `cerrada salvo [Persona]`, aprobá solo si lo automatizable está completo y lo pendiente es únicamente lo que exige credenciales o servicios reales.
> - **Elegir:** elegí la opción más conservadora y compatible con el maestro; si ninguna lo es sin cambiar el maestro, `PARAR`.
> Respondé en ≤ 20 líneas: `VEREDICTO: APROBADO | CAMBIOS | PARAR`, el motivo con los IDs y la regla que citás y, si es `CAMBIOS`, la lista concreta. Ante una duda real de negocio que el Dueño vería, `PARAR`: es mejor frenar que inventar.

## 5. Bloquear la tarea y seguir (no se termina el loop)
Un bloqueo frena **esa tarea**, no la noche.
1. `ESTADO.md` de la tarea: fase, motivo y la pregunta exacta, con opciones (y cuál tomarías vos).
2. Commit parcial en su rama: `<ID>: avance parcial (F<n>)` si hay cambios. No se mergea.
3. `git switch main`. En `AUTONOMO.md`: la pregunta en "Para el Dueño" y una fila en "Bloqueadas" (ID, motivo, rama). Commit en `main`: `Docs: <ID> bloqueada (motivo <letra>)`.
4. Paso 7: la próxima iteración salta las bloqueadas y las tareas que dependan de ellas (si en F0 el analista detecta que depende de una bloqueada, también se bloquea con motivo B) y sigue con la siguiente del plan hasta el límite.

El loop **termina** (paso 6) solo si: no queda tarea elegible hasta el límite; hay 3 tareas bloqueadas seguidas (algo sistémico); `make test` falla en `main` sin tocar nada; o el árbol está sucio sin que se sepa por qué (motivo F).

## 6. Terminar
1. Escribí en `AUTONOMO.md` → "Resumen" (tareas cerradas, paradas, qué revisar a la mañana) y poné `Estado` en `TERMINADO` (salvo que ya diga `PARAR`). Commit en `main`: `Docs: resumen del modo autónomo`.
2. Si estás dentro de `/loop`: `ScheduleWakeup` con `stop: true`. Si te lanzó `scripts/agentes/autonomo.sh`: solo terminá la respuesta (el script lee `Estado` y no lanza otra).
3. Mostrá el resumen.

## 7. Siguiente iteración
- Antes de terminar la iteración, `ESTADO.md` y `AUTONOMO.md` tienen que alcanzar para retomar sin tu memoria: la próxima iteración puede ser una sesión nueva.
- Dentro de `/loop`: `ScheduleWakeup` con `delaySeconds: 60`, `noop: false` y el mismo prompt del `/loop`.
- Lanzado por `scripts/agentes/autonomo.sh`: terminá la respuesta; el script abre una sesión nueva para la siguiente.

## Modo carril (varias tareas a la vez)
Si te lanzó `scripts/agentes/carril.sh lanzar` (el prompt dice «MODO CARRIL»), trabajás en un **worktree propio** y otros carriles trabajan a la vez en otros worktrees. Todo lo anterior vale, con estos reemplazos (`.agents/ORQUESTADOR.md` §11):

- **Control:** el archivo que te nombra el prompt (`<git común>/pos-carriles/<carril>.md`) reemplaza a `docs/tareas/AUTONOMO.md` en los pasos 0, 1, 5 y 6. No se commitea: está fuera del repositorio. La fila de bitácora de cada tarea cerrada va igual a `docs/tareas/AUTONOMO.md`, dentro del commit de cierre de la tarea (ese archivo se mergea por unión, no choca).
- **Qué hacer (paso 1):** solo las tareas de la fila `Tareas` del control, en ese orden. No tomás otras del plan, ni hacés `cierre-etapa`: eso lo decide el Dueño cuando terminan todos los carriles. Una tarea anterior del plan que está en **otro** carril no cuenta como dependencia pendiente, salvo que el plan diga «Depende de» esa tarea o tu tarea necesite su código: en ese caso bloqueala (motivo B) y seguí con la siguiente de tu lista.
- **Árbol (paso 2):** nunca `git switch main` (main está en el worktree principal). Tarea nueva: `git switch -c tarea/<ID> main`. Fuera de una tarea el worktree queda en `main` desprendido (`git switch --detach main`).
- **Reservas** (al aprobar el plan, antes de escribir archivos):
  - Número de migración, ADR o propuesta: `python3 scripts/agentes/reservar.py numero migracion|adr|propuesta <ID>`. Usá **ese** número, nunca «el siguiente» que ves en tu árbol.
  - Zonas calientes que el plan toca: `python3 scripts/agentes/reservar.py zona tomar <zona> <ID>`. Si sale con código 3 (la tiene otra tarea), **no frenes todo**: hacé las tandas que no tocan esa zona (dominio, integración, API, pantallas fuera de la zona) y pará justo antes de la primera que la toca. Commit de lo hecho en `tarea/<ID>`, `ESTADO.md` → «esperando zona <zona>», fila en «Bloqueadas» del control con motivo `zona`, `git switch --detach main` y seguí con la siguiente de tu lista. En cada iteración probá de nuevo tomar la zona; cuando se libera, retomá esa tarea antes que una nueva.
- **Pruebas pesadas:** `make test-e2e` y `make dev` esperan solos su turno (candado compartido): no los mates por lentos. `make test` y `make lint` corren sin candado.
- **Cierre (paso 3, F7) con `APROBADO`:** commit en `tarea/<ID>` como siempre y después `scripts/agentes/carril.sh integrar tarea/<ID> "Merge <ID>: <título corto>"` en lugar de `git switch main && git merge`. Ese comando trae `main` a la rama, corre `make test` si `main` se había movido, mergea con `--no-ff` en el principal, borra la rama y libera tus reservas. Salidas: `4` conflicto con main (resolvelo en tu rama si es del registro, `CHANGELOG` o el plan; si es código de otra tarea, motivo F → paso 5), `5` `make test` en rojo con main adentro (corregilo en tu rama como ronda de F4 y volvé a integrar), `6` el principal tiene cambios que chocan (esperá 10 minutos y reintentá una vez; si sigue, paso 5).
- **Bloquear (paso 5):** commit parcial en `tarea/<ID>` (no se integra), `git switch --detach main`, y la pregunta en «Para el Dueño» y la fila en «Bloqueadas» **del control del carril** (sin commit en main).
- **Terminar (paso 6):** `Estado` → `TERMINADO` en el control y el resumen ahí mismo; no hay commit en main.
