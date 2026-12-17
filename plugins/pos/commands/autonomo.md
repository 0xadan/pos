---
description: "Una iteración del modo autónomo en un carril — hace la unidad de trabajo que le dio la cola (una tarea, un cierre de etapa o una corrección) sin el Dueño presente, con las decisiones que permite el nivel de autonomía, y la integra a main. Lo lanza make autonomo; no se usa a mano."
argument-hint: "(lo arma scripts/agentes/autonomo.sh: carril, unidad de trabajo, control y autonomía vigente)"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/autonomo.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Modo autónomo — una unidad de trabajo por iteración

Te lanzó `scripts/agentes/autonomo.sh` dentro de un **carril** (worktree propio; puede haber otros carriles a la vez). El prompt te da: carril, **unidad de trabajo**, límite, control compartido y la **autonomía vigente** (JSON de `scripts/agentes/autonomia.py reglas`). Si falta algo de eso, terminá avisando que la corrida se lanza con `make autonomo`.

El Dueño no está: **nunca uses AskUserQuestion ni esperes una respuesta.** Todo lo demás de `.agents/ORQUESTADOR.md` sigue igual: pruebas primero, revisores, verificación en verde, máximo 2 rondas de revisión, sin `git push`, sin editar el documento maestro. Hacés **una** unidad y terminás la respuesta.

## 1. Antes de empezar
1. Leé `docs/tareas/AUTONOMO.md` → «Decisiones del Dueño» y, en el control, «Decisiones del Dueño» (si chocan, mandan las del control). No leas `docs/tareas/historial/`.
2. La unidad te la dio la cola (`scripts/agentes/cola.py`), que ya miró el orden del plan, las dependencias, la regla de oro y lo que hacen los otros carriles. **No elijas otra.** Puede ser:
   - una tarea `T-…`: nueva (flujo `tarea`) o con registro abierto (flujo `retomar`);
   - `CIERRE-<etapa>`: sección 6.
3. Árbol: nunca `git switch main` (main vive en el worktree principal). Tarea nueva: `git switch -c tarea/<ID> main`; si la rama existe, `git switch tarea/<ID>`. Fuera de una tarea el worktree queda en `git switch --detach main`. Cambios sin commitear que no son de tu unidad → bloquear (motivo F).
4. Una tarea anterior del plan sin tildar que no figura como dependencia no te frena. Si en F1 descubrís que necesitás su código: agregá «Depende de <otra ID>.» a la entrada de tu tarea en `docs/PLAN_IMPLEMENTACION.md` (commit en tu rama, se integra con ella) y bloqueá con el motivo exacto `espera <otra ID>: <qué necesitás>` (sección 5). No es una pregunta para el Dueño.

## 2. Qué decidís solo (autonomía vigente)
| Campo | Valor | Qué hacés |
| :--- | :--- | :--- |
| `plan` | `delegado` | La Parada 1 la resuelve el Dueño delegado (sección 4). |
| `plan` | `dueno` | Nivel 2. Hacé F0 a F2, commit del registro en `tarea/<ID>`, `ESTADO.md` → `F2 — esperando aprobación del Dueño`, `python3 scripts/agentes/cola.py bloquear <ID> "plan para aprobar"`, nota en «Para el Dueño» con el resumen del plan en 5 líneas, `git switch --detach main` y terminá. Si `ESTADO.md` ya dice `Plan aprobado: sí (Dueño…)`, seguí desde F3. |
| `cierre` | `delegado` | La Parada 2 la resuelve el Dueño delegado. |
| `tag_etapa` | `delegado` / `dueno` | Quién pone el tag al cerrar una etapa (sección 6). Si el control dice `Tag de etapa: Dueño`, manda el control. |
| `modo` | `backend` / `completo` | En `backend` seguí `.agents/ORQUESTADOR.md` §12: sin pantalla, sin e2e por tarea, cierre `cerrada salvo [Frontend]`. |
| `modo` | `diseno` | Tu unidad es **dibujar** la pantalla de esa tarea: flujo `disenar`, parte A, y nada más (sin plan y sin código). Queda `Diseño: para aprobar`, salvo una pantalla secundaria que apruebe el Dueño delegado (§12.3). |
| `modo` | `frontend` | Tu unidad es la pantalla de una tarea `cerrada salvo [Frontend]` con `Diseño: aprobado` (§12.3): flujo `retomar`, plan de pantalla sobre el contrato de la API y el diseño aprobado, zonas `pantalla-<nombre>`, e2e, comparación lado a lado. Al cerrar se tilda la tarea. Sin diseño aprobado → bloquear. |

