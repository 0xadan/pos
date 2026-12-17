# Protocolo del Orquestador — POS a medida

Este es el protocolo que sigue **cualquier agente** (Claude Code, Antigravity u otro) cuando trabaja en una tarea de `docs/PLAN_IMPLEMENTACION.md`. Es independiente de la herramienta: los adaptadores de cada una (comandos, subagentes, skills) solo lo invocan.

Las reglas del proyecto están en `CLAUDE.md` (copiadas en `AGENTS.md`). Este protocolo no las reemplaza: las aplica en un orden fijo.

---

## 1. Principios

1. **Una tarea por sesión.** Una tarea = una entrada `T-XXX-NN` del plan.
2. **El documento maestro manda** (`docs/analisis-funcional.md`). Si algo no está ahí, se **pregunta**; no se inventan requisitos ni se amplía el alcance.
3. **Nunca se edita el documento maestro.** Si hace falta un cambio, se escribe una propuesta en `docs/propuestas/` y se espera la aprobación del Dueño.
4. **Dos paradas obligatorias:** después del plan (aprobación) y antes del commit (cierre). Fuera de esas, se para solo por los motivos de la sección 8. Quién responde cada parada sin el Dueño presente lo fija el nivel de autonomía (§12).
4b. **Backend primero** mientras `autonomia.json` diga `modo: backend` (§12.2): la tarea cierra su parte de Go y API y la pantalla queda anotada.
5. **Pruebas primero.** Cada requisito que se cierra tiene una prueba que cita su ID (`// RF-63`, `// CP-40`) y falla antes de implementar.
6. **La revisión es independiente.** El revisor mira el diff, el plan y el documento maestro, no el razonamiento del que implementó.
7. **Todo queda escrito** en `docs/tareas/<ID>/`, para que otro agente u otra herramienta pueda retomar donde quedó.
8. **Mensajes al Dueño en español rioplatense**, cortos y sin jerga innecesaria.

---

## 2. Roles

Las definiciones completas están en `.agents/roles/<rol>.md`. Cada herramienta las recibe como subagentes (ver `docs/agentes/GUIA.md`).

| Rol | Edita | Fase | Para qué |
| :--- | :---: | :---: | :--- |
| `orquestador` | registro | todas | Conduce las fases, decide a quién llamar, consolida, para cuando corresponde. |
| `analista-requisitos` | no | F1 | Extrae RF/RN/CP/HU/escenarios de la tarea; detecta huecos y preguntas. |
| `investigador-apis` | no | F1–F2 | Verifica la documentación vigente de ARCA, Mercado Pago, Epson, SQLite, Svelte… |
| `arquitecto` | no | F2 | Plan de archivos, puertos, módulos, migraciones, estados, ADR necesarios. |
| `qa-pruebas` | pruebas | F2–F3 | Plan de pruebas trazado a RF/CP y escritura de pruebas que fallan primero. |
| `dev-backend` | código Go | F3 | Implementa en `backend/` lo mínimo para poner las pruebas en verde. |
| `dev-frontend` | código web | F3 | Implementa en `frontend/` (Svelte 5, teclado, lector, vistas). |
| `revisor-dinero` | no | F4 | Centavos, redondeos, prorrateo, pesables, formato. |
| `revisor-datos` | no | F4 | SQLite, migraciones, transacciones, solo agregado, índices únicos. |
| `revisor-pagos` | no | F4 | Intentos de cobro, idempotencia, outbox, uso único, MP y terminales. |
| `revisor-fiscal` | no | F4 | ARCA, RN-01/04/09/10/11/16/19, comprobantes y NC. |
| `revisor-seguridad` | no | F4 | Secretos, cifrado, PIN, logs, auditoría RN-21, red. |
| `disenador` | `docs/diseno/`, `../pos-rediseno/` | F2, F4 | Estilo Mostrador: guía del lienzo, boceto de pantallas sin artboard (modelo `fable`), comparación lado a lado. |
| `revisor-caja` | no | F4 | Teclado, modos, lector, atajos, ayuda `H`, offline, mensajes y fidelidad al diseño de Claude Design. |
| `revisor-alcance` | no | F4 | Que se hizo lo pedido y nada más; etiquetas de etapa; documento maestro. |
| `revisor-pruebas` | no | F4 | Que las pruebas fallen de verdad si el código se rompe; mutación a mano en tareas de riesgo alto. |
| `revisor-rendimiento` | no | F4 / cierre de etapa | RNF-01 y RNF-02 pensando en la PC del local. |
| `verificador` | no | F5 | Corre `make test`/`lint`/`test-e2e`, guardarraíles y la definición de terminado. |
| `documentador` | docs | F6 | `CHANGELOG`, ayuda de atajos, ADR, propuestas, registro de cierre. |
| `auditor-etapa` | no | cierre de etapa | Mira el código entero: duplicación, código muerto, desvíos de arquitectura, skills contra ADR. |
| `cajero-simulado` | no | cierre de etapa | Usa la caja como un cajero apurado con Playwright y adaptadores falsos; busca errores de uso. |

---

## 3. Modos de ejecución

**Modo A — con subagentes** (Claude Code, Antigravity). El orquestador es la sesión principal.
- Los roles **de solo lectura** (analista, investigador, arquitecto, revisores, verificador) se delegan como subagentes. Los revisores de F4 se pueden lanzar **en paralelo**.
- **Paralelo por defecto.** Todo lo que no depende de otra cosa se lanza en el mismo mensaje: análisis e investigación de APIs (F1), arquitecto y plan de pruebas una vez que el arquitecto fijó archivos y contrato (F2), pruebas e implementación en cadena (F3, abajo), todos los revisores (F4), `make test` con `make lint` y el borrador del documentador (F5–F6). Esperar a un subagente sin adelantar otra cosa es la excepción y se justifica en `ESTADO.md`.
- Los roles **que editan** (qa-pruebas, dev-backend, dev-frontend, documentador) pueden ir a la vez **solo si sus rutas no se pisan**: qa-pruebas escribe solo archivos de prueba (`*_test.go`, `*.test.ts`, `e2e/`, `testdata/`), dev-* solo código, documentador solo documentación. Nunca dos roles que editan las mismas rutas.
- **Pruebas e implementación en cadena (F3):** mientras dev-* implementa la tanda N, qa-pruebas ya escribe las pruebas de la tanda N+1 contra el contrato de `02-plan.md`. Cuando la tanda N queda en verde, el orquestador corre las pruebas de N+1 y confirma que **fallan por el motivo correcto** (no por la compilación a medias de N) antes de que dev-* las tome. Así las pruebas siguen yendo primero, pero nadie espera.
- **Backend y frontend a la vez:** un rol que edita solo `backend/` y otro que edita solo `frontend/` pueden ir en paralelo (pruebas rojas de cada lado, implementación de la pantalla contra una API ya en verde, correcciones de F4). Condiciones: el contrato de la API está escrito en `02-plan.md`; cada uno corre solo lo suyo (`go test` de sus paquetes o `pnpm vitest run`); ninguno corre `make test-e2e`, `make build` ni `make lint`, ni toca `config/`, migraciones ajenas o el registro del otro; cada uno devuelve su bitácora al orquestador, que es el único que escribe `03-implementacion.md` y hace el commit. Cuando terminan los dos, el orquestador corre `make test` completo. Si una corrección cruza los dos lados (cambia el contrato), va de a uno.
- A cada subagente se le pasa: el ID de la tarea, la ruta `docs/tareas/<ID>/`, qué archivo tiene que escribir o devolver y los archivos de entrada (plan, diff). No se le pasa el razonamiento propio.

**Modo B — secuencial** (herramienta sin subagentes, o si el Dueño lo pide). El orquestador "se pone el sombrero" de cada rol:
1. Anuncia `▶ Rol: <rol>`.
2. Lee `.agents/roles/<rol>.md` y las skills que ese rol indica.
3. Hace su trabajo y escribe su salida en el registro.
4. Anuncia `■ Fin de <rol>` y vuelve a orquestador.
Para la revisión en modo B: releer el diff desde cero (`git diff`) como si fuera de otra persona, con la checklist del revisor.

Si el subagente no está disponible o falla, se sigue en modo B para ese rol y se anota en `ESTADO.md`.

---

## 4. Registro de la tarea (`docs/tareas/<ID>/`)

Se versiona en git. Plantillas en `.agents/plantillas/`.

| Archivo | Lo escribe | Contenido |
| :--- | :--- | :--- |
| `ESTADO.md` | orquestador | Fase actual, próximo paso, herramienta/agente, preguntas abiertas, decisiones. **Es el contrato de traspaso.** |
| `01-analisis.md` | analista-requisitos | Requisitos en alcance y fuera de alcance, escenarios, CP, reglas, huecos. |
| `02-plan.md` | arquitecto + qa-pruebas | Archivos, pruebas trazadas, migraciones, riesgos, revisores previstos. |
| `03-implementacion.md` | dev-* / qa-pruebas | Bitácora: prueba roja → verde, desvíos del plan. |
| `04-revision.md` | orquestador (consolida) | Línea `Revisores: alcance, …` con los que revisaron (sin ella no se integra), hallazgos y cómo se resolvieron. |
| `05-verificacion.md` | verificador | Salida resumida de los comandos y checklist de terminado. |
| `06-cierre.md` | documentador | Entrada de CHANGELOG, mensaje de commit, pasos [Persona] pendientes. |

`ESTADO.md` se actualiza **al terminar cada fase** (y antes de cualquier parada).

**Un commit por fase, no por archivo.** `ESTADO.md` y el registro van en el mismo commit que el trabajo de la fase (o de la tanda). No se hacen commits sueltos de «estado», ni uno por revisor.

**Presupuesto de tamaño (para no inflar el contexto de las fases siguientes):**
- `01-analisis.md` ≤ 100 líneas (solo IDs, resumen de 1 línea y preguntas; sin copiar párrafos del maestro).
- `02-plan.md` ≤ 150 líneas (tablas compactas de archivos y pruebas, decisiones puntuales).
- `03-implementacion.md` ≤ 60 líneas (lista corta rojo → verde y desvíos; sin pegar firmas de código que ya están en los `*_test.go`).
- `04-revision.md`, `05-verificacion.md` y `06-cierre.md` ≤ 50 líneas cada uno.

---

## 5. Fases