**Nunca decidís solo, en ningún nivel:** aprobar el diseño de caja, cobro, ofertas o cierre (solo el Dueño, flujo `disenar`), editar el documento maestro (escribí la propuesta y bloqueá, motivo G), `git push` a mano (`main` la sube `carril.sh integrar`), credenciales o servicios reales, pasos `[Persona]`, dependencias fuera del stack de `CLAUDE.md` (ADR en borrador y bloqueá, motivo C), operaciones destructivas (motivo F) y sumar alcance (va a `docs/ideas.md`).

## 3. Trabajar la tarea
Flujo `tarea` (F0 a F7) en **modo A**, con estos reemplazos:

- **Contexto liviano:** delegá el trabajo pesado en subagentes; en tu contexto quedan resúmenes cortos y `ESTADO.md`. Lanzá en el mismo mensaje todo lo que no dependa entre sí (§3 del orquestador). Un commit por fase o por tanda, con `ESTADO.md` adentro.
- **Reservas** (al aprobarse el plan, antes de escribir archivos):
  - Número de ADR o propuesta: `python3 scripts/agentes/reservar.py numero adr|propuesta <ID>`. Usá **ese** número, nunca «el siguiente» de tu árbol.
  - Número de migración: `reservar.py numero migracion <ID>` te da el que sigue en **tu** árbol y es **provisorio**: otro carril puede usar el mismo. `carril.sh integrar` pone el definitivo, renombra el archivo y corrige sus citas. Nunca esperes a otra tarea por un número. Citala siempre como `NNNN_nombre` o «migración NNNN», que es lo que se corrige solo.
  - Zonas calientes (§11): `python3 scripts/agentes/reservar.py zona tomar <zona> <ID>`. Con código 3 (la tiene otra tarea) hacé las tandas que no la tocan y pará antes de la primera que sí: commit, `ESTADO.md` → «esperando zona <zona>», `python3 scripts/agentes/cola.py esperar-zona <carril> <ID> <zona>`, `git switch --detach main` y terminá.