### F0 — Contexto (orquestador)
1. Correr `python3 scripts/agentes/estado.py --tarea <ID>` para ubicar la tarea (título, descripción, *Acepta*, marcas e IDs citados) y el estado del registro. **No leer todavía** `docs/analisis-funcional.md`: ese análisis lo hace `analista-requisitos` en F1 (evita leer el documento maestro dos veces).
2. Comprobar precondiciones:
   - Todas las tareas anteriores del plan están tildadas (dependencias). Si no, avisar y preguntar. Excepción: en una corrida en paralelo (§11) la cola ya decidió que la tarea se puede hacer; solo frena una dependencia escrita en el plan o que esta tarea necesite el código de otra.
   - Regla de oro: la etapa anterior cerró su criterio (sección 9 del documento maestro).
   - `[Bloquea: pendiente N]`: leer solo ese pendiente en 10.6. Si no está resuelto → **parada** (motivo B).
   - `[Persona]`: anotar qué parte hace el Dueño; nunca simularla.
   - `git status` limpio (si no, preguntar qué hacer con los cambios).
3. Crear `docs/tareas/<ID>/ESTADO.md` desde la plantilla (o leerlo si ya existe → ver flujo `retomar`).

### F1 — Análisis (analista-requisitos; investigador-apis si hay sistema externo)
Salida: `01-analisis.md`. Debe listar:
- RF/RN/RNF en alcance **de esta tarea** (con la parte que corresponde si el RF es de varias etapas).
- Escenarios Gherkin con la etiqueta de la etapa en curso que esta tarea cumple; los de otras etapas se nombran como "fuera de alcance".
- CP del criterio *Acepta*.
- Reglas de `CLAUDE.md` que aplican (dinero, idempotencia, offline, auditoría, teclado…).
- **Huecos y preguntas**: todo lo que el documento no define. Si alguno impide planificar → parada (motivo A).

### F2 — Plan (arquitecto + qa-pruebas)
Salida: `02-plan.md` (plantilla). Contenido mínimo:
- Archivos a crear/modificar, por módulo, con una línea de propósito.
- Puertos y adaptadores (real y falso) que aparecen.
- Migraciones nuevas (número y tablas).
- Plan de pruebas: cada prueba con su ID (`RF-xx`, `CP-xx`, escenario) y tipo (tabla, integración, golden, Vitest, Playwright), agrupadas por tanda de F3.
- Comandos para verificar y criterio manual para el Dueño.
- Decisiones técnicas que merecen ADR y propuestas de cambio al documento maestro.
- Si la tarea cambia algo visible: artboards del lienzo que aplican y, para lo que no tiene, el **boceto** de `disenador` (trabajo B), que se muestra en la Parada 1 con el plan (skill `diseno-mostrador`).
- Revisores previstos para F4 (matriz de la sección 6).
- Fuera de alcance explícito.

**🛑 PARADA 1 — Aprobación del plan.** Mostrar al Dueño el plan corto (no el archivo entero: un resumen de 10–25 líneas con archivos y pruebas) y preguntar: "¿Lo apruebo así o cambiamos algo?". Anotar en `ESTADO.md`: `fase: F2 — esperando aprobación`. No escribir código hasta el "sí".

### F3 — Implementación con pruebas primero (qa-pruebas → dev-backend / dev-frontend)
**Por tandas**, en este orden y salteando las que la tarea no tenga: (1) dominio (Go, pruebas de tabla), (2) integración (SQLite, API, adaptadores, golden), (3) pantalla (Vitest y Playwright). Cada tanda hace los pasos 1 a 3 antes de empezar la siguiente.
- Cada tanda usa un **subagente nuevo** de qa-pruebas y de dev-*: no se continúa el de la tanda anterior (así el contexto no se acumula).
- Las tandas van **en cadena** (§3): qa-pruebas de la tanda N+1 corre a la vez que dev-* de la tanda N. Si la tarea tiene backend y frontend, las dos cadenas corren a la vez (la de pantalla arranca con la API de su tanda ya en verde o con su contrato escrito en `02-plan.md`).
- El encargo nombra la tanda, los archivos a leer y a tocar, las secciones de `02-plan.md` y los IDs del documento maestro que hacen falta.
- Al cerrar cada tanda, anotar en `03-implementacion.md` qué quedó hecho; la siguiente arranca desde esa bitácora.
- En modo B: hacer las tandas igual, una por vez.

1. qa-pruebas escribe las pruebas de la tanda. Correrlas y comprobar que **fallan por el motivo correcto** (no por un error de compilación ajeno).
2. dev-* implementa lo mínimo para ponerlas en verde, respetando la arquitectura hexagonal y las reglas de `CLAUDE.md`.
3. Refactor con las pruebas en verde.
4. `make test` al cerrar cada tanda (y `make lint` al final). **Tandas de pantalla** (modo `frontend`, o cualquier tanda cuyo diff no toque `backend/`): `make test-frontend` (Vitest, eslint y svelte-check) en vez de `make test`; `make test` completo y `make lint` se corren una sola vez, en F5 (decisión del Dueño, 2026-12-17). Capturas: solo los estados que la tanda cambia, no `make capturas-diseno` entero. Mientras se itera, se corren solo los paquetes tocados (`go test ./internal/<módulo>/...`, `pnpm vitest run <archivo>`).
   - Playwright en F3 y en las correcciones de F4: **solo las specs tocadas o afectadas**, con `make test-e2e SPEC="e2e/<a>.spec.ts e2e/<b>.spec.ts"`. En F5 de una pantalla tampoco se corre la suite entera, salvo que el núcleo cambie (sección F5).
   - **Un solo `make test-e2e` a la vez** en la máquina (usa puertos fijos desde 7171 y recompila la interfaz embebida): lo corre el orquestador o un único subagente. Entre carriles lo garantiza un candado (`scripts/agentes/candado.sh`): si otro carril la está corriendo, `make test-e2e` espera su turno.
5. Bitácora en `03-implementacion.md`: qué prueba, rojo → verde, desvíos.
- Si el plan aprobado tiene que cambiar **en algo que el Dueño vería** (alcance, tablas, teclas, mensajes, dependencias nuevas) → parada (motivo C).
- Dependencias nuevas fuera del stack de `CLAUDE.md` → ADR + parada.

### F4 — Revisión (revisores según matriz, en paralelo)
1. Armar la lista de revisores con la matriz (sección 6) sobre `git diff --name-only <commit-base>` y el contenido.
2. A cada revisor especialista se le pasa: ID, `02-plan.md`, su checklist y **solo el diff de sus rutas** (`git diff <commit-base> -- <rutas del revisor>`), nunca el diff entero si no toca su dominio. `revisor-alcance` recibe `git diff --stat <commit-base>` y el diff acotado a archivos de código/config. Cada uno devuelve hallazgos con el formato de la sección 7.
   Los revisores **devuelven sus hallazgos en la respuesta**; no escriben archivos. No hay `04-revision-<rol>.md`: el único archivo es `04-revision.md`.
3. El orquestador consolida en `04-revision.md` y decide:
   - `BLOQUEANTE` o `IMPORTANTE` → volver a F3 para corregir; después, **solo el revisor que lo marcó** revisa la corrección.
   - `MENOR` → se corrige si es barato o queda anotado.
4. Máximo **2 rondas**. Si sigue habiendo bloqueantes → parada (motivo D). No hay ronda 3.
   - La ronda 2 no es otra revisión completa: cada revisor que marcó algo recibe **solo el diff de la corrección** (`git diff <commit de la ronda 1>`) y contesta si su hallazgo quedó resuelto y si la corrección rompió algo de su dominio. No se buscan hallazgos nuevos en código que la corrección no tocó.
   - Las correcciones de backend y de frontend de una misma ronda van en paralelo (sección 3).

### F5 — Verificación (verificador)
Salida: `05-verificacion.md`. Corre y resume:
- `make test` (siempre), `make lint` (siempre), `make test-e2e` (si la tarea toca la caja y ya existe el frontend, desde T-PC1-08). `make test` y `make lint` pueden correr a la vez; `make test-e2e` va solo, después (la carga de otras corridas hace fallar las specs del lector).
- **Tareas de pantalla** (modo `frontend`, o un diff que no toca `backend/`; decisión del Dueño, 2026-12-17): la e2e de F5 es la de las specs afectadas, no la suite entera. Specs que corre F5 en una pantalla: `python3 scripts/agentes/specs_afectadas.py <commit-base> <ID>` (las del diff, las que nombran `02-plan.md` y `03-implementacion.md` y las de la familia de cada archivo; `TODAS` si toca el núcleo: teclado, marco, cliente de la API, estilos, `config/`, ayudas de e2e cambiadas o el backend). Se corre `make test-e2e SPEC="<lo que imprime>"`, o la suite entera si imprime `TODAS`; si no imprime nada, «e2e: no aplica (sin specs afectadas)». La suite entera la corre el CI de GitHub en cada `main` que sube `carril.sh integrar` (ver «CI en rojo» en el flujo `autonomo`) y el cierre de etapa. La evidencia de `05-verificacion.md` es esa corrida en verde, con la salida del script.
- `make test-e2e` entera reparte las specs en 3 partes en paralelo, cada una con su backend (`E2E_PARTES`; unos 6 minutos). Si falla una spec: se corrige, se repite **esa spec** (`make test-e2e SPEC=…`) hasta que pase y recién entonces se repite la corrida de F5 (la suite entera o las specs afectadas) **una vez más**.
- `python3 scripts/agentes/guardarrailes.py --base <commit-base>`.
- `python3 scripts/agentes/trazabilidad.py --tarea <ID>`: cada RF/CP de la tarea con al menos una prueba que lo cita.
- Checklist `.agents/checklists/terminado.md` (sección 12 del documento maestro + `CLAUDE.md`).
- Criterio *Acepta* del plan: cómo lo prueba el Dueño a mano, en pasos.
Si algo falla → volver a F3 (cuenta como ronda de F4).

### F6 — Documentación (documentador)
- Entrada en `CHANGELOG.md` (sección "Sin publicar") con el ID de la tarea.
- Ayuda `H` / `config/atajos.json` si la tarea agrega teclas (las de etapas posteriores, deshabilitadas).
- ADR en `docs/decisiones/NNNN-*.md` si hubo una decisión técnica. Si la decisión cambia algo de `CLAUDE.md`, actualizar `CLAUDE.md` (eso sí está permitido) y regenerar adaptadores (`python3 scripts/agentes/generar.py`).
- **Skills al día:** si hubo ADR o propuesta aplicada, buscar en `.agents/skills/` y `.agents/roles/` lo que la contradiga (`grep` por los términos que cambiaron) y corregirlo en el mismo cierre. Una skill vieja hace que la próxima tarea arranque mal.
- Propuestas al documento maestro en `docs/propuestas/` (nunca editarlo).
- `06-cierre.md` con el mensaje de commit propuesto.