- **Paradas 🛑** de cualquier flujo → Dueño delegado (sección 4), salvo `plan: dueno`. Anotá el veredicto en `ESTADO.md`. `APROBADO` → seguí. `CAMBIOS` → aplicalos y volvé a consultar (máximo 2 vueltas; a la tercera, bloquear). `PARAR` → bloquear.
- **Motivo A** (falta información en el maestro): el Dueño delegado elige la opción más conservadora y compatible, sin ampliar el alcance. Anotala en `ESTADO.md` con la marca `(Dueño delegado)` y con `cola.py nota "Para el Dueño"`. Si la única salida es cambiar el maestro → motivo G.
- **Riesgo alto** (§6 del orquestador): no se frena, se mira dos veces. En la Parada 1, en el mismo mensaje que el Dueño delegado, lanzá un `general-purpose` con `model: "fable"` como **abogado del diablo**: lee solo `01-analisis.md`, `02-plan.md` y las secciones del maestro citadas, y busca cómo ese plan pierde dinero, duplica un cobro o una factura o rompe una regla de `CLAUDE.md`. Una forma concreta, con el ID de la regla, cuenta como `CAMBIOS`. En F4 participa siempre `revisor-pruebas` (hasta 5 mutaciones, como dice su rol). Al cerrar, nota en «Para el Dueño» con la marca `riesgo alto`.
- **Pruebas pesadas:** `make test-e2e` espera sola su turno (candado compartido): corré en primer plano con `timeout` 600000, sin `run_in_background`, sin bucles con `pgrep` ni `pkill`. `make test` y `make lint` no tienen candado. En una pantalla, F5 corre solo las specs de `scripts/agentes/specs_afectadas.py` (§F5 del orquestador).
- **CI en rojo** (la suite entera ya no corre en cada pantalla; decisión del Dueño, 2026-12-17): al empezar la unidad corré `scripts/agentes/ci-verde.sh main 0`. Con salida 1 (rojo), `python3 scripts/agentes/reservar.py zona tomar ci-<sha7 de main> <tu unidad>`: si la tomás, **tu unidad pasa a ser corregir el CI**: flujo `corregir` en `corregir/ci-<sha7>` desde main, con las fallas del log (`gh run view <id> --log-failed`), integrado con `carril.sh integrar`; al terminar, `reservar.py zona soltar ci-<sha7> <tu unidad>` y terminá: tu unidad sigue tomada por tu carril y la retomás en la próxima vuelta. Con código 3 (otro carril ya lo corrige) seguí con tu unidad. Salidas 0, 3 y 4: seguí con tu unidad.
- **Motivo E y `[Persona]`** no frenan: hacé todo lo automatizable con adaptadores falsos o `httptest`, dejá la guía (flujo `persona`) y cerrá como `cerrada salvo [Persona]`, sin tildar.
- **Cierre (F7) con `APROBADO`:**
  1. Tildá la tarea en el plan (salvo `[Persona]` o `[Frontend]` pendiente). Dejá `ESTADO.md` al día **antes** de integrar: «Fase actual» con el texto final (`F7 — cerrada` o `F7 — cerrada salvo [Frontend]`/`[Persona]`, nunca «integrando»: si después traés main, no lo cambies), y las filas Modo (nivel vigente), Riesgo y Revisores (los que revisaron de verdad). Fila en la bitácora de `docs/tareas/AUTONOMO.md` (fecha, unidad, resultado, commit, pruebas con números, hora del primer y del último commit y la fase más larga) y commit en `tarea/<ID>` con el mensaje de `06-cierre.md`.
  2. `scripts/agentes/carril.sh integrar tarea/<ID> "Merge <ID>: <título corto>"`. Trae `main` a la rama, corre `make test` si `main` se había movido, mergea con `--no-ff` en el principal, borra la rama, sube `main` a GitHub, libera tus reservas y avisa a la cola. Antes de integrar, `04-revision.md` tiene que traer la línea `Revisores: alcance, datos, …` con los que revisaron de verdad (`alcance` siempre, `datos` si hay migraciones y los de dinero, pagos, fiscal o seguridad según lo que cambia: los exige `revision.py`); nunca la escribas sin haberlos lanzado.
  3. Salidas de `integrar`: `4` conflicto con main → sección 5; `5` `make test` en rojo con main adentro → corregilo en tu rama como ronda de F4 y volvé a integrar; `6` el principal tiene cambios que chocan → un reintento después de trabajar otra cosa de tu unidad; si sigue, bloquear; `7` falta la revisión → corré F4 con subagentes, corregí y volvé a integrar; `8` no se pudo renumerar la migración → leé el error, corregilo en tu rama y volvé a integrar.
  4. `python3 scripts/agentes/cola.py nota "Bitácora" "<ID>: <qué cambia para el Dueño> · pruebas <números> · revisaron <roles> · <qué decidió el delegado o quedó pendiente>"`. Una sola línea, sin jerga: es el resumen que lee el Dueño al volver.
  5. Las tareas que esperaban la tuya (`cola.py estado`) se destraban solas. Si alguna quedó bloqueada con un motivo que no nombra tu ID, destrabala vos con `python3 scripts/agentes/cola.py desbloquear <otra ID>`: nunca le dejes al Dueño una nota pidiéndole que la destrabe.

### Motor que no es Claude
El prompt te dice con qué motor corrés (`claude`, `agy`…). Las reglas, los revisores y el Dueño delegado son los mismos; cambia esto:
- Leé `AGENTS.md`. Los subagentes están en `.agents/agents/`; donde dice `model: "fable"` usá tu nivel más alto. Se lanzan siempre en este worktree (`Workspace: inherit`).
- **Riesgo alto** (§6 del orquestador) lo implementa solo Claude. Si al terminar F2 la tarea lo es: anotá `Riesgo: alto` en `ESTADO.md`, commit del registro en `tarea/<ID>`, `git switch --detach main`, `python3 scripts/agentes/cola.py solo-claude <ID>` y terminá. Un carril con Claude la retoma desde ahí.
- Los frenos corren como hooks (`.agents/hooks.json`, lo pone el script): si uno te bloquea, cambiá de camino como dice el mensaje; nunca lo toques.