### F7 — Cierre
**🛑 PARADA 2 — Cierre.** Presentar al Dueño:
- Qué se hizo (3–6 líneas) y qué quedó fuera.
- Evidencia: pruebas y comandos en verde (números).
- Pasos `[Persona]` pendientes y cómo probar a mano el criterio *Acepta*.
- Mensaje de commit propuesto: `T-PC1-05: catálogo y proveedores por API`.
- "¿Tildo la tarea y hago el commit?"

Con el "sí":
1. Tildar la tarea en `docs/PLAN_IMPLEMENTACION.md` (`- [ ]` → `- [x]`). Si queda un paso `[Persona]` pendiente, no se tilda: se anota en `ESTADO.md` como `cerrada salvo [Persona]`.
2. `git add` de los archivos de la tarea (nunca `git add -A` a ciegas: revisar `git status`).
3. `git commit` con el mensaje aprobado (en español, imperativo, con el ID).
4. `ESTADO.md` → `fase: cerrada`.
5. **Nunca `git push`** salvo que el Dueño lo pida. Excepción autorizada (2026-12-15): `carril.sh integrar` sube `main` sola después de cada integración.

---

## 6. Matriz de revisores

`revisor-alcance` y `verificador` participan **siempre**. `disenador` (trabajo C, comparación lado a lado) participa siempre que el diff cambie algo visible en `frontend/src/`. Los demás, si el diff toca:

| Revisor | Rutas | O el contenido menciona |
| :--- | :--- | :--- |
| `revisor-dinero` | `internal/shared/dinero`, `internal/pos`, `internal/contabilidad`, `internal/pagos`, cálculos en `frontend/src/**` | importes, `Centavos`, `Milesimas`, redondeo, prorrateo, pesable, vuelto, recargo, descuento |
| `revisor-datos` | `backend/migrations/`, `**/sqlite*`, `**/repositorio*`, outbox, auditoría | `CREATE TABLE`, `INSERT`, `UPDATE`, transacciones, índices |
| `revisor-pagos` | `internal/pagos`, `internal/pos` (cobro), outbox | `INTENTO_COBRO`, `IntentoCobro`, `external_reference`, idempotencia, `PAGO`, terminal |
| `revisor-fiscal` | `internal/fiscal` | ARCA, CAE, comprobante, CUIT, NC, `CondicionIVAReceptorId` |
| `revisor-seguridad` | `internal/shared` (cripto, usuarios, logs, config), `cmd/server`, `scripts/` | secreto, token, clave, PIN, Argon2, AES, `slog`, `Listen`, auditoría |
| `revisor-caja` | `frontend/src/teclado`, vistas de caja, `config/atajos.json`, **cualquier `.svelte` o `app.css`** (diseño «Mostrador») | atajos, modo, lector, modal, sonido, mensajes al usuario, clases, colores |
| `revisor-pruebas` | `internal/shared/dinero`, `internal/pagos`, `internal/fiscal`, cobro y estados en `internal/pos`, outbox, `backend/migrations/` | tarea de **riesgo alto** (ver abajo) |
| `revisor-rendimiento` | búsqueda del catálogo, consultas de informes, vista principal de caja | `SELECT` nuevo sobre tablas de registro, búsqueda, listados |

**Riesgo alto:** una tarea es de riesgo alto si toca dinero (`shared/dinero`, cálculos de cobro), cobros o pagos, fiscal, máquinas de estados, outbox, migraciones, cripto o secretos. En esas tareas `revisor-pruebas` participa siempre y el modo autónomo pide una segunda mirada (flujo `autonomo`). Se anota `Riesgo: alto` en `ESTADO.md` al terminar F2.

`auditor-etapa`, `cajero-simulado` y `revisor-rendimiento` corren juntos **una vez por etapa**, en el flujo `cierre-etapa`: no frenan cada tarea.

Ante la duda, se incluye el revisor: una revisión de más es barata; un error de dinero o fiscal no.

---

## 7. Formato de hallazgos

Cada revisor devuelve exactamente esto:

```markdown
## <rol> — <ID>
Veredicto: APROBADO | CAMBIOS REQUERIDOS

- [BLOQUEANTE] ruta/archivo.go:42 — Qué está mal. Regla: CLAUDE.md "Dinero en centavos" / RN-06. Propuesta: cómo corregirlo.
- [IMPORTANTE] …
- [MENOR] …

Verificado sin hallazgos: lista corta de lo que sí se revisó.
```

- **BLOQUEANTE**: rompe una regla de `CLAUDE.md`, un RN/RF, pierde dinero o datos, deja un secreto expuesto, o una prueba del criterio *Acepta* no pasa.
- **IMPORTANTE**: bug probable, falta una prueba de un caso del documento, deuda que la próxima tarea va a pisar.
- **MENOR**: estilo, nombres, legibilidad.
Sin "me parece": cada hallazgo cita la regla o el requisito.

---

## 8. Cuándo parar y preguntar

Además de las dos paradas obligatorias, el orquestador para y pregunta cuando:

- **A.** Falta información en el documento maestro para decidir algo que el Dueño vería.
- **B.** La tarea tiene `[Bloquea: pendiente N]` sin resolver, o una tarea anterior no está tildada.
- **C.** El plan aprobado tiene que cambiar (alcance, tablas, teclas, mensajes, dependencias).
- **D.** Dos rondas de revisión y siguen los bloqueantes, o `make test` no se puede poner en verde.
- **E.** Una prueba pediría ARCA producción, credenciales reales de MP o la impresora real.
- **F.** Una operación destructiva: borrar archivos, `git reset`/`checkout` que pierde cambios, editar una migración ya aplicada, tocar datos de `/var/lib/pos`.
- **G.** Hay que cambiar el documento maestro (se escribe la propuesta y se espera).

**Alcance congelado (decisión del Dueño, 2026-12-11):** hasta que el sistema esté instalado y vendiendo en el local no se suman requisitos nuevos al documento maestro. Una idea nueva (del Dueño o de un agente) se anota en `docs/ideas.md` con una línea y se sigue con el plan. Las propuestas solo corrigen o aclaran lo que ya está (huecos, contradicciones, columnas que faltan).

Al parar: actualizar `ESTADO.md` (fase, motivo, pregunta exacta) y hacer **una** pregunta clara, con opciones si se puede.

---

## 9. Traspaso entre herramientas

`docs/tareas/<ID>/ESTADO.md` es el contrato. Cualquier agente puede retomar con el flujo `retomar <ID>`:
1. Leer `ESTADO.md` y los archivos de fases ya hechas.
2. Verificar con `git log`/`git diff` que el árbol coincide con lo que dice el estado.
3. Seguir desde "Próximo paso". Anotar en la bitácora de `ESTADO.md`: fecha, herramienta y fase retomada.

---

## 10. Lo que el orquestador nunca hace

- Editar `docs/analisis-funcional.md`.
- Implementar algo de una etapa posterior "porque ya estaba".
- Usar `float` para importes, redondear fuera de `shared/dinero`.
- Llamar a ARCA o a la impresora dentro de la transacción de la venta.
- Reintentar un cobro o un `FECAESolicitar` sin consultar antes.
- Escribir secretos en el repositorio, en los logs o en el registro de la tarea.
- Saltar una parada obligatoria, aunque "sea obvio".
- Hacer `git push`, borrar ramas o reescribir historia sin pedido explícito.
- Marcar como hecho un paso `[Persona]`.

---

## 11. Carriles: varias tareas a la vez

Una sesión sigue trabajando **una** unidad de trabajo; lo que se paraleliza son las sesiones. `make autonomo` (`scripts/agentes/paralelo.sh [<límite>] [--carriles N] [--tag-dueno] [--fondo]`) es el único modo autónomo: lee límite, carriles, nivel y modo de `.agents/config/autonomia.json` (§12) y crea N **carriles** (worktrees `../pos-c1`, `../pos-c2`…), cada uno con `autonomo.sh` en «modo carril», y los vigila hasta el límite. Qué hace cada carril lo decide la **cola** (`scripts/agentes/cola.py`): orden del plan, dependencias escritas en el plan («Depende de», «Va después/antes de», con rangos), regla de oro (una etapa empieza cuando la anterior tiene su tag; las `T-DIS` no tienen etapa que cerrar), una tarea o un cierre por carril, y las tareas con zona tomada por otra sesión quedan afuera. Ver cómo va: `make autonomo-estado`; frenar: `make autonomo-parar`. Con 1 carril trabaja en serie.

**Qué se comparte y cómo no choca:**

| Recurso | Regla |
| :--- | :--- |
| `main` | Solo se toca con `carril.sh integrar` (candado `main`): exige la revisión F4 de las `tarea/*` con código (`revision.py`), trae main a la rama, numera sus migraciones, `make test` si algo cambió, `merge --no-ff` en el worktree principal. Nunca `git switch main` dentro de un carril. |
| `make test-e2e`, `make capturas-diseno` | Candado `e2e`: una suite por vez en toda la PC (puertos 7171+ y las specs del lector fallan con carga). |
| `make dev` | Candado `dev` (puertos 7070 y 5173). |
| `make test`, `make lint`, `go test`, `vitest` | Libres: cada worktree tiene sus carpetas temporales. |
| Números de ADR y propuesta | Se **reservan** al aprobar el plan: `reservar.py numero <tipo> <ID>`. |
| Números de migración | Provisorios en la rama (el que sigue en su árbol); el definitivo lo pone `carril.sh integrar` (`migraciones.py`). Nadie espera a otro por un número. |
| Zonas calientes | Se **toman** al aprobar el plan: `reservar.py zona tomar <zona> <ID>`; se sueltan al integrar. |
| `CHANGELOG.md`, `docs/tareas/AUTONOMO.md`, `docs/tareas/FRONTEND-PENDIENTE.md` | Merge por unión (`.gitattributes`): las entradas de dos carriles se suman sin conflicto. |
| `docs/PLAN_IMPLEMENTACION.md` | Cada carril tilda solo su tarea (una línea distinta): no choca. |