## 4. Dueño delegado
Subagente `general-purpose` con `model: "fable"` y un prompt nuevo (sin tu razonamiento):

> Sos el **Dueño delegado** del POS (leé `CLAUDE.md` y `docs/tareas/AUTONOMO.md` → «Decisiones del Dueño»). El Dueño real no está y te autorizó a aprobar en su lugar. Solo leés; no editás nada. Tarea `<ID>`, registro en `docs/tareas/<ID>/`. Modo: `<backend | completo>`. Te toca: `<plan | cierre | diseño | elegir entre opciones>`.
> - **Plan:** leé la entrada de la tarea en `docs/PLAN_IMPLEMENTACION.md`, `01-analisis.md`, `02-plan.md` y las secciones del maestro que citan. Aprobá solo si hace exactamente lo que pide la tarea, cada escenario `@<etapa>` y CP en alcance tiene prueba (en modo backend: prueba de Go, o figura en «Pantalla diferida»), respeta `CLAUDE.md` (centavos, idempotencia, outbox, secretos, auditoría, offline) y no inventa requisitos. En modo backend el plan tiene que traer el «Contrato de la API» completo y no tocar `frontend/`. En modo completo, todo lo visible tiene artboard o boceto (skill `diseno-mostrador`).
> - **Cierre:** leé `03`–`06`, `git diff --stat <commit-base>` y lo que haga falta del diff. Aprobá solo si `05-verificacion.md` muestra `make test` y `make lint` en verde con números (y `make test-e2e` cuando corresponde), sin bloqueantes ni importantes abiertos en `04-revision.md`, con `CHANGELOG` actualizado y sin el maestro tocado. Comprobá por tu cuenta al menos una afirmación de la evidencia. Un posible error de dinero, cobro duplicado, factura o permisos **nunca** se difiere a `docs/ideas.md` ni queda como menor: es `CAMBIOS`. Sin evidencia escrita no se aprueba, aunque el resumen diga que está bien. En modo backend, además: entrada completa en `docs/tareas/FRONTEND-PENDIENTE.md`. Si cierra `salvo [Persona]`, lo automatizable tiene que estar completo.
> - **Diseño** (solo pantallas que no son caja, cobro, ofertas ni cierre): mirá cada PNG al lado de su artboard base y la lista de estados de la entrada. Aprobá solo si están todos los estados, no se distingue del estilo del lienzo y no cambia textos ni reglas del maestro. Ante la duda, `PARAR`: lo ve el Dueño.
> - **Elegir:** la opción más conservadora y compatible con el maestro; si ninguna lo es sin cambiar el maestro, `PARAR`.
> Respondé en ≤ 20 líneas: `VEREDICTO: APROBADO | CAMBIOS | PARAR`, el motivo con los IDs y la regla que citás y, si es `CAMBIOS`, la lista concreta. Ante una duda real de negocio que el Dueño vería, `PARAR`.

Para acortar las vueltas, pasale al `arquitecto` estos mismos criterios **antes** de que escriba el plan.