**Zonas calientes** (archivos que dos tareas no pueden cambiar a la vez sin pisarse):
- `caja`: `frontend/src/views/CajaPC.svelte`, `frontend/src/components/caja/`, `frontend/src/teclado/`, `frontend/src/lib/` de la caja.
- `cobro`: `ModalCobro.svelte`, `frontend/src/components/cobro/`, `internal/pos` (cobro) e `internal/pagos`.
- `config-atajos`: `config/atajos.json` y la ayuda `H`.
- `plan`: cualquier cambio al plan que no sea tildar la tarea propia.
- `pantalla-<nombre>`: una pantalla de gestión con lo suyo (`views/<Nombre>.svelte` y `components/<nombre>/`): `pantalla-productos`, `pantalla-clientes`, `pantalla-compras`, `pantalla-configuracion`, `pantalla-cobros-recibidos`, `pantalla-facturacion-pendiente`. Una tarea que agrega una sección a esa pantalla (por ejemplo Backup en Configuración) y T-DIS-06 la toman por turno.

**Reglas:**
- Las dependencias que importan tienen que estar **escritas en el plan** («Depende de T-…», «Va después de T-…»): es lo único que mira la cola. Si una tarea nueva depende de otra, se escribe así al agregarla.
- Dos tareas que comparten zona caliente pueden estar en curso a la vez: la segunda adelanta lo que no toca la zona y espera.
- La regla de oro sigue: una etapa no empieza hasta que la anterior tiene su tag. El cierre de etapa lo hace un solo carril cuando todas sus tareas están cerradas.
- Una tarea que hacés vos en otra sesión: tomá su zona (`reservar.py zona tomar <zona> <ID>`) y la cola no la ofrece; la zona se suelta sola cuando la tarea queda tildada en main.
- **3 carriles** por defecto y 4 como máximo en la PC de desarrollo (12 núcleos, 14 GB). En modo backend casi no se usa el candado de la e2e, así que los carriles no se esperan.
- **Conflictos al integrar:** un choque aditivo en archivos de cableado o de registro (`backend/cmd/server/main.go`, registro de rutas, `CLAUDE.md`, `CHANGELOG.md`, el plan, `docs/tareas/*.md`, `config/*.json`) lo resuelve el carril conservando los dos lados y corriendo `make test`; cualquier otro conflicto de código bloquea la tarea (flujo `autonomo`, sección 5).

---

## 12. Autonomía y modo «backend primero»

Dos decisiones del Dueño viven en `.agents/config/autonomia.json` y se leen en cada iteración (`python3 scripts/agentes/autonomia.py ver`; se cambian con el flujo `autonomia`). Valen sin commit ni reinicio.

### 12.1 Niveles de autonomía

| Nivel | Decide solo | Frena y espera al Dueño |
| :--- | :--- | :--- |
| 1 · Con vos | Nada: no hay corrida desatendida | Plan y cierre de cada tarea (flujo `tarea`) |
| 2 · Planes tuyos | Implementa, revisa, cierra e integra las tareas con plan aprobado; mientras, prepara los planes de las siguientes | Cada plan (flujo `aprobar`) y el cierre de etapa |
| 3 · Etapa sola | Además aprueba planes y cierres (Dueño delegado; abogado del diablo en riesgo alto), elige la opción conservadora ante un hueco del maestro y corrige la auditoría | Al terminar cada etapa: deja la auditoría hecha y espera el tag del Dueño para empezar la siguiente |
| 4 · Hasta el límite | Además pone el tag de etapa, encadena etapas y adelanta tareas de la siguiente mientras se audita la anterior | Solo el límite o la hora de corte |

**En ningún nivel** un agente decide solo: aprobar el diseño de caja, cobro, ofertas o cierre (§12.3), editar el documento maestro, hacer `git push` a mano (`main` la sube `carril.sh integrar`), usar credenciales o servicios reales, dar por hecho un paso `[Persona]`, sumar una dependencia fuera del stack, una operación destructiva (motivo F) o sumar alcance. En esos casos la tarea se bloquea con la pregunta escrita y la corrida sigue con otra.

**Motores** (decisión del Dueño, 2026-12-15): `motores` dice qué agente CLI corre cada carril (`["claude", "agy", "agy"]`; sin el campo, todos `claude`) y `opciones_motor`, su modelo y esfuerzo. Todos siguen los mismos flujos, revisores y frenos. Cómo se llama cada uno, sus frenos y su aviso de cupo están en un solo archivo, `scripts/agentes/motores.sh`: sumar otro CLI es agregar ahí `correr_`, `preparar_` y `cupo_`.
- **Frenos de `agy`:** `.agents/adaptadores/antigravity/` traduce los hooks de Claude Code. Antes de cada iteración se copian al worktree y se prueba que bloqueen; si no, el carril no arranca. Si hubo cambios y el freno no corrió, el carril se para y avisa.
- **Riesgo alto, solo Claude:** `solo_claude` lista lo que no se ofrece a otro motor (`CIERRE` = los cierres de etapa), y un carril que descubre riesgo alto en F2 la devuelve con `cola.py solo-claude <ID>`.
- **Sin cupo:** el carril conserva su tarea y su worktree, espera hasta la hora en que vuelve el cupo (con límite semanal, reprueba cada 6 h) y sigue solo con la misma tarea. Los otros carriles no se enteran. Si la corrida se cortó mientras tanto, `make autonomo` la retoma igual. Cambiarle el motor a un carril que espera lo despierta.

Los otros campos: `limite` (un ID o una etapa entera), `carriles` (1 a 4), `hora_corte` (la corrida pone `PARAR` a esa hora) y `modo`.

### 12.2 Modo `backend` (decisión del Dueño, 2026-12-14)

Con `modo: backend` cada tarea hace **solo su parte de Go y API**. La pantalla se diseña después en Claude Design y se implementa cuando el Dueño lo diga (`modo: frontend`). Cambios al protocolo:

| Fase | En modo backend |
| :--- | :--- |
| F1 | El analista separa «Backend» de «Pantalla diferida» (lo visible, teclas, escenarios que solo se prueban en pantalla). |
| F2 | El arquitecto escribe en `02-plan.md` el **Contrato de la API**: cada ruta con método, cuerpo, respuesta, errores con su mensaje al usuario y eventos de WebSocket. Es lo que después reciben Claude Design y `dev-frontend`: tiene que alcanzar para hacer la pantalla sin leer el Go. Sin `disenador`. |
| F3 | Solo tandas de dominio e integración. Cada ruta nueva tiene prueba de integración en Go (incluidos permisos, PIN y errores). Sin `dev-frontend`, Vitest ni Playwright. Nadie edita `frontend/` (lo frena un hook en los carriles), salvo `frontend/e2e/` cuando una spec existente cambia por el contrato. |
| F4 | Matriz de §6 sin `revisor-caja` ni `disenador`. |
| F5 | `make test` y `make lint`. `make test-e2e` entera **solo** si el diff cambia una ruta, respuesta o permiso que ya existía (lo dice `git diff <commit-base>` sobre archivos que no son nuevos); si no, se anota «e2e: no aplica (modo backend, sin cambios de contrato)». |
| F6 | CHANGELOG y ADR. `config/atajos.json` y la ayuda `H` quedan para la pantalla. |
| F7 | Entrada en `docs/tareas/FRONTEND-PENDIENTE.md` (formato en ese archivo). La tarea **no se tilda**: `ESTADO.md` → `cerrada salvo [Frontend]` (y `[Persona]` si además lo tiene). Para la cola cuenta como hecha. |

- **Tarea sin parte de backend** (solo pantalla): F1 lo detecta; se escribe la entrada en `FRONTEND-PENDIENTE.md`, `ESTADO.md` → `cerrada salvo [Frontend] (sin parte de backend)` y se cierra sin F3 a F5.
- **Fuera del modo backend:** las tareas de `fuera_de_backend` (hoy T-PC6-08) y la fase Android; la cola no las ofrece.
- **Cierre de etapa:** flujo `cierre-etapa` sin `cajero-simulado`; el tag es `backend-<etapa>` (`backend-pc-4`) y alcanza para la regla de oro en modo backend. El tag `etapa-<etapa>` se pone cuando la etapa tenga sus pantallas.
- **Después del backend** (cuando el Dueño lo diga): primero `modo: diseno` y recién con su aprobación `modo: frontend` (§12.3).

### 12.3 Pantallas: primero el diseño, después el código (decisión del Dueño, 2026-12-14)

Las pantallas de `docs/tareas/FRONTEND-PENDIENTE.md` pasan por dos fases, con una compuerta del Dueño en el medio:

| Paso | Modo | Qué pasa | Quién decide |
| :--- | :--- | :--- | :--- |
| 1. Diseño | `diseno` | Un carril por pantalla: el `disenador` dibuja en estilo Mostrador todos los estados (flujo `disenar`, parte A). No se edita `frontend/`. La tarea queda `Diseño: para aprobar`. | Nadie: se prepara |
| 2. Compuerta | — | El Dueño ve los diseños en el lienzo de Claude Design y con el flujo `disenar` aprueba o pide cambios; los cambios vuelven al paso 1. | El Dueño; las secundarias, también el Dueño delegado |
| 3. Código | `frontend` | La cola ofrece solo las tareas con `Diseño: aprobado`. Se programan por pantalla (zonas `pantalla-<nombre>`, Vitest, e2e) y se comparan lado a lado contra el diseño aprobado (skill `diseno-mostrador`). Al cerrar se tilda la tarea. | Según el nivel de autonomía |

- **Estilo Almacén (Dueño, 2026-12-16; ADR 0076):** los bocetos aprobados de `../pos-rediseno/bocetos/<ID>/` están dibujados en Mostrador. Al programar se compara contra el dibujo **del mismo nombre** en `../pos-rediseno/almacen/project/` (`make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="…"`), que es el mismo estado ya en Almacén; el boceto de Mostrador solo vale si no hay dibujo en `almacen/`, y entonces con los colores y la letra de `docs/diseno/GUIA-ALMACEN.md`.
- El diseño aprobado vale como artboard del lienzo: «parecido» no alcanza, cada diferencia se corrige o se lista para el Dueño.
- **Quién aprueba (decisión del Dueño, 2026-12-15):** todo lo que se ve en **caja, cobro, ofertas o cierre** lo aprueba **solo el Dueño**. Las demás pantallas son secundarias y desde el nivel 3 las puede aprobar el Dueño delegado, mirando cada PNG al lado de su artboard base; si una pantalla mezcla las dos cosas o hay duda, la aprueba el Dueño. El Dueño puede reabrir cualquiera. El delegado también aprueba el plan y el cierre de la tarea de código, que tiene que seguir el diseño aprobado.
- En modo `completo` vale lo mismo: lo visible de una tarea se diseña y se aprueba, con la misma regla, antes de F3.
- Cuando una etapa tiene todas sus pantallas programadas se hace su cierre completo (con `cajero-simulado`) y se pone el tag `etapa-<etapa>`.