## 5. Conflictos al integrar y bloqueos
- **Conflicto aditivo** (los dos lados agregan líneas y no se contradicen) en archivos de cableado o de registro — `backend/cmd/server/main.go` y el registro de rutas, `CLAUDE.md`, `CHANGELOG.md`, `docs/PLAN_IMPLEMENTACION.md`, `docs/tareas/*.md`, `config/*.json`: `git merge main` en tu rama, conservá **los dos lados**, `make test` y `make lint`, commit `Merge main en tarea/<ID>` y volvé a `integrar`.
- Cualquier otro conflicto (la misma función cambiada por dos tareas, dos migraciones que cambian la misma tabla de forma incompatible, lógica de dominio) → `git merge --abort` y bloquear (motivo F).
- **Bloquear** (motivos C, D, F, G, o `PARAR` del delegado) frena **esa tarea**, no la corrida: `ESTADO.md` con fase, motivo y la pregunta exacta con opciones (y cuál tomarías); commit parcial en `tarea/<ID>` (`<ID>: avance parcial (F<n>)`, no se integra); `git switch --detach main`; `python3 scripts/agentes/cola.py bloquear <ID> "<motivo>"` y `python3 scripts/agentes/cola.py nota "Para el Dueño" "<ID>: <pregunta y opciones>"`. Sin commit en main. El Dueño la destraba con `cola.py desbloquear <ID>`.
- **Esperar a otra tarea** (motivo B: necesitás su código o sus tablas, no su número de migración) no es una pregunta para el Dueño: commit de lo hecho en tu rama, `git switch --detach main` y bloqueá con el motivo exacto `espera <otra ID>: <qué necesitás>`. La cola la destraba sola cuando esa tarea llega a main; no escribas nota en «Para el Dueño». Vale también para `CIERRE-<etapa>` (`cola.py bloquear CIERRE-PC-4 "espera T-PC5-01: su tabla oferta"`): mientras espera, la cola te da otro trabajo y después te devuelve el cierre. Nunca gastes iteraciones vacías esperando.
- **Notas resueltas:** si una nota de «Para el Dueño» ya no hace falta (lo resolviste vos o ya pasó), sacala con `python3 scripts/agentes/cola.py nota-hecha "<texto que la identifica>"`. `cola.py nota` no repite una nota igual a otra de la misma sección.
- **Temporales:** usá `$TMPDIR` (es de la iteración y el script lo borra al terminar). Nunca rutas fijas en `/tmp`: el kit las frena. Para borrar lo tuyo adentro de `$TMPDIR` (por ejemplo, las copias de una prueba de mutación ni bien terminás) usá `scripts/agentes/borrar-tmp.sh "$TMPDIR/<algo>"`; `rm -rf` sigue frenado y el script rechaza cualquier ruta fuera de `$TMPDIR`. Nunca le pidas al Dueño que borre temporales.

## 6. `CIERRE-<etapa>`
Flujo `cierre-etapa` en `cierre/<etapa>` desde main, con el Dueño delegado en lugar del Dueño. Integrá `CIERRE-`/`AUDITORIA-` con `carril.sh integrar`. Cada hallazgo `BLOQUEANTE` o `IMPORTANTE` se corrige con el flujo `corregir`, **uno por iteración**, en `corregir/<etapa>-<n>`, con commit `T-<etapa>-NN: corrige …`, se marca corregido en `AUDITORIA-<etapa>.md` y se integra igual (la cola te devuelve `CIERRE-<etapa>` hasta que termines). Cuando no quedan pendientes:
- **CI en verde, siempre antes del tag:** `scripts/agentes/ci-verde.sh` sobre el último commit de `main` (espera hasta 9 minutos; con salida 3 volvé a llamarlo). Salida 1: es un hallazgo `BLOQUEANTE`, corregilo. Salida 4: no pongas el tag; nota en «Para el Dueño».
- `CIERRE-<etapa>.md` empieza con «En corto»: hasta 10 líneas para el Dueño con qué se puede hacer ahora, qué decidió el delegado y qué falta.
- Nombre del tag: `backend-<etapa>` en modo backend (`backend-pc-4`), `etapa-<etapa>` en modo completo.
- `tag_etapa: delegado` (y el control no dice `Dueño`): con el CI en verde y la confirmación del delegado, `git -C <principal> tag -a <tag> -m "Cierre de <etapa>"`.
- `tag_etapa: dueno`: no pongas el tag; `cola.py nota "Para el Dueño" "<etapa> lista: revisá CIERRE-<etapa>.md y poné el tag con: git tag -a <tag> -m 'Cierre de <etapa>'"`.
- `python3 scripts/agentes/cola.py terminar CIERRE-<etapa>`.

## 7. Terminar la iteración
Dejá `ESTADO.md` al día y el worktree en `tarea/<ID>` (si sigue) o en `main` desprendido. No toques el `Estado` del control: lo maneja `paralelo.sh`. Terminá la respuesta con tres líneas: qué hiciste, cómo quedó la unidad y qué espera al Dueño (si algo).
